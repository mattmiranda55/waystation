package contactnotes

import (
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
