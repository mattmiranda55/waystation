package actions

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/models"
	"app/support/microsoft"
)

// MailboxToken returns a usable Graph token for the mailbox, saving it when it was refreshed.
// When Microsoft refuses the refresh, the mailbox is marked disconnected and ErrReconnect comes back.
func MailboxToken(ctx context.Context, mailbox *models.Mailbox) (social.Token, error) {
	token, refreshed, err := microsoft.Fresh(ctx, mailbox.Token.Value)
	if errors.Is(err, microsoft.ErrReconnect) {
		return token, errors.Join(MarkDisconnected(ctx, mailbox), err)
	}
	if err != nil || !refreshed {
		return token, err
	}

	return token, model.Update(ctx, mailbox, db.Values{"token": token})
}

// CheckInboxes queues a reply check for every connected mailbox.
func CheckInboxes(ctx context.Context) error {
	ids, err := db.Table("mailboxes").WhereEq("status", models.MailboxConnected).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, CheckInbox{MailboxID: id}); err != nil {
			return err
		}
	}

	return nil
}

// CheckInbox reads the mail that reached a rep's mailbox since the last check and records what came from contacts.
type CheckInbox struct {
	MailboxID int64
}

func (j CheckInbox) Handle(ctx context.Context) error {
	mailbox, err := model.Find[models.Mailbox](ctx, j.MailboxID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if mailbox.Status != models.MailboxConnected {
		return nil
	}

	token, err := MailboxToken(ctx, &mailbox)
	if errors.Is(err, microsoft.ErrReconnect) {
		return nil
	}
	if err != nil {
		return err
	}

	started := date.Now(ctx)
	since := mailbox.ConnectedAt
	if mailbox.InboxCheckedAt != nil {
		// The overlap catches mail Graph indexed late. The unique index drops anything seen twice.
		since = mailbox.InboxCheckedAt.Add(-5 * time.Minute)
	}
	messages, err := microsoft.Received(ctx, token, since)
	if errors.Is(err, microsoft.ErrReconnect) {
		return MarkDisconnected(ctx, &mailbox)
	}
	if err != nil {
		return err
	}
	for _, message := range messages {
		if message.DeliveryReport() {
			if err := RecordBounce(ctx, &mailbox, token, message); err != nil {
				return err
			}
			continue
		}
		if err := RecordInbound(ctx, &mailbox, message); err != nil {
			return err
		}
	}

	return model.Update(ctx, &mailbox, db.Values{"inbox_checked_at": started})
}

// RecordInbound logs mail from a contact on their timeline. A real reply also counts against the contact's open enrollment.
func RecordInbound(ctx context.Context, mailbox *models.Mailbox, message microsoft.Inbound) error {
	sender := message.Sender()
	if sender == "" || sender == strings.ToLower(mailbox.Address) {
		return nil
	}
	contact, err := inboundContact(ctx, mailbox, message)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
		inbound := models.InboundMessage{
			MailboxID:      mailbox.ID,
			ContactID:      contact.ID,
			GraphMessageID: message.ID,
			ConversationID: message.ConversationID,
			Subject:        message.Subject,
			Preview:        message.BodyPreview,
			AutoReply:      message.AutoReply(),
			ReceivedAt:     message.ReceivedAt,
		}
		enrollment, messageID, err := replyEnrollment(tx, mailbox, &contact, message)
		if err != nil {
			return err
		}
		if enrollment != nil {
			inbound.EnrollmentID = &enrollment.ID
		}
		if err := model.Create(tx, &inbound); err != nil {
			return err
		}
		activity := "Emailed " + mailbox.Address
		if inbound.AutoReply {
			activity = "Sent an automatic reply"
		}
		if err := TouchActivity(tx, contact.ID, activity, message.ReceivedAt); err != nil {
			return err
		}
		if enrollment == nil {
			return nil
		}

		if err := markReplied(tx, enrollment, &contact, messageID, message.ReceivedAt); err != nil {
			return err
		}

		err = Notify(tx, mailbox.UserID, models.ReplyNotice, contact.DisplayName()+" replied to your sequence email", inbound.Preview, fmt.Sprintf("/contacts/%d", contact.ID))
		if err != nil {
			return err
		}

		return NotifySlack(tx, models.SlackReplyReceived, enrollment.ID, inbound.Preview)
	})
	if db.IsUniqueViolation(err) {
		return nil
	}

	return err
}

