package users

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Role   models.Role       `json:"role"`
	Status models.UserStatus `json:"status"`
	Limit  int               `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.In(models.Admin, models.Manager, models.Member)),
		rule.Field(&f.Status, rule.In(models.Active, models.Invited, models.Deactivated)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]()
	if filters.Role != "" {
		query = query.WhereEq("role", filters.Role)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}

	users, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(users)
}

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(user)
}
