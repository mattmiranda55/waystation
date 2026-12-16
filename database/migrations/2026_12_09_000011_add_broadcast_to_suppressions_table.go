package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBroadcastToSuppressionsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ForeignID("broadcast_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "suppression_events", func(table *schema.Blueprint) {
		table.ForeignID("broadcast_id").Nullable().Constrained().NullOnDelete()
	})
}
