package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type LifecycleStage string

const (
	Subscriber  LifecycleStage = "subscriber"
	Lead        LifecycleStage = "lead"
	MQL         LifecycleStage = "mql"
	SQL         LifecycleStage = "sql"
	Opportunity LifecycleStage = "opportunity"
	Customer    LifecycleStage = "customer"
	Evangelist  LifecycleStage = "evangelist"
	OtherStage  LifecycleStage = "other"
)

var LifecycleStages = []LifecycleStage{Subscriber, Lead, MQL, SQL, Opportunity, Customer, Evangelist, OtherStage}

type Contact struct {
	ID              int64  `json:"id"`
	Email           string `json:"email"`
	NormalizedEmail string `json:"-"`
	// SortName is the lowercase name, or the email for contacts with no name, for sorting by name.
	SortName       string                  `json:"-"`
	Name           *string                 `json:"name"`
	JobTitle       *string                 `json:"job_title"`
	CompanyID      *int64                  `json:"company_id"`
	ReportsToID    *int64                  `json:"reports_to_id"`
	OwnerID        *int64                  `json:"owner_id"`
	LifecycleStage LifecycleStage          `json:"lifecycle_stage" db:",default"`
	Source         *string                 `json:"source"`
	CustomFields   db.JSON[map[string]any] `json:"custom_fields"`
	LastActivity   *string                 `json:"last_activity"`
	LastActivityAt *time.Time              `json:"last_activity_at"`
	// HiddenAt is when the contact's lead was rejected. Hidden contacts stay out of contact lists, segments and sends.
	HiddenAt  *time.Time `json:"hidden_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Company *Company `json:"company,omitzero" model:"belongs_to"`
	Owner   *User    `json:"owner,omitzero" model:"belongs_to"`
	Tags    []Tag    `json:"tags" model:"belongs_to_many"`
	Notes   []Note   `json:"notes,omitzero" model:"has_many"`
}

type LifecycleChange struct {
	ID        int64           `json:"id"`
	ContactID int64           `json:"contact_id"`
	FromStage *LifecycleStage `json:"from_stage"`
	ToStage   LifecycleStage  `json:"to_stage"`
	UserID    *int64          `json:"user_id"`
	ChangedAt time.Time       `json:"changed_at"`
}

// VisibleContacts leaves out contacts hidden because their lead was rejected.
func VisibleContacts(q *model.Builder[Contact]) *model.Builder[Contact] {
	return q.WhereNull("contacts.hidden_at")
}

func (Contact) Visible(q *model.Builder[Contact]) *model.Builder[Contact] {
	return VisibleContacts(q)
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func UpdateContact(contact *Contact) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return canEdit(ctx, user, contact.OwnerID)
	}
}

func DeleteContact(contact *Contact) auth.Ability[User] {
	return UpdateContact(contact)
}

var lifecycleStageLabels = map[LifecycleStage]string{
	Subscriber:  "Subscriber",
	Lead:        "Lead",
	MQL:         "MQL",
	SQL:         "SQL",
	Opportunity: "Opportunity",
	Customer:    "Customer",
	Evangelist:  "Evangelist",
	OtherStage:  "Other",
}

func (s LifecycleStage) Label() string {
	return lifecycleStageLabels[s]
}

// DisplayName is the contact's name, or its email when it has none.
func (c *Contact) DisplayName() string {
	if c.Name == nil {
		return c.Email
	}

	return *c.Name
}

func (c *Contact) Creating(_ context.Context) error {
	c.SortName = sortName(c.Name, c.Email)

	return nil
}

func (c *Contact) Updating(_ context.Context, values db.Values) error {
	name, nameChanged := values["name"]
	email, emailChanged := values["email"]
	if !nameChanged && !emailChanged {
		return nil
	}

	current := c.Name
	if nameChanged {
		current = nil
		switch name := name.(type) {
		case string:
			current = &name
		case *string:
			current = name
		}
	}
	address := c.Email
	if emailChanged {
		address = email.(string)
	}
	values["sort_name"] = sortName(current, address)

	return nil
}

func sortName(name *string, email string) string {
	if name != nil && strings.TrimSpace(*name) != "" {
		return strings.ToLower(strings.TrimSpace(*name))
	}

	return strings.ToLower(email)
}
