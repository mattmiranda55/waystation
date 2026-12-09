package seeders

import (
	"context"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const newsletterHTML = `<html><body style="font-family: sans-serif">
<p>Hi {{contact.first_name}},</p>
<p>Here is what changed at Northwind Traders this month.</p>
<p><a href="https://northwind.example/changelog">Read the changelog</a></p>
<p><a href="https://northwind.example/docs/imports">See the new import guide</a></p>
<p style="font-size: 12px; color: #666"><a href="{{preferences_url}}">Email preferences</a> · <a href="{{unsubscribe_url}}">Unsubscribe</a></p>
</body></html>`

const newsletterText = `Hi {{contact.first_name}},

Here is what changed at Northwind Traders this month.

Read the changelog: https://northwind.example/changelog
See the new import guide: https://northwind.example/docs/imports

Email preferences: {{preferences_url}}
Unsubscribe: {{unsubscribe_url}}`

// campaigns adds a verified sending domain, a template and a newsletter sent five days ago with opens, clicks and bounces.
// Recipients are written directly, so seeding never queues real email.
func campaigns(ctx context.Context, users []models.User) error {
	random := rand.New(rand.NewPCG(3, 4))
	now := date.Now(ctx)

	domain := models.SendingDomain{
		Domain: "mail.northwind.example", Status: models.DomainVerified,
		Records: db.NewJSON([]models.DNSRecord{}), CheckedAt: &now, VerifiedAt: &now,
	}
	if err := model.Create(ctx, &domain); err != nil {
		return err
	}

	template := models.Template{
		Name: "Monthly newsletter", Subject: "What's new at Northwind Traders",
		HTML: newsletterHTML, Text: newsletterText, UpdatedByID: &users[0].ID,
	}
	if err := model.Create(ctx, &template); err != nil {
		return err
	}

	list, err := model.Query[models.List]().WhereEq("name", "Newsletter").First(ctx)
	if err != nil {
		return err
	}
	newsletter, err := model.Query[models.SubscriptionType]().WhereEq("name", "Newsletter").First(ctx)
	if err != nil {
		return err
	}

	started := now.Add(-5 * 24 * time.Hour).Truncate(time.Hour)
	finished := started.Add(42 * time.Minute)
	campaign := models.Campaign{
		Name: "November newsletter", Status: models.CampaignSent,
		FromName: "Northwind Traders", FromLocal: "news", FromDomain: domain.Domain,
		Subject: template.Subject, Preheader: "Faster imports and a new suppression list",
		ListID: &list.ID, SubscriptionTypeID: &newsletter.ID, TemplateID: &template.ID,
		TrackOpens: true, TrackClicks: true, HTML: &template.HTML, Text: &template.Text,
		ScheduledAt: &started, StartedAt: &started, FinishedAt: &finished, LastTestSentAt: &started,
		SentByID: &users[0].ID, UpdatedByID: &users[0].ID,
	}
	if err := model.Create(ctx, &campaign); err != nil {
		return err
	}

	inserted, err := db.Exec(ctx, `
		insert into campaign_recipients (campaign_id, contact_id, email, token, status, sent_at)
		select ?, contacts.id, contacts.email, replace(gen_random_uuid()::text, '-', ''), 'delivered', cast(? as timestamp)
		from list_members join contacts on contacts.id = list_members.contact_id
		where list_members.list_id = ? and contacts.email not in (select email from suppressions)`,
		campaign.ID, started, list.ID)
	if err != nil {
		return err
	}
	sent, err := inserted.RowsAffected()
	if err != nil {
		return err
	}
	members, err := db.Table("list_members").WhereEq("list_id", list.ID).Count(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &campaign, db.Values{"skipped_count": int64(members) - sent}); err != nil {
		return err
	}

	recipients, err := model.Query[models.CampaignRecipient]().WhereEq("campaign_id", campaign.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	links := []string{"https://northwind.example/changelog", "https://northwind.example/docs/imports"}
	after := func(hours float64) time.Time {
		return started.Add(time.Duration(hours * float64(time.Hour)))
	}

	for _, recipient := range recipients {
		values := db.Values{}
		roll := random.Float64()
		switch {
		case roll < 0.04:
			values["status"] = string(models.RecipientBounced)
			values["detail"] = "smtp; 550 5.1.1 The email account that you tried to reach does not exist"
		case roll < 0.06:
			values["status"] = string(models.RecipientSoftBounce)
			values["detail"] = "smtp; 452 4.2.2 The recipient's inbox is out of storage space"
		case roll < 0.55:
			machine := random.Float64() < 0.25
			openedAt := after(0.01)
			if !machine {
				openedAt = after(random.ExpFloat64() * 6)
			}
			if err := model.Create(ctx, &models.CampaignEvent{
				CampaignID: campaign.ID, CampaignRecipientID: recipient.ID, Type: "open", Machine: machine, At: openedAt,
			}); err != nil {
				return err
			}
			values["opened_at"] = openedAt
			values["machine_open"] = machine

			if !machine && random.Float64() < 0.35 {
				clicks := 1 + random.IntN(3)
				for i := range clicks {
					target := links[random.IntN(len(links))]
					if err := model.Create(ctx, &models.CampaignEvent{
						CampaignID: campaign.ID, CampaignRecipientID: recipient.ID, Type: "click", URL: &target,
						At: openedAt.Add(time.Duration(i+1) * time.Minute),
					}); err != nil {
						return err
					}
				}
				values["clicked_at"] = openedAt.Add(time.Minute)
				values["clicks"] = clicks
			}
			if random.Float64() < 0.05 {
				values["unsubscribed_at"] = openedAt.Add(5 * time.Minute)
			}
		}
		if values["status"] == nil {
			values["delivered_at"] = after(0.01)
		}
		if err := model.Update(ctx, &recipient, values); err != nil {
			return err
		}
	}

	return nil
}
