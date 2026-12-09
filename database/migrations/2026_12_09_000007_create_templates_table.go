package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTemplatesTable(ctx context.Context) error {
	err := schema.Create(ctx, "templates", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("subject").Default("")
		table.Text("html").Default("")
		table.Text("text").Default("")
		table.ForeignID("updated_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.JSON("test_recipients").Nullable()
	})
}
