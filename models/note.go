package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Note struct {
	ID        int64     `json:"id"`
	ContactID int64     `json:"contact_id"`
	UserID    *int64    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Contact *Contact `json:"contact,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}

func UpdateNote(note *Note) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEditAnyRecord() || owns(user, note.UserID))
	}
}

func DeleteNote(note *Note) auth.Ability[User] {
	return UpdateNote(note)
}
