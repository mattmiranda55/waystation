package models

import "time"

type NotificationKind string

const (
	LeadNotice    NotificationKind = "lead"
	ReplyNotice   NotificationKind = "reply"
	MailboxNotice NotificationKind = "mailbox"
	ImportNotice  NotificationKind = "import"
)

// Notification is one entry behind the bell in the sidebar. Path is the page it opens.
type Notification struct {
	ID        int64            `json:"id"`
	UserID    int64            `json:"-"`
	Kind      NotificationKind `json:"kind"`
	Title     string           `json:"title"`
	Detail    *string          `json:"detail"`
	Path      string           `json:"-"`
	ReadAt    *time.Time       `json:"read_at"`
	CreatedAt time.Time        `json:"created_at"`
}

func (Notification) TableName() string {
	return "user_notifications"
}
