// Package contactowners hands a batch of contacts to a new owner.
package contactowners

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewOwner struct {
	Contacts []int64 `json:"contacts"`
	OwnerID  int64   `json:"owner_id"`
}

func (f *NewOwner) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Contacts, rule.Required, rule.Max(1000)),
		rule.Field(&f.OwnerID, rule.Required, model.Exists[models.User]()),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewOwner]()
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := model.Query[models.Contact]().WhereIn("id", form.Contacts).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	for _, contact := range contacts {
		if !editable.Allows(contact.OwnerID) {
			return web.Abortf(http.StatusForbidden, "You can only change the owner of contacts you can edit.")
		}
	}

	_, err = model.Query[models.Contact]().
		WhereIn("id", model.Keys(contacts)).
		Update(r, db.Values{"owner_id": form.OwnerID})
	if err != nil {
		return web.Fail(err)
	}

	owner, err := model.Find[models.User](r, form.OwnerID)
	if err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("%d contacts now owned by %s", len(contacts), owner.Name)
	if len(contacts) == 1 {
		title = "1 contact now owned by " + owner.Name
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
