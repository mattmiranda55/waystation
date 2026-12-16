// Package unsubscribes handles the unsubscribe link and the one-click List-Unsubscribe request.
package unsubscribes

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show sends the reader to the preference center, where they choose what to stop. Opening a link changes nothing, because mail scanners open links too.
func Show(r *web.Request) *web.Response {
	return web.Redirect("/preferences/" + r.PathValue("token"))
}

// Store is the one-click unsubscribe mail clients post to. It opts out of the email's subscription type.
func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	recipient, err := actions.RecipientByToken(r, token)
	if err == nil {
		err = actions.OptOutOfBroadcastType(r, &recipient)
	} else if db.IsNotFound(err) {
		var delivery models.DripDelivery
		if delivery, err = actions.DeliveryByToken(r, token); err == nil {
			err = actions.OptOutOfDripType(r, &delivery)
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
