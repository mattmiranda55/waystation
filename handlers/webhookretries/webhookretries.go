// Package webhookretries sends a delivery again, once, whatever happened to it before.
package webhookretries

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	delivery, err := model.FromRoute[models.WebhookDelivery](r, "delivery")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, actions.DeliverWebhook{DeliveryID: delivery.ID, Once: true}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": fmt.Sprintf("Delivery %d queued to resend", delivery.ID), "color": "success"})

	return web.Back()
}
