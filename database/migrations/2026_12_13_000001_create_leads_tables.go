package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeadsTables(ctx context.Context) error {
	err := schema.Create(ctx, "lead_sources", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("kind")
		table.String("key_hash").Nullable().Unique()
		table.String("key_hint").Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("last_received_at").Nullable()
		table.Timestamp("deleted_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "routing_rules", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("position")
		table.Boolean("active").Default(true)
		table.String("match")
		table.JSON("conditions")
		table.String("method")
		table.ForeignID("team_id").Nullable().References("users").NullOnDelete()
		table.Boolean("include_manager").Default(false)
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("last_assigned_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("last_matched_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "leads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("lead_source_id").Constrained()
		table.String("status").Default("new")
		table.Boolean("existing").Default(false)
		table.String("routing")
		table.ForeignID("routing_rule_id").Nullable().Constrained().NullOnDelete()
		table.String("routing_label").Nullable()
		table.JSON("fields")
		table.String("rejection_reason").Nullable()
		table.Text("rejection_note").Nullable()
		table.Timestamp("received_at")
		table.Timestamps()

		table.Index("status", "received_at")
		table.Index("contact_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.ForeignID("lead_fallback_owner_id").Nullable().References("users").NullOnDelete()
	})
}
