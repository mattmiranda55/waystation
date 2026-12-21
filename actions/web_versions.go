package actions

import (
	"context"
	"maps"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// WebVersion renders the email a broadcast recipient or drip delivery was sent, for reading in a browser. ok is
// false when the token matches nothing that was sent.
func WebVersion(ctx context.Context, token string) (body string, ok bool, err error) {
	location, err := InstallLocation(ctx)
	if err != nil {
		return "", false, err
	}

	recipient, err := RecipientByToken(ctx, token)
	if err == nil {
		if recipient.Broadcast.HTML == nil || recipient.SentAt == nil {
			return "", false, nil
		}
		values, err := RecipientValues(ctx, recipient.Broadcast, &recipient)
		if err != nil {
			return "", false, err
		}
		maps.Copy(values, DateValues(recipient.SentAt.In(location)))

		return Merge(*recipient.Broadcast.HTML, values, true), true, nil
	}
	if !db.IsNotFound(err) {
		return "", false, err
	}

	delivery, err := model.Query[models.DripDelivery]().With("drip_body", "contact.company").WhereEq("token", token).First(ctx)
	if db.IsNotFound(err) {
		return "", false, nil
	}
	if err != nil || delivery.DripBody == nil || delivery.SentAt == nil {
		return "", false, err
	}
	values, err := marketingValues(ctx, delivery.Contact, delivery.Email, delivery.Subject, delivery.Token)
	if err != nil {
		return "", false, err
	}
	maps.Copy(values, DateValues(delivery.SentAt.In(location)))

	return Merge(delivery.DripBody.HTML, values, true), true, nil
}

// SentDripEmail renders a drip delivery's stored body for people in Waystation. Its unsubscribe, preferences and web
// version links go nowhere, so opening them can't change the contact's subscriptions.
func SentDripEmail(ctx context.Context, delivery *models.DripDelivery) (string, error) {
	location, err := InstallLocation(ctx)
	if err != nil {
		return "", err
	}
	values, err := marketingValues(ctx, delivery.Contact, delivery.Email, delivery.Subject, delivery.Token)
	if err != nil {
		return "", err
	}
	for _, key := range []string{"unsubscribe_url", "preferences_url", "webversion_url"} {
		values[key] = "#"
	}
	maps.Copy(values, DateValues(delivery.SentAt.In(location)))

	return Merge(delivery.DripBody.HTML, values, true), nil
}
