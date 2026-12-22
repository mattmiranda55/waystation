package feature_test

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

type receivedWebhook struct {
	header http.Header
	body   []byte
}

// webhookReceiver is an HTTPS server that records each request and answers with the next status in line.
type webhookReceiver struct {
	mu       sync.Mutex
	received []receivedWebhook
	statuses []int
	server   *httptest.Server
}

func newWebhookReceiver(t *testing.T, client *laraveltest.Client) *webhookReceiver {
	receiver := &webhookReceiver{}
	receiver.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receiver.mu.Lock()
		defer receiver.mu.Unlock()
		receiver.received = append(receiver.received, receivedWebhook{header: r.Header, body: body})
		status := http.StatusOK
		if len(receiver.statuses) > 0 {
			status, receiver.statuses = receiver.statuses[0], receiver.statuses[1:]
		}
		w.WriteHeader(status)
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(receiver.server.Close)
	services.From(client.Context()).HTTP = receiver.server.Client()

	return receiver
}

func TestAdminsSendWebhooksToEndpoints(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	jobs := queuetest.New(client, queuetest.Only(actions.DeliverWebhook{}))
	receiver := newWebhookReceiver(t, client)
	ctx := client.Context()

	member := client.Create(factories.User)
	client.ActingAs(&member).Get("/settings/webhooks").AssertForbidden()

	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)
	as.Get("/settings/webhooks").AssertInertia("Settings/Webhooks").AssertProp("endpoints", []any{})

	as.PostJSON("/settings/webhooks/endpoints", map[string]any{"name": "Warehouse", "url": "http://example.com", "events": []string{}}).
		AssertInvalidMessage("url", "Enter an https:// URL.").
		AssertInvalidMessage("events", "Pick at least one event.")
	as.Post("/settings/webhooks/endpoints", url.Values{
		"name": {"Warehouse"}, "url": {receiver.server.URL + "/hooks"}, "events[]": {models.SuppressionAddedEvent, models.SuppressionRemovedEvent},
	}).AssertFlash("toast.title", "Warehouse added")
	endpoint, err := model.Query[models.WebhookEndpoint]().WhereEq("name", "Warehouse").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	contact := client.Create(factories.Contact)
	if _, err := actions.Suppress(ctx, actions.NewSuppression{
		Email: contact.Email, Reason: models.HardBounce, SourceType: models.DeliverySource,
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("suppression_events", db.Values{"email": contact.NormalizedEmail, "webhooks_sent": 1})
	jobs.AssertPushedTimes[actions.DeliverWebhook](1)
	if err := jobs.Pushed[actions.DeliverWebhook]()[0].Job.Handle(ctx); err != nil {
		t.Fatal(err)
	}

	request := receiver.received[0]
	if !actions.VerifyWebhookSignature(endpoint.Secret.Value, request.header.Get("Waystation-Signature"), request.body, date.Now(ctx)) {
		t.Errorf("the signature %q doesn't verify", request.header.Get("Waystation-Signature"))
	}
	var payload struct {
		Event string
		Data  map[string]any
	}
	if err := json.Unmarshal(request.body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Event != models.SuppressionAddedEvent || payload.Data["email"] != contact.NormalizedEmail ||
		payload.Data["contact_id"] != float64(contact.ID) || payload.Data["reason"] != "hard_bounce" {
		t.Errorf("the payload is %s", request.body)
	}

	newsletter := models.SubscriptionType{Name: "Newsletter"}
	if err := model.Create(ctx, &newsletter); err != nil {
		t.Fatal(err)
	}
	if err := actions.SetSubscription(ctx, contact.ID, newsletter.ID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}
	jobs.AssertPushedTimes[actions.DeliverWebhook](1)

	receiver.statuses = []int{http.StatusServiceUnavailable}
	suppression, err := actions.FindSuppression(ctx, contact.Email)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.Unsuppress(ctx, suppression, &admin, "Asked to be emailed again."); err != nil {
		t.Fatal(err)
	}
	failing := jobs.Pushed[actions.DeliverWebhook]()[1].Job
	if err := failing.Handle(ctx); err == nil {
		t.Error("a 503 didn't fail the job")
	}
	failed, err := model.Find[models.WebhookDelivery](ctx, failing.DeliveryID)
	if err != nil {
		t.Fatal(err)
	}
	if failed.StatusCode == nil || *failed.StatusCode != 503 || failed.NextRetryAt == nil || failed.DeliveredAt != nil {
		t.Errorf("the failed delivery is %+v", failed)
	}

	page := "/settings/webhooks/endpoints/" + itoa(endpoint.ID)
	as.Get(page).
		AssertInertia("WebhookEndpoints/Show").
		AssertProp("stats.delivered_24h", 1).
		AssertProp("stats.failed_24h", 1).
		AssertProp("deliveries.total", 2).
		AssertProp("deliveries.data.0.event", models.SuppressionRemovedEvent).
		AssertProp("deliveries.data.0.status_code", 503)
	as.Get("/settings/webhooks").AssertProp("endpoints.0.failed_24h", 1).AssertProp("endpoints.0.last_delivery.status", 503)

	as.From(page).Post("/settings/webhooks/deliveries/"+itoa(failed.ID)+"/retry", nil).AssertRedirect(page)
	retry := jobs.Pushed[actions.DeliverWebhook]()[2].Job
	if !retry.Once || retry.DeliveryID != failed.ID {
		t.Errorf("the retry is %+v", retry)
	}
	if err := retry.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	if delivered, _ := model.Find[models.WebhookDelivery](ctx, failed.ID); delivered.DeliveredAt == nil || delivered.Attempts != 2 {
		t.Errorf("the resent delivery is %+v", delivered)
	}

	as.From(page).Post(page+"/test", nil).AssertFlash("toast.title", "Test event queued for Warehouse")
	jobs.AssertPushedTimes[actions.DeliverWebhook](4)

	as.From(page).Patch(page+"/secret", nil).AssertFlash("toast.title", "Signing secret rotated")
	rotated, err := model.Find[models.WebhookEndpoint](ctx, endpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Secret.Value == endpoint.Secret.Value {
		t.Error("the secret didn't change")
	}

	as.From(page).PatchJSON(page, map[string]any{
		"name": "Warehouse", "url": endpoint.URL, "events": []string{models.SubscriptionChanged}, "active": false,
	}).AssertFlash("toast.title", "Stopped sending to Warehouse")
	client.AssertDatabaseHas("webhook_endpoints", db.Values{"id": endpoint.ID, "active": false})
}

func mandrillSignature(key, address string, form url.Values) string {
	signed := address
	keys := make([]string, 0, len(form))
	for name := range form {
		keys = append(keys, name)
	}
	slices.Sort(keys)
	for _, name := range keys {
		signed += name + form.Get(name)
	}
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(signed))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestIncomingWebhookSourcesSuppressAddresses(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	jobs := queuetest.New(client, queuetest.Only(actions.RecordIncomingEvents{}))
	ctx := client.Context()
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	as.PostJSON("/settings/webhooks/sources", map[string]string{"name": ""}).
		AssertInvalidMessage("name", "Name the system that sends these events.")
	as.From("/settings/webhooks").PostJSON("/settings/webhooks/sources", map[string]string{"name": "Billing app"}).
		AssertRedirect("/settings/webhooks")
	source, err := model.Query[models.WebhookSource]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	path := "/webhooks/incoming/" + itoa(source.ID)
	// Test requests arrive at example.com, the host the source's URL is built from.
	registered := "http://example.com" + path
	as.Get("/settings/webhooks").AssertProp("sources.0.url", registered).AssertProp("sources.0.secret", source.Secret.Value)

	body := []byte(`{"events": [
		{"type": "hard_bounce", "email": "Gone@Example.com", "detail": "550 no such user"},
		{"type": "complaint", "email": "angry@example.com"},
		{"type": "soft_bounce", "email": "full@example.com"}
	]}`)
	client.WithHeader("Waystation-Signature", actions.SignWebhook("wrong", date.Now(ctx), body)).
		PostBody(path, "application/json", body).AssertForbidden()
	client.WithHeader("Waystation-Signature", actions.SignWebhook(source.Secret.Value, date.Now(ctx).Add(-time.Hour), body)).
		PostBody(path, "application/json", body).AssertForbidden()
	client.WithHeader("Waystation-Signature", actions.SignWebhook(source.Secret.Value, date.Now(ctx), body)).
		PostBody(path, "application/json", body).AssertOK().AssertJSONPath("received", 2)

	jobs.AssertPushedTimes[actions.RecordIncomingEvents](1)
	if err := jobs.Pushed[actions.RecordIncomingEvents]()[0].Job.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("suppressions", db.Values{
		"email": "gone@example.com", "reason": "hard_bounce", "source_type": "webhook", "source_name": "Billing app",
		"webhook_source_id": source.ID, "detail": "550 no such user",
	})
	client.AssertDatabaseHas("suppressions", db.Values{"email": "angry@example.com", "reason": "complaint"})
	client.AssertDatabaseMissing("suppressions", db.Values{"email": "full@example.com"})

	empty := url.Values{"mandrill_events": {"[]"}}
	client.WithHeader("X-Mandrill-Signature", mandrillSignature("test-webhook", registered, empty)).Post(path, empty).AssertOK()

	mandrill := url.Values{"mandrill_events": {`[
		{"event": "unsub", "msg": {"email": "left@example.com"}},
		{"event": "hard_bounce", "msg": {"email": "bounced@example.com", "diag": "smtp;550 5.1.1 unknown"}},
		{"event": "soft_bounce", "msg": {"email": "later@example.com"}}
	]`}}
	client.WithHeader("X-Mandrill-Signature", mandrillSignature("mandrill-key", registered, mandrill)).Post(path, mandrill).AssertForbidden()

	as.From("/settings/webhooks").PatchJSON("/settings/webhooks/sources/"+itoa(source.ID), map[string]string{"sender_key": "mandrill-key"}).
		AssertFlash("toast.title", "Signing key saved for Billing app")
	client.WithHeader("X-Mandrill-Signature", mandrillSignature("mandrill-key", registered, mandrill)).Post(path, mandrill).
		AssertOK().AssertJSONPath("received", 2)
	if err := jobs.Pushed[actions.RecordIncomingEvents]()[1].Job.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("suppressions", db.Values{"email": "left@example.com", "reason": "unsubscribe", "webhook_source_id": source.ID})
	client.AssertDatabaseHas("suppressions", db.Values{"email": "bounced@example.com", "detail": "smtp;550 5.1.1 unknown"})

	as.Get("/settings/webhooks").
		AssertProp("sources.0.events_received", 4).
		AssertProp("sources.0.suppressions_added", 4).
		AssertProp("sources.0.sender_key", "mandrill-key")
	as.Get("/suppressions?sources[]=webhook:"+itoa(source.ID)).AssertProp("suppressions.total", 4)
	as.Get("/suppressions?sources[]=manual").AssertProp("suppressions.total", 0)
}

func TestWebhookSourcesAndEndpointsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	ctx := client.Context()
	source := models.WebhookSource{Name: "Postmark", Secret: crypt.NewEncrypted("secret"), Active: true}
	if err := model.Create(ctx, &source); err != nil {
		t.Fatal(err)
	}
	suppression := models.Suppression{Email: "gone@example.com", Reason: models.HardBounce, SourceName: "Postmark", WebhookSourceID: &source.ID, SuppressedAt: time.Now()}
	if err := model.Create(ctx, &suppression); err != nil {
		t.Fatal(err)
	}
	endpoint := models.WebhookEndpoint{Name: "Warehouse", URL: "https://example.com/hook", Events: db.NewJSON(models.WebhookEvents), Secret: crypt.NewEncrypted("secret"), Active: true}
	if err := model.Create(ctx, &endpoint); err != nil {
		t.Fatal(err)
	}

	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)
	as.From("/settings/webhooks").Delete("/settings/webhooks/sources/" + itoa(source.ID)).AssertRedirect("/settings/webhooks")
	as.Delete("/settings/webhooks/endpoints/" + itoa(endpoint.ID)).AssertRedirect("/settings/webhooks")

	client.AssertDatabaseMissing("webhook_sources", db.Values{"id": source.ID})
	client.AssertDatabaseMissing("webhook_endpoints", db.Values{"id": endpoint.ID})
	client.AssertDatabaseHas("suppressions", db.Values{"email": "gone@example.com", "source_name": "Postmark"})
	as.Get("/suppressions").AssertOK()
}
