// Package webhooksecrets rotates an outgoing endpoint's signing secret.
package webhooksecrets

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	endpoint, err := model.FromRoute[models.WebhookEndpoint](r, "endpoint")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &endpoint, db.Values{"secret": actions.NewWebhookSecret()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       "Signing secret rotated",
		"description": "Copy the new secret to the receiving system.",
		"color":       "success",
	})

	return web.Back()
}
