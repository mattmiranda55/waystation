// Package formpauses closes a signup form to new submissions and opens it again.
package formpauses

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/forms"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setStatus(r, models.PausedForm, "Form paused", "neutral")
}

func Destroy(r *web.Request) *web.Response {
	return setStatus(r, models.ActiveForm, "Form resumed", "success")
}

func setStatus(r *web.Request, status models.FormStatus, title, color string) *web.Response {
	form, err := forms.Query().FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &form, db.Values{"status": status}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": title, "color": color})

	return web.Back()
}
