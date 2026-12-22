package actions

import (
	"context"
	"html"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const preferenceCenter = "Preference center"

// RecipientByToken finds the broadcast recipient a tracking, unsubscribe or preferences link belongs to.
func RecipientByToken(ctx context.Context, token string) (models.BroadcastRecipient, error) {
	return model.Query[models.BroadcastRecipient]().
		With("broadcast", "contact.company").
		WhereEq("token", token).
		First(ctx)
}

// Reader is whoever a preferences or unsubscribe link was sent to: a broadcast recipient, a drip delivery, or the
// contact a sequence emailed.
type Reader struct {
	Token     string
	Email     string
	Contact   *models.Contact
	Recipient *models.BroadcastRecipient
	Delivery  *models.DripDelivery
	Message   *models.SequenceMessage
}

func preferenceContact(contact *models.Contact, email string) *models.Contact {
	if contact == nil || contact.NormalizedEmail != models.NormalizeEmail(email) {
		return nil
	}
	return contact
}

func ReaderByToken(ctx context.Context, token string) (Reader, error) {
	recipient, err := RecipientByToken(ctx, token)
	if err == nil {
		contact := preferenceContact(recipient.Contact, recipient.Email)
		return Reader{Token: token, Email: recipient.Email, Contact: contact, Recipient: &recipient}, nil
	}
	if !db.IsNotFound(err) {
		return Reader{}, err
	}

	delivery, err := DeliveryByToken(ctx, token)
	if err == nil {
		contact := preferenceContact(delivery.Contact, delivery.Email)
		return Reader{Token: token, Email: delivery.Email, Contact: contact, Delivery: &delivery}, nil
	}
	if !db.IsNotFound(err) {
		return Reader{}, err
	}

	message, err := model.Query[models.SequenceMessage]().With("contact", "enrollment").
		WhereEq("token", token).WhereNotNull("recipient_email").First(ctx)
	if err != nil {
		return Reader{}, err
	}

	email := *message.RecipientEmail
	return Reader{Token: token, Email: email, Contact: preferenceContact(message.Contact, email), Message: &message}, nil
}

var machineAgents = regexp.MustCompile(`(?i)bot|crawler|spider|barracuda|mimecast|proofpoint|symantec|forcepoint|python|curl|wget`)

// RecordOpen counts an open. Opens from mail scanners, or within seconds of sending, are marked as machine opens.
func RecordOpen(ctx context.Context, recipient *models.BroadcastRecipient, userAgent string) error {
	now := date.Now(ctx)
	machine := userAgent == "" || machineAgents.MatchString(userAgent) ||
		(recipient.SentAt != nil && now.Sub(*recipient.SentAt) < 10*time.Second)

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.BroadcastRecipient]().LockForUpdate().Find(ctx, recipient.ID)
		if err != nil {
			return err
		}
		values := db.Values{}
		if current.OpenedAt == nil {
			values["opened_at"] = now
			values["machine_open"] = machine
			if err := adjustBroadcastTotals(ctx, recipient.BroadcastID, 1, 0, 0); err != nil {
				return err
			}
		} else if current.MachineOpen && !machine {
			values["machine_open"] = false
		}
		if len(values) > 0 {
			if err := model.Update(ctx, &current, values); err != nil {
				return err
			}
		}

		return model.Create(ctx, &models.BroadcastEvent{
			BroadcastID: recipient.BroadcastID, BroadcastRecipientID: recipient.ID, Type: "open", Machine: machine, At: now,
		})
	})
}

