package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSequenceRecipientEmail(ctx context.Context) error {
	return schema.Alter(ctx, "sequence_messages", func(table *schema.Blueprint) {
		table.String("recipient_email").Nullable()
	})
}
