// Package userroles changes a user's role.
package userroles

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Change struct {
	Role models.Role `json:"role"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.Admin, models.Manager, models.Marketing, models.Member)),
	)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Abortf(http.StatusForbidden, "You can't change your own role.")
	}

	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"role": form.Role}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": user.Name + " is now " + string(form.Role), "color": "success"})

	return web.Back()
}
