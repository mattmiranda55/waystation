package broadcasts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Status models.BroadcastStatus `json:"status"`
	ListID *int64                 `json:"list_id"`
	Limit  int                    `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.BroadcastStatuses...)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Broadcast]()
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.ListID != nil {
		query = query.WhereEq("list_id", *filters.ListID)
	}

	broadcasts, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(broadcasts)
}

func Show(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(broadcast)
}
