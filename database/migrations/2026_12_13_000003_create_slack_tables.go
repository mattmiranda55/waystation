package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSlackTables(ctx context.Context) error {
	err := schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.JSON("slack_actions").Default(`["claim_lead","assign_lead","complete_task"]`)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "slack_rules", func(table *schema.Blueprint) {
		table.ID()
		table.String("event")
		table.String("channel_id")
		table.String("channel_name")
		table.Boolean("active").Default(true)
		table.Timestamp("last_posted_at").Nullable()
		table.Timestamps()
		table.Unique("event", "channel_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "slack_users", func(table *schema.Blueprint) {
		table.ID()
		table.String("slack_id").Unique()
		table.String("name")
		table.String("handle")
		table.String("email").Nullable()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.Timestamp("overdue_posted_at").Nullable()
	})
}
