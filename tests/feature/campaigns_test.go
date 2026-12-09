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

// readyCampaign creates a draft that can be scheduled, sent to a list of the given contacts.
func readyCampaign(t *testing.T, client *laraveltest.Client, contacts []models.Contact) models.Campaign {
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

	campaign := models.Campaign{
		Name: "December news", Status: models.CampaignDraft, FromName: "Northwind", FromLocal: "news",
		FromDomain: "mail.example.com", Subject: "News for {{company.name}}", Preheader: "Three changes",
		ListID: &list.ID, SubscriptionTypeID: &newsletter.ID, TemplateID: &template.ID,
		TrackOpens: true, TrackClicks: true, UpdatedByID: &user.ID,
	}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}

	return campaign
}

func TestPeopleDraftCampaigns(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)

	as.Post("/campaigns", nil).AssertRedirectContains("/campaigns/")
	campaign, err := model.Query[models.Campaign]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/campaigns/" + itoa(campaign.ID)

	as.Get(path+"/edit").AssertProp("campaign.name", "Untitled campaign").AssertProp("campaign.reply_to", user.Email)
	as.Patch(path, url.Values{"name": {""}}).AssertInvalidMessage("name", "Give the campaign a name.")
	as.Patch(path, url.Values{"name": {"News"}, "from_domain": {"nope.example.com"}}).
		AssertInvalidMessage("from_domain", "Choose one of your sending domains.")
	as.Patch(path, url.Values{"name": {"News"}, "subject": {"Hello"}}).AssertFlash("toast.title", "Draft saved")
	as.Get("/campaigns?status=draft").AssertProp("counts.draft", float64(1)).AssertProp("campaigns.data.0.name", "News")

	as.Post(path+"/test", url.Values{"recipients[]": {"me@example.com"}}).
		AssertInvalidMessage("recipients", "Choose a template before sending a test.")
	as.Post(path+"/schedule", nil).AssertInvalidMessage("send_at", "Choose a verified sending domain.")
	emails.AssertNothingSent()
}

func TestCampaignsSkipSuppressedAndOptedOutContacts(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendCampaignBatch{}))
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Contoso" })
	contacts := client.CreateMany(3, factories.Contact.State(factories.AtCompany(company)))
	campaign := readyCampaign(t, client, contacts)
	ctx := client.Context()

	if _, err := actions.Suppress(ctx, actions.NewSuppression{
		Email: contacts[1].Email, Reason: models.HardBounce, SourceType: models.DeliverySource,
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.SetSubscription(ctx, contacts[2].ID, *campaign.SubscriptionTypeID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	path := "/campaigns/" + itoa(campaign.ID)
	as.Post(path+"/schedule", nil).AssertInvalidMessage("send_at", "Send a test email first.")

	as.Post(path+"/test", url.Values{"recipients[]": {"me@example.com"}}).AssertFlash("toast.title", "Test sent to me@example.com")
	emails.AssertQueued(func(_ mail.Message, email mail.QueuedEmail) bool {
		return email.Subject == "[Test] News for Contoso" && email.HasTo("me@example.com")
	})

	as.Post(path+"/schedule", url.Values{"send_at": {date.Now(ctx).Add(-time.Hour).Format(time.RFC3339)}}).
		AssertInvalidMessage("send_at", "Pick a time in the future.")
	as.Post(path+"/schedule", nil).AssertRedirect(path).AssertFlash("toast.title", "Campaign is sending")

	jobs.AssertPushedTimes[actions.SendCampaignBatch](1)
	batch := jobs.Pushed[actions.SendCampaignBatch]()[0].Job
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

	finished, err := model.Find[models.Campaign](ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != models.CampaignSent || finished.SkippedCount != 2 {
		t.Errorf("the campaign is %s with %d skipped", finished.Status, finished.SkippedCount)
	}
}
