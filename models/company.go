package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type Company struct {
	ID           int64                   `json:"id"`
	Name         string                  `json:"name"`
	Domain       *string                 `json:"domain"`
	OwnerID      *int64                  `json:"owner_id"`
	CustomFields db.JSON[map[string]any] `json:"custom_fields"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`

	Owner *User `json:"owner,omitzero" model:"belongs_to"`

	Contacts       []Contact  `json:"-" model:"has_many"`
	ContactsCount  *int       `json:"-" model:"count"`
	LastActivityAt *time.Time `json:"-" model:"max=contacts.last_activity_at"`
}

func UpdateCompany(company *Company) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEditAnyRecord() || owns(user, company.OwnerID))
	}
}

func DeleteCompany(company *Company) auth.Ability[User] {
	return UpdateCompany(company)
}

func owns(user *User, ownerID *int64) bool {
	return ownerID != nil && *ownerID == user.ID
}
