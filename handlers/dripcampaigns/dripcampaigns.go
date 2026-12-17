// Package dripcampaigns lists, edits and reports on drip campaigns.
package dripcampaigns

import (
	"context"
	"fmt"
	"maps"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
)

func Index(r *web.Request) *web.Response {
	drips, err := model.Query[models.DripCampaign]().With("list", "updated_by").OrderByDesc("updated_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, len(drips))
	for i, drip := range drips {
		counts, err := enrollmentCounts(r, drip.ID)
		if err != nil {
			return web.Fail(err)
		}
		emails, err := db.Table("drip_emails").WhereEq("drip_campaign_id", drip.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		sent, err := sentDeliveries(db.Table("drip_deliveries").WhereEq("drip_campaign_id", drip.ID)).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		row := map[string]any{
			"id":         drip.ID,
			"name":       drip.Name,
			"status":     drip.Status,
			"locked":     drip.Locked,
			"start_type": drip.StartType,
			"list":       nil,
			"emails":     emails,
			"active":     counts[models.DripActive],
			"sent":       sent,
			"updated_at": drip.UpdatedAt,
			"updated_by": props.UserRef(drip.UpdatedBy),
		}
		if drip.List != nil {
			row["list"] = props.Ref{ID: drip.List.ID, Name: drip.List.Name}
		}
		rows[i] = row
	}

	return inertia.Render("DripCampaigns/Index", inertia.Props{"drips": rows})
}

type NewDripForm struct {
	ListID *int64 `json:"list_id"`
}

func (f *NewDripForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ListID, rule.Exists("lists", "id")))
}

// Store starts a draft with the install's tracking defaults and the first verified sending domain.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDripForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ListID != nil {
		if err := checkStaticList(r, *form.ListID); err != nil {
			return web.Fail(err)
		}
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	drip := models.DripCampaign{
		Name:        "Untitled drip campaign",
		Status:      models.DripDraft,
		ListID:      form.ListID,
		StartType:   models.AfterJoining,
		FromName:    settings.OrganizationName,
		FromLocal:   "news",
		ReplyTo:     &user.Email,
		TrackOpens:  settings.TrackOpens,
		TrackClicks: settings.TrackClicks,
		UpdatedByID: &user.ID,
	}
	domain, err := model.Query[models.SendingDomain]().WhereEq("status", models.DomainVerified).OrderBy("domain").First(r)
	if err == nil {
		drip.FromDomain = domain.Domain
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err := model.Create(r, &drip); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/drip-campaigns/%d/edit", drip.ID))
}

func checkStaticList(ctx context.Context, listID int64) error {
	static, err := model.Query[models.List]().WhereEq("id", listID).WhereEq("kind", models.StaticList).Exists(ctx)
	if err != nil {
		return err
	}
	if !static {
		return actions.Invalid("list_id", "Choose a static list. Drip campaigns can't use segments.")
	}

	return nil
}

