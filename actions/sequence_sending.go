package actions

import (
	"context"
	"errors"
	"html"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/support/hours"
	"app/support/microsoft"
)

// Notes on enrollments paused until something outside the sequence changes.
const (
	NoOwner        = "Contact has no owner"
	MailboxMissing = "Owner's mailbox isn't connected"
)

// AdvanceDueEnrollments queues the next step of every active enrollment whose time has come.
func AdvanceDueEnrollments(ctx context.Context) error {
	now := date.Now(ctx)
	ids, err := db.Table("enrollments").
		WhereEq("status", models.EnrollmentActive).
		WhereNull("task_id").
		Where("next_step_at", "<=", now).
		WhereIn("sequence_id", db.Table("sequences").Select("id").WhereEq("status", models.SequenceActive)).
		OrderBy("next_step_at").
		Limit(1000).
		Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return err
	}

	// The lease keeps the next sweep from queuing a step that's still waiting in the queue.
	if _, err := db.Table("enrollments").WhereIn("id", ids).Update(ctx, db.Values{"next_step_at": now.Add(15 * time.Minute)}); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, AdvanceEnrollment{EnrollmentID: id}); err != nil {
			return err
		}
	}

	return nil
}

// AdvanceEnrollment runs an enrollment's next step, or works out when it can run.
type AdvanceEnrollment struct {
	EnrollmentID int64
}

func (AdvanceEnrollment) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, MaxErrors: 5}
}

func (j AdvanceEnrollment) Handle(ctx context.Context) error {
	enrollment, err := model.Query[models.Enrollment]().With("sequence", "contact.company", "contact.owner").Find(ctx, j.EnrollmentID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if enrollment.Status != models.EnrollmentActive || enrollment.Sequence.Status != models.SequenceActive || enrollment.TaskID != nil {
		return nil
	}

	step, err := model.Query[models.SequenceStep]().
		WhereEq("sequence_id", enrollment.SequenceID).
		Where("position", ">=", enrollment.NextPosition).
		OrderBy("position").
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		return endEnrollment(ctx, &enrollment, models.EnrollmentFinished)
	}
	if err != nil {
		return err
	}

	owner := enrollment.Contact.Owner
	if owner == nil {
		return pauseEnrollment(ctx, &enrollment, NoOwner)
	}
	if owner.Status != models.Active {
		return pauseEnrollment(ctx, &enrollment, OwnerLeft)
	}
	open, err := hours.For(owner)
	if err != nil {
		return err
	}
	now := date.Now(ctx)

	switch step.Type {
	case models.WaitStep:
		return model.Update(ctx, &enrollment, db.Values{
			"next_position": step.Position + 1,
			"next_step_at":  open.AddDays(now, step.Days),
		})
	case models.TaskStep:
		return createStepTask(ctx, &enrollment, &step, owner, open.Next(now))
	default:
		return sendStepEmail(ctx, &enrollment, &step, owner, open, now)
	}
}

func createStepTask(ctx context.Context, enrollment *models.Enrollment, step *models.SequenceStep, owner *models.User, due time.Time) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		task := models.Task{
			AssigneeID:     owner.ID,
			ContactID:      &enrollment.ContactID,
			Type:           step.TaskType,
			Title:          step.Title,
			Note:           step.Note,
			DueAt:          &due,
			EnrollmentID:   &enrollment.ID,
			SequenceStepID: &step.ID,
		}
		if err := model.Create(tx, &task); err != nil {
			return err
		}

		return model.Update(tx, enrollment, db.Values{
			"task_id":       task.ID,
			"next_position": step.Position + 1,
			"steps_done":    enrollment.StepsDone + 1,
			"next_step_at":  nil,
		})
	})
}

// ContinueAfterTask moves an enrollment on once the task its step created is done.
func ContinueAfterTask(ctx context.Context, task *models.Task) error {
	if task.EnrollmentID == nil {
		return nil
	}
	_, err := db.Table("enrollments").
		WhereEq("id", *task.EnrollmentID).
		WhereEq("task_id", task.ID).
		Update(ctx, db.Values{"task_id": nil, "next_step_at": date.Now(ctx), "updated_at": date.Now(ctx)})

	return err
}

