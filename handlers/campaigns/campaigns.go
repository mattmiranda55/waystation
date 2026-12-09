package campaigns

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
	"app/support/tables"
)

var sorts = map[string]string{
	"name":       "campaigns.name",
	"recipients": "recipients",
	"open_rate":  "open_rate",
	"click_rate": "click_rate",
	"when":       "coalesce(campaigns.started_at, campaigns.scheduled_at, campaigns.updated_at)",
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

type listing struct {
	ID                   int64
	Name                 string
	Status               models.CampaignStatus
	Subject              string
	ListID               *int64
	ListKind             *models.ListKind
	ListName             *string
	SubscriptionTypeID   *int64
	SubscriptionTypeName *string
	Recipients           int
	OpenRate             *float64
	ClickRate            *float64
	ScheduledAt          *time.Time
	SentAt               *time.Time
	UpdatedAt            time.Time
	UpdatedByID          *int64
	UpdatedByName        *string
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Status: "all", Sort: "-when", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := db.Table("campaigns")
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereRaw("(campaigns.name ilike ? or campaigns.subject ilike ?)", pattern, pattern)
	}

	counts := map[string]int{"all": 0, "draft": 0, "scheduled": 0, "sending": 0, "sent": 0}
	type statusCount struct {
		Status string
		Count  int
	}
	byStatus, err := query.SelectRaw("status, count(*)::int as count").GroupBy("status").Get[statusCount](r)
	if err != nil {
		return web.Fail(err)
	}
	for _, row := range byStatus {
		counts[row.Status] = row.Count
		counts["all"] += row.Count
	}
	if filters.Status != "all" {
		query = query.WhereEq("campaigns.status", filters.Status)
	}

	direction := "asc"
	if strings.HasPrefix(filters.Sort, "-") {
		direction = "desc"
	}
	paginator, err := query.
		LeftJoin("lists", "lists.id", "=", "campaigns.list_id").
		LeftJoin("subscription_types", "subscription_types.id", "=", "campaigns.subscription_type_id").
		LeftJoin("users", "users.id", "=", "campaigns.updated_by_id").
		SelectRaw(`campaigns.id, campaigns.name, campaigns.status, campaigns.subject,
			lists.id as list_id, lists.kind as list_kind, lists.name as list_name,
			subscription_types.id as subscription_type_id, subscription_types.name as subscription_type_name,
			campaigns.scheduled_at, campaigns.started_at as sent_at, campaigns.updated_at,
			users.id as updated_by_id, users.name as updated_by_name,
			(select count(*) from campaign_recipients where campaign_id = campaigns.id)::int as recipients,
			(select avg((opened_at is not null)::int)::float from campaign_recipients where campaign_id = campaigns.id) as open_rate,
			(select avg((clicked_at is not null)::int)::float from campaign_recipients where campaign_id = campaigns.id) as click_rate`).
		OrderByRaw(sorts[strings.TrimPrefix(filters.Sort, "-")] + " " + direction + " nulls last").
		OrderByDesc("campaigns.id").
		Paginate[listing](r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Campaigns/Index", inertia.Props{
		"filters": filters,
		"counts":  counts,
		"campaigns": tables.From(paginator, func(campaign listing) map[string]any {
			row := map[string]any{
				"id":                campaign.ID,
				"name":              campaign.Name,
				"status":            campaign.Status,
				"subject":           campaign.Subject,
				"audience":          nil,
				"subscription_type": nil,
				"recipients":        campaign.Recipients,
				"open_rate":         campaign.OpenRate,
				"click_rate":        campaign.ClickRate,
				"scheduled_at":      campaign.ScheduledAt,
				"sent_at":           campaign.SentAt,
				"updated_at":        campaign.UpdatedAt,
				"updated_by":        nil,
			}
			if campaign.ListID != nil {
				row["audience"] = map[string]any{"type": actions.AudienceType(*campaign.ListKind), "id": *campaign.ListID, "name": *campaign.ListName}
			}
			if campaign.SubscriptionTypeID != nil {
				row["subscription_type"] = props.Ref{ID: *campaign.SubscriptionTypeID, Name: *campaign.SubscriptionTypeName}
			}
			if campaign.UpdatedByID != nil {
				row["updated_by"] = props.Ref{ID: *campaign.UpdatedByID, Name: *campaign.UpdatedByName}
			}

			return row
		}),
	})
}

// Store starts a draft with the install's tracking defaults and the first verified sending domain.
func Store(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	campaign := models.Campaign{
		Name:        "Untitled campaign",
		Status:      models.CampaignDraft,
		FromName:    settings.OrganizationName,
		FromLocal:   "news",
		ReplyTo:     &user.Email,
		TrackOpens:  settings.TrackOpens,
		TrackClicks: settings.TrackClicks,
		UpdatedByID: &user.ID,
	}
	domain, err := model.Query[models.SendingDomain]().WhereEq("status", models.DomainVerified).OrderBy("domain").First(r)
	if err == nil {
		campaign.FromDomain = domain.Domain
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err := model.Create(r, &campaign); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/campaigns/%d/edit", campaign.ID))
}

var recipientExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "status", Label: "Status"},
	{Key: "opened_at", Label: "First opened"},
	{Key: "clicks", Label: "Clicks"},
	{Key: "detail", Label: "Bounce or complaint detail"},
}

