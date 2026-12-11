package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMailboxesTable(ctx context.Context) error {
	err := schema.Create(ctx, "mailboxes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("address")
		table.Text("token")
		table.String("status").Default("connected")
		table.Integer("daily_limit").Default(200)
		table.Timestamp("connected_at")
		table.Timestamps()

		table.Unique("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("microsoft_id").Nullable().Unique()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.String("microsoft_tenant_id").Nullable()
		table.String("microsoft_tenant_name").Nullable()
		table.JSON("microsoft_domains").Nullable()
		table.Timestamp("microsoft_consent_at").Nullable()
		table.ForeignID("microsoft_consent_by_id").Nullable().References("users").NullOnDelete()
	})
}
