package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInboundMessagesTable(ctx context.Context) error {
	err := schema.Create(ctx, "inbound_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("mailbox_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("enrollment_id").Nullable().Constrained().NullOnDelete()
		table.String("graph_message_id")
		table.String("conversation_id")
		table.String("subject")
		table.Text("preview")
		table.Boolean("auto_reply").Default(false)
		table.Timestamp("received_at")
		table.Timestamps()

		table.Unique("mailbox_id", "graph_message_id")
		table.Index("contact_id", "received_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "mailboxes", func(table *schema.Blueprint) {
		table.Timestamp("inbox_checked_at").Nullable()
		table.String("subscription_id").Nullable().Unique()
		table.Text("subscription_secret").Nullable()
		table.Timestamp("subscription_expires_at").Nullable()
	})
}
