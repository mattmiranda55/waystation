package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSequenceMessagesTable(ctx context.Context) error {
	err := schema.Create(ctx, "sequence_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("enrollment_id").Constrained().CascadeOnDelete()
		table.ForeignID("sequence_step_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("token").Length(64).Unique()
		table.String("graph_message_id")
		table.String("conversation_id")
		table.String("internet_message_id")
		table.String("subject")
		table.Timestamp("sent_at")
		table.Timestamp("replied_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "sent_at")
		table.Index("conversation_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "enrollments", func(table *schema.Blueprint) {
		table.String("thread_message_id").Nullable()
		table.ForeignID("thread_user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("task_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.ForeignID("enrollment_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("sequence_step_id").Nullable().Constrained().NullOnDelete()
	})
}
