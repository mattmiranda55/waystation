package models

import (
	"time"

	"go.laravel.com/db"
)

type FormStatus string

const (
	ActiveForm FormStatus = "active"
	PausedForm FormStatus = "paused"
)

type FormField struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
}

type OptInMode string

const (
	NoOptIn       OptInMode = "off"
	CheckboxOptIn OptInMode = "checkbox"
	AutoOptIn     OptInMode = "auto"
)

type FormSubscription struct {
	SubscriptionTypeID int64     `json:"subscription_type_id"`
	Mode               OptInMode `json:"mode"`
	Label              string    `json:"label"`
}

// Form is a signup form. Forms are the lead sources of kind form, so each submission lands in the lead inbox.
type Form struct {
	ID             int64                       `json:"id"`
	Name           string                      `json:"name"`
	Kind           LeadSourceKind              `json:"-"`
	Status         FormStatus                  `json:"status"`
	Heading        string                      `json:"heading"`
	Fields         db.JSON[[]FormField]        `json:"fields"`
	ListID         *int64                      `json:"list_id"`
	Subscriptions  db.JSON[[]FormSubscription] `json:"subscriptions"`
	LifecycleStage LifecycleStage              `json:"lifecycle_stage"`
	AfterSubmit    string                      `json:"after_submit"`
	SuccessMessage string                      `json:"success_message"`
	RedirectURL    string                      `json:"redirect_url"`
	SubmitLabel    string                      `json:"submit_label"`
	AllowedDomains db.JSON[[]string]           `json:"allowed_domains"`
	CreatedByID    *int64                      `json:"-"`
	UpdatedByID    *int64                      `json:"-"`
	LastReceivedAt *time.Time                  `json:"last_received_at"`
	DeletedAt      *time.Time                  `json:"-"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`

	List      *List `json:"list,omitzero" model:"belongs_to"`
	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to,foreign_key=created_by_id"`
	UpdatedBy *User `json:"updated_by,omitzero" model:"belongs_to,foreign_key=updated_by_id"`
}

func (Form) TableName() string {
	return "lead_sources"
}

// Source is the form as the lead source its submissions come from.
func (f Form) Source() LeadSource {
	return LeadSource{ID: f.ID, Name: f.Name, Kind: FormSource}
}
