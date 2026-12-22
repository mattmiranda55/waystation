package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func indexContactID(table string) func(context.Context) error {
	return func(ctx context.Context) error {
		return schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.Index("contact_id")
		})
	}
}
