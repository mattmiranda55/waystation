package models

import (
	"crypto/rand"
	"time"
)

const InviteLifetime = 7 * 24 * time.Hour

type Invite struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	InvitedByID int64     `json:"invited_by_id"`
	TokenHash   string    `json:"-"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User      *User `json:"user,omitzero" model:"belongs_to"`
	InvitedBy *User `json:"invited_by,omitzero" model:"belongs_to"`
}

func NewInviteToken() string {
	return rand.Text()
}

func (i *Invite) IsExpired(now time.Time) bool {
	return !now.Before(i.ExpiresAt)
}
