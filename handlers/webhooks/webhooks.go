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
	type suppressionCount struct {
		WebhookSourceID int64
		Count           int
	}
	counts, err := db.Select[suppressionCount](r, `
		select webhook_source_id, count(*)::int as count from suppressions
		where webhook_source_id is not null group by webhook_source_id`)
	if err != nil {
		return web.Fail(err)
	}
	added := map[int64]int{}
	for _, count := range counts {
		added[count.WebhookSourceID] = count.Count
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
	type summary struct {
		WebhookEndpointID int64
		Failed            int
		LastStatus        *int
		LastAt            *time.Time
	}
	summaries, err := db.Select[summary](r, `
		select webhook_endpoint_id,
			count(*) filter (where delivered_at is null and attempts > 0 and updated_at > ?)::int as failed,
			(array_agg(status_code order by updated_at desc) filter (where attempts > 0))[1] as last_status,
			max(updated_at) filter (where attempts > 0) as last_at
		from webhook_deliveries group by webhook_endpoint_id`, date.Now(r).Add(-24*time.Hour))
	if err != nil {
		return web.Fail(err)
	}
	byEndpoint := map[int64]summary{}
	for _, s := range summaries {
		byEndpoint[s.WebhookEndpointID] = s
	}

	endpointRows := make([]map[string]any, len(endpoints))
	for i, endpoint := range endpoints {
		s := byEndpoint[endpoint.ID]
		var last map[string]any
		if s.LastAt != nil {
			last = map[string]any{"status": s.LastStatus, "at": s.LastAt}
		}
		endpointRows[i] = map[string]any{
			"id":            endpoint.ID,
			"name":          endpoint.Name,
			"url":           endpoint.URL,
			"events":        endpoint.Events.V,
			"active":        endpoint.Active,
			"last_delivery": last,
			"failed_24h":    s.Failed,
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
