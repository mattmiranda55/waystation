// Package clicks counts a click on a broadcast, drip or sequence email link and sends the reader on to it.
package clicks

import (
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	position, err := strconv.Atoi(r.PathValue("link"))
	if err != nil {
		return web.Text("Link not found").WithStatus(http.StatusNotFound)
	}

	token := r.PathValue("token")
	var target string
	var ok bool
	recipient, err := actions.RecipientByToken(r, token)
	if err == nil {
		target, ok, err = actions.RecordClick(r, &recipient, position)
	} else if db.IsNotFound(err) {
		var delivery models.DripDelivery
		if delivery, err = actions.DeliveryByToken(r, token); err == nil {
			target, ok, err = actions.RecordDripClick(r, &delivery, position)
		}
	}
	if db.IsNotFound(err) {
		var message models.SequenceMessage
		if message, err = actions.SequenceMessageByToken(r, token); err == nil {
			target, ok, err = actions.RecordSequenceClick(r, &message, position)
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Text("Link not found").WithStatus(http.StatusNotFound)
	}

	return web.Redirect(target)
}
