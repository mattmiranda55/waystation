package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html"
	"maps"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// SendDueDripEmails queues every active enrollment whose next email is due, and flags sends that never finished.
// The scheduler runs it every minute.
func SendDueDripEmails(ctx context.Context) error {
	now := date.Now(ctx)
	if _, err := db.Table("drip_deliveries").
		WhereEq("status", models.RecipientSending).
		Where("work_at", "<=", now.Add(-BroadcastStallInterval)).
		Update(ctx, db.Values{"status": string(models.RecipientReview), "detail": uncertainDelivery}); err != nil {
		return err
	}

	ids, err := db.Table("drip_enrollments").
		WhereEq("status", models.DripActive).
		Where("next_send_at", "<=", now).
		WhereIn("drip_campaign_id", db.Table("drip_campaigns").Select("id").WhereIn("status", []models.DripStatus{models.DripRunning, models.DripArchived})).
		OrderBy("next_send_at").
		Limit(1000).
		Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return err
	}

	// The lease keeps the next sweep from queuing an email that's still waiting in the queue.
	if _, err := db.Table("drip_enrollments").WhereIn("id", ids).Update(ctx, db.Values{"next_send_at": now.Add(15 * time.Minute)}); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, SendDripEmail{EnrollmentID: id}); err != nil {
			return err
		}
	}

	return nil
}

// SendDripEmail sends an enrollment's next email if it's due, or works out when it will be.
type SendDripEmail struct {
	EnrollmentID int64
}

func (SendDripEmail) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, MaxErrors: 5, Backoff: sendBackoff}
}

