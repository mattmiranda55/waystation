package lists

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Kind  models.ListKind `json:"kind"`
	Limit int             `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.In(models.StaticList, models.SegmentList)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

// List lists. Static lists and segments, or one kind of them. A segment's rules say which contacts it matches.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.List]().WithCount("members")
	if filters.Kind != "" {
		query = query.WhereEq("kind", filters.Kind)
	}

	lists, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(lists)
}

func Show(r *web.Request) *web.Response {
	list, err := model.Query[models.List]().WithCount("members").FromRoute(r, "list")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(list)
}