func Show(r *web.Request) *web.Response {
	drip, err := model.Query[models.DripCampaign]().With("list", "subscription_type").FromRoute(r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	emails, err := actions.DripEmails(r, drip.ID)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := enrollmentCounts(r, drip.ID)
	if err != nil {
		return web.Fail(err)
	}
	filters := ContactFilters{Status: "all", Group: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	contacts, err := contactPage(r, &drip, filters)
	if err != nil {
		return web.Fail(err)
	}
	ungrouped := false
	if drip.Staggered() {
		ungrouped, err = db.Table("drip_enrollments").WhereEq("drip_campaign_id", drip.ID).WhereNull("stagger_group").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	rows := make([]map[string]any, len(emails))
	for i, email := range emails {
		stats, err := emailStats(r, db.Table("drip_deliveries").WhereEq("drip_email_id", email.ID))
		if err != nil {
			return web.Fail(err)
		}
		stats["id"] = email.ID
		stats["subject"] = email.Subject
		stats["delay_amount"] = email.DelayAmount
		stats["delay_unit"] = email.DelayUnit
		stats["delay_minutes"] = email.DelayMinutes
		stats["condition"] = email.Condition
		stats["variants"] = []any{}
		if email.Condition != nil {
			variants := []any{}
			for _, variant := range []models.DripVariant{models.MatchedVariant, models.DefaultVariant} {
				counts, err := emailStats(r, db.Table("drip_deliveries").WhereEq("drip_email_id", email.ID).WhereEq("variant", variant))
				if err != nil {
					return web.Fail(err)
				}
				counts["variant"] = variant
				counts["subject"] = email.Subject
				if variant == models.MatchedVariant && email.VariantKind == models.WholeEmailVariant {
					counts["subject"] = email.VariantSubject
				}
				variants = append(variants, counts)
			}
			stats["variants"] = variants
		}
		stats["groups"] = []any{}
		if drip.Staggered() {
			if stats["groups"], err = groupStats(r, &drip, email.ID, ungrouped); err != nil {
				return web.Fail(err)
			}
		}
		rows[i] = stats
	}
	fields, err := actions.SegmentFields(r)
	if err != nil {
		return web.Fail(err)
	}
	total, err := emailStats(r, db.Table("drip_deliveries").WhereEq("drip_campaign_id", drip.ID))
	if err != nil {
		return web.Fail(err)
	}

	type delivery struct {
		ID      int64                  `json:"id"`
		Email   string                 `json:"email"`
		Subject string                 `json:"subject"`
		Status  models.RecipientStatus `json:"status"`
		Detail  *string                `json:"detail"`
		SentAt  *time.Time             `json:"sent_at"`
		BodyID  *int64                 `json:"body_id" db:"drip_body_id"`
	}
	recent, err := db.Table("drip_deliveries").WhereEq("drip_campaign_id", drip.ID).
		Select("id", "email", "subject", "status", "detail", "sent_at", "drip_body_id").
		OrderByDesc("id").Limit(25).Get[delivery](r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := previewProps(r, &drip)
	if err != nil {
		return web.Fail(err)
	}
	maps.Copy(page, inertia.Props{
		"drip":        dripProps(&drip),
		"emails":      rows,
		"total":       total,
		"enrollments": counts,
		"recent":      recent,
		"fields":      fields,
		"contacts":    contacts,
		"filters":     filters,
	})

	return inertia.Render("DripCampaigns/Show", page)
}

func dripProps(drip *models.DripCampaign) map[string]any {
	values := map[string]any{
		"id":                drip.ID,
		"name":              drip.Name,
		"status":            drip.Status,
		"locked":            drip.Locked,
		"start_type":        drip.StartType,
		"date_field":        drip.DateField,
		"send_time":         drip.SendTime,
		"stagger_groups":    drip.StaggerGroups,
		"stagger_days":      drip.StaggerDays,
		"started_at":        drip.StartedAt,
		"paused_at":         drip.PausedAt,
		"list":              nil,
		"subscription_type": nil,
	}
	if drip.List != nil {
		values["list"] = props.Ref{ID: drip.List.ID, Name: drip.List.Name}
	}
	if drip.SubscriptionType != nil {
		values["subscription_type"] = props.Ref{ID: drip.SubscriptionType.ID, Name: drip.SubscriptionType.Name}
	}

	return values
}

func enrollmentCounts(ctx context.Context, dripID int64) (map[models.DripEnrollmentStatus]int, error) {
	counts := map[models.DripEnrollmentStatus]int{}
	for _, status := range models.DripEnrollmentStatuses {
		count, err := db.Table("drip_enrollments").WhereEq("drip_campaign_id", dripID).WhereEq("status", status).Count(ctx)
		if err != nil {
			return nil, err
		}
		counts[status] = count
	}

	return counts, nil
}

func sentDeliveries(q *db.Query) *db.Query {
	return q.WhereIn("status", []models.RecipientStatus{
		models.RecipientSent, models.RecipientDelivered, models.RecipientBounced, models.RecipientSoftBounce,
	})
}

// emailStats counts the deliveries the query matches. Rates are out of emails sent, and opens leave out machine opens.
func emailStats(ctx context.Context, deliveries *db.Query) (map[string]any, error) {
	counts := map[string]*db.Query{
		"sent":         sentDeliveries(deliveries),
		"skipped":      deliveries.WhereEq("status", models.RecipientSkipped),
		"failed":       deliveries.WhereIn("status", []models.RecipientStatus{models.RecipientFailed, models.RecipientReview, models.RecipientUnknown}),
		"bounced":      deliveries.WhereEq("status", models.RecipientBounced),
		"opened":       deliveries.WhereNotNull("opened_at").WhereEq("machine_open", false),
		"clicked":      deliveries.WhereNotNull("clicked_at"),
		"unsubscribed": deliveries.WhereNotNull("unsubscribed_at"),
	}
	stats := map[string]any{}
	for key, query := range counts {
		count, err := query.Count(ctx)
		if err != nil {
			return nil, err
		}
		stats[key] = count
	}

	return stats, nil
}

func Edit(r *web.Request) *web.Response {
	drip, err := model.Query[models.DripCampaign]().With("updated_by").FromRoute(r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status == models.DripArchived {
		return web.Redirect(fmt.Sprintf("/drip-campaigns/%d", drip.ID))
	}

	return edit(r, &drip)
}

func edit(r *web.Request, drip *models.DripCampaign) *web.Response {
	emails, err := actions.DripEmails(r, drip.ID)
	if err != nil {
		return web.Fail(err)
	}
	problems, err := actions.DripProblems(r, drip, emails)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.SendingDomain]().OrderBy("domain").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lists, err := model.Query[models.List]().WhereEq("kind", models.StaticList).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.SubscriptionType]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	templates, err := model.Query[models.Template]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	dateFields, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).
		WhereEq("type", models.DateField).OrderBy("label").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := enrollmentCounts(r, drip.ID)
	if err != nil {
		return web.Fail(err)
	}

	sendingDomains := make([]map[string]any, len(domains))
	for i, domain := range domains {
		sendingDomains[i] = map[string]any{"domain": domain.Domain, "verified": domain.Status == models.DomainVerified}
	}
	listOptions := make([]map[string]any, len(lists))
	for i, list := range lists {
		members, err := db.Table("list_members").WhereEq("list_id", list.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		listOptions[i] = map[string]any{"id": list.ID, "name": list.Name, "contacts": members}
	}
	templateOptions := make([]map[string]any, len(templates))
	for i, template := range templates {
		templateOptions[i] = map[string]any{
			"id":                   template.ID,
			"name":                 template.Name,
			"has_unsubscribe_link": actions.HasUnsubscribeLink(template.HTML),
		}
	}
	fieldOptions := make([]map[string]any, len(dateFields))
	for i, field := range dateFields {
		fieldOptions[i] = map[string]any{"key": field.Key, "label": field.Label}
	}
	emailRows := make([]map[string]any, len(emails))
	for i, email := range emails {
		emailRows[i] = map[string]any{
			"id":            email.ID,
			"delay_amount":  email.DelayAmount,
			"delay_unit":    email.DelayUnit,
			"delay_minutes": email.DelayMinutes,
			"subject":       email.Subject,
			"preheader":     email.Preheader,
			"template_id":   email.TemplateID,

			"condition":           email.Condition,
			"variant_kind":        email.VariantKind,
			"variant_subject":     email.VariantSubject,
			"variant_preheader":   email.VariantPreheader,
			"variant_template_id": email.VariantTemplateID,
		}
	}
	fields, err := actions.SegmentFields(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := previewProps(r, drip)
	if err != nil {
		return web.Fail(err)
	}
	maps.Copy(page, inertia.Props{
		"drip": map[string]any{
			"id":                   drip.ID,
			"name":                 drip.Name,
			"status":               drip.Status,
			"locked":               drip.Locked,
			"list_id":              drip.ListID,
			"start_type":           drip.StartType,
			"date_field":           drip.DateField,
			"send_time":            drip.SendTime,
			"stagger_groups":       drip.StaggerGroups,
			"stagger_days":         drip.StaggerDays,
			"subscription_type_id": drip.SubscriptionTypeID,
			"from_name":            drip.FromName,
			"from_local":           drip.FromLocal,
			"from_domain":          drip.FromDomain,
			"reply_to":             text(drip.ReplyTo),
			"track_opens":          drip.TrackOpens,
			"track_clicks":         drip.TrackClicks,
			"started_at":           drip.StartedAt,
			"updated_at":           drip.UpdatedAt,
			"updated_by":           props.UserRef(drip.UpdatedBy),
		},
		"emails":            emailRows,
		"problems":          problems,
		"enrollments":       counts,
		"timezone":          settings.Timezone,
		"sendingDomains":    sendingDomains,
		"lists":             listOptions,
		"subscriptionTypes": types,
		"templates":         templateOptions,
		"dateFields":        fieldOptions,
		"fields":            fields,
	})

	return inertia.Render("DripCampaigns/Edit", page)
}

type DripForm struct {
	Name               string               `json:"name"`
	ListID             *int64               `json:"list_id"`
	StartType          models.DripStartType `json:"start_type"`
	DateField          *string              `json:"date_field"`
	SendTime           *string              `json:"send_time"`
	StaggerGroups      int                  `json:"stagger_groups"`
	StaggerDays        int                  `json:"stagger_days"`
	SubscriptionTypeID *int64               `json:"subscription_type_id"`
	FromName           *string              `json:"from_name"`
	FromLocal          *string              `json:"from_local"`
	FromDomain         *string              `json:"from_domain"`
	ReplyTo            *string              `json:"reply_to"`
	TrackOpens         bool                 `json:"track_opens"`
	TrackClicks        bool                 `json:"track_clicks"`
}

func (f *DripForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the drip campaign a name."), rule.Max(255)),
		rule.Field(&f.ListID, rule.Exists("lists", "id")),
		rule.Field(&f.StartType, rule.Required, rule.In(models.AfterJoining, models.OnDate, models.EveryYear)),
		rule.Field(&f.DateField, rule.Exists("custom_fields", "key").Message("Choose a contact date field.")),
		rule.Field(&f.SendTime, rule.Regex(`^([01]\d|2[0-3]):[0-5]\d$`).Message("Enter a time like 09:00.")),
		rule.Field(&f.StaggerGroups, rule.Required, rule.Between(1, 12).Message("Use 1 to 12 groups.")),
		rule.Field(&f.StaggerDays, rule.Required, rule.Between(1, 60).Message("Use 1 to 60 days.")),
		rule.Field(&f.SubscriptionTypeID, rule.Exists("subscription_types", "id")),
		rule.Field(&f.FromName, rule.Max(255)),
		rule.Field(&f.FromLocal, rule.Regex(`^[A-Za-z0-9._%+-]+$`).Message("Use letters, numbers, dots or dashes."), rule.Max(64)),
		rule.Field(&f.FromDomain, rule.Exists("sending_domains", "domain").Message("Choose one of your sending domains.")),
		rule.Field(&f.ReplyTo, rule.Email.Message("Enter a valid email address."), rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status == models.DripArchived {
		return web.Invalid("name", "This drip campaign is archived, so it can't be changed.")
	}
	if drip.Locked {
		return web.Invalid("name", "This drip campaign is locked. Unlock it to make changes.")
	}

	form, err := r.Validate[DripForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ListID != nil {
		if err := checkStaticList(r, *form.ListID); err != nil {
			return web.Fail(err)
		}
	}
	started := drip.Status != models.DripDraft
	if started && (!sameID(form.ListID, drip.ListID) || form.StartType != drip.StartType) {
		return web.Invalid("list_id", "The list and start type can't change once the drip campaign has started.")
	}
	if started && (form.StaggerGroups != drip.StaggerGroups || form.StaggerDays != drip.StaggerDays) {
		return web.Invalid("stagger_groups", "Groups can't change once the drip campaign has started.")
	}
	if form.StartType == models.AfterJoining {
		form.DateField, form.SendTime = nil, nil
	}

	changes := db.Values{
		"name":                 form.Name,
		"list_id":              form.ListID,
		"start_type":           string(form.StartType),
		"date_field":           form.DateField,
		"send_time":            form.SendTime,
		"stagger_groups":       form.StaggerGroups,
		"stagger_days":         form.StaggerDays,
		"subscription_type_id": form.SubscriptionTypeID,
		"from_name":            text(form.FromName),
		"from_local":           text(form.FromLocal),
		"from_domain":          text(form.FromDomain),
		"reply_to":             form.ReplyTo,
		"track_opens":          form.TrackOpens,
		"track_clicks":         form.TrackClicks,
		"updated_by_id":        models.CurrentUser(r).ID,
	}
	reschedule := started && (text(form.DateField) != text(drip.DateField) || text(form.SendTime) != text(drip.SendTime))
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &drip, changes); err != nil {
			return err
		}
		if !reschedule {
			return nil
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			_, err := queue.Dispatch(ctx, actions.RescheduleDrip{DripCampaignID: drip.ID})
			return err
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Drip campaign saved", "color": "success"})

	return web.Back()
}

// Destroy deletes a draft. A drip campaign that has started keeps its history.
func Destroy(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status != models.DripDraft {
		inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " wasn't deleted", "description": "Only drafts can be deleted. Pause it instead.", "color": "error"})
		return web.Back()
	}
	if err := model.Delete(r, &drip); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " deleted", "color": "success"})

	return web.Redirect("/drip-campaigns")
}

func sameID(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
