package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSequencesTables(ctx context.Context) error {
	err := schema.Create(ctx, "sequences", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("status").Default("draft")
		table.ForeignID("owner_id").References("users")
		table.Boolean("stop_on_reply").Default(true)
		table.Boolean("unenroll_company_on_reply").Default(false)
		table.Boolean("include_unsubscribe_link").Default(false)
		table.Integer("enrolled_count").Default(0)
		table.Integer("active_count").Default(0)
		table.Integer("replied_count").Default(0)
		table.Integer("bounced_count").Default(0)
		table.Integer("finished_count").Default(0)
		table.Integer("emailed_count").Default(0)
		table.Double("reply_rate").Nullable()
		table.Timestamps()

		table.Index("status")
		table.Index("updated_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "sequence_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sequence_id").Constrained().CascadeOnDelete()
		table.Integer("position")
		table.String("type")
		table.String("subject").Default("")
		table.Text("body").Nullable()
		table.Boolean("same_thread").Default(false)
		table.Integer("days").Default(0)
		table.String("task_type").Default("todo")
		table.String("title").Default("")
		table.Text("note").Nullable()
		table.Timestamps()

		table.Index("sequence_id", "position")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sequence_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("enrolled_by_id").Nullable().References("users").NullOnDelete()
		table.String("status").Default("active")
		table.Integer("next_position").Default(0)
		table.Integer("steps_done").Default(0)
		table.Timestamp("next_step_at").Nullable()
		table.Text("note").Nullable()
		table.Timestamp("replied_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()

		table.Index("sequence_id", "status")
		table.Index("contact_id", "status")
		table.Index("status", "next_step_at")
	})
}
