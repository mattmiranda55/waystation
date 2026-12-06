package notes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type NoteChanges struct {
	Body validation.Sometimes[string] `json:"body"`
}

func (f *NoteChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(65535)),
	)
}

func Show(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(note)
}

func Update(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NoteChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &note, db.Values{"body": form.Body}); err != nil {
		return web.Fail(err)
	}

	return api.Item(note)
}

func Destroy(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteNote(&note)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
