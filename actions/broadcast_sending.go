package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/rate"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
)

const batchSize = 100

func UpdateBroadcastDraft(ctx context.Context, draft *models.Broadcast, field string, changes db.Values) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		current, err := model.Query[models.Broadcast]().LockForUpdate().Find(tx, draft.ID)
		if err != nil {
			return err
		}
		if current.Status != models.BroadcastDraft || !current.UpdatedAt.Equal(draft.UpdatedAt) {
			return Invalid(field, "The broadcast changed. Reload it before continuing.")
		}

		return model.Update(tx, &current, changes)
	})
}

func TestedTemplate(broadcast *models.Broadcast, template *models.Template) bool {
	return broadcast.LastTestSentAt != nil && broadcast.HTML != nil && broadcast.Text != nil &&
		*broadcast.HTML == template.HTML && *broadcast.Text == template.Text
}

// BroadcastProblems lists what stops the broadcast from being scheduled, in the editor's checklist wording.
func BroadcastProblems(ctx context.Context, broadcast *models.Broadcast) ([]string, error) {
	problems := []string{}

	verified, err := model.Query[models.SendingDomain]().
		WhereEq("domain", broadcast.FromDomain).
		WhereEq("status", models.DomainVerified).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !verified || broadcast.FromLocal == "" {
		problems = append(problems, "Choose a verified sending domain.")
	}
	if broadcast.Subject == "" || broadcast.Preheader == "" {
		problems = append(problems, "Add a subject and preheader.")
	}
	if broadcast.ListID == nil {
		problems = append(problems, "Choose a list or segment.")
	}
	if broadcast.SubscriptionTypeID == nil {
		problems = append(problems, "Choose a subscription type.")
	}
	if broadcast.TemplateID == nil {
		problems = append(problems, "Choose a template.")
	} else {
		template, err := model.Find[models.Template](ctx, *broadcast.TemplateID)
		if err != nil {
			return nil, err
		}
		if !HasUnsubscribeLink(template.HTML) {
			problems = append(problems, "Add an unsubscribe link to the template.")
		}
		if broadcast.LastTestSentAt != nil && !TestedTemplate(broadcast, &template) {
			problems = append(problems, "The template changed. Send another test email.")
		}
	}
	if broadcast.LastTestSentAt == nil {
		problems = append(problems, "Send a test email first.")
	}

	return problems, nil
}

// StartDueBroadcasts starts every scheduled broadcast whose time has come. The scheduler runs it every minute.
func StartDueBroadcasts(ctx context.Context) error {
	due, err := model.Query[models.Broadcast]().
		WhereEq("status", models.BroadcastScheduled).
		Where("scheduled_at", "<=", date.Now(ctx)).
		Get(ctx)
	if err != nil {
		return err
	}

	var errs []error
	for _, broadcast := range due {
		if err := StartBroadcast(ctx, &broadcast); err != nil {
			errs = append(errs, fmt.Errorf("broadcast %d: %w", broadcast.ID, err))
		}
	}

	return errors.Join(errs...)
}