func sendStepEmail(ctx context.Context, enrollment *models.Enrollment, step *models.SequenceStep, owner *models.User, open hours.Hours, now time.Time) error {
	contact := enrollment.Contact
	suppression, err := FindSuppression(ctx, contact.Email)
	if err != nil {
		return err
	}
	if suppression != nil {
		status := models.EnrollmentUnsubscribed
		if suppression.Reason == models.HardBounce {
			status = models.EnrollmentBounced
		}

		return endEnrollment(ctx, enrollment, status)
	}

	mailbox, err := model.Query[models.Mailbox]().WhereEq("user_id", owner.ID).WhereEq("status", models.MailboxConnected).First(ctx)
	if db.IsNotFound(err) {
		return pauseEnrollment(ctx, enrollment, MailboxMissing)
	}
	if err != nil {
		return err
	}

	if !open.Open(now) {
		return model.Update(ctx, enrollment, db.Values{"next_step_at": open.Next(now)})
	}
	sentToday, err := db.Table("sequence_messages").WhereEq("user_id", owner.ID).Where("sent_at", ">=", open.DayStart(now)).Count(ctx)
	if err != nil {
		return err
	}
	if sentToday >= mailbox.DailyLimit {
		return model.Update(ctx, enrollment, db.Values{"next_step_at": open.NextDay(now)})
	}

	token, err := MailboxToken(ctx, &mailbox)
	if errors.Is(err, microsoft.ErrReconnect) {
		return pauseEnrollment(ctx, enrollment, MailboxMissing)
	}
	if err != nil {
		return err
	}

	messageToken := recipientToken()
	values := MergeValues(contact, contact.Company)
	first, _, _ := strings.Cut(owner.Name, " ")
	values["owner.first_name"] = first
	values["owner.name"] = owner.Name
	values["owner.signature"] = owner.Signature
	values["unsubscribe_url"] = urls.To(ctx, "/u/"+messageToken)
	body := SequenceHTML(*step.Body, values, enrollment.Sequence.IncludeUnsubscribeLink)
	to := microsoft.Recipient{Name: contact.DisplayName(), Address: contact.Email}

	var sent microsoft.Sent
	if step.SameThread && enrollment.ThreadMessageID != nil && enrollment.ThreadUserID != nil && *enrollment.ThreadUserID == owner.ID {
		sent, err = microsoft.SendReply(ctx, token, *enrollment.ThreadMessageID, to, body)
	} else {
		var subject string
		subject, err = stepSubject(ctx, enrollment, step, values)
		if err != nil {
			return err
		}
		sent, err = microsoft.SendNew(ctx, token, to, subject, body)
	}
	if errors.Is(err, microsoft.ErrReconnect) {
		return disconnectMailbox(ctx, &mailbox, enrollment)
	}
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		err := model.Create(tx, &models.SequenceMessage{
			EnrollmentID:      enrollment.ID,
			SequenceStepID:    &step.ID,
			ContactID:         contact.ID,
			UserID:            &owner.ID,
			Token:             messageToken,
			RecipientEmail:    &to.Address,
			GraphMessageID:    sent.ID,
			ConversationID:    sent.ConversationID,
			InternetMessageID: sent.InternetMessageID,
			Subject:           sent.Subject,
			SentAt:            now,
		})
		if err != nil {
			return err
		}

		return model.Update(tx, enrollment, db.Values{
			"thread_message_id": sent.ID,
			"thread_user_id":    owner.ID,
			"next_position":     step.Position + 1,
			"steps_done":        enrollment.StepsDone + 1,
			"next_step_at":      now,
		})
	})
}

