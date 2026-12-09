package actions

import (
	"context"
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

// StartCampaign snapshots the template and the audience, then queues the sends in batches.
// Suppressed contacts and those who opted out of the subscription type are skipped.
func StartCampaign(ctx context.Context, campaign *models.Campaign) error {
	list, err := model.Find[models.List](ctx, *campaign.ListID)
	if err != nil {
		return err
	}
	if list.Kind == models.SegmentList {
		if err := RefreshSegment(ctx, &list); err != nil {
			return err
		}
	}

	template, err := model.Find[models.Template](ctx, *campaign.TemplateID)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := db.Table("campaigns").
			WhereEq("id", campaign.ID).
			WhereEq("status", models.CampaignScheduled).
			Update(ctx, db.Values{
				"status":     string(models.CampaignSending),
				"started_at": date.Now(ctx),
				"html":       template.HTML,
				"text":       template.Text,
			})
		if err != nil || claimed == 0 {
			return err
		}

		members, err := db.Table("list_members").WhereEq("list_id", list.ID).Count(ctx)
		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, `
			insert into campaign_recipients (campaign_id, contact_id, email, token, status)
			select distinct on (contacts.normalized_email)
				cast(? as bigint), contacts.id, contacts.email, replace(gen_random_uuid()::text, '-', ''), 'queued'
			from list_members
			join contacts on contacts.id = list_members.contact_id
			where list_members.list_id = ?
				and contacts.normalized_email not in (select email from suppressions)
				and not exists (
					select 1 from contact_subscriptions
					where contact_subscriptions.contact_id = contacts.id
						and contact_subscriptions.subscription_type_id = ?
						and not contact_subscriptions.subscribed
				)
			order by contacts.normalized_email, contacts.id`,
			campaign.ID, list.ID, *campaign.SubscriptionTypeID)
		if err != nil {
			return err
		}

		ids, err := db.Table("campaign_recipients").WhereEq("campaign_id", campaign.ID).OrderBy("id").Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		if _, err := db.Table("campaigns").WhereEq("id", campaign.ID).Update(ctx, db.Values{"skipped_count": int(members) - len(ids)}); err != nil {
			return err
		}

		for start := 0; start < len(ids); start += batchSize {
			batch := SendCampaignBatch{CampaignID: campaign.ID, RecipientIDs: ids[start:min(start+batchSize, len(ids))]}
			if _, err := queue.Dispatch(ctx, batch); err != nil {
				return err
			}
		}

		return finishCampaign(ctx, campaign.ID)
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

	recipients, err := model.Query[models.CampaignRecipient]().
		With("contact.company").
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

func sendToRecipient(ctx context.Context, campaign *models.Campaign, recipient *models.CampaignRecipient) error {
	message := CampaignMessage(ctx, campaign, recipient)

	now := date.Now(ctx)
	values := db.Values{"status": string(models.RecipientSent), "sent_at": now}
	err := mail.To(mail.Addr(recipient.Email)).Send(ctx, message)
	if err != nil {
		detail := err.Error()
		values = db.Values{"status": string(models.RecipientFailed), "detail": detail}
	}

	return model.Update(ctx, recipient, values)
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
		pixel := `<img src="` + urls.To(ctx, "/o/"+recipient.Token+".gif") + `" width="1" height="1" alt="" style="display:block;border:0">`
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
	_, err := db.Exec(ctx, `
		update campaigns set status = 'sent', finished_at = cast(? as timestamp)
		where id = ? and status = 'sending'
			and not exists (select 1 from campaign_recipients where campaign_id = ? and status = 'queued')`,
		date.Now(ctx), campaignID, campaignID)

	return err
}
