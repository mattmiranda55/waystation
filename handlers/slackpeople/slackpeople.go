// Package slackpeople refreshes the workspace's people from Slack and matches them to users by email.
package slackpeople

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	err := actions.RefreshSlackUsers(r)
	var refused *actions.SlackError
	if errors.As(err, &refused) {
		inertia.Flash(r, "toast", map[string]string{"title": "Slack refused the refresh: " + refused.Code, "color": "error"})
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "People refreshed from Slack", "color": "success"})

	return web.Back()
}
