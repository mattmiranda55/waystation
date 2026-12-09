package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhooksTables(ctx context.Context) error {
	err := schema.Create(ctx, "webhook_sources", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("secret")
		table.Text("sender_key").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamp("last_received_at").Nullable()
		table.Integer("events_received").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "webhook_endpoints", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("url")
		table.JSON("events")
		table.Text("secret")
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "webhook_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("webhook_endpoint_id").Constrained().CascadeOnDelete()
		table.String("event")
		table.JSON("payload")
		table.Integer("attempts").Default(0)
		table.Integer("status_code").Nullable()
		table.Text("response_body").Nullable()
		table.Integer("duration_ms").Nullable()
		table.Timestamp("next_retry_at").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamps()

		table.Index("webhook_endpoint_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ForeignID("webhook_source_id").Nullable().Constrained().NullOnDelete()
	})
}
