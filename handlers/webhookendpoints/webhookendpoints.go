// Package webhookendpoints adds outgoing webhook endpoints and shows their deliveries.
package webhookendpoints

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/tables"
)

type EndpointForm struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Active *bool    `json:"active"`
}

func (f *EndpointForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name."), rule.Max(255)),
		rule.Field(&f.URL, rule.Message(rule.Required, "Enter an https:// URL."),
			rule.Message(rule.Regex(`^https://\S+$`), "Enter an https:// URL."), rule.Max(2048)),
		rule.Field(&f.Events, rule.Message(rule.Required, "Pick at least one event."), rule.Each(rule.In(models.WebhookEvents...))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EndpointForm]()
	if err != nil {
		return web.Fail(err)
	}

	endpoint := models.WebhookEndpoint{
		Name: form.Name, URL: form.URL, Events: db.NewJSON(form.Events),
		Secret: crypt.NewEncrypted(actions.NewWebhookSecret()), Active: true,
	}
	if err := model.Create(r, &endpoint); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": endpoint.Name + " added", "color": "success"})

	return web.Redirect(fmt.Sprintf("/settings/webhooks/endpoints/%d", endpoint.ID))
}

type DeliveryFilters struct {
	PerPage int `json:"per_page"`
}

func (f *DeliveryFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)))
}

func Show(r *web.Request) *web.Response {
	endpoint, err := model.FromRoute[models.WebhookEndpoint](r, "endpoint")
	if err != nil {
		return web.Fail(err)
	}

	filters := DeliveryFilters{PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	type stats struct {
		Delivered24h int `json:"delivered_24h" db:"delivered_24h"`
		Failed24h    int `json:"failed_24h" db:"failed_24h"`
		AverageMS    int `json:"average_ms" db:"average_ms"`
	}
	recent := db.Table("webhook_deliveries").WhereEq("webhook_endpoint_id", endpoint.ID).WhereGt("updated_at", date.Now(r).Add(-24*time.Hour))
	var day stats
	if day.Delivered24h, err = recent.WhereNotNull("delivered_at").Count(r); err != nil {
		return web.Fail(err)
	}
	if day.Failed24h, err = recent.WhereNull("delivered_at").WhereGt("attempts", 0).Count(r); err != nil {
		return web.Fail(err)
	}
	average, err := recent.Avg[*float64](r, "duration_ms")
	if err != nil {
		return web.Fail(err)
	}
	if average != nil {
		day.AverageMS = int(math.Round(*average))
	}

	deliveries, err := model.Query[models.WebhookDelivery]().
		WhereEq("webhook_endpoint_id", endpoint.ID).
		OrderByDesc("id").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("WebhookEndpoints/Show", inertia.Props{
		"endpoint": map[string]any{
			"id":         endpoint.ID,
			"name":       endpoint.Name,
			"url":        endpoint.URL,
			"events":     endpoint.Events.V,
			"active":     endpoint.Active,
			"secret":     endpoint.Secret.Value,
			"created_at": endpoint.CreatedAt,
		},
		"events":     models.WebhookEvents,
		"stats":      day,
		"deliveries": tables.From(deliveries, deliveryRow),
	})
}

func deliveryRow(delivery models.WebhookDelivery) map[string]any {
	var response map[string]any
	if delivery.StatusCode != nil {
		response = map[string]any{"status": *delivery.StatusCode, "body": delivery.ResponseBody}
	} else if delivery.ResponseBody != nil {
		response = map[string]any{"status": nil, "body": delivery.ResponseBody}
	}
	body, _ := json.Marshal(delivery.Payload.V)

	return map[string]any{
		"id":            delivery.ID,
		"event":         delivery.Event,
		"status_code":   delivery.StatusCode,
		"attempts":      delivery.Attempts,
		"duration_ms":   delivery.DurationMS,
		"created_at":    delivery.CreatedAt,
		"delivered_at":  delivery.DeliveredAt,
		"next_retry_at": delivery.NextRetryAt,
		"request":       map[string]any{"headers": actions.WebhookHeaders(&delivery), "body": json.RawMessage(body)},
		"response":      response,
	}
}

func Update(r *web.Request) *web.Response {
	endpoint, err := model.FromRoute[models.WebhookEndpoint](r, "endpoint")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EndpointForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "url": form.URL, "events": db.NewJSON(form.Events)}
	title := form.Name + " saved"
	if form.Active != nil && *form.Active != endpoint.Active {
		values["active"] = *form.Active
		title = "Stopped sending to " + form.Name
		if *form.Active {
			title = "Sending events to " + form.Name
		}
	}
	if err := model.Update(r, &endpoint, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

// Destroy stops sending to the endpoint and deletes its delivery history.
func Destroy(r *web.Request) *web.Response {
	endpoint, err := model.FromRoute[models.WebhookEndpoint](r, "endpoint")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &endpoint); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": endpoint.Name + " deleted", "color": "success"})

	return web.Redirect("/settings/webhooks")
}
