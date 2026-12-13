// Package leadowners hands a batch of leads to a new owner.
package leadowners

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewOwner struct {
	Leads   []int64 `json:"leads"`
	OwnerID int64   `json:"owner_id"`
}

func (f *NewOwner) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Leads, rule.Required, rule.Max(1000)),
		rule.Field(&f.OwnerID, rule.Message(rule.Required, "Choose an owner.")),
	)
}

// Update gives each lead's contact the new owner and marks the leads as reassigned by the current user.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewOwner]()
	if err != nil {
		return web.Fail(err)
	}
	owner, err := model.Query[models.User]().WhereEq("status", models.Active).Find(r, form.OwnerID)
	if db.IsNotFound(err) {
		return web.Invalid("owner_id", "Choose an active user.")
	}
	if err != nil {
		return web.Fail(err)
	}

	leads, err := model.Query[models.InboundLead]().With("contact").WhereIn("id", form.Leads).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	editable, err := models.EditableBy(r, user)
	if err != nil {
		return web.Fail(err)
	}
	for _, lead := range leads {
		if !editable.Allows(lead.Contact.OwnerID) {
			return web.Abortf(http.StatusForbidden, "You can only reassign leads whose contact you can edit.")
		}
	}

	if err := actions.AssignLeads(r, leads, &owner, user); err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("Reassigned %d leads to %s", len(leads), owner.Name)
	if len(leads) == 1 {
		name := leads[0].Contact.Email
		if leads[0].Contact.Name != nil {
			name = *leads[0].Contact.Name
		}
		title = fmt.Sprintf("Reassigned %s to %s", name, owner.Name)
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
