package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// indexAnalyticsTimes records when each lead was last worked, and indexes the times reports filter on.
func indexAnalyticsTimes(ctx context.Context) error {
	err := schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.Timestamp("status_changed_at").Nullable().Index()
	})
	if err != nil {
		return err
	}
	if _, err := db.Table("leads").WhereNe("status", "new").Update(ctx, db.Values{"status_changed_at": db.Raw("updated_at")}); err != nil {
		return err
	}

	for _, index := range []struct{ table, column string }{
		{"broadcast_recipients", "sent_at"},
		{"drip_deliveries", "sent_at"},
		{"sequence_messages", "sent_at"},
		{"sequence_messages", "replied_at"},
		{"tasks", "completed_at"},
		{"contacts", "created_at"},
		{"lifecycle_changes", "changed_at"},
		{"list_events", "at"},
	} {
		if err := schema.Alter(ctx, index.table, func(table *schema.Blueprint) { table.Index(index.column) }); err != nil {
			return err
		}
	}

	return nil
}
