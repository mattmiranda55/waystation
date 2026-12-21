// Package embedcontacts shows a contact's card and recent activity inside another app.
package embedcontacts

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/contacts"
	"app/models"
	"app/support/props"
)

const recentActivity = 20

type Lookup struct {
	Email string `json:"email"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Max(255)))
}

// Index looks the contact up by email, for host apps that don't store Waystation IDs.
func Index(r *web.Request) *web.Response {
	lookup, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	contact, err := model.Query[models.Contact]().With("company", "owner", "tags").
		WhereEq("normalized_email", models.NormalizeEmail(lookup.Email)).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return show(r, &contact)
}

func Show(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("company", "owner", "tags").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	return show(r, &contact)
}

func show(r *web.Request, contact *models.Contact) *web.Response {
	custom, err := props.CustomValues(r, models.ContactField, contact.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}
	timeline, err := contacts.Timeline(r, contact)
	if err != nil {
		return web.Fail(err)
	}
	suppression, err := actions.FindSuppression(r, contact.Email)
	if err != nil {
		return web.Fail(err)
	}

	var suppressed any
	if suppression != nil {
		suppressed = map[string]any{"reason": suppression.Reason, "source": suppression.SourceName, "suppressed_at": suppression.SuppressedAt}
	}
	var company any
	if contact.Company != nil {
		company = map[string]any{"id": contact.Company.ID, "name": contact.Company.Name, "domain": contact.Company.Domain}
	}
	tags := make([]string, len(contact.Tags))
	for i, tag := range contact.Tags {
		tags[i] = tag.Name
	}

	return inertia.Render("Embed/Contact", inertia.Props{
		"appUrl": urls.To(r, fmt.Sprintf("/contacts/%d", contact.ID)),
		"contact": map[string]any{
			"id":              contact.ID,
			"name":            contact.DisplayName(),
			"email":           contact.Email,
			"job_title":       contact.JobTitle,
			"company":         company,
			"owner":           props.UserRef(contact.Owner),
			"lifecycle_stage": contact.LifecycleStage,
			"tags":            tags,
			"properties":      custom,
		},
		"suppression": suppressed,
		"activity":    timeline[:min(len(timeline), recentActivity)],
	})
}
