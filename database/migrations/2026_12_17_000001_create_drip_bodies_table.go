package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDripBodiesTable(ctx context.Context) error {
	err := schema.Create(ctx, "drip_bodies", func(table *schema.Blueprint) {
		table.ID()
		table.String("hash").Unique()
		table.Text("html")
		table.Text("text")
		table.Timestamp("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "drip_deliveries", func(table *schema.Blueprint) {
		table.ForeignID("drip_body_id").Nullable().Constrained().RestrictOnDelete()
	})
}
