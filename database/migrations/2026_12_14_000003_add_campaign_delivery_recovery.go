package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCampaignDeliveryRecovery(ctx context.Context) error {
	return schema.Alter(ctx, "campaign_recipients", func(table *schema.Blueprint) {
		table.Timestamp("work_at").Nullable()
		table.Index("campaign_id", "status", "work_at")
	})
}
