package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSendingDomainsTable(ctx context.Context) error {
	return schema.Create(ctx, "sending_domains", func(table *schema.Blueprint) {
		table.ID()
		table.String("domain").Unique()
		table.String("status")
		table.JSON("records")
		table.Timestamp("checked_at").Nullable()
		table.Timestamp("verified_at").Nullable()
		table.Timestamps()
	})
}
