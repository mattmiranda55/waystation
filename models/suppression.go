package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type SubscriptionType struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SuppressionReason string

const (
	Unsubscribed SuppressionReason = "unsubscribe"
	HardBounce   SuppressionReason = "hard_bounce"
	Complaint    SuppressionReason = "complaint"
	Manual       SuppressionReason = "manual"
)

var SuppressionReasons = []SuppressionReason{Unsubscribed, HardBounce, Complaint, Manual}

type SourceType string

const (
	DeliverySource    SourceType = "delivery"
	UnsubscribeSource SourceType = "unsubscribe"
	ImportSource      SourceType = "import"
	ManualSource      SourceType = "manual"
	IncomingWebhook   SourceType = "webhook"
)

// Suppression is an address no broadcast or sequence email goes to. Suppressions never expire.
type Suppression struct {
	ID              int64                    `json:"id"`
	Email           string                   `json:"email"`
	Domain          string                   `json:"domain"`
	Reason          SuppressionReason        `json:"reason"`
	SourceType      SourceType               `json:"source_type"`
	SourceName      string                   `json:"source_name"`
	Detail          *string                  `json:"detail"`
	Payload         *db.JSON[map[string]any] `json:"payload"`
	BroadcastID     *int64                   `json:"broadcast_id"`
	DripCampaignID  *int64                   `json:"drip_campaign_id"`
	SequenceID      *int64                   `json:"sequence_id"`
	WebhookSourceID *int64                   `json:"webhook_source_id"`
	SuppressedAt    time.Time                `json:"suppressed_at"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`

	Broadcast    *Broadcast    `json:"broadcast,omitzero" model:"belongs_to"`
	DripCampaign *DripCampaign `json:"drip_campaign,omitzero" model:"belongs_to"`
	Sequence     *Sequence     `json:"sequence,omitzero" model:"belongs_to"`
}

type SuppressionAction string

const (
	SuppressionAdded   SuppressionAction = "added"
	SuppressionRemoved SuppressionAction = "removed"
)

type SuppressionEvent struct {
	ID             int64             `json:"id"`
	Email          string            `json:"email"`
	Action         SuppressionAction `json:"action"`
	Reason         SuppressionReason `json:"reason"`
	SourceName     string            `json:"source_name"`
	UserID         *int64            `json:"user_id"`
	Note           *string           `json:"note"`
	WebhooksSent   int               `json:"webhooks_sent" db:",default"`
	BroadcastID    *int64            `json:"broadcast_id"`
	DripCampaignID *int64            `json:"drip_campaign_id"`
	SequenceID     *int64            `json:"sequence_id"`
	At             time.Time         `json:"at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Broadcast    *Broadcast    `json:"broadcast,omitzero" model:"belongs_to"`
	DripCampaign *DripCampaign `json:"drip_campaign,omitzero" model:"belongs_to"`
	Sequence     *Sequence     `json:"sequence,omitzero" model:"belongs_to"`
}

func RemoveSuppressions(_ context.Context, user *User) error {
	return auth.Allow(user.CanManageMarketing())
}
