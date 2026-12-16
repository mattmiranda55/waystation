// Package unsubscribes handles the unsubscribe link and the one-click List-Unsubscribe request.
package unsubscribes

import (
	"go.laravel.com/web"

	"app/actions"
)

// Show sends the reader to the preference center, where they choose what to stop. Opening a link changes nothing, because mail scanners open links too.
func Show(r *web.Request) *web.Response {
	return web.Redirect("/preferences/" + r.PathValue("token"))
}

// Store is the one-click unsubscribe mail clients post to. It opts out of the broadcast's subscription type.
func Store(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.OptOutOfBroadcastType(r, &recipient); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
