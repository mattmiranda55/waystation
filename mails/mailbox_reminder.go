package mails

import (
	"go.laravel.com/mail"
)

type MailboxReminder struct {
	Organization string
	SentBy       string
	URL          string
}

func (m MailboxReminder) Build() mail.Message {
	return mail.Message{
		Subject: "Connect your mailbox to Waystation",
		View:    "mails.mailbox-reminder",
		Data: map[string]any{
			"organization": m.Organization,
			"sent_by":      m.SentBy,
			"url":          m.URL,
		},
	}
}
