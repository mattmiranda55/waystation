package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTables(ctx context.Context) error {
	err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "contact_tag", func(table *schema.Blueprint) {
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("contact_id", "tag_id")
		table.Index("tag_id")
	})
}