// Resolve the audience at send time while keeping the email approved at scheduling.
func StartBroadcast(ctx context.Context, broadcast *models.Broadcast) error {
	if broadcast.ListID == nil || broadcast.SubscriptionTypeID == nil {
		return errors.New("broadcast needs an audience and subscription type")
	}
	now := date.Now(ctx)
	changes := db.Values{"status": string(models.BroadcastSending), "started_at": now, "sort_at": now}
	if broadcast.ScheduledAt == nil {
		if broadcast.TemplateID == nil {
			return errors.New("choose a template before starting the broadcast")
		}
		template, err := model.Find[models.Template](ctx, *broadcast.TemplateID)
		if err != nil {
			return err
		}
		changes["html"] = Sections(template.HTML, false)
		changes["text"] = Sections(template.Text, false)
	} else {
		if broadcast.ScheduledAt.After(now) {
			return nil
		}
		if broadcast.HTML == nil || broadcast.Text == nil {
			return errors.New("broadcast has no tested content. Cancel the schedule and send a new test")
		}
		changes["html"] = Sections(*broadcast.HTML, false)
		changes["text"] = Sections(*broadcast.Text, false)
	}
	list, err := model.Find[models.List](ctx, *broadcast.ListID)
	if err != nil {
		return err
	}
	if list.Kind == models.SegmentList {
		if err := RefreshSegment(ctx, &list); err != nil {
			return err
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		claim := db.Table("broadcasts").
			WhereEq("id", broadcast.ID).
			WhereEq("status", models.BroadcastScheduled)
		if broadcast.ScheduledAt == nil {
			claim = claim.WhereNull("scheduled_at")
		} else {
			claim = claim.WhereEq("scheduled_at", *broadcast.ScheduledAt)
		}
		claimed, err := claim.Update(ctx, changes)
		if err != nil || claimed == 0 {
			return err
		}

		members, err := db.Table("list_members").WhereEq("list_id", list.ID).Count(ctx)
		if err != nil {
			return err
		}

		recipients := db.Table("contacts").
			WhereIn("id", db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)).
			Scope(MarketingAudience(*broadcast.SubscriptionTypeID)).
			Select("id", "email")
		type recipient struct {
			ID    int64  `db:"id"`
			Email string `db:"email"`
		}
		total := 0
		for chunk, err := range recipients.ChunkByID[recipient](ctx, 500, "id") {
			if err != nil {
				return err
			}
			rows := make([]db.Values, len(chunk))
			for i, contact := range chunk {
				rows[i] = db.Values{
					"broadcast_id": broadcast.ID, "contact_id": contact.ID, "email": contact.Email,
					"token": recipientToken(), "status": string(models.RecipientQueued), "work_at": now,
				}
			}
			if err := db.Table("broadcast_recipients").Insert(ctx, rows...); err != nil {
				return err
			}
			total += len(chunk)
		}

		totals := BroadcastTotals(total, 0, 0)
		totals["skipped_count"] = int(members) - total
		if _, err := db.Table("broadcasts").WhereEq("id", broadcast.ID).Update(ctx, totals); err != nil {
			return err
		}

		if total == 0 {
			return finishBroadcast(ctx, broadcast.ID)
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			return dispatchRecipients(ctx, broadcast.ID)
		})
	})
}

// SendBroadcastBatch sends a broadcast to up to 100 recipients. Recipients that were already sent are skipped, so a retried batch doesn't send twice.
type SendBroadcastBatch struct {
	BroadcastID  int64
	RecipientIDs []int64
}

func (SendBroadcastBatch) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, MaxErrors: 5, Backoff: sendBackoff}
}

func (j SendBroadcastBatch) Handle(ctx context.Context) error {
	broadcast, err := model.Find[models.Broadcast](ctx, j.BroadcastID)
	if err != nil {
		return err
	}

	if broadcast.Status != models.BroadcastSending {
		return nil
	}
	recipients, err := model.Query[models.BroadcastRecipient]().
		With("contact.company").
		WhereEq("broadcast_id", broadcast.ID).
		WhereIn("id", j.RecipientIDs).
		WhereEq("status", models.RecipientQueued).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, recipient := range recipients {
		if err := throttle(ctx); err != nil {
			return err
		}
		if err := sendToRecipient(ctx, &broadcast, &recipient); err != nil {
			return err
		}
	}

	return finishBroadcast(ctx, broadcast.ID)
}

// sendBackoff waits out a mail provider that's busy or over its quota.
var sendBackoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute}

// throttle keeps every worker together under the SES account's send rate. Other mailers aren't throttled.
func throttle(ctx context.Context) error {
	if config.From(ctx).Mail.Mailer != "ses" {
		return nil
	}

	perSecond, err := cache.Remember(ctx, "ses:max-send-rate", time.Hour, func(ctx context.Context) (int, error) {
		account, err := services.From(ctx).SES.GetAccount(ctx, nil)
		if err != nil {
			return 0, err
		}

		return max(1, int(account.SendQuota.MaxSendRate)), nil
	})
	if err != nil {
		return err
	}

	_, err = rate.Attempt(ctx, "ses:send", rate.PerSecond(perSecond))

	return err
}

