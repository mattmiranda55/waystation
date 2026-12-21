// Package embedapps adds, changes and removes the host apps that embed Waystation views.
package embedapps

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store adds the app and flashes its secret once.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EmbedAppForm]()
	if err != nil {
		return web.Fail(err)
	}

	app, secret, err := actions.AddEmbedApp(r, form, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "embedSecret", map[string]string{"title": app.Name + " added", "app_id": app.AppID, "secret": secret})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.EmbedApp](r, "app")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.EmbedAppForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateEmbedApp(r, &app, form); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": app.Name + " saved", "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.EmbedApp](r, "app")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &app); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": app.Name + " removed"})

	return web.Back()
}