// RecordClick counts a click on the broadcast's link at position (from 1) and returns where it goes.
// A click is also a human open. ok is false when there's no such link.
func RecordClick(ctx context.Context, recipient *models.BroadcastRecipient, position int) (target string, ok bool, err error) {
	links := BroadcastLinks(*recipient.Broadcast.HTML)
	if position < 1 || position > len(links) {
		return "", false, nil
	}
	values, err := RecipientValues(ctx, recipient.Broadcast, recipient)
	if err != nil {
		return "", false, err
	}
	target = Merge(html.UnescapeString(links[position-1]), values, false)
	if !strings.HasPrefix(target, "https://") && !strings.HasPrefix(target, "http://") {
		return "", false, nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.BroadcastRecipient]().LockForUpdate().Find(ctx, recipient.ID)
		if err != nil {
			return err
		}
		values := db.Values{"clicks": current.Clicks + 1, "machine_open": false}
		opened, clicked := 0, 0
		if current.ClickedAt == nil {
			values["clicked_at"] = now
			clicked = 1
		}
		if current.OpenedAt == nil {
			values["opened_at"] = now
			opened = 1
		}
		if err := adjustBroadcastTotals(ctx, recipient.BroadcastID, opened, clicked, 0); err != nil {
			return err
		}

		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}

		return model.Create(ctx, &models.BroadcastEvent{
			BroadcastID: recipient.BroadcastID, BroadcastRecipientID: recipient.ID, Type: "click", URL: &target, At: now,
		})
	})

	return target, err == nil, err
}

// OptOutOfBroadcastType opts the recipient out of the broadcast's subscription type, as one-click List-Unsubscribe asks.
func OptOutOfBroadcastType(ctx context.Context, recipient *models.BroadcastRecipient) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if recipient.ContactID != nil && recipient.Broadcast.SubscriptionTypeID != nil {
			contact, err := model.Query[models.Contact]().LockForUpdate().Find(ctx, *recipient.ContactID)
			if err != nil {
				return err
			}
			if preferenceContact(&contact, recipient.Email) != nil {
				if err := SetSubscription(ctx, contact.ID, *recipient.Broadcast.SubscriptionTypeID, false, "Unsubscribe link"); err != nil {
					return err
				}
			}
		}
		if recipient.UnsubscribedAt != nil {
			return nil
		}

		return model.Update(ctx, recipient, db.Values{"unsubscribed_at": date.Now(ctx)})
	})
}

// SetPreferences saves the contact's choice for each subscription type they can see.
func SetPreferences(ctx context.Context, reader Reader, choices map[int64]bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		contact, err := model.Query[models.Contact]().LockForUpdate().Find(ctx, reader.Contact.ID)
		if err != nil {
			return err
		}
		if preferenceContact(&contact, reader.Email) == nil {
			return Invalid("subscriptions", "The contact’s email address changed. Reload this page.")
		}
		for typeID, subscribed := range choices {
			if err := SetSubscription(ctx, contact.ID, typeID, subscribed, preferenceCenter); err != nil {
				return err
			}
		}

		return nil
	})
}

// UnsubscribeFromAll suppresses the reader's address, so no broadcast or sequence email reaches it.
func UnsubscribeFromAll(ctx context.Context, reader Reader) error {
	suppression := NewSuppression{
		Email:      reader.Email,
		Reason:     models.Unsubscribed,
		SourceType: models.UnsubscribeSource,
		Detail:     new("Unsubscribed from all email"),
	}
	switch {
	case reader.Recipient != nil:
		suppression.BroadcastID = &reader.Recipient.BroadcastID
	case reader.Delivery != nil:
		suppression.DripCampaignID = &reader.Delivery.DripCampaignID
	case reader.Message != nil && reader.Message.Enrollment != nil:
		suppression.SequenceID = &reader.Message.Enrollment.SequenceID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Suppress(ctx, suppression); err != nil {
			return err
		}
		if reader.Delivery != nil && reader.Delivery.UnsubscribedAt == nil {
			return model.Update(ctx, reader.Delivery, db.Values{"unsubscribed_at": date.Now(ctx)})
		}
		if reader.Recipient == nil || reader.Recipient.UnsubscribedAt != nil {
			return nil
		}

		return model.Update(ctx, reader.Recipient, db.Values{"unsubscribed_at": date.Now(ctx)})
	})
}

// Resubscribe lifts a suppression the contact made themselves. Bounces, complaints and manual suppressions stay.
func Resubscribe(ctx context.Context, email string) error {
	suppression, err := FindSuppression(ctx, email)
	if err != nil || suppression == nil || suppression.Reason != models.Unsubscribed {
		return err
	}

	return removeSuppression(ctx, suppression, models.SuppressionEvent{
		SourceName: preferenceCenter,
		Note:       new("Subscribed again from the preference center."),
	})
}
