// Package listmembers adds contacts to a static list and takes them off it.
package listmembers

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewMembers struct {
	Contacts []int64  `json:"contacts"`
	Emails   []string `json:"emails"`
}

func (f *NewMembers) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Contacts, rule.Max(1000)),
		rule.Field(&f.Emails,
			rule.Max(1000).Message("Add up to 1,000 addresses at a time."),
			rule.Each(rule.Email.Message("Line :position isn't a valid email address.")),
		),
	)
}

func Store(r *web.Request) *web.Response {
	list, err := editableList(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewMembers]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Contacts) == 0 && len(form.Emails) == 0 {
		return web.Invalid("emails", "Enter at least one email address.")
	}

	ids := form.Contacts
	for _, email := range form.Emails {
		email = models.NormalizeEmail(email)
		contact, err := model.Query[models.Contact]().WhereEq("normalized_email", email).First(r)
		if db.IsNotFound(err) {
			contact, err = actions.CreateContact(r, actions.NewContact{Email: email, Source: new("Added to " + list.Name)})
		}
		if err != nil {
			return web.Fail(err)
		}
		ids = append(ids, contact.ID)
	}

	added, err := actions.AddToList(r, &list, ids, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("Added %s to %s", contacts(added), list.Name)
	if added == 0 {
		title = "Those contacts are already on " + list.Name
		hidden, err := db.Table("contacts").WhereIn("id", ids).WhereNotNull("hidden_at").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if hidden {
			title = "No contacts added. Contacts whose lead was rejected can't join a list."
		}
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

type Removal struct {
	Contacts []int64 `json:"contacts"`
}

func (f *Removal) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Contacts, rule.Required, rule.Max(1000)))
}

func Destroy(r *web.Request) *web.Response {
	list, err := editableList(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Removal]()
	if err != nil {
		return web.Fail(err)
	}

	removed, err := actions.RemoveFromList(r, &list, form.Contacts, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title": fmt.Sprintf("Removed %s from %s", contacts(removed), list.Name),
		"color": "success",
	})

	return web.Back()
}

func editableList(r *web.Request) (models.List, error) {
	list, err := model.Query[models.List]().WhereEq("kind", models.StaticList).FromRoute(r, "list")
	if err != nil {
		return list, err
	}

	return list, auth.Authorize(r, models.UpdateList(&list))
}

func contacts(count int64) string {
	if count == 1 {
		return "1 contact"
	}

	return fmt.Sprintf("%d contacts", count)
}
