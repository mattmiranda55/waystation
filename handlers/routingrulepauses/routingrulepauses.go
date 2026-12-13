// Package routingrulepauses pauses a lead routing rule and resumes it.
package routingrulepauses

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setActive(r, false, " paused")
}

func Destroy(r *web.Request) *web.Response {
	return setActive(r, true, " resumed")
}

func setActive(r *web.Request, active bool, verb string) *web.Response {
	routing, err := model.FromRoute[models.RoutingRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &routing, db.Values{"active": active}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": routing.Name + verb, "color": "success"})

	return web.Back()
}
