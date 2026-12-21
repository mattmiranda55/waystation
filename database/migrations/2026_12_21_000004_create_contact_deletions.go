package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactDeletions(ctx context.Context) error {
	return schema.Create(ctx, "contact_deletions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("contact_id")
		table.Timestamp("contact_created_at")
		table.Timestamp("deleted_at").Index()
	})
}
