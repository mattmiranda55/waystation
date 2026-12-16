package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// DripProblems lists what stops the drip campaign from starting, in the editor's checklist wording.
func DripProblems(ctx context.Context, drip *models.DripCampaign, emails []models.DripEmail) ([]string, error) {
	problems := []string{}

	verified, err := model.Query[models.SendingDomain]().
		WhereEq("domain", drip.FromDomain).
		WhereEq("status", models.DomainVerified).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !verified || drip.FromLocal == "" {
		problems = append(problems, "Choose a verified sending domain.")
	}
	if drip.ListID == nil {
		problems = append(problems, "Choose a list.")
	}
	if drip.SubscriptionTypeID == nil {
		problems = append(problems, "Choose a subscription type.")
	}
	if drip.StartType != models.AfterJoining {
		field, err := dripDateField(ctx, drip)
		if err != nil {
			return nil, err
		}
		if field == nil {
			problems = append(problems, "Choose a date field.")
		}
		if _, err := sendClock(drip.SendTime); err != nil {
			problems = append(problems, "Choose a send time.")
		}
	}
	if len(emails) == 0 {
		problems = append(problems, "Add an email.")
	}
	var fields []SegmentField
	for i, email := range emails {
		if email.Condition != nil {
			if fields == nil {
				if fields, err = SegmentFields(ctx); err != nil {
					return nil, err
				}
			}
			problems = append(problems, conditionProblems(email, i+1, fields)...)
		}
		if email.Subject == "" {
			problems = append(problems, fmt.Sprintf("Add a subject to email %d.", i+1))
		}
		if email.Template == nil {
			problems = append(problems, fmt.Sprintf("Choose a template for email %d.", i+1))
		} else if !HasUnsubscribeLink(email.Template.HTML) {
			problems = append(problems, fmt.Sprintf("Add an unsubscribe link to the template for email %d.", i+1))
		}
	}

	return problems, nil
}

func dripDateField(ctx context.Context, drip *models.DripCampaign) (*models.CustomField, error) {
	if drip.DateField == nil {
		return nil, nil
	}
	field, err := model.Query[models.CustomField]().
		WhereEq("entity", models.ContactField).
		WhereEq("key", *drip.DateField).
		WhereEq("type", models.DateField).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &field, err
}

// DripEmails loads the drip campaign's emails in send order, with their templates.
func DripEmails(ctx context.Context, dripID int64) ([]models.DripEmail, error) {
	return model.Query[models.DripEmail]().With("template", "variant_template").
		WhereEq("drip_campaign_id", dripID).
		OrderBy("delay_minutes").
		OrderBy("id").
		Get(ctx)
}

// StartDrip starts sending and enrolls everyone on the list. Their clocks start now.
func StartDrip(ctx context.Context, drip *models.DripCampaign) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := db.Table("drip_campaigns").WhereEq("id", drip.ID).WhereEq("status", models.DripDraft).
			Update(ctx, db.Values{"status": string(models.DripRunning), "started_at": now, "updated_at": now})
		if err != nil || claimed == 0 {
			return err
		}

		return enrollMembers(ctx, drip, now)
	})
}

func PauseDrip(ctx context.Context, drip *models.DripCampaign) error {
	now := date.Now(ctx)
	_, err := db.Table("drip_campaigns").WhereEq("id", drip.ID).WhereEq("status", models.DripRunning).
		Update(ctx, db.Values{"status": string(models.DripPaused), "paused_at": now, "updated_at": now})

	return err
}

// ResumeDrip pushes every enrollment's clock back by the time the drip campaign was paused, so remaining waits are
// kept, and enrolls anyone who joined the list while it was paused.
func ResumeDrip(ctx context.Context, drip *models.DripCampaign) error {
	if drip.PausedAt == nil {
		return errors.New("the drip campaign isn't paused")
	}
	now := date.Now(ctx)
	paused := now.Sub(*drip.PausedAt)

	return db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := db.Table("drip_campaigns").WhereEq("id", drip.ID).WhereEq("status", models.DripPaused).
			Update(ctx, db.Values{"status": string(models.DripRunning), "paused_at": nil, "updated_at": now})
		if err != nil || claimed == 0 {
			return err
		}

		active := model.Query[models.DripEnrollment]().
			WhereEq("drip_campaign_id", drip.ID).
			WhereEq("status", models.DripActive)
		for enrollments, err := range active.ChunkByID(ctx, 500) {
			if err != nil {
				return err
			}
			for _, enrollment := range enrollments {
				values := db.Values{"started_at": enrollment.StartedAt.Add(paused)}
				if enrollment.NextSendAt != nil {
					values["next_send_at"] = enrollment.NextSendAt.Add(paused)
				}
				if err := model.Update(ctx, &enrollment, values); err != nil {
					return err
				}
			}
		}

		if err := enrollMembers(ctx, drip, now); err != nil {
			return err
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			_, err := queue.Dispatch(ctx, RescheduleDrip{DripCampaignID: drip.ID})
			return err
		})
	})
}

