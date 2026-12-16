package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// readyBroadcast creates a draft that can be scheduled, sent to a list of the given contacts.
func readyBroadcast(t *testing.T, client *laraveltest.Client, contacts []models.Contact) models.Broadcast {
	user := client.Create(factories.User)
	ctx := client.Context()

	if err := model.Create(ctx, &models.SendingDomain{
		Domain: "mail.example.com", Status: models.DomainVerified, Records: db.NewJSON([]models.DNSRecord{}),
	}); err != nil {
		t.Fatal(err)
	}
	newsletter := models.SubscriptionType{Name: "Newsletter"}
	if err := model.Create(ctx, &newsletter); err != nil {
		t.Fatal(err)
	}
	template := client.Create(factories.Template, func(template *models.Template) {
		template.HTML = `<html><body><p>Hi {{contact.first_name}}</p><a href="https://example.com/news">Read</a> <a href="{{unsubscribe_url}}">Unsubscribe</a></body></html>`
	})
	list := client.Create(factories.List)
	for _, contact := range contacts {
		if err := db.Table("list_members").Insert(ctx, db.Values{"list_id": list.ID, "contact_id": contact.ID, "joined_at": date.Now(ctx)}); err != nil {
			t.Fatal(err)
		}
	}

	broadcast := models.Broadcast{
		Name: "December news", Status: models.BroadcastDraft, FromName: "Northwind", FromLocal: "news",
		FromDomain: "mail.example.com", Subject: "News for {{company.name}}", Preheader: "Three changes",
		ListID: &list.ID, SubscriptionTypeID: &newsletter.ID, TemplateID: &template.ID,
		TrackOpens: true, TrackClicks: true, UpdatedByID: &user.ID,
	}
	if err := model.Create(ctx, &broadcast); err != nil {
		t.Fatal(err)
	}

	return broadcast
}

func TestBroadcastStartsFromAList(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	list := client.Create(factories.List)
	as := client.ActingAs(&user)

	as.Post("/broadcasts", url.Values{"list_id": {"999999"}}).AssertInvalid("list_id")
	as.Post("/broadcasts", url.Values{"list_id": {itoa(list.ID)}}).AssertRedirectContains("/broadcasts/")

	broadcast, err := model.Query[models.Broadcast]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if broadcast.ListID == nil || *broadcast.ListID != list.ID {
		t.Fatalf("broadcast list = %v, want %d", broadcast.ListID, list.ID)
	}
}

func TestPeopleDraftBroadcasts(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)

	as.Post("/broadcasts", nil).AssertRedirectContains("/broadcasts/")
	broadcast, err := model.Query[models.Broadcast]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/broadcasts/" + itoa(broadcast.ID)

	as.Get(path+"/edit").AssertProp("broadcast.name", "Untitled broadcast").AssertProp("broadcast.reply_to", user.Email)
	as.Patch(path, url.Values{"name": {""}}).AssertInvalidMessage("name", "Give the broadcast a name.")
	as.Patch(path, url.Values{"name": {"News"}, "from_domain": {"nope.example.com"}}).
		AssertInvalidMessage("from_domain", "Choose one of your sending domains.")
	as.Patch(path, url.Values{"name": {"News"}, "subject": {"Hello"}}).AssertFlash("toast.title", "Draft saved")
	as.Get("/broadcasts?status=draft").AssertProp("counts.draft", float64(1)).AssertProp("broadcasts.data.0.name", "News")

	as.Post(path+"/test", url.Values{"recipients[]": {"me@example.com"}}).
		AssertInvalidMessage("recipients", "Choose a template before sending a test.")
	as.Post(path+"/schedule", nil).AssertInvalidMessage("send_at", "Choose a verified sending domain.")
	emails.AssertNothingSent()
}

func TestBroadcastsSkipSuppressedAndOptedOutContacts(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendBroadcastBatch{}))
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Contoso" })
	contacts := client.CreateMany(3, factories.Contact.State(factories.AtCompany(company)))
	broadcast := readyBroadcast(t, client, contacts)
	ctx := client.Context()

	if _, err := actions.Suppress(ctx, actions.NewSuppression{
		Email: contacts[1].Email, Reason: models.HardBounce, SourceType: models.DeliverySource,
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.SetSubscription(ctx, contacts[2].ID, *broadcast.SubscriptionTypeID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	path := "/broadcasts/" + itoa(broadcast.ID)
	as.Post(path+"/schedule", nil).AssertInvalidMessage("send_at", "Send a test email first.")

	as.Post(path+"/test", url.Values{"recipients[]": {"me@example.com"}}).AssertFlash("toast.title", "Test sent to me@example.com")
	emails.AssertQueued(func(_ mail.Message, email mail.QueuedEmail) bool {
		return email.Subject == "[Test] News for Contoso" && email.HasTo("me@example.com")
	})

	as.Post(path+"/schedule", url.Values{"send_at": {date.Now(ctx).Add(-time.Hour).Format(time.RFC3339)}}).
		AssertInvalidMessage("send_at", "Pick a time in the future.")
	as.Post(path+"/schedule", nil).AssertRedirect(path).AssertFlash("toast.title", "Broadcast is sending")

	jobs.AssertPushedTimes[actions.SendBroadcastBatch](1)
	batch := jobs.Pushed[actions.SendBroadcastBatch]()[0].Job
	if len(batch.RecipientIDs) != 1 {
		t.Fatalf("the batch has %d recipients", len(batch.RecipientIDs))
	}
	if err := batch.Handle(ctx); err != nil {
		t.Fatal(err)
	}

	sent := emails.Emails()
	if len(sent) != 1 {
		t.Fatalf("%d emails were sent", len(sent))
	}
	email := sent[0]
	if !email.HasTo(contacts[0].Email) || email.Subject != "News for Contoso" {
		t.Errorf("sent %q to %v", email.Subject, email.To)
	}
	if !strings.Contains(email.Headers["List-Unsubscribe"], "/u/") || email.Headers["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" {
		t.Errorf("the headers are %v", email.Headers)
	}
	if !strings.Contains(email.HTML, "/c/") || strings.Contains(email.HTML, "https://example.com/news") || !strings.Contains(email.HTML, "/o/") {
		t.Errorf("the HTML isn't tracked: %s", email.HTML)
	}

	finished, err := model.Find[models.Broadcast](ctx, broadcast.ID)
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != models.BroadcastSent || finished.SkippedCount != 2 {
		t.Errorf("the broadcast is %s with %d skipped", finished.Status, finished.SkippedCount)
	}
}
