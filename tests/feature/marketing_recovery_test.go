package feature_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// busyMailer turns email away until status is 0, the way SES does over its quota.
type busyMailer struct {
	status int
	sent   []*mail.Email
}

func (m *busyMailer) Send(_ context.Context, email *mail.Email) error {
	if m.status != 0 {
		return &mail.RejectedError{Provider: "SES", Status: m.status, Err: errors.New("sending quota exceeded")}
	}
	m.sent = append(m.sent, email)

	return nil
}

func busyClient(t *testing.T) (*laraveltest.Client, *busyMailer) {
	mailer := &busyMailer{status: http.StatusTooManyRequests}
	options := bootstrap.Options()
	register := options.Register
	options.Register = func(app *laravel.Registrar) error {
		app.Mailer("busy", mailer)
		if register == nil {
			return nil
		}

		return register(app)
	}
	client := tests.NewApp(t, options, laraveltest.Env(map[string]string{"MAIL_MAILER": "busy"}))
	setUp(client)

	return client, mailer
}

func TestABroadcastWaitsWhileTheMailServiceIsBusy(t *testing.T) {
	client, mailer := busyClient(t)
	broadcast, recipients := startedBroadcast(t, client, client.CreateMany(2, factories.Contact))
	batch := actions.SendBroadcastBatch{BroadcastID: broadcast.ID, RecipientIDs: []int64{recipients[0].ID, recipients[1].ID}}

	if err := batch.Handle(client.Context()); err == nil {
		t.Fatal("the batch reported success")
	}
	client.AssertDatabaseCount("broadcast_recipients", 2)
	for _, recipient := range recipients {
		client.AssertDatabaseHas("broadcast_recipients", db.Values{"id": recipient.ID, "status": "queued"})
	}

	mailer.status = 0
	if err := batch.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	if len(mailer.sent) != 2 {
		t.Errorf("%d emails went out, want 2", len(mailer.sent))
	}
	client.AssertDatabaseHas("broadcasts", db.Values{"id": broadcast.ID, "status": "sent"})
}

func TestADripEmailWaitsWhileTheMailServiceIsBusy(t *testing.T) {
	client, mailer := busyClient(t)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	contact := client.Create(factories.Contact)
	drip, _ := readyDrip(t, client, []models.Contact{contact}, 0)
	ctx := client.Context()
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	if err := actions.SendDueDripEmails(ctx); err != nil {
		t.Fatal(err)
	}

	job := jobs.Pushed[actions.SendDripEmail]()[0].Job
	if err := job.Handle(ctx); err == nil {
		t.Fatal("the job reported success")
	}
	client.AssertDatabaseCount("drip_deliveries", 0)
	if waiting := enrollment(t, client, drip.ID, contact.ID); waiting.Status != models.DripActive || waiting.SentThrough != nil {
		t.Errorf("the enrollment moved on: %+v", waiting)
	}

	mailer.status = 0
	if err := job.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	if len(mailer.sent) != 1 {
		t.Errorf("%d emails went out, want 1", len(mailer.sent))
	}
	client.AssertDatabaseHas("drip_deliveries", db.Values{"contact_id": contact.ID, "status": "sent"})
}

func TestRaisingTheDelayOfASentEmailDoesNotSendItAgain(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	contact := client.Create(factories.Contact)
	drip, _ := readyDrip(t, client, []models.Contact{contact}, 1, 10)
	ctx := client.Context()
	handled := 0
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	client.Travel(25 * time.Hour)
	sendDue(t, client, jobs, &handled)

	if _, err := db.Table("drip_emails").WhereEq("subject", "Email 1").Update(ctx, db.Values{"delay_amount": 5, "delay_minutes": 5 * 24 * 60}); err != nil {
		t.Fatal(err)
	}
	if err := (actions.RescheduleDrip{DripCampaignID: drip.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	client.Travel(5 * 24 * time.Hour)
	sendDue(t, client, jobs, &handled)
	client.Travel(5 * 24 * time.Hour)
	sendDue(t, client, jobs, &handled)

	subjects := []string{}
	for _, email := range emails.Emails() {
		subjects = append(subjects, email.Subject)
	}
	if strings.Join(subjects, ",") != "Email 1,Email 2" {
		t.Errorf("sent %q", subjects)
	}
}

func TestScheduledBroadcastsSendTheDefaultBlocks(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	queuetest.New(client, queuetest.Only(actions.SendBroadcastBatch{}))
	broadcast := readyBroadcast(t, client, client.CreateMany(1, factories.Contact))
	html := `<p>{{#matches}}VIP{{/matches}}{{#default}}Everyone{{/default}}</p>`
	scheduled := time.Now().Add(-time.Minute)
	if err := model.Update(client.Context(), &broadcast, db.Values{
		"status": string(models.BroadcastScheduled), "scheduled_at": scheduled, "html": html, "text": html,
	}); err != nil {
		t.Fatal(err)
	}
	fresh, err := model.Find[models.Broadcast](client.Context(), broadcast.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.StartBroadcast(client.Context(), &fresh); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("broadcasts", db.Values{"id": broadcast.ID, "status": "sending", "html": "<p>Everyone</p>", "text": "<p>Everyone</p>"})
}
