// Package embedsecrets rotates a host app's signing secret.
package embedsecrets

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Update replaces the secret and flashes the new one once. Views the app embeds stop loading until its server
// signs with the new secret.
func Update(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.EmbedApp](r, "app")
	if err != nil {
		return web.Fail(err)
	}

	secret, err := actions.RotateEmbedSecret(r, &app)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "embedSecret", map[string]string{"title": "New secret for " + app.Name, "app_id": app.AppID, "secret": secret})

	return web.Back()
}