func MarketingAudience(typeID int64) func(*db.Query) *db.Query {
	return func(q *db.Query) *db.Query {
		choices := func(subscribed bool) *db.Query {
			return db.Table("contact_subscriptions").Select("contact_id").
				WhereEq("subscription_type_id", typeID).WhereEq("subscribed", subscribed)
		}
		allowUnspecified := db.Table("settings").WhereEq("require_opt_in", false)

		return q.WhereNull("hidden_at").
			WhereNotIn("normalized_email", db.Table("suppressions").Select("email")).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("id", choices(true)).OrWhereGroup(func(q *db.Query) *db.Query {
					return q.WhereExists(allowUnspecified).WhereNotIn("id", choices(false))
				})
			})
	}
}

func sendToRecipient(ctx context.Context, broadcast *models.Broadcast, recipient *models.BroadcastRecipient) error {
	if recipient.ContactID == nil || broadcast.SubscriptionTypeID == nil {
		return skipRecipient(ctx, recipient, "The contact or subscription type was removed.")
	}
	eligible, err := db.Table("contacts").
		WhereEq("id", *recipient.ContactID).
		WhereEq("normalized_email", models.NormalizeEmail(recipient.Email)).
		Scope(MarketingAudience(*broadcast.SubscriptionTypeID)).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !eligible {
		reason, err := marketingSkipReason(ctx, *recipient.ContactID, recipient.Email, *broadcast.SubscriptionTypeID)
		if err != nil {
			return err
		}
		return skipRecipient(ctx, recipient, reason)
	}
	now := date.Now(ctx)
	location, err := InstallLocation(ctx)
	if err != nil {
		return err
	}
	message, err := BroadcastMessage(ctx, broadcast, recipient, now.In(location))
	if err != nil {
		return err
	}

	claimed, err := db.Table("broadcast_recipients").WhereEq("id", recipient.ID).
		WhereEq("status", models.RecipientQueued).
		Update(ctx, db.Values{"status": string(models.RecipientSending), "work_at": now, "detail": nil})
	if err != nil || claimed == 0 {
		return err
	}

	values := db.Values{"status": string(models.RecipientSent), "sent_at": now}
	err = mail.To(mail.Addr(recipient.Email)).Send(ctx, message)
	if err != nil {
		if rejected, ok := errors.AsType[*mail.RejectedError](err); ok && !rejected.Permanent() {
			_, requeued := db.Table("broadcast_recipients").WhereEq("id", recipient.ID).
				WhereEq("status", models.RecipientSending).
				Update(ctx, db.Values{"status": string(models.RecipientQueued), "detail": "The email service is busy. Waiting to try again."})
			return errors.Join(err, requeued)
		} else if ok {
			values = db.Values{"status": string(models.RecipientFailed), "detail": rejected.Error()}
		} else {
			values = db.Values{"status": string(models.RecipientReview), "detail": uncertainDelivery}
		}
	}

	// A delivery event can arrive before the synchronous send returns.
	_, err = db.Table("broadcast_recipients").WhereEq("id", recipient.ID).
		WhereEq("status", models.RecipientSending).Update(ctx, values)
	return err
}

