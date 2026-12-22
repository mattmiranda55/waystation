package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBounceToInboundMessages(ctx context.Context) error {
	return schema.Alter(ctx, "inbound_messages", func(table *schema.Blueprint) {
		table.String("bounce").Nullable()
	})
}
