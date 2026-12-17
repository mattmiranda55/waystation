package models

import (
	"time"

	"go.laravel.com/db"
)

type DripStatus string

const (
	DripDraft   DripStatus = "draft"
	DripRunning DripStatus = "running"
	DripPaused  DripStatus = "paused"
	// DripArchived takes no new contacts. Contacts still in progress keep getting its emails.
	DripArchived DripStatus = "archived"
)

var DripStatuses = []DripStatus{DripDraft, DripRunning, DripPaused, DripArchived}

// Sends says whether contacts in progress get the drip campaign's emails.
func (s DripStatus) Sends() bool {
	return s == DripRunning || s == DripArchived
}

type DripStartType string

const (
	AfterJoining DripStartType = "after_joining"
	OnDate       DripStartType = "on_date"
	EveryYear    DripStartType = "yearly"
)

type DripCampaign struct {
	ID                 int64         `json:"id"`
	Name               string        `json:"name"`
	Status             DripStatus    `json:"status"`
	ListID             *int64        `json:"list_id"`
	StartType          DripStartType `json:"start_type"`
	DateField          *string       `json:"date_field"`
	SendTime           *string       `json:"send_time"`
	SubscriptionTypeID *int64        `json:"subscription_type_id"`
	FromName           string        `json:"from_name" db:",default"`
	FromLocal          string        `json:"from_local" db:",default"`
	FromDomain         string        `json:"from_domain" db:",default"`
	ReplyTo            *string       `json:"reply_to"`
	TrackOpens         bool          `json:"track_opens"`
	TrackClicks        bool          `json:"track_clicks"`
	Locked             bool          `json:"locked" db:",default"`
	StaggerGroups      int           `json:"stagger_groups" db:",default"`
	StaggerDays        int           `json:"stagger_days" db:",default"`
	StartedAt          *time.Time    `json:"started_at"`
	PausedAt           *time.Time    `json:"paused_at"`
	UpdatedByID        *int64        `json:"updated_by_id"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`

	List             *List             `json:"list,omitzero" model:"belongs_to"`
	SubscriptionType *SubscriptionType `json:"subscription_type,omitzero" model:"belongs_to"`
	UpdatedBy        *User             `json:"updated_by,omitzero" model:"belongs_to"`
	Emails           []DripEmail       `json:"emails,omitzero" model:"has_many"`
}

func (c *DripCampaign) FromAddress() string {
	return c.FromLocal + "@" + c.FromDomain
}

// Staggered says whether the starting members are split into groups that start some days apart.
func (c *DripCampaign) Staggered() bool {
	return c.StaggerGroups > 1
}

// StaggerOffset is how much later than group 1 the given group starts. Contacts in no group have none.
func (c *DripCampaign) StaggerOffset(group *int) time.Duration {
	if group == nil {
		return 0
	}

	return time.Duration(*group-1) * time.Duration(c.StaggerDays) * 24 * time.Hour
}

type DelayUnit string

const (
	Hours DelayUnit = "hours"
	Days  DelayUnit = "days"
	Weeks DelayUnit = "weeks"
)

var DelayUnits = []DelayUnit{Hours, Days, Weeks}

// DelayMinutes converts a delay such as 3 days into minutes.
func DelayMinutes(amount int, unit DelayUnit) int {
	switch unit {
	case Hours:
		return amount * 60
	case Weeks:
		return amount * 7 * 24 * 60
	}

	return amount * 24 * 60
}

