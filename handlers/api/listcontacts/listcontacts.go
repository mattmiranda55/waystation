package listcontacts

import (
	"go.laravel.com/db"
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

// List contacts on list. A segment's contacts are as of its last hourly update.
func Index(r *web.Request) *web.Response {
	list, err := model.FromRoute[models.List](r, "list")
	if err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := model.Query[models.Contact]().
		With("tags").
		WhereIn("id", db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)).
		OrderBy("id").
		CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(contacts)
}
