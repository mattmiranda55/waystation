package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionsAndSuppressionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "subscription_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// Contacts are subscribed to every type until they opt out, so a row records a choice the contact made.
	err = schema.Create(ctx, "contact_subscriptions", func(table *schema.Blueprint) {
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.ForeignID("subscription_type_id").Constrained().CascadeOnDelete()
		table.Boolean("subscribed")
		table.String("source")
		table.Timestamp("changed_at")

		table.Unique("contact_id", "subscription_type_id")
		table.Index("subscription_type_id", "subscribed")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.String("reason")
		table.String("source_type")
		table.String("source_name")
		table.Text("detail").Nullable()
		table.JSON("payload").Nullable()
		table.Timestamp("suppressed_at")
		table.Timestamps()

		table.Index("suppressed_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "suppression_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("email")
		table.String("action")
		table.String("reason")
		table.String("source_name")
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Text("note").Nullable()
		table.Integer("webhooks_sent").Default(0)
		table.Timestamp("at")

		table.Index("email", "at")
	})
}
