package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Text("body")
		table.Timestamps()

		table.Index("contact_id", "created_at")
	})
}
