package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSendCountToMailboxes(ctx context.Context) error {
	return schema.Alter(ctx, "mailboxes", func(table *schema.Blueprint) {
		table.String("sent_on").Length(10).Nullable()
		table.Integer("sent_today").Default(0)
	})
}
