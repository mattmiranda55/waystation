package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("manager_id").Nullable().References("users").NullOnDelete()
		table.String("team").Nullable()
		table.Timestamp("last_active_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "invites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("invited_by_id").References("users")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamps()
	})
}
