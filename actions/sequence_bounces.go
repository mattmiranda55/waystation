package actions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/microsoft"
)

// RecordBounce logs a delivery report about a sequence email on the contact's timeline. When the address can't get
// mail at all, it's suppressed and the contact's enrollment ends. Reports about a rep's other mail are ignored.
func RecordBounce(ctx context.Context, mailbox *models.Mailbox, token social.Token, message microsoft.Inbound) error {
	text, err := microsoft.ReadText(ctx, token, message.ID)
	if errors.Is(err, microsoft.ErrNotFound) {
		// The rep deleted the report before it was read.
		return nil
	}
	if err != nil {
		return err
	}
	bounce, ok := message.ReadBounce(text, mailbox.Address)
	if !ok {
		return nil
	}
	sent, err := bouncedMessage(ctx, mailbox, message, bounce.Recipient)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	kind := models.TemporaryBounce
	if bounce.Permanent {
		kind = models.PermanentBounce
	}
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &models.InboundMessage{
			MailboxID:      mailbox.ID,
			ContactID:      sent.ContactID,
			EnrollmentID:   &sent.EnrollmentID,
			GraphMessageID: message.ID,
			ConversationID: message.ConversationID,
			Subject:        sent.Subject,
			Preview:        bounce.Detail,
			Bounce:         &kind,
			ReceivedAt:     message.ReceivedAt,
		}); err != nil {
			return err
		}
		if !bounce.Permanent {
			return nil
		}

		enrollment, err := model.Query[models.Enrollment]().LockForUpdate().Find(tx, sent.EnrollmentID)
		if err != nil {
			return err
		}
		if _, err := Suppress(tx, NewSuppression{
			Email: bounce.Recipient, Reason: models.HardBounce, SourceType: models.DeliverySource,
			Detail: &bounce.Detail, SequenceID: &enrollment.SequenceID,
		}); err != nil {
			return err
		}
		if sent.Contact.NormalizedEmail != bounce.Recipient {
			return nil
		}
		// The last email can bounce after the enrollment finished.
		if !slices.Contains(append([]models.EnrollmentStatus{models.EnrollmentFinished}, openStatuses...), enrollment.Status) {
			return nil
		}

		return endEnrollment(tx, &enrollment, models.EnrollmentBounced)
	})
	if db.IsUniqueViolation(err) {
		return nil
	}

	return err
}

// bouncedMessage is the sequence email the report is about: one sent from this mailbox to the address, found by its
// thread, then by the message IDs the report refers to, then by being the latest within a week.
func bouncedMessage(ctx context.Context, mailbox *models.Mailbox, message microsoft.Inbound, recipient string) (models.SequenceMessage, error) {
	sent := model.Query[models.SequenceMessage]().
		With("contact").
		WhereEq("user_id", mailbox.UserID).
		Where("sent_at", "<=", message.ReceivedAt).
		Where("sent_at", ">=", message.ReceivedAt.AddDate(0, 0, -7)).
		WhereGroup(func(q *model.Builder[models.SequenceMessage]) *model.Builder[models.SequenceMessage] {
			contacts := db.Table("contacts").Select("id").WhereEq("normalized_email", recipient)
			return q.WhereEq("recipient_email", recipient).
				OrWhereGroup(func(q *model.Builder[models.SequenceMessage]) *model.Builder[models.SequenceMessage] {
					return q.WhereIn("contact_id", contacts)
				})
		}).
		OrderByDesc("sent_at").
		OrderByDesc("id")

	if message.ConversationID != "" {
		found, err := sent.WhereEq("conversation_id", message.ConversationID).First(ctx)
		if !db.IsNotFound(err) {
			return found, err
		}
	}
	if references := message.References(); len(references) > 0 {
		found, err := sent.WhereIn("internet_message_id", references).First(ctx)
		if !db.IsNotFound(err) {
			return found, err
		}
	}

	return sent.First(ctx)
}
