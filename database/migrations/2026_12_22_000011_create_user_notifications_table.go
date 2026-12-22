package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "user_notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("title")
		table.Text("detail").Nullable()
		table.String("path")
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at")

		table.Index("user_id", "read_at")
		table.Index("created_at")
	})
}
