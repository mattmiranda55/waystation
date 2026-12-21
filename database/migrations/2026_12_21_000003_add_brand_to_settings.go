package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBrandToSettings(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.String("brand_color").Length(7).Nullable()
		table.String("brand_logo").Nullable()
		table.String("brand_logo_dark").Nullable()
	})
}
