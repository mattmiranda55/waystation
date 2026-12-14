package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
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

func UpdateCampaignDraft(ctx context.Context, draft *models.Campaign, field string, changes db.Values) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		current, err := model.Query[models.Campaign]().LockForUpdate().Find(tx, draft.ID)
		if err != nil {
			return err
		}
		if current.Status != models.CampaignDraft || !current.UpdatedAt.Equal(draft.UpdatedAt) {
			return Invalid(field, "The campaign changed. Reload it before continuing.")
		}

		return model.Update(tx, &current, changes)
	})
}

func TestedTemplate(campaign *models.Campaign, template *models.Template) bool {
	return campaign.LastTestSentAt != nil && campaign.HTML != nil && campaign.Text != nil &&
		*campaign.HTML == template.HTML && *campaign.Text == template.Text
}

// CampaignProblems lists what stops the campaign from being scheduled, in the editor's checklist wording.
func CampaignProblems(ctx context.Context, campaign *models.Campaign) ([]string, error) {
	problems := []string{}

	verified, err := model.Query[models.SendingDomain]().
		WhereEq("domain", campaign.FromDomain).
		WhereEq("status", models.DomainVerified).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !verified || campaign.FromLocal == "" {
		problems = append(problems, "Choose a verified sending domain.")
	}
	if campaign.Subject == "" || campaign.Preheader == "" {
		problems = append(problems, "Add a subject and preheader.")
	}
	if campaign.ListID == nil {
		problems = append(problems, "Choose a list or segment.")
	}
	if campaign.SubscriptionTypeID == nil {
		problems = append(problems, "Choose a subscription type.")
	}
	if campaign.TemplateID == nil {
		problems = append(problems, "Choose a template.")
	} else {
		template, err := model.Find[models.Template](ctx, *campaign.TemplateID)
		if err != nil {
			return nil, err
		}
		if !HasUnsubscribeLink(template.HTML) {
			problems = append(problems, "Add an unsubscribe link to the template.")
		}
		if campaign.LastTestSentAt != nil && !TestedTemplate(campaign, &template) {
			problems = append(problems, "The template changed. Send another test email.")
		}
	}
	if campaign.LastTestSentAt == nil {
		problems = append(problems, "Send a test email first.")
	}

	return problems, nil
}

// StartDueCampaigns starts every scheduled campaign whose time has come. The scheduler runs it every minute.
func StartDueCampaigns(ctx context.Context) error {
	due, err := model.Query[models.Campaign]().
		WhereEq("status", models.CampaignScheduled).
		Where("scheduled_at", "<=", date.Now(ctx)).
		Get(ctx)
	if err != nil {
		return err
	}

	var errs []error
	for _, campaign := range due {
		if err := StartCampaign(ctx, &campaign); err != nil {
			errs = append(errs, fmt.Errorf("campaign %d: %w", campaign.ID, err))
		}
	}

	return errors.Join(errs...)
}

// Resolve the audience at send time while keeping the email approved at scheduling.
func StartCampaign(ctx context.Context, campaign *models.Campaign) error {
	if campaign.ListID == nil || campaign.SubscriptionTypeID == nil {
		return errors.New("campaign needs an audience and subscription type")
	}
	now := date.Now(ctx)
	changes := db.Values{"status": string(models.CampaignSending), "started_at": now, "sort_at": now}
	if campaign.ScheduledAt == nil {
		if campaign.TemplateID == nil {
			return errors.New("choose a template before starting the campaign")
		}
		template, err := model.Find[models.Template](ctx, *campaign.TemplateID)
		if err != nil {
			return err
		}
		changes["html"] = template.HTML
		changes["text"] = template.Text
	} else {
		if campaign.ScheduledAt.After(now) {
			return nil
		}
		if campaign.HTML == nil || campaign.Text == nil {
			return errors.New("campaign has no tested content. Cancel the schedule and send a new test")
		}
	}
	list, err := model.Find[models.List](ctx, *campaign.ListID)
	if err != nil {
		return err
	}
	if list.Kind == models.SegmentList {
		if err := RefreshSegment(ctx, &list); err != nil {
			return err
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		claim := db.Table("campaigns").
			WhereEq("id", campaign.ID).
			WhereEq("status", models.CampaignScheduled)
		if campaign.ScheduledAt == nil {
			claim = claim.WhereNull("scheduled_at")
		} else {
			claim = claim.WhereEq("scheduled_at", *campaign.ScheduledAt)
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
			Scope(MarketingAudience(*campaign.SubscriptionTypeID)).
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
					"campaign_id": campaign.ID, "contact_id": contact.ID, "email": contact.Email,
					"token": recipientToken(), "status": string(models.RecipientQueued), "work_at": now,
				}
			}
			if err := db.Table("campaign_recipients").Insert(ctx, rows...); err != nil {
				return err
			}
			total += len(chunk)
		}

		totals := CampaignTotals(total, 0, 0)
		totals["skipped_count"] = int(members) - total
		if _, err := db.Table("campaigns").WhereEq("id", campaign.ID).Update(ctx, totals); err != nil {
			return err
		}

		if total == 0 {
			return finishCampaign(ctx, campaign.ID)
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			return dispatchRecipients(ctx, campaign.ID)
		})
	})
}

