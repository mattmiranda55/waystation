// Package userdeactivations deactivates and reactivates users.
package userdeactivations

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Abortf(http.StatusForbidden, "You can't deactivate yourself.")
	}
	if user.Status != models.Active {
		return web.Abortf(http.StatusConflict, "Only active users can be deactivated.")
	}

	if err := model.Update(r, &user, db.Values{"status": models.Deactivated, "remember_token": nil}); err != nil {
		return web.Fail(err)
	}
	if err := actions.PauseForDeparture(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": user.Name + " deactivated", "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.Status != models.Deactivated {
		return web.Abortf(http.StatusConflict, "Only deactivated users can be reactivated.")
	}

	if err := model.Update(r, &user, db.Values{"status": models.Active}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": user.Name + " reactivated", "color": "success"})

	return web.Back()
}
