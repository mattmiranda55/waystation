package actions

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// NewSuppression describes an address to suppress and where the suppression came from.
type NewSuppression struct {
	Email          string
	Reason         models.SuppressionReason
	SourceType     models.SourceType
	SourceName     string
	Detail         *string
	Payload        map[string]any
	User           *models.User
	Note           *string
	BroadcastID    *int64
	DripCampaignID *int64
	SequenceID     *int64
	// WebhookSourceID is set for suppressions reported by an incoming webhook source.
	WebhookSourceID *int64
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
	_, domain, _ := strings.Cut(email, "@")
	values := db.Values{
		"email":             email,
		"domain":            domain,
		"reason":            string(input.Reason),
		"source_type":       string(input.SourceType),
		"source_name":       sourceName,
		"detail":            input.Detail,
		"payload":           nil,
		"suppressed_at":     now,
		"broadcast_id":      input.BroadcastID,
		"drip_campaign_id":  input.DripCampaignID,
		"sequence_id":       input.SequenceID,
		"webhook_source_id": input.WebhookSourceID,
		"created_at":        now,
		"updated_at":        now,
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
			Email:          email,
			Action:         models.SuppressionAdded,
			Reason:         input.Reason,
			SourceName:     sourceName,
			Note:           input.Note,
			BroadcastID:    input.BroadcastID,
			DripCampaignID: input.DripCampaignID,
			SequenceID:     input.SequenceID,
			At:             now,
		}
		if input.User != nil {
			event.UserID = &input.User.ID
		}

		data := map[string]any{
			"email":       email,
			"reason":      input.Reason,
			"source":      input.SourceType,
			"source_name": sourceName,
			"detail":      input.Detail,
		}
		if event.WebhooksSent, err = queueSuppressionWebhooks(ctx, models.SuppressionAddedEvent, data); err != nil {
			return err
		}
		id, err := db.Table("suppressions").WhereEq("email", email).Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		if err := NotifySlack(ctx, models.SlackSuppressionAdded, id, ""); err != nil {
			return err
		}

		return model.Create(ctx, &event)
	})

	return added, err
}

// Unsuppress takes the address off the suppression list. The note is kept in its history.
func Unsuppress(ctx context.Context, suppression *models.Suppression, user *models.User, note string) error {
	return removeSuppression(ctx, suppression, models.SuppressionEvent{
		SourceName: SourceName(models.ManualSource),
		UserID:     &user.ID,
		Note:       &note,
	})
}

// removeSuppression deletes the suppression, records the removal in its history and tells outgoing webhooks.
func removeSuppression(ctx context.Context, suppression *models.Suppression, event models.SuppressionEvent) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, suppression); err != nil {
			return err
		}

		sent, err := queueSuppressionWebhooks(ctx, models.SuppressionRemovedEvent, map[string]any{
			"email":       suppression.Email,
			"reason":      suppression.Reason,
			"source_name": event.SourceName,
			"note":        event.Note,
		})
		if err != nil {
			return err
		}

		event.Email = suppression.Email
		event.Action = models.SuppressionRemoved
		event.Reason = suppression.Reason
		event.WebhooksSent = sent
		event.At = date.Now(ctx)

		return model.Create(ctx, &event)
	})
}

// queueSuppressionWebhooks adds the contact with that address, if there is one, and queues the event.
func queueSuppressionWebhooks(ctx context.Context, event string, data map[string]any) (int, error) {
	contactID, err := model.Query[models.Contact]().WhereEq("normalized_email", data["email"]).Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	data["contact_id"] = nil
	if len(contactID) > 0 {
		data["contact_id"] = contactID[0]
	}

	return QueueWebhooks(ctx, event, data)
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

// SuppressedContacts says which of the contacts have an address on the suppression list.
func SuppressedContacts(ctx context.Context, contacts []models.Contact) (map[int64]bool, error) {
	emails := make([]string, len(contacts))
	for i, contact := range contacts {
		emails[i] = contact.NormalizedEmail
	}
	found, err := db.Table("suppressions").WhereIn("email", emails).Pluck[string](ctx, "email")
	if err != nil {
		return nil, err
	}

	suppressed := map[int64]bool{}
	for _, contact := range contacts {
		suppressed[contact.ID] = slices.Contains(found, contact.NormalizedEmail)
	}

	return suppressed, nil
}

// SetSubscription records a contact opting in to or out of one subscription type, and tells outgoing webhooks when it changes.
func SetSubscription(ctx context.Context, contactID, typeID int64, subscribed bool, source string) error {
	current, err := db.Table("contact_subscriptions").
		WhereEq("contact_id", contactID).
		WhereEq("subscription_type_id", typeID).
		Pluck[bool](ctx, "subscribed")
	if err != nil {
		return err
	}
	if len(current) > 0 && current[0] == subscribed {
		return nil
	}

	contact, err := model.Find[models.Contact](ctx, contactID)
	if err != nil {
		return err
	}
	subscriptionType, err := model.Find[models.SubscriptionType](ctx, typeID)
	if err != nil {
		return err
	}
	status := "unsubscribed"
	if subscribed {
		status = "subscribed"
	}
	if _, err := QueueWebhooks(ctx, models.SubscriptionChanged, map[string]any{
		"email":             contact.Email,
		"contact_id":        contact.ID,
		"subscription_type": map[string]any{"id": subscriptionType.ID, "name": subscriptionType.Name},
		"status":            status,
		"source":            source,
	}); err != nil {
		return err
	}

	_, err = db.Table("contact_subscriptions").Upsert(ctx,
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
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Subscribed  bool       `json:"subscribed"`
	ChangedAt   *time.Time `json:"changed_at"`
}

// ChangedAt stays nil when the switch reflects install policy instead of a recorded choice.
func Subscriptions(ctx context.Context, contact *models.Contact) ([]Subscription, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil {
		return nil, err
	}
	types, err := model.Query[models.SubscriptionType]().OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	type choice struct {
		SubscriptionTypeID int64     `db:"subscription_type_id"`
		Subscribed         bool      `db:"subscribed"`
		ChangedAt          time.Time `db:"changed_at"`
	}
	choices, err := db.Table("contact_subscriptions").
		Select("subscription_type_id", "subscribed", "changed_at").
		WhereEq("contact_id", contact.ID).
		Get[choice](ctx)
	if err != nil {
		return nil, err
	}

	subscriptions := make([]Subscription, len(types))
	for i, subscriptionType := range types {
		subscriptions[i] = Subscription{ID: subscriptionType.ID, Name: subscriptionType.Name, Description: subscriptionType.Description, Subscribed: !settings.RequireOptIn}
		for _, choice := range choices {
			if choice.SubscriptionTypeID == subscriptionType.ID {
				subscriptions[i].Subscribed, subscriptions[i].ChangedAt = choice.Subscribed, &choice.ChangedAt
			}
		}
	}

	return subscriptions, nil
}
