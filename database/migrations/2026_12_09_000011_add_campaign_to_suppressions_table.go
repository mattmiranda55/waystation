package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCampaignToSuppressionsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ForeignID("campaign_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "suppression_events", func(table *schema.Blueprint) {
		table.ForeignID("campaign_id").Nullable().Constrained().NullOnDelete()
	})
}
