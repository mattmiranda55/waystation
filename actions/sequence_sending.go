package actions

import (
	"context"
	"errors"
	"html"
	"regexp"
	"strconv"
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
	if enrollment.Contact.HiddenAt != nil {
		return Unenroll(ctx, &enrollment)
	}

	steps, err := SequenceSteps(ctx, enrollment.SequenceID)
	if err != nil {
		return err
	}
	changes, err := loadEnrollmentSteps(ctx, enrollment.ID)
	if err != nil {
		return err
	}
	finished, err := finishedSteps(ctx, enrollment.ID)
	if err != nil {
		return err
	}
	next, done := nextUpcoming(steps, changes, enrollment.NextPosition, finished)
	if done {
		if err := markSkipped(ctx, next.skipped, date.Now(ctx)); err != nil {
			return err
		}
		return endEnrollment(ctx, &enrollment, models.EnrollmentFinished)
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
	if err := markSkipped(ctx, next.skipped, now); err != nil {
		return err
	}

	if added := next.added; added != nil {
		if added.WaitedAt == nil {
			return db.Transaction(ctx, func(tx context.Context) error {
				if err := model.Update(tx, added, db.Values{"waited_at": now}); err != nil {
					return err
				}
				return model.Update(tx, &enrollment, db.Values{
					"next_position": next.position,
					"next_step_at":  open.AddDays(now, added.Days),
				})
			})
		}
		content, err := templateContent(ctx, *added.SalesTemplateID, added.LockedVersion)
		if err != nil {
			return err
		}
		content.SameThread = true
		return sendStepEmail(ctx, &enrollment, outgoing{content: content, change: added, nextPosition: next.position}, owner, open, now)
	}

	step := next.step
	switch step.Type {
	case models.WaitStep:
		return model.Update(ctx, &enrollment, db.Values{
			"next_position": step.Position + 1,
			"next_step_at":  open.AddDays(now, step.Days),
		})
	case models.TaskStep:
		return createStepTask(ctx, &enrollment, step, owner, open.Next(now))
	default:
		content, err := stepContent(ctx, step, next.swap)
		if err != nil {
			return err
		}
		send := outgoing{content: content, stepID: &step.ID, change: next.swap, nextPosition: step.Position + 1, countsStep: true}
		return sendStepEmail(ctx, &enrollment, send, owner, open, now)
	}
}

// outgoing is one email an enrollment is about to send. Steps the rep added don't count toward the sequence's steps.
type outgoing struct {
	content      emailContent
	stepID       *int64
	change       *models.EnrollmentStep
	nextPosition int
	countsStep   bool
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

func sendStepEmail(ctx context.Context, enrollment *models.Enrollment, send outgoing, owner *models.User, open hours.Hours, now time.Time) (err error) {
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
	day := open.DayStart(now).Format(time.DateOnly)
	reserved, err := reserveSend(ctx, &mailbox, day)
	if err != nil {
		return err
	}
	if !reserved {
		return model.Update(ctx, enrollment, db.Values{"next_step_at": open.NextDay(now)})
	}
	delivered := false
	defer func() {
		if !delivered {
			err = errors.Join(err, releaseSend(ctx, &mailbox, day))
		}
	}()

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
	body, links := SequenceHTML(ctx, send.content.Body, values, enrollment.Sequence, messageToken)
	to := microsoft.Recipient{Name: contact.DisplayName(), Address: contact.Email}

	var sent microsoft.Sent
	if send.content.SameThread && enrollment.ThreadMessageID != nil && enrollment.ThreadUserID != nil && *enrollment.ThreadUserID == owner.ID {
		sent, err = microsoft.SendReply(ctx, token, *enrollment.ThreadMessageID, to, body)
	} else {
		var subject string
		subject, err = stepSubject(ctx, enrollment, send.content, values)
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
	delivered = true

	return db.Transaction(ctx, func(tx context.Context) error {
		var changeID *int64
		if send.change != nil {
			changeID = &send.change.ID
			if err := model.Update(tx, send.change, db.Values{"sent_at": now}); err != nil {
				return err
			}
		}
		err := model.Create(tx, &models.SequenceMessage{
			EnrollmentID:      enrollment.ID,
			SequenceStepID:    send.stepID,
			EnrollmentStepID:  changeID,
			SalesTemplateID:   send.content.TemplateID,
			TemplateVersion:   send.content.Version,
			ContactID:         contact.ID,
			UserID:            &owner.ID,
			Token:             messageToken,
			RecipientEmail:    &to.Address,
			GraphMessageID:    sent.ID,
			ConversationID:    sent.ConversationID,
			InternetMessageID: sent.InternetMessageID,
			Subject:           sent.Subject,
			SentAt:            now,
			Links:             new(db.NewJSON(links)),
		})
		if err != nil {
			return err
		}

		done := enrollment.StepsDone
		if send.countsStep {
			done++
		}
		return model.Update(tx, enrollment, db.Values{
			"thread_message_id": sent.ID,
			"thread_user_id":    owner.ID,
			"next_position":     send.nextPosition,
			"steps_done":        done,
			"next_step_at":      now,
		})
	})
}

// reserveSend takes one of the mailbox's sends for day, or reports that its daily limit is used up. The single
// conditional update keeps workers that overlap from both taking the last send.
func reserveSend(ctx context.Context, mailbox *models.Mailbox, day string) (bool, error) {
	_, err := db.Table("mailboxes").
		WhereEq("id", mailbox.ID).
		WhereGroup(func(q *db.Query) *db.Query { return q.WhereNull("sent_on").OrWhereNe("sent_on", day) }).
		Update(ctx, db.Values{"sent_on": day, "sent_today": 0})
	if err != nil {
		return false, err
	}
	taken, err := db.Table("mailboxes").
		WhereEq("id", mailbox.ID).
		WhereEq("sent_on", day).
		WhereColumn("sent_today", "<", "daily_limit").
		Increment(ctx, "sent_today", 1)

	return taken == 1, err
}

// SentToday is how many sequence emails the mailbox has sent today in its owner's timezone.
func SentToday(ctx context.Context, owner *models.User, mailbox *models.Mailbox) (int, error) {
	open, err := hours.For(owner)
	if err != nil {
		return 0, err
	}

	return mailbox.SentOnDay(open.DayStart(date.Now(ctx)).Format(time.DateOnly)), nil
}

// releaseSend gives back a send that was reserved but never reached Microsoft.
func releaseSend(ctx context.Context, mailbox *models.Mailbox, day string) error {
	_, err := db.Table("mailboxes").WhereEq("id", mailbox.ID).WhereEq("sent_on", day).WhereGt("sent_today", 0).Decrement(ctx, "sent_today", 1)

	return err
}

// stepSubject is the email's subject, or for a same-thread email that has to start a new thread, the last subject
// this contact got.
func stepSubject(ctx context.Context, enrollment *models.Enrollment, content emailContent, values map[string]string) (string, error) {
	if !content.SameThread && content.Subject != "" {
		return Merge(content.Subject, values, false), nil
	}
	subject, err := db.Table("sequence_messages").WhereEq("enrollment_id", enrollment.ID).OrderByDesc("id").Value[string](ctx, "subject")
	if db.IsNotFound(err) && content.Subject != "" {
		return Merge(content.Subject, values, false), nil
	}
	if db.IsNotFound(err) {
		first, err := model.Query[models.SequenceStep]().
			WhereEq("sequence_id", enrollment.SequenceID).
			WhereEq("type", models.EmailStep).
			OrderBy("position").
			First(ctx)
		if err != nil {
			return "", err
		}
		opening, err := stepContent(ctx, &first, nil)

		return Merge(opening.Subject, values, false), err
	}

	return subject, err
}

// SequenceHTML turns a step's plain text body into the HTML that's sent, with the sequence's tracking and
// unsubscribe link. It returns the tracked links in order, which click URLs point at by position.
func SequenceHTML(ctx context.Context, body string, values map[string]string, sequence *models.Sequence, token string) (string, []string) {
	content := Merge(html.EscapeString(body), values, true)
	links := []string{}
	if sequence.TrackClicks {
		content = bareURL.ReplaceAllStringFunc(content, func(found string) string {
			link := strings.TrimRight(found, ".,;:!?)'")
			links = append(links, html.UnescapeString(link))
			tracked := urls.To(ctx, "/c/"+token+"/"+strconv.Itoa(len(links)))

			return `<a href="` + html.EscapeString(tracked) + `">` + link + `</a>` + found[len(link):]
		})
	}
	content = strings.ReplaceAll(content, "\n", "<br>")
	if sequence.IncludeUnsubscribeLink {
		content += `<p style="font-size:12px;color:#6b7280"><a href="` + html.EscapeString(values["unsubscribe_url"]) + `">Unsubscribe</a></p>`
	}
	if sequence.TrackOpens {
		content += `<img src="` + urls.To(ctx, "/o/"+token) + `" width="1" height="1" alt="" style="display:block;border:0">`
	}

	return `<div>` + content + `</div>`, links
}

var bareURL = regexp.MustCompile(`https?://[^\s<>"]+`)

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

	err = Notify(ctx, owner.ID, models.MailboxNotice, "Your mailbox was disconnected", "Reconnect "+mailbox.Address+" to keep sending sequence emails.", "/account")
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
