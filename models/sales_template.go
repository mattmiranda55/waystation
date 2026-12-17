package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// SalesTemplate is a sequence email in the template bank. Private templates are seen only by their owner until shared.
// Edits go to the draft. Publishing the draft adds the next version, and sequences send published versions only.
type SalesTemplate struct {
	ID           int64                  `json:"id"`
	OwnerID      int64                  `json:"owner_id"`
	Name         string                 `json:"name"`
	Shared       bool                   `json:"shared"`
	SharedAt     *time.Time             `json:"shared_at"`
	DraftSubject string                 `json:"draft_subject"`
	DraftBody    string                 `json:"draft_body"`
	Rules        *db.JSON[SegmentRules] `json:"rules"`
	CopiedFromID *int64                 `json:"copied_from_id"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`

	Owner      *User                  `json:"owner,omitzero" model:"belongs_to"`
	CopiedFrom *SalesTemplate         `json:"-" model:"belongs_to"`
	Versions   []SalesTemplateVersion `json:"-" model:"has_many"`
	Tags       []Tag                  `json:"-" model:"belongs_to_many"`
}

type SalesTemplateVersion struct {
	ID              int64     `json:"id"`
	SalesTemplateID int64     `json:"sales_template_id"`
	Number          int       `json:"number"`
	Subject         string    `json:"subject"`
	Body            string    `json:"body"`
	PublishedByID   *int64    `json:"published_by_id"`
	CreatedAt       time.Time `json:"created_at"`

	PublishedBy *User `json:"-" model:"belongs_to"`
}

// ViewSalesTemplate lets anyone see the bank, and only the owner see a private template.
func ViewSalesTemplate(template *SalesTemplate) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(template.Shared || template.OwnerID == user.ID)
	}
}

// UpdateSalesTemplate lets the owner change a private template. A shared one can also be changed by an admin or a
// manager over the owner's team.
func UpdateSalesTemplate(template *SalesTemplate) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if !template.Shared {
			return auth.Allow(template.OwnerID == user.ID)
		}
		return canEdit(ctx, user, &template.OwnerID)
	}
}

// CreateSharedSalesTemplate lets admins and managers add to the bank without sharing a private template first.
func CreateSharedSalesTemplate(_ context.Context, user *User) error {
	return auth.Allow(user.LeadsTeam())
}
