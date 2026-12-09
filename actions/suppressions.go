package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// NewSuppression describes an address to suppress and where the suppression came from.
type NewSuppression struct {
	Email      string
	Reason     models.SuppressionReason
	SourceType models.SourceType
	SourceName string
	Detail     *string
	Payload    map[string]any
	User       *models.User
	Note       *string
	CampaignID *int64
}

var sourceNames = map[models.SourceType]string{
	models.DeliverySource:    "Delivery report",
	models.UnsubscribeSource: "Unsubscribe link",
	models.ImportSource:      "Import",
	models.ManualSource:      "Manual",
}

// SourceName is the label for a source that isn't an incoming webhook.
func SourceName(source models.SourceType) string {
	return sourceNames[source]
}

// Suppress adds the address to the suppression list unless it's already there, and reports whether it was added.
func Suppress(ctx context.Context, input NewSuppression) (bool, error) {
	email := models.NormalizeEmail(input.Email)
	sourceName := input.SourceName
	if sourceName == "" {
		sourceName = SourceName(input.SourceType)
	}

	now := date.Now(ctx)
	values := db.Values{
		"email":         email,
		"reason":        string(input.Reason),
		"source_type":   string(input.SourceType),
		"source_name":   sourceName,
		"detail":        input.Detail,
		"payload":       nil,
		"suppressed_at": now,
		"campaign_id":   input.CampaignID,
		"created_at":    now,
		"updated_at":    now,
	}
	if input.Payload != nil {
		values["payload"] = db.NewJSON(input.Payload)
	}

	var added bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		inserted, err := db.Table("suppressions").InsertOrIgnore(ctx, values)
		if err != nil || inserted == 0 {
			return err
		}
		added = true

		event := models.SuppressionEvent{
			Email:      email,
			Action:     models.SuppressionAdded,
			Reason:     input.Reason,
			SourceName: sourceName,
			Note:       input.Note,
			CampaignID: input.CampaignID,
			At:         now,
		}
		if input.User != nil {
			event.UserID = &input.User.ID
		}

		return model.Create(ctx, &event)
	})

	return added, err
}

// Unsuppress takes the address off the suppression list. The note is kept in its history.
func Unsuppress(ctx context.Context, suppression *models.Suppression, user *models.User, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, suppression); err != nil {
			return err
		}

		return model.Create(ctx, &models.SuppressionEvent{
			Email:      suppression.Email,
			Action:     models.SuppressionRemoved,
			Reason:     suppression.Reason,
			SourceName: SourceName(models.ManualSource),
			UserID:     &user.ID,
			Note:       &note,
			At:         date.Now(ctx),
		})
	})
}

// FindSuppression returns the suppression for an address, or nil when it isn't suppressed.
func FindSuppression(ctx context.Context, email string) (*models.Suppression, error) {
	suppression, err := model.Query[models.Suppression]().WhereEq("email", models.NormalizeEmail(email)).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &suppression, nil
}

// SetSubscription records a contact opting in to or out of one subscription type.
func SetSubscription(ctx context.Context, contactID, typeID int64, subscribed bool, source string) error {
	_, err := db.Table("contact_subscriptions").Upsert(ctx,
		[]db.Values{{
			"contact_id":           contactID,
			"subscription_type_id": typeID,
			"subscribed":           subscribed,
			"source":               source,
			"changed_at":           date.Now(ctx),
		}},
		[]string{"contact_id", "subscription_type_id"},
		[]string{"subscribed", "source", "changed_at"},
	)

	return err
}

type Subscription struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Subscribed  bool      `json:"subscribed"`
	ChangedAt   time.Time `json:"changed_at"`
}

// Subscriptions lists every subscription type with the contact's choice. Types the contact never chose count as subscribed since the contact was created.
func Subscriptions(ctx context.Context, contact *models.Contact) ([]Subscription, error) {
	return db.Select[Subscription](ctx, `
		select subscription_types.id, subscription_types.name, subscription_types.description,
			coalesce(contact_subscriptions.subscribed, true) as subscribed,
			coalesce(contact_subscriptions.changed_at, cast(? as timestamp)) as changed_at
		from subscription_types
		left join contact_subscriptions
			on contact_subscriptions.subscription_type_id = subscription_types.id
			and contact_subscriptions.contact_id = ?
		order by subscription_types.name`, contact.CreatedAt, contact.ID)
}
