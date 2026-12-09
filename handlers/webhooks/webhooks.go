// Package webhooks is the settings page for incoming sources and outgoing endpoints.
package webhooks

import (
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

var eventDescriptions = map[string]string{
	models.SuppressionAddedEvent:   "An address was added to the suppression list",
	models.SuppressionRemovedEvent: "Someone removed an address from the suppression list",
	models.SubscriptionChanged:     "A contact opted in or out of a subscription type",
}

func Show(r *web.Request) *web.Response {
	sources, err := model.Query[models.WebhookSource]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	added := map[int64]int{}
	for _, source := range sources {
		added[source.ID], err = db.Table("suppressions").WhereEq("webhook_source_id", source.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	sourceRows := make([]map[string]any, len(sources))
	for i, source := range sources {
		var senderKey *string
		if source.SenderKey != nil {
			senderKey = &source.SenderKey.Value
		}
		sourceRows[i] = map[string]any{
			"id":                 source.ID,
			"name":               source.Name,
			"url":                urls.To(r, "/webhooks/incoming/"+strconv.FormatInt(source.ID, 10)),
			"secret":             source.Secret.Value,
			"sender_key":         senderKey,
			"active":             source.Active,
			"last_received_at":   source.LastReceivedAt,
			"events_received":    source.EventsReceived,
			"suppressions_added": added[source.ID],
		}
	}

	endpoints, err := model.Query[models.WebhookEndpoint]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	endpointRows := make([]map[string]any, len(endpoints))
	for i, endpoint := range endpoints {
		attempted := model.Query[models.WebhookDelivery]().WhereEq("webhook_endpoint_id", endpoint.ID).WhereGt("attempts", 0)
		failed, err := attempted.WhereNull("delivered_at").WhereGt("updated_at", date.Now(r).Add(-24*time.Hour)).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		var last map[string]any
		latest, err := attempted.OrderByDesc("updated_at").OrderByDesc("id").First(r)
		if err == nil {
			last = map[string]any{"status": latest.StatusCode, "at": latest.UpdatedAt}
		} else if !db.IsNotFound(err) {
			return web.Fail(err)
		}
		endpointRows[i] = map[string]any{
			"id":            endpoint.ID,
			"name":          endpoint.Name,
			"url":           endpoint.URL,
			"events":        endpoint.Events.V,
			"active":        endpoint.Active,
			"last_delivery": last,
			"failed_24h":    failed,
		}
	}

	events := make([]map[string]string, len(models.WebhookEvents))
	for i, event := range models.WebhookEvents {
		events[i] = map[string]string{"value": event, "description": eventDescriptions[event]}
	}

	return inertia.Render("Settings/Webhooks", inertia.Props{
		"sources":   sourceRows,
		"endpoints": endpointRows,
		"events":    events,
	})
}
