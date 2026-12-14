package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImportRecovery(ctx context.Context) error {
	return schema.Alter(ctx, "imports", func(table *schema.Blueprint) {
		table.Integer("revision").Default(0)
		table.Timestamp("recovery_at").Nullable()
		table.Index("status", "updated_at")
	})
}
