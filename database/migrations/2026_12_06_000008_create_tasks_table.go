package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("assignee_id").References("users").CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().CascadeOnDelete()
		table.String("type").Default("todo")
		table.String("title")
		table.Text("note").Nullable()
		table.Timestamp("due_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("assignee_id", "completed_at")
		table.Index("contact_id")
		table.Index("updated_at")
	})
}
