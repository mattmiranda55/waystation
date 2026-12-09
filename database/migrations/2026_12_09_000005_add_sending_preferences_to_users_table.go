package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSendingPreferencesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("signature").Default("")
		table.JSON("business_days").Default(`["Mon","Tue","Wed","Thu","Fri"]`)
		table.String("business_start").Default("09:00")
		table.String("business_end").Default("17:00")
	})
}
