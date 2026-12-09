package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLastActivityToContactsTable(ctx context.Context) error {
	return schema.Alter(ctx, "contacts", func(table *schema.Blueprint) {
		table.String("last_activity").Nullable()
		table.Timestamp("last_activity_at").Nullable()
		table.Index("last_activity_at")
	})
}
