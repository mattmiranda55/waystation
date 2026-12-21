package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTrackingToSequences(ctx context.Context) error {
	err := schema.Alter(ctx, "sequences", func(table *schema.Blueprint) {
		table.Boolean("track_opens").Default(false)
		table.Boolean("track_clicks").Default(false)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "sequence_messages", func(table *schema.Blueprint) {
		table.JSON("links").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Boolean("machine_open").Default(false)
		table.Timestamp("clicked_at").Nullable()
		table.Integer("clicks").Default(0)
	})
}
