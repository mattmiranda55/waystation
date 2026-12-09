// Package incomingwebhooks receives bounces, complaints and unsubscribes from the company's other senders.
package incomingwebhooks

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show answers the HEAD request Mandrill sends when the webhook is created.
func Show(r *web.Request) *web.Response {
	if _, err := model.FromRoute[models.WebhookSource](r, "source"); err != nil {
		return web.Fail(err)
	}

	return web.Text("OK")
}

func Store(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.WebhookSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}
	if !source.Active {
		return web.Text("This source is paused.").WithStatus(http.StatusServiceUnavailable)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		return web.Fail(err)
	}

	var events []actions.IncomingEvent
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		form, err := url.ParseQuery(string(body))
		if err != nil || !form.Has("mandrill_events") {
			return web.Text("Expected mandrill_events.").WithStatus(http.StatusBadRequest)
		}
		registered := urls.To(r, "/webhooks/incoming/"+r.PathValue("source"))
		signature := r.Header.Get("X-Mandrill-Signature")
		test := form.Get("mandrill_events") == "[]" && actions.VerifyMandrillSignature("test-webhook", registered, form, signature)
		if !test && (source.SenderKey == nil || !actions.VerifyMandrillSignature(source.SenderKey.Value, registered, form, signature)) {
			return web.Text("The signature doesn't match the sender's signing key.").WithStatus(http.StatusForbidden)
		}
		if events, err = actions.ParseMandrillEvents(form); err != nil {
			return web.Text("mandrill_events isn't valid JSON.").WithStatus(http.StatusBadRequest)
		}
	} else {
		if !actions.VerifyWebhookSignature(source.Secret.Value, r.Header.Get("Waystation-Signature"), body, date.Now(r)) {
			return web.Text("The signature doesn't match the signing secret.").WithStatus(http.StatusForbidden)
		}
		if events, err = actions.ParseIncomingEvents(bytes.TrimSpace(body)); err != nil {
			return web.Text("The body isn't valid JSON.").WithStatus(http.StatusBadRequest)
		}
	}

	if len(events) > 0 {
		if _, err := queue.Dispatch(r, actions.RecordIncomingEvents{SourceID: source.ID, Events: events}); err != nil {
			return web.Fail(err)
		}
	}
	received := db.Table("webhook_sources").WhereEq("id", source.ID)
	if _, err := received.Increment(r, "events_received", len(events)); err != nil {
		return web.Fail(err)
	}
	if _, err := received.Update(r, db.Values{"last_received_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"received": len(events)})
}
