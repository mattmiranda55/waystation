package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type BroadcastStatus string

const (
	BroadcastDraft     BroadcastStatus = "draft"
	BroadcastScheduled BroadcastStatus = "scheduled"
	BroadcastSending   BroadcastStatus = "sending"
	BroadcastSent      BroadcastStatus = "sent"
)

var BroadcastStatuses = []BroadcastStatus{BroadcastDraft, BroadcastScheduled, BroadcastSending, BroadcastSent}

type Broadcast struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	Status             BroadcastStatus `json:"status"`
	FromName           string          `json:"from_name" db:",default"`
	FromLocal          string          `json:"from_local" db:",default"`
	FromDomain         string          `json:"from_domain" db:",default"`
	ReplyTo            *string         `json:"reply_to"`
	Subject            string          `json:"subject" db:",default"`
	Preheader          string          `json:"preheader" db:",default"`
	ListID             *int64          `json:"list_id"`
	SubscriptionTypeID *int64          `json:"subscription_type_id"`
	TemplateID         *int64          `json:"template_id"`
	TrackOpens         bool            `json:"track_opens"`
	TrackClicks        bool            `json:"track_clicks"`
	HTML               *string         `json:"-" db:"html"`
	Text               *string         `json:"-"`
	SkippedCount       int             `json:"skipped_count" db:",default"`
	ScheduledAt        *time.Time      `json:"scheduled_at"`
	StartedAt          *time.Time      `json:"started_at"`
	FinishedAt         *time.Time      `json:"finished_at"`
	LastTestSentAt     *time.Time      `json:"last_test_sent_at"`
	SentByID           *int64          `json:"sent_by_id"`
	UpdatedByID        *int64          `json:"updated_by_id"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	RecipientsCount    int             `json:"recipients_count" db:",default"`
	OpenedCount        int             `json:"opened_count" db:",default"`
	ClickedCount       int             `json:"clicked_count" db:",default"`
	OpenRate           *float64        `json:"open_rate"`
	ClickRate          *float64        `json:"click_rate"`
	// SortAt is when the broadcast went out, is set to go out, or was last edited, for sorting the broadcast list.
	SortAt time.Time `json:"-"`

	List             *List             `json:"list,omitzero" model:"belongs_to"`
	SubscriptionType *SubscriptionType `json:"subscription_type,omitzero" model:"belongs_to"`
	Template         *Template         `json:"template,omitzero" model:"belongs_to"`
	SentBy           *User             `json:"sent_by,omitzero" model:"belongs_to"`
	UpdatedBy        *User             `json:"updated_by,omitzero" model:"belongs_to"`
}

func (c *Broadcast) Creating(ctx context.Context) error {
	c.SortAt = BroadcastSortAt(c.StartedAt, c.ScheduledAt, date.Now(ctx))

	return nil
}

func (c *Broadcast) Updating(_ context.Context, values db.Values) error {
	started, scheduled, updated := c.StartedAt, c.ScheduledAt, c.UpdatedAt
	if value, ok := values["started_at"]; ok {
		started = timeValue(value)
	}
	if value, ok := values["scheduled_at"]; ok {
		scheduled = timeValue(value)
	}
	if value, ok := values["updated_at"]; ok && timeValue(value) != nil {
		updated = *timeValue(value)
	}
	values["sort_at"] = BroadcastSortAt(started, scheduled, updated)

	return nil
}

// BroadcastSortAt is the first of when the broadcast started, when it's scheduled, and when it was last edited.
func BroadcastSortAt(started, scheduled *time.Time, updated time.Time) time.Time {
	switch {
	case started != nil:
		return *started
	case scheduled != nil:
		return *scheduled
	}

	return updated
}

func timeValue(value any) *time.Time {
	switch value := value.(type) {
	case time.Time:
		return &value
	case *time.Time:
		return value
	}

	return nil
}

func (c *Broadcast) FromAddress() string {
	return c.FromLocal + "@" + c.FromDomain
}

type RecipientStatus string

const (
	RecipientQueued     RecipientStatus = "queued"
	RecipientSending    RecipientStatus = "sending"
	RecipientReview     RecipientStatus = "review"
	RecipientUnknown    RecipientStatus = "unknown"
	RecipientSkipped    RecipientStatus = "skipped"
	RecipientSent       RecipientStatus = "sent"
	RecipientDelivered  RecipientStatus = "delivered"
	RecipientBounced    RecipientStatus = "bounced"
	RecipientSoftBounce RecipientStatus = "soft_bounced"
	RecipientFailed     RecipientStatus = "failed"
)

type BroadcastRecipient struct {
	ID             int64           `json:"id"`
	BroadcastID    int64           `json:"broadcast_id"`
	ContactID      *int64          `json:"contact_id"`
	Email          string          `json:"email"`
	Token          string          `json:"-"`
	Status         RecipientStatus `json:"status"`
	MessageID      *string         `json:"message_id"`
	Detail         *string         `json:"detail"`
	WorkAt         *time.Time      `json:"-"`
	SentAt         *time.Time      `json:"sent_at"`
	DeliveredAt    *time.Time      `json:"delivered_at"`
	OpenedAt       *time.Time      `json:"opened_at"`
	MachineOpen    bool            `json:"machine_open" db:",default"`
	ClickedAt      *time.Time      `json:"clicked_at"`
	Clicks         int             `json:"clicks" db:",default"`
	UnsubscribedAt *time.Time      `json:"unsubscribed_at"`
	ComplainedAt   *time.Time      `json:"complained_at"`

	Broadcast *Broadcast `json:"broadcast,omitzero" model:"belongs_to"`
	Contact   *Contact   `json:"contact,omitzero" model:"belongs_to"`
}

type BroadcastEvent struct {
	ID                   int64     `json:"id"`
	BroadcastID          int64     `json:"broadcast_id"`
	BroadcastRecipientID int64     `json:"broadcast_recipient_id"`
	Type                 string    `json:"type"`
	URL                  *string   `json:"url"`
	Machine              bool      `json:"machine" db:",default"`
	At                   time.Time `json:"at"`
}
