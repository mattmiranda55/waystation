package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompaniesTable(ctx context.Context) error {
	return schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("domain").Nullable().Unique()
		table.ForeignID("owner_id").Nullable().References("users").NullOnDelete()
		table.JSON("custom_fields").Default("{}")
		table.Timestamps()

		table.Index("owner_id")
		table.Index("updated_at")
	})
}
