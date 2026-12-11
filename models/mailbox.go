package models

import (
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
)

type MailboxStatus string

const (
	MailboxConnected MailboxStatus = "connected"
	// MailboxDisconnected means Microsoft stopped accepting the refresh token, usually after a password change.
	MailboxDisconnected MailboxStatus = "disconnected"
)

type Mailbox struct {
	ID          int64                         `json:"id"`
	UserID      int64                         `json:"user_id"`
	Address     string                        `json:"address"`
	Token       crypt.Encrypted[social.Token] `json:"-"`
	Status      MailboxStatus                 `json:"status" db:",default"`
	DailyLimit  int                           `json:"daily_limit" db:",default"`
	ConnectedAt time.Time                     `json:"connected_at"`
	User        *User                         `json:"-" model:"belongs_to"`
	CreatedAt   time.Time                     `json:"-"`
	UpdatedAt   time.Time                     `json:"-"`
}

func (Mailbox) TableName() string {
	return "mailboxes"
}
