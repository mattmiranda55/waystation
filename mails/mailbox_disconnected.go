package mails

import (
	"go.laravel.com/mail"
)

type MailboxDisconnected struct {
	Mailbox string
	Waiting int
	URL     string
}

func (m MailboxDisconnected) Build() mail.Message {
	return mail.Message{
		Subject: "Your mailbox lost its connection to Waystation",
		View:    "mails.mailbox-disconnected",
		Data:    map[string]any{"mailbox": m.Mailbox, "waiting": m.Waiting, "url": m.URL},
	}
}
