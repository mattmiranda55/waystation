// Package dripdeliveries shows people in Waystation the email a drip delivery sent.
package dripdeliveries

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/webversions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	delivery, err := model.Query[models.DripDelivery]().
		With("drip_body", "contact.company").
		WhereEq("drip_campaign_id", r.PathValue("drip_campaign")).
		FromRoute(r, "delivery")
	if err != nil {
		return web.Fail(err)
	}
	if delivery.DripBody == nil || delivery.SentAt == nil {
		return web.Text("This email wasn't sent.").WithStatus(http.StatusNotFound)
	}
	body, err := actions.SentDripEmail(r, &delivery)
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(body).
		WithHeader("Content-Security-Policy", webversions.Policy).
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("X-Robots-Tag", "noindex")
}
