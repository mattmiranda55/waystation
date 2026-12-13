// Package publicforms is the hosted signup form that visitors fill in, on its own page or inside an iframe.
package publicforms

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func find(r *web.Request) (models.Form, error) {
	return model.Query[models.Form]().WhereEq("kind", models.FormSource).WhereNull("deleted_at").FromRoute(r, "form")
}

func Show(r *web.Request) *web.Response {
	form, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	available, err := actions.AvailableFormFields(r)
	if err != nil {
		return web.Fail(err)
	}
	definitions := map[string]actions.AvailableFormField{}
	for _, field := range available {
		definitions[field.Key] = field
	}

	fields := make([]map[string]any, len(form.Fields.V))
	for i, field := range form.Fields.V {
		fields[i] = map[string]any{
			"key":         field.Key,
			"label":       field.Label,
			"type":        definitions[field.Key].Type,
			"placeholder": field.Placeholder,
			"required":    field.Required,
			"options":     definitions[field.Key].Options,
		}
	}
	consents := []map[string]any{}
	for _, item := range form.Subscriptions.V {
		if item.Mode == models.CheckboxOptIn {
			consents = append(consents, map[string]any{"subscription_type_id": item.SubscriptionTypeID, "label": item.Label})
		}
	}

	res := inertia.Render("Forms/Public", inertia.Props{
		"organization": map[string]any{"name": settings.OrganizationName},
		"embedded":     r.URL.Query().Get("embed") == "1",
		"page":         r.URL.Query().Get("page"),
		"form": map[string]any{
			"id":              form.ID,
			"closed":          form.Status == models.PausedForm,
			"heading":         form.Heading,
			"fields":          fields,
			"consents":        consents,
			"submit_label":    form.SubmitLabel,
			"after_submit":    form.AfterSubmit,
			"success_message": form.SuccessMessage,
			"redirect_url":    form.RedirectURL,
		},
	})
	// Browsers ignore the global X-Frame-Options header when frame-ancestors is set.
	res.Header.Set("Content-Security-Policy", actions.FrameAncestors(&form))

	return res
}

type Entry struct {
	Values   map[string]any `json:"values"`
	Consents []int64        `json:"consents"`
	PageURL  string         `json:"page_url"`
	Referrer string         `json:"referrer"`
}

// Store takes a submission and sends it to the lead inbox like any other lead.
func Store(r *web.Request) *web.Response {
	form, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if form.Status == models.PausedForm {
		return web.Abortf(http.StatusGone, "This form is closed.")
	}

	var entry Entry
	if err := r.BindInto(&entry); err != nil {
		return web.Fail(err)
	}
	submission, optIns, err := actions.FormSubmission(r, &form, entry.Values, entry.Consents)
	if err != nil {
		return web.Fail(err)
	}

	source := form.Source()
	_, err = actions.ReceiveLead(r, &source, submission, actions.LeadOptions{
		Stage:     form.LifecycleStage,
		PageURL:   clip(entry.PageURL),
		Referrer:  clip(entry.Referrer),
		IPAddress: new(r.IP()),
		ListID:    form.ListID,
		OptIns:    optIns,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"ok": true})
}

func clip(url string) *string {
	if url == "" {
		return nil
	}
	if len(url) > 2048 {
		url = url[:2048]
	}

	return &url
}
