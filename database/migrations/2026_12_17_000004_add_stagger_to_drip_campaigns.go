package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStaggerToDripCampaigns(ctx context.Context) error {
	err := schema.Alter(ctx, "drip_campaigns", func(table *schema.Blueprint) {
		table.Integer("stagger_groups").Default(1)
		table.Integer("stagger_days").Default(7)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "drip_enrollments", func(table *schema.Blueprint) {
		table.Integer("stagger_group").Nullable()

		table.Index("drip_campaign_id", "stagger_group")
	})
}
