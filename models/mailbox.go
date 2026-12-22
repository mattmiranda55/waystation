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
	ID         int64                         `json:"id"`
	UserID     int64                         `json:"user_id"`
	Address    string                        `json:"address"`
	Token      crypt.Encrypted[social.Token] `json:"-"`
	Status     MailboxStatus                 `json:"status" db:",default"`
	DailyLimit int                           `json:"daily_limit" db:",default"`
	// SentOn is the owner's local date (YYYY-MM-DD) that SentToday counts sends for.
	SentOn      *string   `json:"-"`
	SentToday   int       `json:"-" db:",default"`
	ConnectedAt time.Time `json:"connected_at"`
	// InboxCheckedAt is when the inbox was last read for replies.
	InboxCheckedAt        *time.Time               `json:"-"`
	SubscriptionID        *string                  `json:"-"`
	SubscriptionSecret    *crypt.Encrypted[string] `json:"-"`
	SubscriptionExpiresAt *time.Time               `json:"-"`
	User                  *User                    `json:"-" model:"belongs_to"`
	CreatedAt             time.Time                `json:"-"`
	UpdatedAt             time.Time                `json:"-"`
}

func (Mailbox) TableName() string {
	return "mailboxes"
}

// SentOnDay is how many sequence emails the mailbox sent on day, a YYYY-MM-DD date in the owner's timezone.
func (m *Mailbox) SentOnDay(day string) int {
	if m.SentOn == nil || *m.SentOn != day {
		return 0
	}

	return m.SentToday
}

type BounceKind string

const (
	PermanentBounce BounceKind = "permanent"
	TemporaryBounce BounceKind = "temporary"
)

// InboundMessage is mail a contact sent to a rep's mailbox. Mail from addresses that aren't contacts isn't kept.
type InboundMessage struct {
	ID             int64  `json:"id"`
	MailboxID      int64  `json:"mailbox_id"`
	ContactID      int64  `json:"contact_id"`
	EnrollmentID   *int64 `json:"enrollment_id"`
	GraphMessageID string `json:"-"`
	ConversationID string `json:"-"`
	Subject        string `json:"subject"`
	Preview        string `json:"preview"`
	AutoReply      bool   `json:"auto_reply" db:",default"`
	// Bounce is set on a mail server's report that a sequence email wasn't delivered. Preview then holds its reason.
	Bounce     *BounceKind `json:"bounce"`
	ReceivedAt time.Time   `json:"received_at"`
	CreatedAt  time.Time   `json:"-"`
	UpdatedAt  time.Time   `json:"-"`

	Mailbox *Mailbox `json:"-" model:"belongs_to"`
}
