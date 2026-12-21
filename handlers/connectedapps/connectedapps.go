// Package connectedapps disconnects apps the signed-in user let in through OAuth.
package connectedapps

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	grant, err := model.Query[models.OAuthGrant]().
		With("client").
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("revoked_at").
		FromRoute(r, "connected_app")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RevokeOAuthGrant(r, grant); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": grant.Client.Name + " disconnected", "color": "success"})

	return web.Back()
}
