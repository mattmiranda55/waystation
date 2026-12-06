package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomFieldsTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_fields", func(table *schema.Blueprint) {
		table.ID()
		table.String("entity")
		table.String("key")
		table.String("label")
		table.String("type")
		table.JSON("options").Nullable()
		table.Timestamps()

		table.Unique("entity", "key")
	})
}