func Show(r *web.Request) *web.Response {
	campaign, err := model.Query[models.Campaign]().With("list", "subscription_type", "template", "sent_by").FromRoute(r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status == models.CampaignDraft {
		return web.Redirect(fmt.Sprintf("/campaigns/%d/edit", campaign.ID))
	}

	filters := RecipientFilters{Activity: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	summary, err := campaignStats(r, &campaign)
	if err != nil {
		return web.Fail(err)
	}
	points, err := timeline(r, campaign.ID, settings.Timezone)
	if err != nil {
		return web.Fail(err)
	}
	links, err := topLinks(r, campaign.ID)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := activityCounts(r, campaign.ID)
	if err != nil {
		return web.Fail(err)
	}
	recipients, err := recipientQuery(campaign.ID, filters).Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	var audience map[string]any
	if campaign.List != nil {
		audience = map[string]any{"type": actions.AudienceType(campaign.List.Kind), "id": campaign.List.ID, "name": campaign.List.Name}
	}
	var subscriptionType *props.Ref
	if campaign.SubscriptionType != nil {
		subscriptionType = &props.Ref{ID: campaign.SubscriptionType.ID, Name: campaign.SubscriptionType.Name}
	}

	return inertia.Render("Campaigns/Show", inertia.Props{
		"campaign": map[string]any{
			"id":                campaign.ID,
			"name":              campaign.Name,
			"status":            campaign.Status,
			"subject":           campaign.Subject,
			"from":              campaign.FromName + " <" + campaign.FromAddress() + ">",
			"audience":          audience,
			"subscription_type": subscriptionType,
			"template":          props.Ref{ID: campaign.Template.ID, Name: campaign.Template.Name},
			"scheduled_at":      campaign.ScheduledAt,
			"sent_at":           campaign.StartedAt,
			"finished_at":       campaign.FinishedAt,
			"track_opens":       campaign.TrackOpens,
			"track_clicks":      campaign.TrackClicks,
			"sent_by":           props.UserRef(campaign.SentBy),
		},
		"timezone":       settings.Timezone,
		"stats":          summary,
		"timeline":       points,
		"links":          links,
		"filters":        filters,
		"activityCounts": counts,
		"recipients":     tables.From(recipients, toRecipientRow),
		"exportColumns":  recipientExportColumns,
	})
}

func Edit(r *web.Request) *web.Response {
	campaign, err := model.Query[models.Campaign]().With("list", "updated_by").FromRoute(r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status != models.CampaignDraft {
		return web.Redirect(fmt.Sprintf("/campaigns/%d", campaign.ID))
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
	for i, template := range templates {
		templateOptions[i] = map[string]any{
			"id":                   template.ID,
			"name":                 template.Name,
			"has_unsubscribe_link": actions.HasUnsubscribeLink(template.HTML),
			"html":                 actions.Merge(template.HTML, actions.SampleValues(fields, campaign.Subject), true),
		}
	}

	audienceKey := ""
	if campaign.List != nil {
		audienceKey = actions.AudienceKey(campaign.List)
	}

	return inertia.Render("Campaigns/Edit", inertia.Props{
		"campaign": map[string]any{
			"id":                   campaign.ID,
			"name":                 campaign.Name,
			"status":               campaign.Status,
			"from_name":            campaign.FromName,
			"from_local":           campaign.FromLocal,
			"from_domain":          campaign.FromDomain,
			"reply_to":             text(campaign.ReplyTo),
			"subject":              campaign.Subject,
			"preheader":            campaign.Preheader,
			"audience_key":         audienceKey,
			"subscription_type_id": campaign.SubscriptionTypeID,
			"template_id":          campaign.TemplateID,
			"track_opens":          campaign.TrackOpens,
			"track_clicks":         campaign.TrackClicks,
			"scheduled_at":         campaign.ScheduledAt,
			"last_test_sent_at":    campaign.LastTestSentAt,
			"updated_at":           campaign.UpdatedAt,
			"updated_by":           props.UserRef(campaign.UpdatedBy),
		},
		"timezone":          settings.Timezone,
		"sendingDomains":    sendingDomains,
		"audiences":         audiences,
		"subscriptionTypes": types,
		"templates":         templateOptions,
		"testRecipients":    actions.TestRecipients(models.CurrentUser(r)),
	})
}

type CampaignForm struct {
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

func (f *CampaignForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the campaign a name."), rule.Max(255)),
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
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status != models.CampaignDraft {
		return web.Invalid("name", "This campaign has already been scheduled or sent, so it can't change.")
	}

	form, err := r.Validate[CampaignForm]()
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

	err = model.Update(r, &campaign, db.Values{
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
	})
	if err != nil {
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