// inboundContact is the contact who sent the message, or the contact a sequence thread it answers was sent to.
func inboundContact(ctx context.Context, mailbox *models.Mailbox, message microsoft.Inbound) (models.Contact, error) {
	contact, err := model.Query[models.Contact]().WhereEq("normalized_email", message.Sender()).First(ctx)
	if !db.IsNotFound(err) || message.ConversationID == "" {
		return contact, err
	}

	id, err := db.Table("sequence_messages").
		WhereEq("conversation_id", message.ConversationID).
		WhereEq("user_id", mailbox.UserID).
		OrderByDesc("id").
		Value[int64](ctx, "contact_id")
	if err != nil {
		return models.Contact{}, err
	}

	return model.Find[models.Contact](ctx, id)
}

func replyEnrollment(ctx context.Context, mailbox *models.Mailbox, contact *models.Contact, message microsoft.Inbound) (*models.Enrollment, int64, error) {
	if message.AutoReply() {
		return nil, 0, nil
	}
	sent, err := replyTarget(ctx, mailbox, contact, message)
	if db.IsNotFound(err) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	enrollment, err := model.Query[models.Enrollment]().With("sequence").
		WhereEq("id", sent.EnrollmentID).
		WhereEq("contact_id", contact.ID).
		// The last email finishes the enrollment, so its replies come after that.
		WhereIn("status", append([]models.EnrollmentStatus{models.EnrollmentFinished}, openStatuses...)).
		LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}

	return &enrollment, sent.ID, nil
}

func replyTarget(ctx context.Context, mailbox *models.Mailbox, contact *models.Contact, message microsoft.Inbound) (models.SequenceMessage, error) {
	sent := func() *model.Builder[models.SequenceMessage] {
		return model.Query[models.SequenceMessage]().
			WhereEq("contact_id", contact.ID).
			WhereEq("user_id", mailbox.UserID).
			Where("sent_at", "<=", message.ReceivedAt).
			OrderByDesc("sent_at").
			OrderByDesc("id")
	}
	if message.ConversationID != "" {
		thread, err := sent().WhereEq("conversation_id", message.ConversationID).First(ctx)
		if !db.IsNotFound(err) || message.Sender() != contact.NormalizedEmail {
			return thread, err
		}
	}

	// A fresh conversation counts only in the mailbox that sent the sequence.
	return sent().WhereIn("enrollment_id", db.Table("enrollments").Select("id").
		WhereEq("contact_id", contact.ID).WhereIn("status", openStatuses)).First(ctx)
}

func markReplied(ctx context.Context, enrollment *models.Enrollment, contact *models.Contact, messageID int64, at time.Time) error {
	_, err := db.Table("sequence_messages").WhereEq("id", messageID).WhereNull("replied_at").Update(ctx, db.Values{"replied_at": at, "updated_at": date.Now(ctx)})
	if err != nil {
		return err
	}

	values := db.Values{}
	if enrollment.RepliedAt == nil {
		values["replied_at"] = at
	}
	if enrollment.Sequence.StopOnReply {
		values["status"] = models.EnrollmentReplied
		values["note"] = nil
		values["next_step_at"] = nil
		values["finished_at"] = at
	}
	if len(values) > 0 {
		if err := model.Update(ctx, enrollment, values); err != nil {
			return err
		}
	}

	if enrollment.Sequence.UnenrollCompanyOnReply && contact.CompanyID != nil {
		now := date.Now(ctx)
		_, err := db.Table("enrollments").
			WhereEq("sequence_id", enrollment.SequenceID).
			WhereIn("status", openStatuses).
			WhereNe("id", enrollment.ID).
			WhereIn("contact_id", db.Table("contacts").Select("id").WhereEq("company_id", *contact.CompanyID)).
			Update(ctx, db.Values{
				"status":       models.EnrollmentUnenrolled,
				"note":         contact.DisplayName() + " replied",
				"next_step_at": nil,
				"finished_at":  now,
				"updated_at":   now,
			})
		if err != nil {
			return err
		}
	}

	return RecountSequence(ctx, enrollment.SequenceID)
}

