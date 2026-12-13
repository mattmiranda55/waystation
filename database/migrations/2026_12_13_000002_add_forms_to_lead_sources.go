package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addFormsToLeadSources(ctx context.Context) error {
	err := schema.Alter(ctx, "lead_sources", func(table *schema.Blueprint) {
		table.String("status").Default("active")
		table.String("heading").Nullable()
		table.JSON("fields").Nullable()
		table.ForeignID("list_id").Nullable().Constrained().NullOnDelete()
		table.JSON("subscriptions").Nullable()
		table.String("lifecycle_stage").Nullable()
		table.String("after_submit").Nullable()
		table.Text("success_message").Nullable()
		table.String("redirect_url").Length(2048).Nullable()
		table.String("submit_label").Nullable()
		table.JSON("allowed_domains").Nullable()
		table.ForeignID("updated_by_id").Nullable().References("users").NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "leads", func(table *schema.Blueprint) {
		table.String("page_url").Length(2048).Nullable()
		table.String("referrer").Length(2048).Nullable()
		table.String("ip_address").Length(45).Nullable()
	})
}
