package models

import "time"

type CampaignStatus string

const (
	CampaignDraft     CampaignStatus = "draft"
	CampaignScheduled CampaignStatus = "scheduled"
	CampaignSending   CampaignStatus = "sending"
	CampaignSent      CampaignStatus = "sent"
)

var CampaignStatuses = []CampaignStatus{CampaignDraft, CampaignScheduled, CampaignSending, CampaignSent}

type Campaign struct {
	ID                 int64          `json:"id"`
	Name               string         `json:"name"`
	Status             CampaignStatus `json:"status"`
	FromName           string         `json:"from_name" db:",default"`
	FromLocal          string         `json:"from_local" db:",default"`
	FromDomain         string         `json:"from_domain" db:",default"`
	ReplyTo            *string        `json:"reply_to"`
	Subject            string         `json:"subject" db:",default"`
	Preheader          string         `json:"preheader" db:",default"`
	ListID             *int64         `json:"list_id"`
	SubscriptionTypeID *int64         `json:"subscription_type_id"`
	TemplateID         *int64         `json:"template_id"`
	TrackOpens         bool           `json:"track_opens"`
	TrackClicks        bool           `json:"track_clicks"`
	HTML               *string        `json:"-" db:"html"`
	Text               *string        `json:"-"`
	SkippedCount       int            `json:"skipped_count" db:",default"`
	ScheduledAt        *time.Time     `json:"scheduled_at"`
	StartedAt          *time.Time     `json:"started_at"`
	FinishedAt         *time.Time     `json:"finished_at"`
	LastTestSentAt     *time.Time     `json:"last_test_sent_at"`
	SentByID           *int64         `json:"sent_by_id"`
	UpdatedByID        *int64         `json:"updated_by_id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`

	List             *List             `json:"list,omitzero" model:"belongs_to"`
	SubscriptionType *SubscriptionType `json:"subscription_type,omitzero" model:"belongs_to"`
	Template         *Template         `json:"template,omitzero" model:"belongs_to"`
	SentBy           *User             `json:"sent_by,omitzero" model:"belongs_to"`
	UpdatedBy        *User             `json:"updated_by,omitzero" model:"belongs_to"`
}

func (c *Campaign) FromAddress() string {
	return c.FromLocal + "@" + c.FromDomain
}

type RecipientStatus string

const (
	RecipientQueued     RecipientStatus = "queued"
	RecipientSent       RecipientStatus = "sent"
	RecipientDelivered  RecipientStatus = "delivered"
	RecipientBounced    RecipientStatus = "bounced"
	RecipientSoftBounce RecipientStatus = "soft_bounced"
	RecipientFailed     RecipientStatus = "failed"
)

type CampaignRecipient struct {
	ID             int64           `json:"id"`
	CampaignID     int64           `json:"campaign_id"`
	ContactID      *int64          `json:"contact_id"`
	Email          string          `json:"email"`
	Token          string          `json:"-"`
	Status         RecipientStatus `json:"status"`
	MessageID      *string         `json:"message_id"`
	Detail         *string         `json:"detail"`
	SentAt         *time.Time      `json:"sent_at"`
	DeliveredAt    *time.Time      `json:"delivered_at"`
	OpenedAt       *time.Time      `json:"opened_at"`
	MachineOpen    bool            `json:"machine_open" db:",default"`
	ClickedAt      *time.Time      `json:"clicked_at"`
	Clicks         int             `json:"clicks" db:",default"`
	UnsubscribedAt *time.Time      `json:"unsubscribed_at"`
	ComplainedAt   *time.Time      `json:"complained_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
	Contact  *Contact  `json:"contact,omitzero" model:"belongs_to"`
}

type CampaignEvent struct {
	ID                  int64     `json:"id"`
	CampaignID          int64     `json:"campaign_id"`
	CampaignRecipientID int64     `json:"campaign_recipient_id"`
	Type                string    `json:"type"`
	URL                 *string   `json:"url"`
	Machine             bool      `json:"machine" db:",default"`
	At                  time.Time `json:"at"`
}
