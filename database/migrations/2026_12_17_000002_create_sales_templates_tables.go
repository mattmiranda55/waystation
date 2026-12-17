package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSalesTemplatesTables(ctx context.Context) error {
	err := schema.Create(ctx, "sales_templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").RestrictOnDelete()
		table.String("name")
		table.Boolean("shared").Default(false)
		table.Timestamp("shared_at").Nullable()
		table.Text("draft_subject")
		table.Text("draft_body")
		table.JSON("rules").Nullable()
		table.ForeignID("copied_from_id").Nullable().References("sales_templates").NullOnDelete()
		table.Timestamps()

		table.Index("shared")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "sales_template_versions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sales_template_id").Constrained().CascadeOnDelete()
		table.Integer("number")
		table.Text("subject")
		table.Text("body")
		table.ForeignID("published_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")

		table.Unique("sales_template_id", "number")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "sales_template_tag", func(table *schema.Blueprint) {
		table.ForeignID("sales_template_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("sales_template_id", "tag_id")
		table.Index("tag_id")
	})
}
