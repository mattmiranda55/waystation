package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEnrollmentStepsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "sequence_steps", func(table *schema.Blueprint) {
		table.Boolean("fillable").Default(false)
		table.ForeignID("sales_template_id").Nullable().Constrained().RestrictOnDelete()
		table.Integer("template_version").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "enrollment_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("enrollment_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.ForeignID("sequence_step_id").Constrained().CascadeOnDelete()
		table.Integer("days").Default(0)
		table.ForeignID("sales_template_id").Nullable().Constrained().RestrictOnDelete()
		table.Integer("locked_version").Nullable()
		table.Timestamp("waited_at").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()

		table.Index("sequence_step_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "sequence_messages", func(table *schema.Blueprint) {
		table.ForeignID("enrollment_step_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("sales_template_id").Nullable().Constrained().NullOnDelete()
		table.Integer("template_version").Nullable()
	})
}
