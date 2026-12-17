package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDripCampaignsTables(ctx context.Context) error {
	err := schema.Create(ctx, "drip_campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("status")
		table.ForeignID("list_id").Nullable().Constrained().RestrictOnDelete()
		table.String("start_type")
		table.String("date_field").Nullable()
		table.String("send_time").Nullable()
		table.ForeignID("subscription_type_id").Nullable().Constrained().NullOnDelete()
		table.String("from_name").Default("")
		table.String("from_local").Default("")
		table.String("from_domain").Default("")
		table.String("reply_to").Nullable()
		table.Boolean("track_opens")
		table.Boolean("track_clicks")
		table.Boolean("locked").Default(false)
		table.Timestamp("started_at").Nullable()
		table.Timestamp("paused_at").Nullable()
		table.ForeignID("updated_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "drip_emails", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("drip_campaign_id").Constrained().CascadeOnDelete()
		table.Integer("delay_amount")
		table.String("delay_unit")
		table.Integer("delay_minutes")
		table.String("subject").Default("")
		table.String("preheader").Default("")
		table.ForeignID("template_id").Nullable().Constrained().RestrictOnDelete()
		table.JSON("condition").Nullable()
		table.String("variant_kind").Default("email")
		table.String("variant_subject").Default("")
		table.String("variant_preheader").Default("")
		table.ForeignID("variant_template_id").Nullable().References("templates").RestrictOnDelete()
		table.Timestamps()

		table.Index("drip_campaign_id", "delay_minutes")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "drip_enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("drip_campaign_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.String("status")
		table.Timestamp("started_at")
		table.Integer("cycle_year").Nullable()
		table.Integer("sent_through").Nullable()
		table.BigInteger("last_email_id").Nullable()
		table.Timestamp("next_send_at").Nullable()
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Unique("drip_campaign_id", "contact_id")
		table.Index("status", "next_send_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "drip_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("drip_campaign_id").Constrained().CascadeOnDelete()
		table.ForeignID("drip_email_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("drip_enrollment_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.String("email")
		table.String("token").Unique()
		table.String("status")
		table.String("subject")
		table.String("variant").Nullable()
		table.JSON("links")
		table.ForeignID("subscription_type_id").Nullable().Constrained().NullOnDelete()
		table.Text("detail").Nullable()
		table.Timestamp("work_at").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Boolean("machine_open").Default(false)
		table.Timestamp("clicked_at").Nullable()
		table.Integer("clicks").Default(0)
		table.Timestamp("unsubscribed_at").Nullable()
		table.Timestamp("complained_at").Nullable()

		table.Index("drip_enrollment_id")
		table.Index("drip_email_id", "status")
		table.Index("drip_campaign_id", "status")
	})
}
