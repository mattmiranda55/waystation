package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBroadcastsTables(ctx context.Context) error {
	err := schema.Create(ctx, "broadcasts", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("status")
		table.String("from_name").Default("")
		table.String("from_local").Default("")
		table.String("from_domain").Default("")
		table.String("reply_to").Nullable()
		table.String("subject").Default("")
		table.String("preheader").Default("")
		table.ForeignID("list_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("subscription_type_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("template_id").Nullable().Constrained().RestrictOnDelete()
		table.Boolean("track_opens")
		table.Boolean("track_clicks")
		table.Text("html").Nullable()
		table.Text("text").Nullable()
		table.Integer("skipped_count").Default(0)
		table.Timestamp("scheduled_at").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamp("last_test_sent_at").Nullable()
		table.ForeignID("sent_by_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "scheduled_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "broadcast_recipients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("broadcast_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.String("email")
		table.String("token").Unique()
		table.String("status")
		table.String("message_id").Nullable().Unique()
		table.Text("detail").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Boolean("machine_open").Default(false)
		table.Timestamp("clicked_at").Nullable()
		table.Integer("clicks").Default(0)
		table.Timestamp("unsubscribed_at").Nullable()
		table.Timestamp("complained_at").Nullable()

		table.Unique("broadcast_id", "email")
		table.Index("broadcast_id", "status")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "broadcast_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("broadcast_id").Constrained().CascadeOnDelete()
		table.ForeignID("broadcast_recipient_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.Text("url").Nullable()
		table.Boolean("machine").Default(false)
		table.Timestamp("at")

		table.Index("broadcast_id", "type", "at")
	})
}