func marketingSkipReason(ctx context.Context, contactID int64, email string, typeID int64) (string, error) {
	suppression, err := FindSuppression(ctx, email)
	if err != nil {
		return "", err
	}
	if suppression != nil {
		return "This email address is suppressed.", nil
	}
	current, err := db.Table("contacts").WhereEq("id", contactID).
		WhereEq("normalized_email", models.NormalizeEmail(email)).Exists(ctx)
	if err != nil {
		return "", err
	}
	if !current {
		return "The contact was removed or their address changed.", nil
	}
	hidden, err := db.Table("contacts").WhereEq("id", contactID).WhereNotNull("hidden_at").Exists(ctx)
	if err != nil {
		return "", err
	}
	if hidden {
		return "The contact's lead was rejected.", nil
	}
	optedOut, err := db.Table("contact_subscriptions").WhereEq("contact_id", contactID).
		WhereEq("subscription_type_id", typeID).WhereEq("subscribed", false).Exists(ctx)
	if err != nil {
		return "", err
	}
	if optedOut {
		return "The contact opted out of this email type.", nil
	}
	return "This email type requires an opt-in.", nil
}

func skipRecipient(ctx context.Context, recipient *models.BroadcastRecipient, reason string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		changed, err := db.Table("broadcast_recipients").
			WhereEq("id", recipient.ID).
			WhereEq("status", models.RecipientQueued).
			Update(tx, db.Values{"status": string(models.RecipientSkipped), "detail": reason})
		if err != nil || changed == 0 {
			return err
		}

		return adjustBroadcastTotals(tx, recipient.BroadcastID, 0, 0, 1)
	})
}

var hrefPattern = regexp.MustCompile(`(?i)(<a\s[^>]*?href\s*=\s*")([^"]+)(")`)

// BroadcastLinks lists the broadcast's tracked links in order. Click URLs point at a link by its position.
func BroadcastLinks(html string) []string {
	links := []string{}
	for _, match := range hrefPattern.FindAllStringSubmatch(html, -1) {
		if trackable(match[2]) {
			links = append(links, match[2])
		}
	}

	return links
}

func trackable(href string) bool {
	if tag := mergeTag.FindStringSubmatch(href); tag != nil && (tag[1] == "unsubscribe_url" || tag[1] == "preferences_url" || tag[1] == "webversion_url") {
		return false
	}

	return absoluteLink.MatchString(href)
}

var absoluteLink = regexp.MustCompile(`(?i)^(https?://|\{\{)`)

// BroadcastMessage builds the email one recipient gets, with their merge values, tracking and unsubscribe headers.
// The date merge fields use sentAt as it is, so pass it in the install's timezone.
func BroadcastMessage(ctx context.Context, broadcast *models.Broadcast, recipient *models.BroadcastRecipient, sentAt time.Time) (mail.Message, error) {
	values, err := RecipientValues(ctx, broadcast, recipient)
	if err != nil {
		return mail.Message{}, err
	}
	maps.Copy(values, DateValues(sentAt))

	return marketingMessage(ctx, marketingEmail{
		From: mail.Addr(broadcast.FromAddress(), broadcast.FromName), ReplyTo: broadcast.ReplyTo,
		Subject: broadcast.Subject, Preheader: broadcast.Preheader, HTML: *broadcast.HTML, Text: *broadcast.Text,
		TrackOpens: broadcast.TrackOpens, TrackClicks: broadcast.TrackClicks,
	}, recipient.Token, values), nil
}

type marketingEmail struct {
	From        mail.Address
	ReplyTo     *string
	Subject     string
	Preheader   string
	HTML        string
	Text        string
	TrackOpens  bool
	TrackClicks bool
}