func (j SendDripEmail) Handle(ctx context.Context) error {
	enrollment, err := model.Query[models.DripEnrollment]().With("drip_campaign", "contact.company").Find(ctx, j.EnrollmentID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	drip := enrollment.DripCampaign
	if enrollment.Status != models.DripActive || !drip.Status.Sends() {
		return nil
	}

	emails, err := DripEmails(ctx, drip.ID)
	if err != nil {
		return err
	}
	location, err := InstallLocation(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)

	step, ok := nextDripStep(drip, emails, &enrollment, location)
	if !ok || step.Waiting || step.Due.After(now) {
		values := dripStepValues(step, ok, now)
		values["updated_at"] = now
		_, err := db.Table("drip_enrollments").WhereEq("id", enrollment.ID).WhereEq("status", models.DripActive).Update(ctx, values)
		return err
	}

	return sendDripStep(ctx, &enrollment, emails, step, location, now)
}

// dripChoice is what one contact gets from one drip email: the variant, its content, or why it's skipped.
type dripChoice struct {
	Variant   *models.DripVariant
	Matched   bool
	Subject   string
	Preheader string
	Template  *models.Template
	Skip      string
}

// chooseDripEmail checks the email's condition and the contact's eligibility as they are at now.
func chooseDripEmail(ctx context.Context, drip *models.DripCampaign, contact *models.Contact, email *models.DripEmail, now time.Time) (dripChoice, error) {
	choice := dripChoice{Subject: email.Subject, Preheader: email.Preheader, Template: email.Template}
	if email.Condition != nil {
		picked, reason, err := pickDripVariant(ctx, email, contact.ID, now)
		if err != nil {
			return choice, err
		}
		if reason == "" {
			choice.Variant = &picked
		}
		choice.Skip = reason
		choice.Matched = picked == models.MatchedVariant
		if choice.Matched && email.VariantKind == models.WholeEmailVariant {
			choice.Subject, choice.Preheader, choice.Template = email.VariantSubject, email.VariantPreheader, email.VariantTemplate
		}
	}

	switch {
	case choice.Skip != "":
	case drip.SubscriptionTypeID == nil:
		choice.Skip = "The drip campaign has no subscription type."
	case choice.Template == nil:
		choice.Skip = "The email has no template."
	default:
		eligible, err := db.Table("contacts").WhereEq("id", contact.ID).
			Scope(MarketingAudience(*drip.SubscriptionTypeID)).Exists(ctx)
		if err != nil {
			return choice, err
		}
		if !eligible {
			if choice.Skip, err = marketingSkipReason(ctx, contact.ID, contact.Email, *drip.SubscriptionTypeID); err != nil {
				return choice, err
			}
		}
	}

	return choice, nil
}

func sendDripStep(ctx context.Context, enrollment *models.DripEnrollment, emails []models.DripEmail, step dripStep, location *time.Location, now time.Time) error {
	drip, contact, email := enrollment.DripCampaign, enrollment.Contact, step.Email
	repeat, err := alreadyDelivered(ctx, enrollment, email, now)
	if err != nil {
		return err
	}
	choice, err := chooseDripEmail(ctx, drip, contact, email, now)
	if err != nil {
		return err
	}
	subject, preheader, template, variant, matched, skip := choice.Subject, choice.Preheader, choice.Template, choice.Variant, choice.Matched, choice.Skip

	sent := *enrollment
	sent.CycleYear, sent.SentThrough, sent.LastEmailID = step.Cycle, &email.DelayMinutes, &email.ID
	following, more := nextDripStep(drip, emails, &sent, location)

	delivery := models.DripDelivery{
		DripCampaignID: drip.ID, DripEmailID: &email.ID, DripEnrollmentID: enrollment.ID, ContactID: &contact.ID,
		Email: contact.Email, Token: recipientToken(), Status: models.RecipientSending, Subject: subject, Variant: variant,
		Links: db.NewJSON([]string{}), SubscriptionTypeID: drip.SubscriptionTypeID, WorkAt: &now,
	}
	var body, text string
	if skip != "" {
		delivery.Status, delivery.Detail, delivery.WorkAt = models.RecipientSkipped, &skip, nil
	} else {
		body, text = Sections(template.HTML, matched), Sections(template.Text, matched)
		delivery.Links = db.NewJSON(BroadcastLinks(body))
	}

	// Anything that can fail before the send comes before the claim, which moves the enrollment past this email.
	var message mail.Message
	if skip == "" && !repeat {
		if err := throttle(ctx); err != nil {
			return err
		}
		merge, err := marketingValues(ctx, contact, contact.Email, subject, delivery.Token)
		if err != nil {
			return err
		}
		maps.Copy(merge, DateValues(now.In(location)))
		message = marketingMessage(ctx, marketingEmail{
			From: mail.Addr(drip.FromAddress(), drip.FromName), ReplyTo: drip.ReplyTo,
			Subject: subject, Preheader: preheader, HTML: body, Text: text,
			TrackOpens: drip.TrackOpens, TrackClicks: drip.TrackClicks,
		}, delivery.Token, merge)
	}

	claimed := false
	err = db.Transaction(ctx, func(ctx context.Context) error {
		values := dripStepValues(following, more, now)
		values["cycle_year"], values["sent_through"], values["last_email_id"] = step.Cycle, email.DelayMinutes, email.ID
		values["updated_at"] = now
		count, err := samePlace(db.Table("drip_enrollments").WhereEq("id", enrollment.ID).WhereEq("status", models.DripActive), enrollment).
			Update(ctx, values)
		if err != nil || count == 0 {
			return err
		}
		claimed = true
		if repeat {
			return nil
		}
		if skip == "" {
			id, err := storeDripBody(ctx, body, text, now)
			if err != nil {
				return err
			}
			delivery.DripBodyID = &id
		}

		return model.Create(ctx, &delivery)
	})
	if err != nil || !claimed || repeat || skip != "" {
		return err
	}

	values := db.Values{"status": string(models.RecipientSent), "sent_at": now}
	if err := mail.To(mail.Addr(contact.Email)).Send(ctx, message); err != nil {
		if rejected, ok := errors.AsType[*mail.RejectedError](err); ok && !rejected.Permanent() {
			return errors.Join(err, returnToStep(ctx, enrollment, &sent, &delivery, now))
		} else if ok {
			values = db.Values{"status": string(models.RecipientFailed), "detail": rejected.Error()}
		} else {
			values = db.Values{"status": string(models.RecipientReview), "detail": uncertainDelivery}
		}
	}

	// A delivery event can arrive before the synchronous send returns.
	_, err = db.Table("drip_deliveries").WhereEq("id", delivery.ID).
		WhereEq("status", models.RecipientSending).Update(ctx, values)
	return err
}

// alreadyDelivered reports whether the enrollment got this email before, which happens when its delay is raised after
// it went out. Yearly drip campaigns send each email again the next year.
func alreadyDelivered(ctx context.Context, enrollment *models.DripEnrollment, email *models.DripEmail, now time.Time) (bool, error) {
	earlier := db.Table("drip_deliveries").WhereEq("drip_enrollment_id", enrollment.ID).WhereEq("drip_email_id", email.ID)
	if enrollment.DripCampaign.StartType == models.EveryYear {
		earlier = earlier.Where("created_at", ">", now.AddDate(0, -6, 0))
	}

	return earlier.Exists(ctx)
}

// returnToStep undoes the claim on an email the mail service turned away for now, so a retry sends it.
func returnToStep(ctx context.Context, enrollment, sent *models.DripEnrollment, delivery *models.DripDelivery, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		returned, err := samePlace(db.Table("drip_enrollments").WhereEq("id", enrollment.ID), sent).
			WhereIn("status", []models.DripEnrollmentStatus{models.DripActive, models.DripFinished}).
			Update(ctx, db.Values{
				"status": string(models.DripActive), "ended_at": nil, "next_send_at": now.Add(15 * time.Minute),
				"cycle_year": enrollment.CycleYear, "sent_through": enrollment.SentThrough, "last_email_id": enrollment.LastEmailID,
				"updated_at": now,
			})
		if err != nil || returned == 0 {
			return err
		}
		_, err = db.Table("drip_deliveries").WhereEq("id", delivery.ID).WhereEq("status", models.RecipientSending).Delete(ctx)

		return err
	})
}

