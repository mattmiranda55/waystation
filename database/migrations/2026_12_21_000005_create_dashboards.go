package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDashboards(ctx context.Context) error {
	if err := schema.Create(ctx, "dashboards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.String("name")
		table.String("sharing").Length(20).Default("private")
		table.ForeignID("team_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "dashboard_widgets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("dashboard_id").Constrained().CascadeOnDelete()
		table.String("metric").Length(50)
		table.String("visualization").Length(20)
		table.String("size").Length(10)
		table.Integer("position")
	})
}
