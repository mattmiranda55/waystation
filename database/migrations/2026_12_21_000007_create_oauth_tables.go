package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOAuthTables(ctx context.Context) error {
	if err := schema.Create(ctx, "oauth_clients", func(table *schema.Blueprint) {
		table.ID()
		table.String("client_id").Length(500).Unique()
		table.String("name").Length(200)
		table.JSON("redirect_uris")
		table.Boolean("metadata_document").Default(false)
		table.Timestamp("fetched_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "oauth_grants", func(table *schema.Blueprint) {
		table.ID()
		table.String("request_id").Length(64).Unique()
		table.ForeignID("oauth_client_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.JSON("scopes")
		table.Timestamp("expires_at").Index()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "oauth_secrets", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind").Length(20)
		table.String("signature").Length(64)
		table.String("request_id").Length(64).Index()
		table.ForeignID("oauth_client_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.JSON("requested_scopes")
		table.JSON("granted_scopes")
		table.JSON("audience")
		table.JSON("form")
		table.Boolean("active").Default(true)
		table.Timestamp("requested_at")
		table.Timestamp("expires_at").Index()
		table.Timestamp("created_at")
		table.Unique("kind", "signature")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ForeignID("oauth_grant_id").Nullable().Constrained().CascadeOnDelete()
	})
}
