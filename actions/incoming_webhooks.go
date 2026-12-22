package actions

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"slices"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// IncomingEvent is one bounce, complaint or unsubscribe another sender reported.
type IncomingEvent struct {
	Type   models.SuppressionReason `json:"type"`
	Email  string                   `json:"email"`
	Detail string                   `json:"detail"`
}

// ParseIncomingEvents reads the generic format, {"events": [{"type", "email", "detail"}]}.
// Types other than unsubscribe, hard_bounce and complaint are left out.
func ParseIncomingEvents(body []byte) ([]IncomingEvent, error) {
	var payload struct {
		Events []IncomingEvent `json:"events"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	events := []IncomingEvent{}
	for _, event := range payload.Events {
		if event.Email != "" && slices.Contains([]models.SuppressionReason{models.Unsubscribed, models.HardBounce, models.Complaint}, event.Type) {
			events = append(events, event)
		}
	}

	return events, nil
}

var mandrillReasons = map[string]models.SuppressionReason{
	"hard_bounce": models.HardBounce,
	"spam":        models.Complaint,
	"unsub":       models.Unsubscribed,
}

// ParseMandrillEvents reads the mandrill_events field Mandrill posts. Soft bounces, rejects and other events are left out.
func ParseMandrillEvents(form url.Values) ([]IncomingEvent, error) {
	var payload []struct {
		Event string `json:"event"`
		Msg   struct {
			Email             string `json:"email"`
			BounceDescription string `json:"bounce_description"`
			Diag              string `json:"diag"`
		} `json:"msg"`
	}
	if err := json.Unmarshal([]byte(form.Get("mandrill_events")), &payload); err != nil {
		return nil, err
	}

	events := []IncomingEvent{}
	for _, item := range payload {
		reason, ok := mandrillReasons[item.Event]
		if !ok || item.Msg.Email == "" {
			continue
		}
		detail := item.Msg.Diag
		if detail == "" {
			detail = item.Msg.BounceDescription
		}
		events = append(events, IncomingEvent{Type: reason, Email: item.Msg.Email, Detail: detail})
	}

	return events, nil
}

// VerifyMandrillSignature checks X-Mandrill-Signature: Base64 HMAC-SHA1 of the registered URL followed by each
// POST key and value, keys sorted. SHA-1 is Mandrill's choice and the only signature it sends.
func VerifyMandrillSignature(key, registeredURL string, form url.Values, signature string) bool {
	signed := registeredURL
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

	return hmac.Equal([]byte(base64.StdEncoding.EncodeToString(mac.Sum(nil))), []byte(signature))
}

// RecordIncomingEvents suppresses each reported address under the source's name.
type RecordIncomingEvents struct {
	SourceID int64
	Events   []IncomingEvent
}

// The endpoint has already answered the sender, so nobody else will retry these.
func (RecordIncomingEvents) JobOptions() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{10 * time.Second, time.Minute, 10 * time.Minute}}
}

func (j RecordIncomingEvents) Handle(ctx context.Context) error {
	source, err := model.Find[models.WebhookSource](ctx, j.SourceID)
	if err != nil {
		return err
	}

	for _, event := range j.Events {
		detail := event.Detail
		input := NewSuppression{
			Email:           event.Email,
			Reason:          event.Type,
			SourceType:      models.IncomingWebhook,
			SourceName:      source.Name,
			WebhookSourceID: &source.ID,
		}
		if detail != "" {
			input.Detail = &detail
		}
		if _, err := Suppress(ctx, input); err != nil {
			return err
		}
	}

	return nil
}
