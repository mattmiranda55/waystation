package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDripCampaignToSuppressionsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ForeignID("drip_campaign_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "suppression_events", func(table *schema.Blueprint) {
		table.ForeignID("drip_campaign_id").Nullable().Constrained().NullOnDelete()
	})
}
