// Package forms lists signup forms, shows each form's submissions and edits its fields and what happens on submit.
package forms

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
	"app/support/tables"
)

// Query is the forms that haven't been deleted.
func Query() *model.Builder[models.Form] {
	return model.Query[models.Form]().WhereEq("kind", models.FormSource).WhereNull("deleted_at")
}

func submissions(formID int64) *db.Query {
	return db.Table("leads").WhereEq("lead_source_id", formID)
}

func Index(r *web.Request) *web.Response {
	forms, err := Query().With("list", "created_by").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	since := date.Now(r).AddDate(0, 0, -30)
	rows := make([]map[string]any, len(forms))
	for i, form := range forms {
		total, err := submissions(form.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		recent, err := submissions(form.ID).WhereGe("received_at", since).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		rows[i] = map[string]any{
			"id":                 form.ID,
			"name":               form.Name,
			"status":             form.Status,
			"submissions_30d":    recent,
			"submissions_total":  total,
			"list":               listRef(form.List),
			"last_submission_at": form.LastReceivedAt,
			"created_by":         userRef(form.CreatedBy),
		}
	}

	return inertia.Render("Forms/Index", inertia.Props{"forms": rows})
}

func listRef(list *models.List) any {
	if list == nil {
		return nil
	}

	return props.Ref{ID: list.ID, Name: list.Name}
}

func userRef(user *models.User) any {
	if user == nil {
		return nil
	}

	return props.Ref{ID: user.ID, Name: user.Name}
}

type Filters struct {
	Search  string `json:"search"`
	Outcome string `json:"outcome"`
	Sort    string `json:"sort"`
	PerPage int    `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Outcome, rule.In("all", "new", "updated")),
		rule.Field(&f.Sort, rule.In("submitted_at", "-submitted_at")),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

func DefaultFilters() Filters {
	return Filters{Outcome: "all", Sort: "-submitted_at", PerPage: 25}
}

// Submissions is the form's leads that the search and outcome filters match.
func Submissions(formID int64, filters Filters) *model.Builder[models.InboundLead] {
	query := model.Query[models.InboundLead]().WhereEq("lead_source_id", formID)
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		query = query.WhereIn("contact_id", db.Table("contacts").Select("id").WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		}))
	}
	switch filters.Outcome {
	case "new":
		query = query.WhereEq("existing", false)
	case "updated":
		query = query.WhereEq("existing", true)
	}

	if filters.Sort == "submitted_at" {
		return query.OrderBy("received_at").OrderBy("id")
	}

	return query.OrderByDesc("received_at").OrderByDesc("id")
}

// ExportColumns is the fixed columns plus one for each field on the form and each opt-in checkbox.
func ExportColumns(r *web.Request, form *models.Form) ([]props.ExportColumn, error) {
	columns := []props.ExportColumn{
		{Key: "email", Label: "Email"},
		{Key: "name", Label: "Name"},
		{Key: "outcome", Label: "New or updated"},
	}
	for _, field := range form.Fields.V {
		if field.Key != "email" {
			columns = append(columns, props.ExportColumn{Key: field.Key, Label: field.Label})
		}
	}
	for _, item := range form.Subscriptions.V {
		if item.Mode != models.CheckboxOptIn {
			continue
		}
		subscriptionType, err := model.Find[models.SubscriptionType](r, item.SubscriptionTypeID)
		if err != nil {
			return nil, err
		}
		columns = append(columns, props.ExportColumn{Key: SubscriptionKey(item.SubscriptionTypeID), Label: "Opted in to " + subscriptionType.Name})
	}

	return append(columns,
		props.ExportColumn{Key: "page_url", Label: "Page URL"},
		props.ExportColumn{Key: "referrer", Label: "Referrer", Default: new(false)},
		props.ExportColumn{Key: "ip_address", Label: "IP address", Default: new(false)},
		props.ExportColumn{Key: "submitted_at", Label: "Submitted"},
	), nil
}

// SubscriptionKey is the field key that records whether a visitor ticked an opt-in checkbox.
func SubscriptionKey(typeID int64) string {
	return "subscription_" + strconv.FormatInt(typeID, 10)
}

func Show(r *web.Request) *web.Response {
	form, err := Query().With("list", "created_by").FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	filters := DefaultFilters()
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	counts := map[string]int{}
	for _, outcome := range []string{"all", "new", "updated"} {
		total, err := Submissions(form.ID, Filters{Search: filters.Search, Outcome: outcome}).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[outcome] = total
	}

	page, err := Submissions(form.ID, filters).With("contact").Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	stats, err := formStats(r, form.ID)
	if err != nil {
		return web.Fail(err)
	}
	columns, err := ExportColumns(r, &form)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Forms/Show", inertia.Props{
		"form": map[string]any{
			"id":         form.ID,
			"name":       form.Name,
			"status":     form.Status,
			"list":       listRef(form.List),
			"created_at": form.CreatedAt,
			"created_by": userRef(form.CreatedBy),
		},
		"stats":         stats,
		"filters":       filters,
		"counts":        counts,
		"exportColumns": columns,
		"submissions": tables.From(page, func(lead models.InboundLead) map[string]any {
			name := lead.Contact.Email
			if lead.Contact.Name != nil {
				name = *lead.Contact.Name
			}
			outcome := "new"
			if lead.Existing {
				outcome = "updated"
			}
			return map[string]any{
				"id":           lead.ID,
				"contact":      map[string]any{"id": lead.Contact.ID, "name": name, "email": lead.Contact.Email},
				"outcome":      outcome,
				"fields":       lead.Fields.V,
				"page_url":     lead.PageURL,
				"submitted_at": lead.ReceivedAt,
			}
		}),
	})
}

// formStats counts the last 30 days of submissions, with a trend of 15 two-day bars as a percentage of the largest.
func formStats(r *web.Request, formID int64) (map[string]any, error) {
	since := date.Now(r).AddDate(0, 0, -30)
	recent, err := model.Query[models.InboundLead]().WhereEq("lead_source_id", formID).WhereGe("received_at", since).Get(r)
	if err != nil {
		return nil, err
	}
	total, err := submissions(formID).Count(r)
	if err != nil {
		return nil, err
	}

	created := 0
	trend := make([]int, 15)
	for _, lead := range recent {
		if !lead.Existing {
			created++
		}
		trend[min(int(lead.ReceivedAt.Sub(since).Hours()/48), 14)]++
	}
	largest := max(slices.Max(trend), 1)
	for i, count := range trend {
		trend[i] = count * 100 / largest
	}

	return map[string]any{
		"submissions_30d":      len(recent),
		"new_contacts_30d":     created,
		"updated_contacts_30d": len(recent) - created,
		"submissions_total":    total,
		"trend":                trend,
	}, nil
}

// Store starts a form with an email field and sends the user to edit it.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form := models.Form{
		Name:           "Untitled form",
		Kind:           models.FormSource,
		Status:         models.ActiveForm,
		Fields:         db.NewJSON([]models.FormField{{Key: "email", Label: "Email", Placeholder: "name@company.com", Required: true}}),
		Subscriptions:  db.NewJSON([]models.FormSubscription{}),
		LifecycleStage: models.Lead,
		AfterSubmit:    "message",
		SuccessMessage: "Thanks. We'll be in touch soon.",
		SubmitLabel:    "Submit",
		AllowedDomains: db.NewJSON([]string{}),
		CreatedByID:    &user.ID,
		UpdatedByID:    &user.ID,
	}
	if err := model.Create(r, &form); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/forms/%d/edit", form.ID))
}

func Edit(r *web.Request) *web.Response {
	form, err := Query().With("updated_by").FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	available, err := actions.AvailableFormFields(r)
	if err != nil {
		return web.Fail(err)
	}
	lists, err := model.Query[models.List]().WhereEq("kind", models.StaticList).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.SubscriptionType]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listOptions := make([]props.Ref, len(lists))
	for i, list := range lists {
		listOptions[i] = props.Ref{ID: list.ID, Name: list.Name}
	}
	typeOptions := make([]props.Ref, len(types))
	subscriptions := make([]models.FormSubscription, len(types))
	for i, subscriptionType := range types {
		typeOptions[i] = props.Ref{ID: subscriptionType.ID, Name: subscriptionType.Name}
		subscriptions[i] = models.FormSubscription{SubscriptionTypeID: subscriptionType.ID, Mode: models.NoOptIn, Label: "Send me " + strings.ToLower(subscriptionType.Name)}
		for _, saved := range form.Subscriptions.V {
			if saved.SubscriptionTypeID == subscriptionType.ID {
				if saved.Mode != models.AutoOptIn {
					subscriptions[i] = saved
				}
			}
		}
	}

	return inertia.Render("Forms/Edit", inertia.Props{
		"appUrl": strings.TrimSuffix(urls.To(r, "/"), "/"),
		"form": map[string]any{
			"id":              form.ID,
			"name":            form.Name,
			"status":          form.Status,
			"heading":         form.Heading,
			"fields":          form.Fields.V,
			"list_id":         form.ListID,
			"subscriptions":   subscriptions,
			"lifecycle_stage": form.LifecycleStage,
			"after_submit":    form.AfterSubmit,
			"success_message": form.SuccessMessage,
			"redirect_url":    form.RedirectURL,
			"submit_label":    form.SubmitLabel,
			"allowed_domains": form.AllowedDomains.V,
			"updated_at":      form.UpdatedAt,
			"updated_by":      userRef(form.UpdatedBy),
		},
		"availableFields":   available,
		"lists":             listOptions,
		"subscriptionTypes": typeOptions,
	})
}

type FormInput struct {
	Name           string                    `json:"name"`
	Heading        string                    `json:"heading"`
	Fields         []models.FormField        `json:"fields"`
	ListID         *int64                    `json:"list_id"`
	Subscriptions  []models.FormSubscription `json:"subscriptions"`
	LifecycleStage models.LifecycleStage     `json:"lifecycle_stage"`
	AfterSubmit    string                    `json:"after_submit"`
	SuccessMessage string                    `json:"success_message"`
	RedirectURL    string                    `json:"redirect_url"`
	SubmitLabel    string                    `json:"submit_label"`
	AllowedDomains []string                  `json:"allowed_domains"`
}

func (f *FormInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Give the form a name."), rule.Max(255)),
		rule.Field(&f.Heading, rule.Max(255)),
		rule.Field(&f.SuccessMessage, rule.Max(2000)),
		rule.Field(&f.RedirectURL, rule.Max(2048)),
		rule.Field(&f.SubmitLabel, rule.Message(rule.Required, "Add a label for the button."), rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := Query().FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[FormInput]()
	if err != nil {
		return web.Fail(err)
	}

	domains := []string{}
	for _, domain := range input.AllowedDomains {
		domains = append(domains, strings.ToLower(strings.TrimSpace(domain)))
	}
	// model.Update skips columns whose value matches the struct, so the changes go on a copy.
	changed := form
	changed.Name = strings.TrimSpace(input.Name)
	changed.Heading = strings.TrimSpace(input.Heading)
	changed.Fields = db.NewJSON(input.Fields)
	changed.ListID = input.ListID
	changed.Subscriptions = db.NewJSON(input.Subscriptions)
	changed.LifecycleStage = input.LifecycleStage
	changed.AfterSubmit = input.AfterSubmit
	changed.SuccessMessage = strings.TrimSpace(input.SuccessMessage)
	changed.RedirectURL = strings.TrimSpace(input.RedirectURL)
	changed.SubmitLabel = strings.TrimSpace(input.SubmitLabel)
	changed.AllowedDomains = db.NewJSON(domains)
	if err := actions.CheckForm(r, &changed); err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &form, db.Values{
		"name":            changed.Name,
		"heading":         changed.Heading,
		"fields":          changed.Fields,
		"list_id":         changed.ListID,
		"subscriptions":   changed.Subscriptions,
		"lifecycle_stage": changed.LifecycleStage,
		"after_submit":    changed.AfterSubmit,
		"success_message": changed.SuccessMessage,
		"redirect_url":    changed.RedirectURL,
		"submit_label":    changed.SubmitLabel,
		"allowed_domains": changed.AllowedDomains,
		"updated_by_id":   models.CurrentUser(r).ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Form saved", "color": "success"})

	return web.Back()
}

// Destroy closes the form for good. The leads it sent stay in the inbox.
func Destroy(r *web.Request) *web.Response {
	form, err := Query().FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &form, db.Values{"deleted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": form.Name + " deleted", "color": "success"})

	return web.Redirect("/forms")
}