// stepSubject is the step's subject, or for a same-thread step that has to start a new thread, the last subject this contact got.
func stepSubject(ctx context.Context, enrollment *models.Enrollment, step *models.SequenceStep, values map[string]string) (string, error) {
	if step.Subject != "" {
		return Merge(step.Subject, values, false), nil
	}
	subject, err := db.Table("sequence_messages").WhereEq("enrollment_id", enrollment.ID).OrderByDesc("id").Value[string](ctx, "subject")
	if db.IsNotFound(err) {
		first, err := db.Table("sequence_steps").
			WhereEq("sequence_id", enrollment.SequenceID).
			WhereEq("type", models.EmailStep).
			WhereNe("subject", "").
			OrderBy("position").
			Value[string](ctx, "subject")

		return Merge(first, values, false), err
	}

	return subject, err
}

// SequenceHTML turns a step's plain text body into the HTML that's sent, with an unsubscribe link when the sequence adds one.
func SequenceHTML(body string, values map[string]string, unsubscribe bool) string {
	content := strings.ReplaceAll(Merge(html.EscapeString(body), values, true), "\n", "<br>")
	if unsubscribe {
		content += `<p style="font-size:12px;color:#6b7280"><a href="` + html.EscapeString(values["unsubscribe_url"]) + `">Unsubscribe</a></p>`
	}

	return `<div>` + content + `</div>`
}

func pauseEnrollment(ctx context.Context, enrollment *models.Enrollment, note string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		err := model.Update(tx, enrollment, db.Values{"status": models.EnrollmentPaused, "note": note, "next_step_at": nil})
		if err != nil {
			return err
		}

		return RecountSequence(tx, enrollment.SequenceID)
	})
}

func endEnrollment(ctx context.Context, enrollment *models.Enrollment, status models.EnrollmentStatus) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		err := model.Update(tx, enrollment, db.Values{"status": status, "next_step_at": nil, "finished_at": date.Now(tx)})
		if err != nil {
			return err
		}

		return RecountSequence(tx, enrollment.SequenceID)
	})
}

func disconnectMailbox(ctx context.Context, mailbox *models.Mailbox, enrollment *models.Enrollment) error {
	if err := MarkDisconnected(ctx, mailbox); err != nil {
		return err
	}

	return pauseEnrollment(ctx, enrollment, MailboxMissing)
}

// MarkDisconnected records that Microsoft stopped accepting the mailbox's token and asks the rep to reconnect.
func MarkDisconnected(ctx context.Context, mailbox *models.Mailbox) error {
	if err := model.Update(ctx, mailbox, db.Values{"status": models.MailboxDisconnected}); err != nil {
		return err
	}

	owner, err := model.Find[models.User](ctx, mailbox.UserID)
	if err != nil {
		return err
	}
	waiting, err := db.Table("enrollments").
		WhereIn("status", openStatuses).
		WhereIn("contact_id", db.Table("contacts").Select("id").WhereEq("owner_id", owner.ID)).
		Count(ctx)
	if err != nil {
		return err
	}

	return mail.To(owner.MailAddress()).Queue(ctx, mails.MailboxDisconnected{
		Mailbox: mailbox.Address,
		Waiting: waiting,
		URL:     urls.To(ctx, "/account"),
	})
}

// ResumeForMailbox restarts the enrollments that paused because the user's mailbox wasn't connected.
func ResumeForMailbox(ctx context.Context, user *models.User) error {
	paused := func() *db.Query {
		return db.Table("enrollments").
			WhereEq("status", models.EnrollmentPaused).
			WhereEq("note", MailboxMissing).
			WhereIn("contact_id", db.Table("contacts").Select("id").WhereEq("owner_id", user.ID))
	}
	sequences, err := paused().Distinct().Pluck[int64](ctx, "sequence_id")
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		now := date.Now(tx)
		_, err := paused().Update(tx, db.Values{"status": models.EnrollmentActive, "note": nil, "next_step_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		for _, id := range sequences {
			if err := RecountSequence(tx, id); err != nil {
				return err
			}
		}

		return nil
	})
}