// SendCampaignBatch sends a campaign to up to 100 recipients. Recipients that were already sent are skipped, so a retried batch doesn't send twice.
type SendCampaignBatch struct {
	CampaignID   int64
	RecipientIDs []int64
}

func (SendCampaignBatch) JobOptions() queue.Options {
	return queue.Options{RetryFor: 24 * time.Hour, MaxErrors: 5}
}

func (j SendCampaignBatch) Handle(ctx context.Context) error {
	campaign, err := model.Find[models.Campaign](ctx, j.CampaignID)
	if err != nil {
		return err
	}

	if campaign.Status != models.CampaignSending {
		return nil
	}
	recipients, err := model.Query[models.CampaignRecipient]().
		With("contact.company").
		WhereEq("campaign_id", campaign.ID).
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
		if err := sendToRecipient(ctx, &campaign, &recipient); err != nil {
			return err
		}
	}

	return finishCampaign(ctx, campaign.ID)
}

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

		return q.WhereNotIn("normalized_email", db.Table("suppressions").Select("email")).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("id", choices(true)).OrWhereGroup(func(q *db.Query) *db.Query {
					return q.WhereExists(allowUnspecified).WhereNotIn("id", choices(false))
				})
			})
	}
}

func sendToRecipient(ctx context.Context, campaign *models.Campaign, recipient *models.CampaignRecipient) error {
	if recipient.ContactID == nil || campaign.SubscriptionTypeID == nil {
		return skipRecipient(ctx, recipient, "The contact or subscription type was removed.")
	}
	eligible, err := db.Table("contacts").
		WhereEq("id", *recipient.ContactID).
		WhereEq("normalized_email", models.NormalizeEmail(recipient.Email)).
		Scope(MarketingAudience(*campaign.SubscriptionTypeID)).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !eligible {
		reason, err := marketingSkipReason(ctx, recipient, *campaign.SubscriptionTypeID)
		if err != nil {
			return err
		}
		return skipRecipient(ctx, recipient, reason)
	}
	message := CampaignMessage(ctx, campaign, recipient)

	now := date.Now(ctx)
	claimed, err := db.Table("campaign_recipients").WhereEq("id", recipient.ID).
		WhereEq("status", models.RecipientQueued).
		Update(ctx, db.Values{"status": string(models.RecipientSending), "work_at": now, "detail": nil})
	if err != nil || claimed == 0 {
		return err
	}

	values := db.Values{"status": string(models.RecipientSent), "sent_at": now}
	err = mail.To(mail.Addr(recipient.Email)).Send(ctx, message)
	if err != nil {
		if rejected, ok := errors.AsType[*mail.RejectedError](err); ok {
			values = db.Values{"status": string(models.RecipientFailed), "detail": rejected.Error()}
		} else {
			values = db.Values{"status": string(models.RecipientReview), "detail": uncertainDelivery}
		}
	}

	// A delivery event can arrive before the synchronous send returns.
	_, err = db.Table("campaign_recipients").WhereEq("id", recipient.ID).
		WhereEq("status", models.RecipientSending).Update(ctx, values)
	return err
}

func marketingSkipReason(ctx context.Context, recipient *models.CampaignRecipient, typeID int64) (string, error) {
	suppression, err := FindSuppression(ctx, recipient.Email)
	if err != nil {
		return "", err
	}
	if suppression != nil {
		return "This email address is suppressed.", nil
	}
	current, err := db.Table("contacts").WhereEq("id", *recipient.ContactID).
		WhereEq("normalized_email", models.NormalizeEmail(recipient.Email)).Exists(ctx)
	if err != nil {
		return "", err
	}
	if !current {
		return "The contact was removed or their address changed.", nil
	}
	optedOut, err := db.Table("contact_subscriptions").WhereEq("contact_id", *recipient.ContactID).
		WhereEq("subscription_type_id", typeID).WhereEq("subscribed", false).Exists(ctx)
	if err != nil {
		return "", err
	}
	if optedOut {
		return "The contact opted out of this email type.", nil
	}
	return "This email type requires an opt-in.", nil
}

func skipRecipient(ctx context.Context, recipient *models.CampaignRecipient, reason string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		changed, err := db.Table("campaign_recipients").
			WhereEq("id", recipient.ID).
			WhereEq("status", models.RecipientQueued).
			Update(tx, db.Values{"status": string(models.RecipientSkipped), "detail": reason})
		if err != nil || changed == 0 {
			return err
		}

		return adjustCampaignTotals(tx, recipient.CampaignID, 0, 0, 1)
	})
}

var hrefPattern = regexp.MustCompile(`(?i)(<a\s[^>]*?href\s*=\s*")([^"]+)(")`)

