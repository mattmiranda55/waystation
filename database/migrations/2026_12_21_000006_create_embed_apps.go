package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmbedApps(ctx context.Context) error {
	if err := schema.Create(ctx, "embed_apps", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(100)
		table.String("app_id").Length(40).Unique()
		table.Text("secret")
		table.String("secret_hint").Length(8)
		table.JSON("origins")
		table.String("access").Length(20)
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("secret_rotated_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "embed_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("embed_app_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").CascadeOnDelete()
		table.String("token_hash").Length(64).Unique()
		table.String("session_hash").Length(64).Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamp("created_at")
	})
}
