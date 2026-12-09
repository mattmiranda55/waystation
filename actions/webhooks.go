package actions

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

const TestEvent = "test"

var webhookBackoff = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour}

// NewWebhookSecret makes a signing secret for a webhook source or endpoint.
func NewWebhookSecret() string {
	key := make([]byte, 32)
	rand.Read(key)

	return "whsec_" + hex.EncodeToString(key)
}

// SignWebhook builds the Waystation-Signature header: a timestamp and an HMAC-SHA256 of "timestamp.body".
func SignWebhook(secret string, at time.Time, body []byte) string {
	timestamp := strconv.FormatInt(at.Unix(), 10)

	return "t=" + timestamp + ",v1=" + webhookMAC(secret, timestamp, body)
}

// VerifyWebhookSignature checks a Waystation-Signature header made within five minutes of now.
func VerifyWebhookSignature(secret, header string, body []byte, now time.Time) bool {
	var timestamp, signature string
	for part := range strings.SplitSeq(header, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch key {
		case "t":
			timestamp = value
		case "v1":
			signature = value
		}
	}
	at, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || now.Sub(time.Unix(at, 0)).Abs() > 5*time.Minute {
		return false
	}

	return hmac.Equal([]byte(signature), []byte(webhookMAC(secret, timestamp, body)))
}

func webhookMAC(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)

	return hex.EncodeToString(mac.Sum(nil))
}

// QueueWebhooks records a delivery of the event for each active endpoint that wants it, and returns how many it queued.
func QueueWebhooks(ctx context.Context, event string, data map[string]any) (int, error) {
	endpoints, err := model.Query[models.WebhookEndpoint]().
		WhereEq("active", true).
		WhereRaw("events::jsonb @> ?::jsonb", `["`+event+`"]`).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	for _, endpoint := range endpoints {
		delivery, err := NewDelivery(ctx, &endpoint, event, data)
		if err != nil {
			return 0, err
		}
		if _, err := queue.Dispatch(ctx, DeliverWebhook{DeliveryID: delivery.ID}); err != nil {
			return 0, err
		}
	}

	return len(endpoints), nil
}

// NewDelivery records one delivery of the event to the endpoint.
func NewDelivery(ctx context.Context, endpoint *models.WebhookEndpoint, event string, data map[string]any) (models.WebhookDelivery, error) {
	delivery := models.WebhookDelivery{
		WebhookEndpointID: endpoint.ID,
		Event:             event,
		Payload:           db.NewJSON(map[string]any{"event": event, "occurred_at": date.Now(ctx).UTC(), "data": data}),
	}
	err := model.Create(ctx, &delivery)

	return delivery, err
}

// DeliverWebhook posts one delivery to its endpoint and retries with backoff until it succeeds.
// Once makes a single attempt, even for a delivery that already succeeded, for tests and resends from the page.
type DeliverWebhook struct {
	DeliveryID int64
	Once       bool
}

func (DeliverWebhook) JobOptions() queue.Options {
	return queue.Options{Tries: len(webhookBackoff) + 1, Backoff: webhookBackoff}
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	delivery, err := model.Query[models.WebhookDelivery]().With("webhook_endpoint").Find(ctx, j.DeliveryID)
	if err != nil {
		return err
	}
	endpoint := delivery.WebhookEndpoint
	if (delivery.DeliveredAt != nil && !j.Once) || (!endpoint.Active && delivery.Event != TestEvent) {
		return nil
	}

	body, err := json.Marshal(delivery.Payload.V)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	for key, value := range WebhookHeaders(&delivery) {
		request.Header.Set(key, value)
	}
	request.Header.Set("Waystation-Signature", SignWebhook(endpoint.Secret.Value, date.Now(ctx), body))

	started := time.Now()
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	response, sendErr := services.From(ctx).HTTP.Do(request.WithContext(sendCtx))
	duration := int(time.Since(started).Milliseconds())

	values := db.Values{"attempts": delivery.Attempts + 1, "duration_ms": duration, "next_retry_at": nil}
	if sendErr != nil {
		values["status_code"] = nil
		values["response_body"] = sendErr.Error()
	} else {
		defer response.Body.Close()
		reply, _ := io.ReadAll(io.LimitReader(response.Body, 2000))
		values["status_code"] = response.StatusCode
		values["response_body"] = string(reply)
		if response.StatusCode < 300 {
			values["delivered_at"] = date.Now(ctx)
		} else {
			sendErr = fmt.Errorf("%s answered %s", endpoint.URL, response.Status)
		}
	}
	if sendErr != nil && !j.Once && delivery.Attempts < len(webhookBackoff) {
		values["next_retry_at"] = date.Now(ctx).Add(webhookBackoff[delivery.Attempts])
	}
	if err := model.Update(ctx, &delivery, values); err != nil {
		return err
	}

	if j.Once {
		return nil
	}

	return sendErr
}

// WebhookHeaders are the headers every delivery carries, apart from its signature.
func WebhookHeaders(delivery *models.WebhookDelivery) map[string]string {
	return map[string]string{
		"Content-Type":        "application/json",
		"User-Agent":          "Waystation-Webhooks/1.0",
		"Waystation-Event":    delivery.Event,
		"Waystation-Delivery": strconv.FormatInt(delivery.ID, 10),
	}
}