// MailNotification is one entry of a Graph change notification.
type MailNotification struct {
	SubscriptionID string `json:"subscriptionId"`
	ClientState    string `json:"clientState"`
}

// QueueNotifiedInboxes checks the inbox of each mailbox Graph says got new mail. Notifications whose secret doesn't match are dropped.
func QueueNotifiedInboxes(ctx context.Context, notifications []MailNotification) error {
	queued := map[int64]bool{}
	for _, notification := range notifications {
		mailbox, err := model.Query[models.Mailbox]().WhereEq("subscription_id", notification.SubscriptionID).First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}
		if mailbox.SubscriptionSecret == nil || subtle.ConstantTimeCompare([]byte(mailbox.SubscriptionSecret.Value), []byte(notification.ClientState)) != 1 {
			continue
		}
		if queued[mailbox.ID] {
			continue
		}
		queued[mailbox.ID] = true
		if _, err := queue.Dispatch(ctx, CheckInbox{MailboxID: mailbox.ID}); err != nil {
			return err
		}
	}

	return nil
}

// RenewMailSubscriptions keeps a Graph subscription on each connected mailbox, so replies are seen within seconds of arriving.
func RenewMailSubscriptions(ctx context.Context) error {
	notifyURL := urls.To(ctx, "/api/v1/webhooks/microsoft")
	// Graph only posts to https URLs. Installs without one rely on the inbox sweep alone.
	if !strings.HasPrefix(notifyURL, "https://") {
		return nil
	}

	now := date.Now(ctx)
	mailboxes, err := model.Query[models.Mailbox]().
		WhereEq("status", models.MailboxConnected).
		WhereGroup(func(q *model.Builder[models.Mailbox]) *model.Builder[models.Mailbox] {
			return q.WhereNull("subscription_expires_at").OrWhere("subscription_expires_at", "<", now.Add(24*time.Hour))
		}).
		Get(ctx)
	if err != nil {
		return err
	}

	var failed []error
	for _, mailbox := range mailboxes {
		if err := subscribeMailbox(ctx, &mailbox, notifyURL, now.Add(3*24*time.Hour)); err != nil {
			failed = append(failed, err)
		}
	}

	return errors.Join(failed...)
}

func subscribeMailbox(ctx context.Context, mailbox *models.Mailbox, notifyURL string, expires time.Time) error {
	token, err := MailboxToken(ctx, mailbox)
	if errors.Is(err, microsoft.ErrReconnect) {
		return nil
	}
	if err != nil {
		return err
	}

	if mailbox.SubscriptionID != nil {
		renewed, err := microsoft.Renew(ctx, token, *mailbox.SubscriptionID, expires)
		if err == nil {
			return model.Update(ctx, mailbox, db.Values{"subscription_expires_at": renewed.ExpiresAt})
		}
		if !errors.Is(err, microsoft.ErrNotFound) {
			return err
		}
	}

	secret := recipientToken()
	created, err := microsoft.Subscribe(ctx, token, notifyURL, secret, expires)
	if err != nil {
		return err
	}

	return model.Update(ctx, mailbox, db.Values{
		"subscription_id":         created.ID,
		"subscription_secret":     secret,
		"subscription_expires_at": created.ExpiresAt,
	})
}
