package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Stored totals let the broadcast list sort by open and click rate with the query builder on every database.
func addTotalsToBroadcastsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "broadcasts", func(table *schema.Blueprint) {
		table.Integer("recipients_count").Default(0)
		table.Integer("opened_count").Default(0)
		table.Integer("clicked_count").Default(0)
		table.Double("open_rate").Nullable()
		table.Double("click_rate").Nullable()
		table.Timestamp("sort_at").Nullable()
		table.Index("sort_at")
	})
	if err != nil {
		return err
	}

	type broadcast struct {
		ID          int64      `db:"id"`
		StartedAt   *time.Time `db:"started_at"`
		ScheduledAt *time.Time `db:"scheduled_at"`
		UpdatedAt   time.Time  `db:"updated_at"`
	}
	for rows, err := range db.Table("broadcasts").Select("id", "started_at", "scheduled_at", "updated_at").ChunkByID[broadcast](ctx, 100, "id") {
		if err != nil {
			return err
		}
		for _, row := range rows {
			recipients := db.Table("broadcast_recipients").WhereEq("broadcast_id", row.ID)
			total, err := recipients.Count(ctx)
			if err != nil {
				return err
			}
			opened, err := db.Table("broadcast_recipients").WhereEq("broadcast_id", row.ID).WhereNotNull("opened_at").Count(ctx)
			if err != nil {
				return err
			}
			clicked, err := db.Table("broadcast_recipients").WhereEq("broadcast_id", row.ID).WhereNotNull("clicked_at").Count(ctx)
			if err != nil {
				return err
			}
			sortAt := row.UpdatedAt
			if row.ScheduledAt != nil {
				sortAt = *row.ScheduledAt
			}
			if row.StartedAt != nil {
				sortAt = *row.StartedAt
			}
			values := db.Values{"recipients_count": total, "opened_count": opened, "clicked_count": clicked, "sort_at": sortAt}
			if total > 0 {
				values["open_rate"] = float64(opened) / float64(total)
				values["click_rate"] = float64(clicked) / float64(total)
			}
			if _, err := db.Table("broadcasts").WhereEq("id", row.ID).Update(ctx, values); err != nil {
				return err
			}
		}
	}

	return nil
}
