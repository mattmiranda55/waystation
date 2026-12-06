package contactnotes

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Limit int `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

type NewNote struct {
	Body string `json:"body"`
}

func (f *NewNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(65535)),
	)
}

func Index(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	notes, err := model.Related[models.Note](&contact, "notes").
		Latest("created_at").
		Latest("id").
		CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(notes)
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

	note := models.Note{
		ContactID: contact.ID,
		UserID:    &models.CurrentUser(r).ID,
		Body:      form.Body,
	}
	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	return api.Created(note)
}
