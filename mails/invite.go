// Package mails holds the app's mailables.
package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type Invite struct {
	Organization string
	InvitedBy    string
	Role         models.Role
	URL          string
}

func (m Invite) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Join %s on Waystation", m.Organization),
		View:    "mails.invite",
		Data: map[string]any{
			"organization": m.Organization,
			"invited_by":   m.InvitedBy,
			"role":         m.Role.WithArticle(),
			"days":         int(models.InviteLifetime.Hours() / 24),
			"url":          m.URL,
		},
	}
}
