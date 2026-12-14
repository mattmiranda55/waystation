package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMarketingConsentPolicy(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.Boolean("require_opt_in").Default(true)
	})
}