// CampaignLinks lists the campaign's tracked links in order. Click URLs point at a link by its position.
func CampaignLinks(html string) []string {
	links := []string{}
	for _, match := range hrefPattern.FindAllStringSubmatch(html, -1) {
		if trackable(match[2]) {
			links = append(links, match[2])
		}
	}

	return links
}

func trackable(href string) bool {
	if tag := mergeTag.FindStringSubmatch(href); tag != nil && (tag[1] == "unsubscribe_url" || tag[1] == "preferences_url") {
		return false
	}

	return absoluteLink.MatchString(href)
}

var absoluteLink = regexp.MustCompile(`(?i)^(https?://|\{\{)`)

// CampaignMessage builds the email one recipient gets, with their merge values, tracking and unsubscribe headers.
func CampaignMessage(ctx context.Context, campaign *models.Campaign, recipient *models.CampaignRecipient) mail.Message {
	values := RecipientValues(ctx, campaign, recipient)

	html := WithPreheader(*campaign.HTML, campaign.Preheader)
	if campaign.TrackClicks {
		position := 0
		html = hrefPattern.ReplaceAllStringFunc(html, func(anchor string) string {
			parts := hrefPattern.FindStringSubmatch(anchor)
			if !trackable(parts[2]) {
				return anchor
			}
			position++

			return parts[1] + urls.To(ctx, "/c/"+recipient.Token+"/"+strconv.Itoa(position)) + parts[3]
		})
	}
	html = Merge(html, values, true)
	if campaign.TrackOpens {
		pixel := `<img src="` + urls.To(ctx, "/o/"+recipient.Token) + `" width="1" height="1" alt="" style="display:block;border:0">`
		if location := closingBody.FindStringIndex(html); location != nil {
			html = html[:location[0]] + pixel + html[location[0]:]
		} else {
			html += pixel
		}
	}

	message := mail.Message{
		From:    mail.Addr(campaign.FromAddress(), campaign.FromName),
		Subject: Merge(campaign.Subject, values, false),
		HTML:    html,
		Text:    Merge(*campaign.Text, values, false),
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + values["unsubscribe_url"] + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
		Tags: map[string]string{"waystation_recipient": recipient.Token},
	}
	if campaign.ReplyTo != nil {
		message.ReplyTo = []mail.Address{mail.Addr(*campaign.ReplyTo)}
	}

	return message
}

var closingBody = regexp.MustCompile(`(?i)</body>`)

// RecipientValues fills every merge field for one recipient. A recipient whose contact was deleted only has an email.
func RecipientValues(ctx context.Context, campaign *models.Campaign, recipient *models.CampaignRecipient) map[string]string {
	values := map[string]string{"contact.email": recipient.Email}
	if recipient.Contact != nil {
		values = MergeValues(recipient.Contact, recipient.Contact.Company)
	}
	values["campaign.subject"] = campaign.Subject
	values["unsubscribe_url"] = urls.To(ctx, "/u/"+recipient.Token)
	values["preferences_url"] = urls.To(ctx, "/preferences/"+recipient.Token)

	return values
}

// finishCampaign marks the campaign sent once no recipient is waiting.
func finishCampaign(ctx context.Context, campaignID int64) error {
	waiting := db.Table("campaign_recipients").WhereEq("campaign_id", campaignID).
		WhereIn("status", []models.RecipientStatus{models.RecipientQueued, models.RecipientSending, models.RecipientReview})
	finished, err := db.Table("campaigns").
		WhereEq("id", campaignID).
		WhereEq("status", models.CampaignSending).
		WhereNotExists(waiting).
		Update(ctx, db.Values{"status": string(models.CampaignSent), "finished_at": date.Now(ctx)})
	if err != nil || finished == 0 {
		return err
	}

	return NotifySlack(ctx, models.SlackCampaignSent, campaignID, "")
}

// CampaignTotals is the stored recipient, open and click totals with the rates the campaign list sorts by.
func CampaignTotals(recipients, opened, clicked int) db.Values {
	values := db.Values{"recipients_count": recipients, "opened_count": opened, "clicked_count": clicked, "open_rate": nil, "click_rate": nil}
	if recipients > 0 {
		values["open_rate"] = float64(opened) / float64(recipients)
		values["click_rate"] = float64(clicked) / float64(recipients)
	}

	return values
}

func adjustCampaignTotals(ctx context.Context, campaignID int64, opened, clicked, skipped int) error {
	if opened == 0 && clicked == 0 && skipped == 0 {
		return nil
	}
	campaign, err := model.Query[models.Campaign]().WhereEq("id", campaignID).LockForUpdate().First(ctx)
	if err != nil {
		return err
	}
	totals := CampaignTotals(campaign.RecipientsCount-skipped, campaign.OpenedCount+opened, campaign.ClickedCount+clicked)
	totals["skipped_count"] = campaign.SkippedCount + skipped
	_, err = db.Table("campaigns").WhereEq("id", campaignID).Update(ctx, totals)

	return err
}

// recipientToken makes the unguessable token in a recipient's tracking and unsubscribe links.
func recipientToken() string {
	token := make([]byte, 16)
	rand.Read(token)

	return hex.EncodeToString(token)
}
