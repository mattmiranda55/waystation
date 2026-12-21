// Package opens serves the tracking pixel in broadcast, drip and sequence emails.
package opens

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// pixel is a transparent 1x1 GIF.
const pixel = "GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\x00\x00\x00!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;"

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	recipient, err := actions.RecipientByToken(r, token)
	if err == nil {
		err = actions.RecordOpen(r, &recipient, r.UserAgent())
	} else if db.IsNotFound(err) {
		var delivery models.DripDelivery
		if delivery, err = actions.DeliveryByToken(r, token); err == nil {
			err = actions.RecordDripOpen(r, &delivery, r.UserAgent())
		}
	}
	if db.IsNotFound(err) {
		var message models.SequenceMessage
		if message, err = actions.SequenceMessageByToken(r, token); err == nil {
			err = actions.RecordSequenceOpen(r, &message, r.UserAgent())
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(pixel).WithHeader("Content-Type", "image/gif").WithHeader("Cache-Control", "no-store")
}
