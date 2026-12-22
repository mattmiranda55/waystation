package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSendClaimsToEnrollments(ctx context.Context) error {
	return schema.Alter(ctx, "enrollments", func(table *schema.Blueprint) {
		table.Timestamp("sending_since").Nullable()
		table.String("draft_message_id").Nullable()
		table.String("draft_token").Nullable()
	})
}
