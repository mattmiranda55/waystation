package broadcasts

import (
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/order"
	"app/support/props"
	"app/support/tables"
)

var sorts = map[string]string{
	"name":       "name",
	"recipients": "recipients_count",
	"open_rate":  "open_rate",
	"click_rate": "click_rate",
	"when":       "sort_at",
}

type Filters struct {
	Status  string `json:"status"`
	Search  string `json:"search"`
	Sort    string `json:"sort"`
	PerPage int    `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	sortValues := []string{}
	for key := range sorts {
		sortValues = append(sortValues, key, "-"+key)
	}

	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", "draft", "scheduled", "sending", "sent")),
		rule.Field(&f.Sort, rule.In(sortValues...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Status: "all", Sort: "-when", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Broadcast]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Broadcast]) *model.Builder[models.Broadcast] {
			return q.WhereLike("name", pattern, false).OrWhereLike("subject", pattern, false)
		})
	}

	counts := map[string]int{"all": 0}
	for _, status := range models.BroadcastStatuses {
		count, err := query.WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[string(status)] = count
		counts["all"] += count
	}
	if filters.Status != "all" {
		query = query.WhereEq("status", filters.Status)
	}

	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[strings.HasPrefix(filters.Sort, "-")]
	paginator, err := order.NullsLast(query.With("list", "subscription_type", "updated_by"), sorts[strings.TrimPrefix(filters.Sort, "-")], direction).
		OrderByDesc("id").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Broadcasts/Index", inertia.Props{
		"filters": filters,
		"counts":  counts,
		"broadcasts": tables.From(paginator, func(broadcast models.Broadcast) map[string]any {
			row := map[string]any{
				"id":                broadcast.ID,
				"name":              broadcast.Name,
				"status":            broadcast.Status,
				"subject":           broadcast.Subject,
				"audience":          nil,
				"subscription_type": nil,
				"recipients":        broadcast.RecipientsCount,
				"open_rate":         broadcast.OpenRate,
				"click_rate":        broadcast.ClickRate,
				"scheduled_at":      broadcast.ScheduledAt,
				"sent_at":           broadcast.StartedAt,
				"updated_at":        broadcast.UpdatedAt,
				"updated_by":        nil,
			}
			if broadcast.List != nil {
				row["audience"] = map[string]any{"type": actions.AudienceType(broadcast.List.Kind), "id": broadcast.List.ID, "name": broadcast.List.Name}
			}
			if broadcast.SubscriptionType != nil {
				row["subscription_type"] = props.Ref{ID: broadcast.SubscriptionType.ID, Name: broadcast.SubscriptionType.Name}
			}
			if broadcast.UpdatedBy != nil {
				row["updated_by"] = props.Ref{ID: broadcast.UpdatedBy.ID, Name: broadcast.UpdatedBy.Name}
			}

			return row
		}),
	})
}

type NewBroadcastForm struct {
	ListID *int64 `json:"list_id"`
}

func (f *NewBroadcastForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ListID, rule.Exists("lists", "id")))
}

// Store starts a draft with the install's tracking defaults and the first verified sending domain.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBroadcastForm]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	broadcast := models.Broadcast{
		Name:        "Untitled broadcast",
		Status:      models.BroadcastDraft,
		ListID:      form.ListID,
		FromName:    settings.OrganizationName,
		FromLocal:   "news",
		ReplyTo:     &user.Email,
		TrackOpens:  settings.TrackOpens,
		TrackClicks: settings.TrackClicks,
		UpdatedByID: &user.ID,
	}
	domain, err := model.Query[models.SendingDomain]().WhereEq("status", models.DomainVerified).OrderBy("domain").First(r)
	if err == nil {
		broadcast.FromDomain = domain.Domain
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err := model.Create(r, &broadcast); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/broadcasts/%d/edit", broadcast.ID))
}

var RecipientExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "status", Label: "Status"},
	{Key: "opened_at", Label: "First opened"},
	{Key: "clicks", Label: "Clicks"},
	{Key: "detail", Label: "Delivery detail"},
}

func Show(r *web.Request) *web.Response {
	broadcast, err := model.Query[models.Broadcast]().With("list", "subscription_type", "template", "sent_by").FromRoute(r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	if broadcast.Status == models.BroadcastDraft {
		return web.Redirect(fmt.Sprintf("/broadcasts/%d/edit", broadcast.ID))
	}

	filters := RecipientFilters{Activity: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	summary, err := broadcastStats(r, &broadcast)
	if err != nil {
		return web.Fail(err)
	}
	points, err := timeline(r, broadcast.ID, settings.Timezone)
	if err != nil {
		return web.Fail(err)
	}
	links, err := topLinks(r, broadcast.ID)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := activityCounts(r, broadcast.ID)
	if err != nil {
		return web.Fail(err)
	}
	recipients, err := recipientQuery(r, broadcast.ID, filters).Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	var audience map[string]any
	if broadcast.List != nil {
		audience = map[string]any{"type": actions.AudienceType(broadcast.List.Kind), "id": broadcast.List.ID, "name": broadcast.List.Name}
	}
	var subscriptionType *props.Ref
	if broadcast.SubscriptionType != nil {
		subscriptionType = &props.Ref{ID: broadcast.SubscriptionType.ID, Name: broadcast.SubscriptionType.Name}
	}

	return inertia.Render("Broadcasts/Show", inertia.Props{
		"broadcast": map[string]any{
			"id":                broadcast.ID,
			"name":              broadcast.Name,
			"status":            broadcast.Status,
			"subject":           broadcast.Subject,
			"from":              broadcast.FromName + " <" + broadcast.FromAddress() + ">",
			"audience":          audience,
			"subscription_type": subscriptionType,
			"template":          props.Ref{ID: broadcast.Template.ID, Name: broadcast.Template.Name},
			"scheduled_at":      broadcast.ScheduledAt,
			"sent_at":           broadcast.StartedAt,
			"finished_at":       broadcast.FinishedAt,
			"track_opens":       broadcast.TrackOpens,
			"track_clicks":      broadcast.TrackClicks,
			"sent_by":           props.UserRef(broadcast.SentBy),
		},
		"timezone":       settings.Timezone,
		"stats":          summary,
		"timeline":       points,
		"links":          links,
		"filters":        filters,
		"activityCounts": counts,
		"recipients":     tables.From(recipients, toRecipientRow),
		"exportColumns":  RecipientExportColumns,
	})
}

func Edit(r *web.Request) *web.Response {
	broadcast, err := model.Query[models.Broadcast]().With("list", "updated_by").FromRoute(r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	if broadcast.Status != models.BroadcastDraft {
		return web.Redirect(fmt.Sprintf("/broadcasts/%d", broadcast.ID))
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.SendingDomain]().OrderBy("domain").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	audiences, err := actions.Audiences(r)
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
	fields, err := actions.MergeFields(r)
	if err != nil {
		return web.Fail(err)
	}

	sendingDomains := make([]map[string]any, len(domains))
	for i, domain := range domains {
		sendingDomains[i] = map[string]any{"domain": domain.Domain, "verified": domain.Status == models.DomainVerified}
	}
	templateOptions := make([]map[string]any, len(templates))
	tested := false
	for i, template := range templates {
		if broadcast.TemplateID != nil && template.ID == *broadcast.TemplateID {
			tested = actions.TestedTemplate(&broadcast, &template)
		}
		templateOptions[i] = map[string]any{
			"id":                   template.ID,
			"name":                 template.Name,
			"has_unsubscribe_link": actions.HasUnsubscribeLink(template.HTML),
			"html":                 actions.Merge(actions.Sections(template.HTML, false), actions.SampleValues(fields, broadcast.Subject), true),
		}
	}

	audienceKey := ""
	if !tested {
		broadcast.LastTestSentAt = nil
	}
	if broadcast.List != nil {
		audienceKey = actions.AudienceKey(broadcast.List)
	}

	return inertia.Render("Broadcasts/Edit", inertia.Props{
		"broadcast": map[string]any{
			"id":                   broadcast.ID,
			"name":                 broadcast.Name,
			"status":               broadcast.Status,
			"from_name":            broadcast.FromName,
			"from_local":           broadcast.FromLocal,
			"from_domain":          broadcast.FromDomain,
			"reply_to":             text(broadcast.ReplyTo),
			"subject":              broadcast.Subject,
			"preheader":            broadcast.Preheader,
			"audience_key":         audienceKey,
			"subscription_type_id": broadcast.SubscriptionTypeID,
			"template_id":          broadcast.TemplateID,
			"track_opens":          broadcast.TrackOpens,
			"track_clicks":         broadcast.TrackClicks,
			"scheduled_at":         broadcast.ScheduledAt,
			"last_test_sent_at":    broadcast.LastTestSentAt,
			"updated_at":           broadcast.UpdatedAt,
			"updated_by":           props.UserRef(broadcast.UpdatedBy),
		},
		"timezone":          settings.Timezone,
		"sendingDomains":    sendingDomains,
		"audiences":         audiences,
		"subscriptionTypes": types,
		"templates":         templateOptions,
		"testRecipients":    actions.TestRecipients(models.CurrentUser(r)),
	})
}

type BroadcastForm struct {
	Name               string  `json:"name"`
	FromName           *string `json:"from_name"`
	FromLocal          *string `json:"from_local"`
	FromDomain         *string `json:"from_domain"`
	ReplyTo            *string `json:"reply_to"`
	Subject            *string `json:"subject"`
	Preheader          *string `json:"preheader"`
	AudienceKey        *string `json:"audience_key"`
	SubscriptionTypeID *int64  `json:"subscription_type_id"`
	TemplateID         *int64  `json:"template_id"`
	TrackOpens         bool    `json:"track_opens"`
	TrackClicks        bool    `json:"track_clicks"`
}

func (f *BroadcastForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the broadcast a name."), rule.Max(255)),
		rule.Field(&f.FromName, rule.Max(255)),
		rule.Field(&f.FromLocal, rule.Regex(`^[A-Za-z0-9._%+-]+$`).Message("Use letters, numbers, dots or dashes."), rule.Max(64)),
		rule.Field(&f.FromDomain, rule.Exists("sending_domains", "domain").Message("Choose one of your sending domains.")),
		rule.Field(&f.ReplyTo, rule.Email.Message("Enter a valid email address."), rule.Max(255)),
		rule.Field(&f.Subject, rule.Max(255)),
		rule.Field(&f.Preheader, rule.Max(255)),
		rule.Field(&f.AudienceKey, rule.Regex(`^(list|segment):\d+$`)),
		rule.Field(&f.SubscriptionTypeID, rule.Exists("subscription_types", "id")),
		rule.Field(&f.TemplateID, rule.Exists("templates", "id")),
	)
}

func Update(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	if broadcast.Status != models.BroadcastDraft {
		return web.Invalid("name", "This broadcast has already been scheduled or sent, so it can't change.")
	}

	form, err := r.Validate[BroadcastForm]()
	if err != nil {
		return web.Fail(err)
	}

	var listID *int64
	if form.AudienceKey != nil {
		_, id, _ := strings.Cut(*form.AudienceKey, ":")
		parsed, _ := strconv.ParseInt(id, 10, 64)
		exists, err := model.Query[models.List]().WhereEq("id", parsed).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Invalid("audience_key", "Choose a list or segment.")
		}
		listID = &parsed
	}

	changes := db.Values{
		"name":                 form.Name,
		"from_name":            text(form.FromName),
		"from_local":           text(form.FromLocal),
		"from_domain":          text(form.FromDomain),
		"reply_to":             form.ReplyTo,
		"subject":              text(form.Subject),
		"preheader":            text(form.Preheader),
		"list_id":              listID,
		"subscription_type_id": form.SubscriptionTypeID,
		"template_id":          form.TemplateID,
		"track_opens":          form.TrackOpens,
		"track_clicks":         form.TrackClicks,
		"updated_by_id":        models.CurrentUser(r).ID,
	}
	if broadcast.FromName != text(form.FromName) || broadcast.FromLocal != text(form.FromLocal) ||
		broadcast.FromDomain != text(form.FromDomain) || text(broadcast.ReplyTo) != text(form.ReplyTo) ||
		broadcast.Subject != text(form.Subject) || broadcast.Preheader != text(form.Preheader) ||
		broadcast.TrackOpens != form.TrackOpens || broadcast.TrackClicks != form.TrackClicks ||
		broadcast.TemplateID == nil || form.TemplateID == nil || *broadcast.TemplateID != *form.TemplateID {
		changes["last_test_sent_at"] = nil
		changes["html"] = nil
		changes["text"] = nil
	}
	if err := actions.UpdateBroadcastDraft(r, &broadcast, "name", changes); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Draft saved", "color": "success"})

	return web.Back()
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// Destroy deletes a draft. Broadcasts that were scheduled or sent keep their report.
func Destroy(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	deleted, err := db.Table("broadcasts").
		WhereEq("id", broadcast.ID).
		WhereEq("status", string(models.BroadcastDraft)).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		inertia.Flash(r, "toast", map[string]string{"title": broadcast.Name + " wasn't deleted", "description": "Only drafts can be deleted.", "color": "error"})
		return web.Back()
	}

	inertia.Flash(r, "toast", map[string]string{"title": broadcast.Name + " deleted", "color": "success"})

	return web.Redirect("/broadcasts")
}
