package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createListsTables(ctx context.Context) error {
	err := schema.Create(ctx, "lists", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("kind")
		table.Text("description").Nullable()
		table.ForeignID("owner_id").References("users")
		table.JSON("rules").Nullable()
		table.Timestamp("computed_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "list_members", func(table *schema.Blueprint) {
		table.ForeignID("list_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.Timestamp("joined_at")

		table.Unique("list_id", "contact_id")
		table.Index("contact_id")
	})
	if err != nil {
		return err
	}

	// Events keep a copy of the contact's name and email so the history survives the contact being deleted.
	return schema.Create(ctx, "list_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("list_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.String("contact_name").Nullable()
		table.String("contact_email")
		table.String("action")
		table.String("via")
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("at")

		table.Index("list_id", "at")
	})
}