// enrollMembers enrolls the list's members who were never in the drip campaign.
func enrollMembers(ctx context.Context, drip *models.DripCampaign, now time.Time) error {
	members := db.Table("list_members").WhereEq("list_id", *drip.ListID)
	type member struct {
		ContactID int64 `db:"contact_id"`
	}
	for rows, err := range members.Select("contact_id").ChunkByID[member](ctx, 500, "contact_id") {
		if err != nil {
			return err
		}
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ContactID
		}
		if err := enroll(ctx, drip.ID, ids, now); err != nil {
			return err
		}
	}

	return nil
}

// enroll adds the contacts to the drip campaign. A contact who was ever enrolled keeps that enrollment, so leaving and
// rejoining the list doesn't start the drip campaign over.
func enroll(ctx context.Context, dripID int64, contactIDs []int64, now time.Time) error {
	if len(contactIDs) == 0 {
		return nil
	}
	rows := make([]db.Values, len(contactIDs))
	for i, id := range contactIDs {
		rows[i] = db.Values{
			"drip_campaign_id": dripID, "contact_id": id, "status": string(models.DripActive),
			"started_at": now, "next_send_at": now, "created_at": now, "updated_at": now,
		}
	}
	_, err := db.Table("drip_enrollments").InsertOrIgnore(ctx, rows...)

	return err
}

// enrollJoined enrolls contacts who joined the list in its running drip campaigns.
func enrollJoined(ctx context.Context, listID int64, contactIDs []int64, now time.Time) error {
	drips, err := db.Table("drip_campaigns").WhereEq("list_id", listID).WhereEq("status", models.DripRunning).
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range drips {
		if err := enroll(ctx, id, contactIDs, now); err != nil {
			return err
		}
	}

	return nil
}

// endLeaving ends the enrollments of contacts who left the list.
func endLeaving(ctx context.Context, listID int64, contactIDs []int64, now time.Time) error {
	_, err := db.Table("drip_enrollments").
		WhereIn("drip_campaign_id", db.Table("drip_campaigns").Select("id").WhereEq("list_id", listID)).
		WhereIn("contact_id", contactIDs).
		WhereEq("status", models.DripActive).
		Update(ctx, db.Values{"status": string(models.DripLeft), "ended_at": now, "next_send_at": nil, "updated_at": now})

	return err
}

// dripStep is an enrollment's next email and when it's due. Waiting means the contact has no date to count from.
type dripStep struct {
	Email   *models.DripEmail
	Due     time.Time
	Cycle   *int
	Waiting bool
}

// nextDripStep works out the enrollment's next email from the emails in send order. ok is false once nothing is left.
func nextDripStep(drip *models.DripCampaign, emails []models.DripEmail, enrollment *models.DripEnrollment, location *time.Location) (step dripStep, ok bool) {
	pending := func(sentThrough *int, lastID *int64) []models.DripEmail {
		for i, email := range emails {
			if sentThrough == nil || email.DelayMinutes > *sentThrough || (email.DelayMinutes == *sentThrough && email.ID > *lastID) {
				return emails[i:]
			}
		}
		return nil
	}
	delay := func(email models.DripEmail) time.Duration { return time.Duration(email.DelayMinutes) * time.Minute }

	if drip.StartType == models.AfterJoining {
		next := pending(enrollment.SentThrough, enrollment.LastEmailID)
		if len(next) == 0 {
			return dripStep{}, false
		}
		return dripStep{Email: &next[0], Due: enrollment.StartedAt.Add(delay(next[0]))}, true
	}

	day, found := contactDate(enrollment.Contact, drip.DateField)
	clock, err := sendClock(drip.SendTime)
	if !found || err != nil {
		return dripStep{Waiting: true}, true
	}

	if drip.StartType == models.OnDate {
		anchor := time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, location)
		for _, email := range pending(enrollment.SentThrough, enrollment.LastEmailID) {
			if due := anchor.Add(delay(email)); !due.Before(enrollment.StartedAt) {
				return dripStep{Email: &email, Due: due}, true
			}
		}
		return dripStep{}, false
	}

	year := enrollment.StartedAt.In(location).Year() - 1
	sentThrough, lastID := (*int)(nil), (*int64)(nil)
	if enrollment.CycleYear != nil {
		year, sentThrough, lastID = *enrollment.CycleYear, enrollment.SentThrough, enrollment.LastEmailID
	}
	for range 3 {
		anchor := anniversary(day, year, clock, location)
		for _, email := range pending(sentThrough, lastID) {
			if due := anchor.Add(delay(email)); !due.Before(enrollment.StartedAt) {
				return dripStep{Email: &email, Due: due, Cycle: &year}, true
			}
		}
		year++
		sentThrough, lastID = nil, nil
	}

	return dripStep{}, false
}

