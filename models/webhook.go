package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

const (
	SuppressionAddedEvent   = "suppression.added"
	SuppressionRemovedEvent = "suppression.removed"
	SubscriptionChanged     = "subscription.changed"
)

var WebhookEvents = []string{SuppressionAddedEvent, SuppressionRemovedEvent, SubscriptionChanged}

// WebhookSource is another system that reports bounces, complaints and unsubscribes into the suppression list.
type WebhookSource struct {
	ID             int64                    `json:"id"`
	Name           string                   `json:"name"`
	Secret         crypt.Encrypted[string]  `json:"-"`
	SenderKey      *crypt.Encrypted[string] `json:"-"`
	Active         bool                     `json:"active" db:",default"`
	LastReceivedAt *time.Time               `json:"last_received_at"`
	EventsReceived int                      `json:"events_received" db:",default"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

// WebhookEndpoint is a URL that gets suppression and subscription events.
type WebhookEndpoint struct {
	ID        int64                   `json:"id"`
	Name      string                  `json:"name"`
	URL       string                  `json:"url" db:"url"`
	Events    db.JSON[[]string]       `json:"events"`
	Secret    crypt.Encrypted[string] `json:"-"`
	Active    bool                    `json:"active" db:",default"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type WebhookDelivery struct {
	ID                int64                   `json:"id"`
	WebhookEndpointID int64                   `json:"webhook_endpoint_id"`
	Event             string                  `json:"event"`
	Payload           db.JSON[map[string]any] `json:"payload"`
	Attempts          int                     `json:"attempts" db:",default"`
	StatusCode        *int                    `json:"status_code"`
	ResponseBody      *string                 `json:"response_body"`
	DurationMS        *int                    `json:"duration_ms" db:"duration_ms"`
	NextRetryAt       *time.Time              `json:"next_retry_at"`
	DeliveredAt       *time.Time              `json:"delivered_at"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`

	WebhookEndpoint *WebhookEndpoint `json:"webhook_endpoint,omitzero" model:"belongs_to"`
}
