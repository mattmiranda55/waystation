package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBroadcastDeliveryRecovery(ctx context.Context) error {
	return schema.Alter(ctx, "broadcast_recipients", func(table *schema.Blueprint) {
		table.Timestamp("work_at").Nullable()
		table.Index("broadcast_id", "status", "work_at")
	})
}