// anniversary is the date's month and day in the given year. February 29 falls on February 28 in other years.
func anniversary(day time.Time, year int, clock time.Time, location *time.Location) time.Time {
	month, dayOfMonth := day.Month(), day.Day()
	if month == time.February && dayOfMonth == 29 && time.Date(year, time.March, 0, 0, 0, 0, 0, time.UTC).Day() != 29 {
		dayOfMonth = 28
	}

	return time.Date(year, month, dayOfMonth, clock.Hour(), clock.Minute(), 0, 0, location)
}

func contactDate(contact *models.Contact, key *string) (time.Time, bool) {
	if contact == nil || key == nil {
		return time.Time{}, false
	}
	text, ok := contact.CustomFields.V[*key].(string)
	if !ok {
		return time.Time{}, false
	}
	day, err := time.Parse(time.DateOnly, text)

	return day, err == nil
}

func sendClock(value *string) (time.Time, error) {
	if value == nil {
		return time.Time{}, errors.New("no send time")
	}

	return time.Parse("15:04", *value)
}

func installLocation(ctx context.Context) (*time.Location, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return time.UTC, nil
	}

	return time.LoadLocation(settings.Timezone)
}

// dripStepValues is how the enrollment is stored once it's waiting on the given step.
func dripStepValues(step dripStep, ok bool, now time.Time) db.Values {
	if !ok {
		return db.Values{"status": string(models.DripFinished), "ended_at": now, "next_send_at": nil}
	}
	if step.Waiting {
		return db.Values{"next_send_at": nil}
	}

	return db.Values{"next_send_at": step.Due}
}

// RescheduleDrip recomputes when each active enrollment's next email is due, after the emails, delays or dates change.
type RescheduleDrip struct {
	DripCampaignID int64
}

func (RescheduleDrip) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour, MaxErrors: 5}
}

func (j RescheduleDrip) Handle(ctx context.Context) error {
	drip, err := model.Find[models.DripCampaign](ctx, j.DripCampaignID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	emails, err := DripEmails(ctx, drip.ID)
	if err != nil {
		return err
	}
	location, err := installLocation(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)

	active := model.Query[models.DripEnrollment]().With("contact").
		WhereEq("drip_campaign_id", drip.ID).
		WhereEq("status", models.DripActive)
	for enrollments, err := range active.ChunkByID(ctx, 500) {
		if err != nil {
			return err
		}
		for _, enrollment := range enrollments {
			step, ok := nextDripStep(&drip, emails, &enrollment, location)
			values := dripStepValues(step, ok, now)
			if ok && sameTime(enrollment.NextSendAt, values["next_send_at"]) {
				continue
			}
			values["updated_at"] = now
			if _, err := db.Table("drip_enrollments").WhereEq("id", enrollment.ID).WhereEq("status", models.DripActive).
				Update(ctx, values); err != nil {
				return err
			}
		}
	}

	return nil
}

func sameTime(current *time.Time, next any) bool {
	due, ok := next.(time.Time)
	if !ok {
		return current == nil
	}

	return current != nil && current.Equal(due)
}

// RescheduleDateDrips catches date field changes for every running date-based drip campaign. It runs hourly.
func RescheduleDateDrips(ctx context.Context) error {
	ids, err := db.Table("drip_campaigns").WhereEq("status", models.DripRunning).
		WhereNe("start_type", models.AfterJoining).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, RescheduleDrip{DripCampaignID: id}); err != nil {
			return err
		}
	}

	return nil
}
