package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLifecycleChangesTable(ctx context.Context) error {
	return schema.Create(ctx, "lifecycle_changes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.String("from_stage").Nullable()
		table.String("to_stage")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("changed_at")

		table.Index("contact_id", "changed_at")
	})
}
