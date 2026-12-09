// Package webhooktests sends a test event to an outgoing endpoint.
package webhooktests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	endpoint, err := model.FromRoute[models.WebhookEndpoint](r, "endpoint")
	if err != nil {
		return web.Fail(err)
	}

	delivery, err := actions.NewDelivery(r, &endpoint, actions.TestEvent, map[string]any{"message": "Test event from Waystation"})
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, actions.DeliverWebhook{DeliveryID: delivery.ID, Once: true}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Test event queued for " + endpoint.Name, "color": "success"})

	return web.Back()
}
