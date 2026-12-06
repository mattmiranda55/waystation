package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "contacts", func(table *schema.Blueprint) {
		table.ID()
		table.String("email")
		table.String("normalized_email").Unique()
		table.String("name").Nullable()
		table.String("job_title").Nullable()
		table.ForeignID("company_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("reports_to_id").Nullable().References("contacts").NullOnDelete()
		table.ForeignID("owner_id").Nullable().References("users").NullOnDelete()
		table.String("lifecycle_stage").Default("subscriber")
		table.String("source").Nullable()
		table.JSON("custom_fields").Default("{}")
		table.Timestamps()

		table.Index("company_id")
		table.Index("owner_id")
		table.Index("lifecycle_stage")
		table.Index("updated_at")
	})
}
