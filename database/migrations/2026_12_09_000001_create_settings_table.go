package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("organization_name")
		table.String("timezone").Default("UTC")
		table.Boolean("password_sign_in").Default(true)
		table.Boolean("auto_associate_companies").Default(true)
		table.Boolean("track_opens").Default(true)
		table.Boolean("track_clicks").Default(true)
		table.Timestamps()
	})
}