// DripEmail is one email in a drip campaign. Its delay counts from the contact joining, or from their date, where a
// negative delay sends before the date.
type DripEmail struct {
	ID             int64     `json:"id"`
	DripCampaignID int64     `json:"drip_campaign_id"`
	DelayAmount    int       `json:"delay_amount"`
	DelayUnit      DelayUnit `json:"delay_unit"`
	DelayMinutes   int       `json:"delay_minutes"`
	Subject        string    `json:"subject" db:",default"`
	Preheader      string    `json:"preheader" db:",default"`
	TemplateID     *int64    `json:"template_id"`

	// Condition picks the variant at send time. Contacts who match get the variant, everyone else the email above.
	Condition         *db.JSON[SegmentRules] `json:"condition"`
	VariantKind       DripVariantKind        `json:"variant_kind" db:",default"`
	VariantSubject    string                 `json:"variant_subject" db:",default"`
	VariantPreheader  string                 `json:"variant_preheader" db:",default"`
	VariantTemplateID *int64                 `json:"variant_template_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Template        *Template `json:"template,omitzero" model:"belongs_to"`
	VariantTemplate *Template `json:"variant_template,omitzero" model:"belongs_to"`
}

// DripVariantKind says whether contacts who match get a whole different email or the matching sections of one template.
type DripVariantKind string

const (
	WholeEmailVariant DripVariantKind = "email"
	SectionsVariant   DripVariantKind = "sections"
)

type DripVariant string

const (
	MatchedVariant DripVariant = "matched"
	DefaultVariant DripVariant = "default"
)

type DripEnrollmentStatus string

const (
	DripActive   DripEnrollmentStatus = "active"
	DripFinished DripEnrollmentStatus = "finished"
	DripLeft     DripEnrollmentStatus = "left"
	DripRemoved  DripEnrollmentStatus = "removed"
)

var DripEnrollmentStatuses = []DripEnrollmentStatus{DripActive, DripFinished, DripLeft, DripRemoved}

// DripEnrollment is one contact's place in a drip campaign. SentThrough and LastEmailID mark the last email sent,
// so an email added later with an earlier delay is passed over. Yearly drips start over each CycleYear.
type DripEnrollment struct {
	ID             int64                `json:"id"`
	DripCampaignID int64                `json:"drip_campaign_id"`
	ContactID      int64                `json:"contact_id"`
	Status         DripEnrollmentStatus `json:"status"`
	StartedAt      time.Time            `json:"started_at"`
	CycleYear      *int                 `json:"cycle_year"`
	StaggerGroup   *int                 `json:"stagger_group"`
	SentThrough    *int                 `json:"sent_through"`
	LastEmailID    *int64               `json:"last_email_id"`
	NextSendAt     *time.Time           `json:"next_send_at"`
	EndedAt        *time.Time           `json:"ended_at"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`

	DripCampaign *DripCampaign `json:"drip_campaign,omitzero" model:"belongs_to"`
	Contact      *Contact      `json:"contact,omitzero" model:"belongs_to"`
}

// DripDelivery is one drip email sent, or skipped, for one enrollment. It keeps the subject and links as sent.
type DripDelivery struct {
	ID                 int64             `json:"id"`
	DripCampaignID     int64             `json:"drip_campaign_id"`
	DripEmailID        *int64            `json:"drip_email_id"`
	DripEnrollmentID   int64             `json:"drip_enrollment_id"`
	ContactID          *int64            `json:"contact_id"`
	Email              string            `json:"email"`
	Token              string            `json:"-"`
	Status             RecipientStatus   `json:"status"`
	Variant            *DripVariant      `json:"variant"`
	Subject            string            `json:"subject"`
	Links              db.JSON[[]string] `json:"-"`
	DripBodyID         *int64            `json:"drip_body_id"`
	SubscriptionTypeID *int64            `json:"subscription_type_id"`
	Detail             *string           `json:"detail"`
	WorkAt             *time.Time        `json:"-"`
	SentAt             *time.Time        `json:"sent_at"`
	DeliveredAt        *time.Time        `json:"delivered_at"`
	OpenedAt           *time.Time        `json:"opened_at"`
	MachineOpen        bool              `json:"machine_open" db:",default"`
	ClickedAt          *time.Time        `json:"clicked_at"`
	Clicks             int               `json:"clicks" db:",default"`
	UnsubscribedAt     *time.Time        `json:"unsubscribed_at"`
	ComplainedAt       *time.Time        `json:"complained_at"`

	DripCampaign *DripCampaign `json:"drip_campaign,omitzero" model:"belongs_to"`
	Contact      *Contact      `json:"contact,omitzero" model:"belongs_to"`
	DripBody     *DripBody     `json:"-" model:"belongs_to"`
}

// DripBody is the HTML and text a drip delivery was sent with, before merge tags were filled in. Deliveries that sent
// the same content share one row, found by the SHA-256 hash of both parts.
type DripBody struct {
	ID        int64     `json:"id"`
	Hash      string    `json:"-"`
	HTML      string    `json:"-" db:"html"`
	Text      string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
