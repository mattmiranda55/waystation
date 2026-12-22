package contactnotes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewNote struct {
	Body string `json:"body"`
}

func (f *NewNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(65535)),
	)
}

func Store(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewNote]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AddNote(r, &contact, models.CurrentUser(r), form.Body); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	note, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewNote]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &note, db.Values{"body": form.Body}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	note, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// editable is the contact's note from the route, if the signed-in user may change it.
func editable(r *web.Request) (models.Note, error) {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return models.Note{}, err
	}
	note, err := model.Query[models.Note]().WhereEq("contact_id", contact.ID).FromRoute(r, "note")
	if err != nil {
		return note, err
	}

	return note, auth.Authorize(r, models.UpdateNote(&note))
}