// storeDripBody keeps the body a delivery is sent with. Deliveries with the same body share it.
func storeDripBody(ctx context.Context, html, text string, now time.Time) (int64, error) {
	sum := sha256.Sum256([]byte(html + "\x00" + text))
	hash := hex.EncodeToString(sum[:])
	if _, err := db.Table("drip_bodies").InsertOrIgnore(ctx, db.Values{"hash": hash, "html": html, "text": text, "created_at": now}); err != nil {
		return 0, err
	}

	return db.Table("drip_bodies").WhereEq("hash", hash).Value[int64](ctx, "id")
}

// samePlace limits an enrollment update to the place in the drip campaign the worker read, so a stale job does nothing.
func samePlace(q *db.Query, enrollment *models.DripEnrollment) *db.Query {
	if enrollment.CycleYear != nil {
		q = q.WhereEq("cycle_year", *enrollment.CycleYear)
	} else {
		q = q.WhereNull("cycle_year")
	}
	if enrollment.SentThrough != nil {
		q = q.WhereEq("sent_through", *enrollment.SentThrough)
	} else {
		q = q.WhereNull("sent_through")
	}
	if enrollment.LastEmailID != nil {
		return q.WhereEq("last_email_id", *enrollment.LastEmailID)
	}

	return q.WhereNull("last_email_id")
}

// DeliveryByToken finds the drip delivery a tracking, unsubscribe or preferences link belongs to.
func DeliveryByToken(ctx context.Context, token string) (models.DripDelivery, error) {
	return model.Query[models.DripDelivery]().
		With("drip_campaign", "contact.company").
		WhereEq("token", token).
		First(ctx)
}

// RecordDripOpen counts an open the same way broadcasts do.
func RecordDripOpen(ctx context.Context, delivery *models.DripDelivery, userAgent string) error {
	now := date.Now(ctx)
	machine := userAgent == "" || machineAgents.MatchString(userAgent) ||
		(delivery.SentAt != nil && now.Sub(*delivery.SentAt) < 10*time.Second)

	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.DripDelivery]().LockForUpdate().Find(ctx, delivery.ID)
		if err != nil {
			return err
		}
		if current.OpenedAt == nil {
			return model.Update(ctx, &current, db.Values{"opened_at": now, "machine_open": machine})
		}
		if current.MachineOpen && !machine {
			return model.Update(ctx, &current, db.Values{"machine_open": false})
		}

		return nil
	})
}

// RecordDripClick counts a click on the delivery's link at position (from 1) and returns where it goes.
func RecordDripClick(ctx context.Context, delivery *models.DripDelivery, position int) (target string, ok bool, err error) {
	links := delivery.Links.V
	if position < 1 || position > len(links) {
		return "", false, nil
	}
	values, err := marketingValues(ctx, delivery.Contact, delivery.Email, delivery.Subject, delivery.Token)
	if err != nil {
		return "", false, err
	}
	target = Merge(html.UnescapeString(links[position-1]), values, false)
	if !strings.HasPrefix(target, "https://") && !strings.HasPrefix(target, "http://") {
		return "", false, nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.DripDelivery]().LockForUpdate().Find(ctx, delivery.ID)
		if err != nil {
			return err
		}
		values := db.Values{"clicks": current.Clicks + 1, "machine_open": false}
		if current.ClickedAt == nil {
			values["clicked_at"] = now
		}
		if current.OpenedAt == nil {
			values["opened_at"] = now
		}

		return model.Update(ctx, &current, values)
	})

	return target, err == nil, err
}

// OptOutOfDripType opts the reader out of the subscription type the drip email was sent under.
func OptOutOfDripType(ctx context.Context, delivery *models.DripDelivery) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if delivery.ContactID != nil && delivery.SubscriptionTypeID != nil {
			contact, err := model.Query[models.Contact]().LockForUpdate().Find(ctx, *delivery.ContactID)
			if err != nil {
				return err
			}
			if preferenceContact(&contact, delivery.Email) != nil {
				if err := SetSubscription(ctx, contact.ID, *delivery.SubscriptionTypeID, false, "Unsubscribe link"); err != nil {
					return err
				}
			}
		}
		if delivery.UnsubscribedAt != nil {
			return nil
		}

		return model.Update(ctx, delivery, db.Values{"unsubscribed_at": date.Now(ctx)})
	})
}

func updateDelivery(ctx context.Context, delivery *models.DripDelivery, values db.Values) error {
	if delivery == nil {
		return nil
	}

	switch delivery.Status {
	case models.RecipientSending, models.RecipientReview, models.RecipientUnknown:
		values["sent_at"] = delivery.WorkAt
		if _, ok := values["detail"]; !ok {
			values["detail"] = nil
		}
		if _, ok := values["status"]; !ok {
			values["status"] = string(models.RecipientSent)
		}
	}
	return model.Update(ctx, delivery, values)
}