// marketingMessage builds a broadcast or drip email for the recipient whose token is given.
func marketingMessage(ctx context.Context, email marketingEmail, token string, values map[string]string) mail.Message {
	html := WithPreheader(email.HTML, email.Preheader)
	if email.TrackClicks {
		position := 0
		html = hrefPattern.ReplaceAllStringFunc(html, func(anchor string) string {
			parts := hrefPattern.FindStringSubmatch(anchor)
			if !trackable(parts[2]) {
				return anchor
			}
			position++

			return parts[1] + urls.To(ctx, "/c/"+token+"/"+strconv.Itoa(position)) + parts[3]
		})
	}
	html = Merge(html, values, true)
	if email.TrackOpens {
		pixel := `<img src="` + urls.To(ctx, "/o/"+token) + `" width="1" height="1" alt="" style="display:block;border:0">`
		if location := closingBody.FindStringIndex(html); location != nil {
			html = html[:location[0]] + pixel + html[location[0]:]
		} else {
			html += pixel
		}
	}

	message := mail.Message{
		From:    email.From,
		Subject: Merge(email.Subject, values, false),
		HTML:    html,
		Text:    Merge(email.Text, values, false),
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + values["unsubscribe_url"] + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
		Tags: map[string]string{"waystation_recipient": token},
	}
	if email.ReplyTo != nil {
		message.ReplyTo = []mail.Address{mail.Addr(*email.ReplyTo)}
	}

	return message
}

var closingBody = regexp.MustCompile(`(?i)</body>`)

// RecipientValues fills every merge field for one recipient. A recipient whose contact was deleted only has an email.
func RecipientValues(ctx context.Context, broadcast *models.Broadcast, recipient *models.BroadcastRecipient) (map[string]string, error) {
	return marketingValues(ctx, recipient.Contact, recipient.Email, broadcast.Subject, recipient.Token)
}

func marketingValues(ctx context.Context, contact *models.Contact, email, subject, token string) (map[string]string, error) {
	brand, err := CurrentBrand(ctx)
	if err != nil {
		return nil, err
	}

	values := map[string]string{"contact.email": email}
	if contact != nil {
		values = MergeValues(contact, contact.Company)
	}
	values["email.subject"] = subject
	values["unsubscribe_url"] = urls.To(ctx, "/u/"+token)
	values["preferences_url"] = urls.To(ctx, "/preferences/"+token)
	values["webversion_url"] = urls.To(ctx, "/w/"+token)
	maps.Copy(values, BrandValues(brand))

	return values, nil
}

// finishBroadcast marks the broadcast sent once no recipient is waiting.
func finishBroadcast(ctx context.Context, broadcastID int64) error {
	waiting := db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcastID).
		WhereIn("status", []models.RecipientStatus{models.RecipientQueued, models.RecipientSending, models.RecipientReview})
	finished, err := db.Table("broadcasts").
		WhereEq("id", broadcastID).
		WhereEq("status", models.BroadcastSending).
		WhereNotExists(waiting).
		Update(ctx, db.Values{"status": string(models.BroadcastSent), "finished_at": date.Now(ctx)})
	if err != nil || finished == 0 {
		return err
	}

	return NotifySlack(ctx, models.SlackBroadcastSent, broadcastID, "")
}

// BroadcastTotals is the stored recipient, open and click totals with the rates the broadcast list sorts by.
func BroadcastTotals(recipients, opened, clicked int) db.Values {
	values := db.Values{"recipients_count": recipients, "opened_count": opened, "clicked_count": clicked, "open_rate": nil, "click_rate": nil}
	if recipients > 0 {
		values["open_rate"] = float64(opened) / float64(recipients)
		values["click_rate"] = float64(clicked) / float64(recipients)
	}

	return values
}

func adjustBroadcastTotals(ctx context.Context, broadcastID int64, opened, clicked, skipped int) error {
	if opened == 0 && clicked == 0 && skipped == 0 {
		return nil
	}
	broadcast, err := model.Query[models.Broadcast]().WhereEq("id", broadcastID).LockForUpdate().First(ctx)
	if err != nil {
		return err
	}
	totals := BroadcastTotals(broadcast.RecipientsCount-skipped, broadcast.OpenedCount+opened, broadcast.ClickedCount+clicked)
	totals["skipped_count"] = broadcast.SkippedCount + skipped
	_, err = db.Table("broadcasts").WhereEq("id", broadcastID).Update(ctx, totals)

	return err
}

// recipientToken makes the unguessable token in a recipient's tracking and unsubscribe links.
func recipientToken() string {
	token := make([]byte, 16)
	rand.Read(token)

	return hex.EncodeToString(token)
}
