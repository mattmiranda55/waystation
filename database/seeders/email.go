package seeders

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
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

// broadcasts adds a verified sending domain, a template and a newsletter sent five days ago with opens, clicks and bounces.
// Recipients are written directly, so seeding never queues real email.
func broadcasts(ctx context.Context, users []models.User) error {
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
	broadcast := models.Broadcast{
		Name: "November newsletter", Status: models.BroadcastSent,
		FromName: "Northwind Traders", FromLocal: "news", FromDomain: domain.Domain,
		Subject: template.Subject, Preheader: "Faster imports and a new suppression list",
		ListID: &list.ID, SubscriptionTypeID: &newsletter.ID, TemplateID: &template.ID,
		TrackOpens: true, TrackClicks: true, HTML: &template.HTML, Text: &template.Text,
		ScheduledAt: &started, StartedAt: &started, FinishedAt: &finished, LastTestSentAt: &started,
		SentByID: &users[0].ID, UpdatedByID: &users[0].ID,
	}
	if err := model.Create(ctx, &broadcast); err != nil {
		return err
	}

	type contact struct {
		ID    int64  `db:"id"`
		Email string `db:"email"`
	}
	audience, err := db.Table("contacts").
		Select("id", "email").
		WhereIn("id", db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)).
		WhereNotIn("email", db.Table("suppressions").Select("email")).
		OrderBy("id").
		Get[contact](ctx)
	if err != nil {
		return err
	}
	for _, c := range audience {
		token := make([]byte, 16)
		crand.Read(token)
		if err := db.Table("broadcast_recipients").Insert(ctx, db.Values{
			"broadcast_id": broadcast.ID, "contact_id": c.ID, "email": c.Email, "token": hex.EncodeToString(token),
			"status": string(models.RecipientDelivered), "sent_at": started,
		}); err != nil {
			return err
		}
	}
	sent := int64(len(audience))
	members, err := db.Table("list_members").WhereEq("list_id", list.ID).Count(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &broadcast, db.Values{"skipped_count": int64(members) - sent}); err != nil {
		return err
	}

	recipients, err := model.Query[models.BroadcastRecipient]().WhereEq("broadcast_id", broadcast.ID).OrderBy("id").Get(ctx)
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
			if err := model.Create(ctx, &models.BroadcastEvent{
				BroadcastID: broadcast.ID, BroadcastRecipientID: recipient.ID, Type: "open", Machine: machine, At: openedAt,
			}); err != nil {
				return err
			}
			values["opened_at"] = openedAt
			values["machine_open"] = machine

			if !machine && random.Float64() < 0.35 {
				clicks := 1 + random.IntN(3)
				for i := range clicks {
					target := links[random.IntN(len(links))]
					if err := model.Create(ctx, &models.BroadcastEvent{
						BroadcastID: broadcast.ID, BroadcastRecipientID: recipient.ID, Type: "click", URL: &target,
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

	recipientsOf := func() *db.Query { return db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcast.ID) }
	opened, err := recipientsOf().WhereNotNull("opened_at").Count(ctx)
	if err != nil {
		return err
	}
	clicked, err := recipientsOf().WhereNotNull("clicked_at").Count(ctx)
	if err != nil {
		return err
	}
	_, err = db.Table("broadcasts").WhereEq("id", broadcast.ID).Update(ctx, actions.BroadcastTotals(len(recipients), opened, clicked))

	return err
}
