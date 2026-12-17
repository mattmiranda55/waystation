package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// readyDrip creates a draft drip campaign on a list of the given contacts, with emails at the given delays in days.
func readyDrip(t *testing.T, client *laraveltest.Client, contacts []models.Contact, days ...int) (models.DripCampaign, models.List) {
	t.Helper()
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

	drip := models.DripCampaign{
		Name: "Welcome", Status: models.DripDraft, ListID: &list.ID, StartType: models.AfterJoining,
		SubscriptionTypeID: &newsletter.ID, FromName: "Northwind", FromLocal: "news", FromDomain: "mail.example.com",
		TrackOpens: true, TrackClicks: true,
	}
	if err := model.Create(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	for i, delay := range days {
		email := models.DripEmail{
			DripCampaignID: drip.ID, DelayAmount: delay, DelayUnit: models.Days, DelayMinutes: delay * 24 * 60,
			Subject: "Email " + itoa(int64(i+1)), Preheader: "Hello", TemplateID: &template.ID,
		}
		if err := model.Create(ctx, &email); err != nil {
			t.Fatal(err)
		}
	}

	return drip, list
}

// sendDue runs the minute sweep and handles the jobs it queued.
func sendDue(t *testing.T, client *laraveltest.Client, jobs *queuetest.Fake, handled *int) {
	t.Helper()
	ctx := client.Context()
	if err := actions.SendDueDripEmails(ctx); err != nil {
		t.Fatal(err)
	}
	pushed := jobs.Pushed[actions.SendDripEmail]()
	for _, job := range pushed[*handled:] {
		if err := job.Job.Handle(ctx); err != nil {
			t.Fatal(err)
		}
	}
	*handled = len(pushed)
}

func enrollment(t *testing.T, client *laraveltest.Client, dripID, contactID int64) models.DripEnrollment {
	t.Helper()
	found, err := model.Query[models.DripEnrollment]().
		WhereEq("drip_campaign_id", dripID).WhereEq("contact_id", contactID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestPeopleBuildAndStartDripCampaigns(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	contacts := client.CreateMany(2, factories.Contact)
	drip, list := readyDrip(t, client, contacts)
	segment := client.Create(factories.List, func(list *models.List) { list.Kind = models.SegmentList })
	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)

	as.Post("/drip-campaigns", url.Values{"list_id": {itoa(segment.ID)}}).
		AssertInvalidMessage("list_id", "Choose a static list. Drip campaigns can't use segments.")
	as.Post("/drip-campaigns", url.Values{"list_id": {itoa(list.ID)}}).AssertRedirectContains("/drip-campaigns/")

	as.Get(path+"/edit").AssertProp("problems.0", "Add an email.")
	as.Post(path+"/start", nil).AssertInvalidMessage("start", "Add an email.")

	as.Post(path+"/emails", url.Values{"delay_amount": {"1"}, "delay_unit": {"days"}}).
		AssertInvalidMessage("subject", "Add a subject line.")
	as.Post(path+"/emails", url.Values{"delay_amount": {"1"}, "delay_unit": {"days"}, "subject": {"Welcome"}}).
		AssertFlash("toast.title", "Email added")
	as.Get(path+"/edit").AssertProp("problems.0", "Choose a template for email 1.")

	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if email.DelayMinutes != 24*60 {
		t.Errorf("the delay is %d minutes", email.DelayMinutes)
	}
	template := client.Create(factories.Template, func(template *models.Template) {
		template.HTML = `<a href="{{unsubscribe_url}}">Unsubscribe</a>`
	})
	as.Patch(path+"/emails/"+itoa(email.ID), url.Values{
		"delay_amount": {"1"}, "delay_unit": {"days"}, "subject": {"Welcome"}, "template_id": {itoa(template.ID)},
	}).AssertFlash("toast.title", "Email saved")

	as.Post(path+"/start", nil).AssertRedirect(path).AssertFlash("toast.title", "Welcome started")
	client.AssertDatabaseCount("drip_enrollments", 2)
	as.Get(path).AssertProp("enrollments.active", float64(2))

	as.Patch(path, url.Values{"name": {"Welcome"}, "start_type": {"after_joining"}, "list_id": {itoa(segment.ID)}, "stagger_groups": {"1"}, "stagger_days": {"7"}}).
		AssertInvalid("list_id")
	as.Delete(path).AssertFlash("toast.title", "Welcome wasn't deleted")
}

func TestLockedDripCampaignsCantChange(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	drip, _ := readyDrip(t, client, nil, 0)
	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)

	as.Post(path+"/lock", nil).AssertFlash("toast.title", "Welcome locked")
	as.Patch(path, url.Values{"name": {"Changed"}, "start_type": {"after_joining"}, "stagger_groups": {"1"}, "stagger_days": {"7"}}).
		AssertInvalidMessage("name", "This drip campaign is locked. Unlock it to make changes.")
	as.Post(path+"/emails", url.Values{"delay_amount": {"1"}, "delay_unit": {"days"}, "subject": {"More"}}).
		AssertInvalid("subject")

	as.Delete(path+"/lock").AssertFlash("toast.title", "Welcome unlocked")
	as.Patch(path, url.Values{"name": {"Changed"}, "start_type": {"after_joining"}, "stagger_groups": {"1"}, "stagger_days": {"7"}}).
		AssertFlash("toast.title", "Drip campaign saved")
}

func TestDripEmailsSendOnScheduleAndSkipOptedOutContacts(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	contacts := client.CreateMany(2, factories.Contact)
	drip, _ := readyDrip(t, client, contacts, 0, 2)
	ctx := client.Context()
	handled := 0

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	sendDue(t, client, jobs, &handled)
	if sent := emails.Emails(); len(sent) != 2 || sent[0].Subject != "Email 1" {
		t.Fatalf("sent %d emails", len(sent))
	}
	first := emails.Emails()[0]
	if !strings.Contains(first.HTML, "/c/") || !strings.Contains(first.HTML, "/o/") ||
		!strings.Contains(first.Headers["List-Unsubscribe"], "/u/") {
		t.Errorf("the email isn't tracked: %s", first.HTML)
	}

	sendDue(t, client, jobs, &handled)
	if len(emails.Emails()) != 2 {
		t.Fatal("email 2 went out before its delay")
	}

	if err := actions.SetSubscription(ctx, contacts[1].ID, *drip.SubscriptionTypeID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}
	client.Travel(2*24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)

	if len(emails.Emails()) != 3 {
		t.Fatalf("sent %d emails in all", len(emails.Emails()))
	}
	client.AssertDatabaseHas("drip_deliveries", db.Values{
		"contact_id": contacts[1].ID, "subject": "Email 2", "status": string(models.RecipientSkipped),
		"detail": "The contact opted out of this email type.",
	})
	for _, contact := range contacts {
		if status := enrollment(t, client, drip.ID, contact.ID).Status; status != models.DripFinished {
			t.Errorf("contact %d is %s", contact.ID, status)
		}
	}
}

func TestLeavingTheListEndsTheDripCampaignForGood(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	contacts := client.CreateMany(2, factories.Contact)
	drip, list := readyDrip(t, client, contacts[:1], 0)
	ctx := client.Context()

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RemoveFromList(ctx, &list, []int64{contacts[0].ID}, &user); err != nil {
		t.Fatal(err)
	}
	if status := enrollment(t, client, drip.ID, contacts[0].ID).Status; status != models.DripLeft {
		t.Fatalf("after leaving the enrollment is %s", status)
	}

	if _, err := actions.AddToList(ctx, &list, []int64{contacts[0].ID, contacts[1].ID}, &user); err != nil {
		t.Fatal(err)
	}
	if status := enrollment(t, client, drip.ID, contacts[0].ID).Status; status != models.DripLeft {
		t.Errorf("rejoining restarted the drip campaign: %s", status)
	}
	if status := enrollment(t, client, drip.ID, contacts[1].ID).Status; status != models.DripActive {
		t.Errorf("a new member's enrollment is %s", status)
	}
}

func TestYearlyDripsCountFromTheContactsDate(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(2026, time.December, 16, 14, 0, 0, 0, location))
	ctx := client.Context()

	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "funded_date", Label: "Funded date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	funded := func(day string) func(*models.Contact) {
		return func(contact *models.Contact) {
			contact.CustomFields = db.NewJSON(map[string]any{"funded_date": day})
		}
	}
	tomorrow := client.Create(factories.Contact, funded("2021-12-17"))
	today := client.Create(factories.Contact, funded("2019-12-16"))
	leap := client.Create(factories.Contact, funded("2024-02-29"))
	undated := client.Create(factories.Contact)

	drip, _ := readyDrip(t, client, []models.Contact{tomorrow, today, leap, undated})
	if err := model.Update(ctx, &drip, db.Values{
		"start_type": string(models.EveryYear), "date_field": "funded_date", "send_time": "09:00",
	}); err != nil {
		t.Fatal(err)
	}
	template, err := model.Query[models.Template]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, minutes := range []int{-24 * 60, 0} {
		if err := model.Create(ctx, &models.DripEmail{
			DripCampaignID: drip.ID, DelayAmount: 1, DelayUnit: models.Days, DelayMinutes: minutes,
			Subject: "Anniversary", TemplateID: &template.ID,
		}); err != nil {
			t.Fatal(err)
		}
	}

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	want := map[int64]*time.Time{
		tomorrow.ID: new(time.Date(2026, time.December, 17, 9, 0, 0, 0, location)),
		today.ID:    new(time.Date(2027, time.December, 15, 9, 0, 0, 0, location)),
		leap.ID:     new(time.Date(2027, time.February, 27, 9, 0, 0, 0, location)),
		undated.ID:  nil,
	}
	for id, due := range want {
		next := enrollment(t, client, drip.ID, id).NextSendAt
		if (due == nil) != (next == nil) || (due != nil && !due.Equal(*next)) {
			t.Errorf("contact %d is next due %v, want %v", id, next, due)
		}
	}
	client.AssertDatabaseCount("drip_deliveries", 0)
}

func TestDripEmailLinksTrackAndUnsubscribe(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	contacts := client.CreateMany(1, factories.Contact)
	drip, _ := readyDrip(t, client, contacts, 0)
	ctx := client.Context()

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)
	delivery, err := model.Query[models.DripDelivery]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token := delivery.Token
	client.Travel(time.Minute)

	client.WithHeader("User-Agent", "Mozilla/5.0 (Macintosh)").Get("/o/" + token).AssertOK()
	client.WithoutRedirects().Get("/c/" + token + "/1").AssertRedirect("https://example.com/news")
	client.Get("/c/" + token + "/2").AssertNotFound()
	client.Get("/preferences/" + token).AssertOK()
	client.Post("/u/"+token, nil).AssertNoContent()

	client.AssertDatabaseHas("contact_subscriptions", db.Values{
		"contact_id": contacts[0].ID, "subscription_type_id": *drip.SubscriptionTypeID, "subscribed": false,
	})
	tracked, err := model.Find[models.DripDelivery](ctx, delivery.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tracked.OpenedAt == nil || tracked.MachineOpen || tracked.Clicks != 1 || tracked.UnsubscribedAt == nil {
		t.Errorf("opened %v, machine %v, %d clicks, unsubscribed %v", tracked.OpenedAt, tracked.MachineOpen, tracked.Clicks, tracked.UnsubscribedAt)
	}
}

func fundedCondition(days int) map[string]any {
	return map[string]any{"match": "all", "groups": []any{map[string]any{"match": "all", "conditions": []any{
		map[string]any{"field": "custom.funded_date", "operator": "not_within", "value": days},
	}}}}
}

func TestPeopleAddConditionsToDripEmails(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	drip, _ := readyDrip(t, client, nil)
	ctx := client.Context()
	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "funded_date", Label: "Funded date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	template, err := model.Query[models.Template]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)
	email := map[string]any{
		"delay_amount": 1, "delay_unit": "days", "subject": "Checking in", "template_id": template.ID,
		"condition": fundedCondition(1095),
	}

	as.PostJSON(path+"/emails", email).AssertInvalidMessage("variant_kind", "Choose what contacts who match get.")
	email["variant_kind"] = "email"
	as.PostJSON(path+"/emails", email).AssertInvalidMessage("variant_subject", "Add a subject line.")
	email["variant_subject"] = "Thanks for three years"
	email["condition"] = map[string]any{"match": "all", "groups": []any{}}
	as.PostJSON(path+"/emails", email).AssertInvalidMessage("condition", "Add a condition.")
	email["condition"] = map[string]any{"match": "all", "groups": []any{map[string]any{"match": "all", "conditions": []any{
		map[string]any{"field": "custom.gone", "operator": "within", "value": 30},
	}}}}
	as.PostJSON(path+"/emails", email).AssertInvalidMessage("condition.groups.0.conditions.0", "Choose a field.")

	email["condition"] = fundedCondition(1095)
	as.PostJSON(path+"/emails", email).AssertFlash("toast.title", "Email added")
	as.Get(path+"/edit").
		AssertProp("emails.0.variant_subject", "Thanks for three years").
		AssertProp("emails.0.condition.groups.0.conditions.0.field", "custom.funded_date").
		AssertProp("problems.0", "Choose a template for contacts who match in email 1.")

	saved, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	email["condition"] = nil
	as.PatchJSON(path+"/emails/"+itoa(saved.ID), email).AssertFlash("toast.title", "Email saved")
	client.AssertDatabaseHas("drip_emails", db.Values{"id": saved.ID, "condition": nil, "variant_subject": ""})
}

func TestConditionalDripEmailsPickTheVariantWhenTheySend(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(2026, time.December, 16, 14, 0, 0, 0, location))
	ctx := client.Context()
	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "funded_date", Label: "Funded date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	funded := func(day string) func(*models.Contact) {
		return func(contact *models.Contact) {
			contact.CustomFields = db.NewJSON(map[string]any{"funded_date": day})
		}
	}
	longtime := client.Create(factories.Contact, funded("2020-03-01"))
	recent := client.Create(factories.Contact, funded("2026-06-01"))
	undated := client.Create(factories.Contact)

	drip, _ := readyDrip(t, client, []models.Contact{longtime, recent, undated}, 0, 1)
	second, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).WhereEq("delay_minutes", 24*60).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &second, db.Values{
		"condition":           db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{Match: models.MatchAll, Conditions: []models.Condition{{Field: "custom.funded_date", Operator: "not_within", Value: 1095}}}}}),
		"variant_subject":     "Thanks for three years",
		"variant_template_id": second.TemplateID,
	}); err != nil {
		t.Fatal(err)
	}

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	// The condition is checked at send time, so a date changed during the wait decides the variant.
	if err := model.Update(ctx, &recent, db.Values{"custom_fields": db.NewJSON(map[string]any{"funded_date": "2019-01-01"})}); err != nil {
		t.Fatal(err)
	}
	client.Travel(24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)

	want := map[int64]struct {
		subject string
		variant models.DripVariant
	}{
		longtime.ID: {"Thanks for three years", models.MatchedVariant},
		recent.ID:   {"Thanks for three years", models.MatchedVariant},
		undated.ID:  {"Email 2", models.DefaultVariant},
	}
	for id, expected := range want {
		client.AssertDatabaseHas("drip_deliveries", db.Values{
			"contact_id": id, "drip_email_id": second.ID, "subject": expected.subject, "variant": string(expected.variant),
		})
	}
	if len(emails.Emails()) != 6 {
		t.Fatalf("sent %d emails", len(emails.Emails()))
	}

	user := client.Create(factories.User.State(factories.Marketing))
	client.ActingAs(&user).Get("/drip-campaigns/"+itoa(drip.ID)).
		AssertProp("emails.1.variants.0.variant", "matched").
		AssertProp("emails.1.variants.0.sent", float64(2)).
		AssertProp("emails.1.variants.1.sent", float64(1)).
		AssertProp("emails.1.sent", float64(3))
}

func TestDripEmailsSkipWhenTheConditionFieldIsDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	contacts := client.CreateMany(1, factories.Contact)
	drip, _ := readyDrip(t, client, contacts, 0)
	ctx := client.Context()

	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &email, db.Values{
		"condition":           db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{Match: models.MatchAll, Conditions: []models.Condition{{Field: "custom.funded_date", Operator: "within", Value: 30}}}}}),
		"variant_subject":     "Recently funded",
		"variant_template_id": email.TemplateID,
	}); err != nil {
		t.Fatal(err)
	}

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	client.AssertDatabaseHas("drip_deliveries", db.Values{
		"contact_id": contacts[0].ID, "status": string(models.RecipientSkipped), "variant": nil,
		"detail": "The condition uses a field that was deleted.",
	})
}

func TestConditionalSectionsSendTheBlocksForEachContact(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	ctx := client.Context()
	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "funded_date", Label: "Funded date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	longtime := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CustomFields = db.NewJSON(map[string]any{"funded_date": "2020-03-01"})
	})
	undated := client.Create(factories.Contact)
	drip, _ := readyDrip(t, client, []models.Contact{longtime, undated}, 0)

	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)
	form := map[string]any{
		"delay_amount": 0, "delay_unit": "days", "subject": "Checking in", "template_id": *email.TemplateID,
		"condition": fundedCondition(1095), "variant_kind": "sections", "variant_subject": "Ignored",
	}
	as.PatchJSON(path+"/emails/"+itoa(email.ID), form).AssertFlash("toast.title", "Email saved")
	client.AssertDatabaseHas("drip_emails", db.Values{"id": email.ID, "variant_kind": "sections", "variant_subject": ""})
	as.Get(path+"/edit").AssertProp("problems.0", "Add {{#matches}} or {{#default}} sections to the template for email 1.")

	html := "<html><body>{{#matches}}<p>Thanks for three years</p>{{/matches}}{{#default}}<p>Getting started</p>{{/default}}" +
		`<a href="{{unsubscribe_url}}">Unsubscribe</a></body></html>`
	if _, err := db.Table("templates").WhereEq("id", *email.TemplateID).Update(ctx, db.Values{
		"html": html, "text": "{{#matches}}\nThanks for three years\n{{/matches}}\nBye",
	}); err != nil {
		t.Fatal(err)
	}
	as.Get(path + "/edit").AssertPropMissing("problems.0")

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	sent := emails.Emails()
	if len(sent) != 2 {
		t.Fatalf("sent %d emails", len(sent))
	}
	for _, message := range sent {
		matched := message.HasTo(longtime.Email)
		if message.Subject != "Checking in" || strings.Contains(message.HTML, "{{") ||
			strings.Contains(message.HTML, "Thanks for three years") != matched || strings.Contains(message.HTML, "Getting started") == matched {
			t.Errorf("sent %q with %s", message.Subject, message.HTML)
		}
		if want := map[bool]string{true: "Thanks for three years\nBye", false: "Bye"}[matched]; message.Text != want {
			t.Errorf("sent text %q", message.Text)
		}
	}
	client.AssertDatabaseHas("drip_deliveries", db.Values{"contact_id": longtime.ID, "variant": string(models.MatchedVariant)})
	client.AssertDatabaseHas("drip_deliveries", db.Values{"contact_id": undated.ID, "variant": string(models.DefaultVariant)})
}

func TestRecipientsOpenTheWebVersionOfADripEmail(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	client.TravelTo(time.Date(2026, time.December, 17, 15, 0, 0, 0, time.UTC))
	contact := client.Create(factories.Contact, func(contact *models.Contact) { contact.Name = new("Dana Kim") })
	drip, _ := readyDrip(t, client, []models.Contact{contact}, 0)
	ctx := client.Context()

	email, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	html := `<html><body><p>Hi {{contact.first_name}}, on {{contact.custom.plan|the free plan}} in {{date.year}}</p>` +
		`<script>alert(1)</script><a href="{{webversion_url}}">View online</a> <a href="{{unsubscribe_url}}">Leave</a></body></html>`
	if _, err := db.Table("templates").WhereEq("id", *email.TemplateID).Update(ctx, db.Values{"html": html}); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	delivery, err := model.Query[models.DripDelivery]().WhereEq("contact_id", contact.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sent := emails.Emails()
	if len(sent) != 1 || !strings.Contains(sent[0].HTML, `href="http://localhost:8000/w/`+delivery.Token+`"`) {
		t.Fatalf("the email doesn't link to its web version: %v", sent)
	}

	client.Get("/w/"+delivery.Token).AssertOK().
		AssertSee("Hi Dana, on the free plan in 2026").
		AssertHeaderContains("Content-Security-Policy", "sandbox").
		AssertDontSee("/o/" + delivery.Token)
	client.Get("/w/nothing").AssertNotFound()
}

func TestPeopleRemoveAContactFromADripCampaign(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	user := client.Create(factories.User.State(factories.Marketing))
	member := client.Create(factories.User)
	contacts := client.CreateMany(2, factories.Contact)
	drip, list := readyDrip(t, client, contacts, 0, 2)
	ctx := client.Context()
	handled := 0

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	sendDue(t, client, jobs, &handled)

	contactPath := "/contacts/" + itoa(contacts[0].ID)
	client.ActingAs(&user).Get(contactPath).AssertOK().
		AssertProp("drips.0.drip.name", "Welcome").
		AssertProp("drips.0.sent", float64(1)).
		AssertProp("drips.0.next.label", "Email 2: Email 2")

	removed := enrollment(t, client, drip.ID, contacts[0].ID)
	path := "/drip-campaigns/" + itoa(drip.ID) + "/enrollments/" + itoa(removed.ID)
	client.ActingAs(&member).Delete(path).AssertForbidden()
	client.ActingAs(&user).From(contactPath).Delete(path).AssertRedirectBack()
	if status := enrollment(t, client, drip.ID, contacts[0].ID).Status; status != models.DripRemoved {
		t.Fatalf("the enrollment is %s", status)
	}
	client.ActingAs(&user).Delete(path).AssertConflict()

	client.Travel(2*24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)
	client.AssertDatabaseCount("drip_deliveries", 3)
	client.AssertDatabaseMissing("drip_deliveries", db.Values{"contact_id": contacts[0].ID, "subject": "Email 2"})

	if _, err := actions.RemoveFromList(ctx, &list, []int64{contacts[0].ID}, &user); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.AddToList(ctx, &list, []int64{contacts[0].ID}, &user); err != nil {
		t.Fatal(err)
	}
	if status := enrollment(t, client, drip.ID, contacts[0].ID).Status; status != models.DripRemoved {
		t.Errorf("rejoining the list brought the contact back: %s", status)
	}
}

func TestArchivedDripCampaignsTakeNobodyNew(t *testing.T) {
	for _, tc := range []struct {
		inProgress string
		status     models.DripEnrollmentStatus
		deliveries int
	}{
		{"finish", models.DripFinished, 2},
		{"end", models.DripRemoved, 1},
	} {
		t.Run(tc.inProgress, func(t *testing.T) {
			client := tests.New(t)
			setUp(client)
			mailtest.New(client)
			jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
			user := client.Create(factories.User.State(factories.Marketing))
			contacts := client.CreateMany(2, factories.Contact)
			drip, list := readyDrip(t, client, contacts[:1], 0, 2)
			ctx := client.Context()
			handled := 0
			as := client.ActingAs(&user)
			path := "/drip-campaigns/" + itoa(drip.ID)

			as.Post(path+"/archive", url.Values{"in_progress": {tc.inProgress}}).
				AssertInvalidMessage("in_progress", "Only a running or paused drip campaign can be archived.")
			if err := actions.StartDrip(ctx, &drip); err != nil {
				t.Fatal(err)
			}
			sendDue(t, client, jobs, &handled)

			as.Post(path+"/archive", url.Values{}).
				AssertInvalidMessage("in_progress", "Choose what happens to contacts in progress.")
			as.Post(path+"/archive", url.Values{"in_progress": {tc.inProgress}}).
				AssertFlash("toast.title", "Welcome archived")
			client.AssertDatabaseHas("drip_campaigns", db.Values{"id": drip.ID, "status": string(models.DripArchived)})

			if _, err := actions.AddToList(ctx, &list, []int64{contacts[1].ID}, &user); err != nil {
				t.Fatal(err)
			}
			client.AssertDatabaseMissing("drip_enrollments", db.Values{"contact_id": contacts[1].ID})

			client.Travel(2*24*time.Hour + time.Minute)
			sendDue(t, client, jobs, &handled)
			client.AssertDatabaseCount("drip_deliveries", tc.deliveries)
			if status := enrollment(t, client, drip.ID, contacts[0].ID).Status; status != tc.status {
				t.Errorf("the enrollment is %s", status)
			}

			as.Get(path + "/edit").AssertRedirect(path)
			as.Patch(path, url.Values{"name": {"Changed"}, "start_type": {"after_joining"}, "stagger_groups": {"1"}, "stagger_days": {"7"}}).
				AssertInvalidMessage("name", "This drip campaign is archived, so it can't be changed.")
			as.Post(path+"/lock", nil).AssertInvalid("lock")
		})
	}
}

func TestArchivingAPausedDripKeepsTheRemainingWaits(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	contacts := client.CreateMany(1, factories.Contact)
	drip, _ := readyDrip(t, client, contacts, 2)
	ctx := client.Context()

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	if err := actions.PauseDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	before := enrollment(t, client, drip.ID, contacts[0].ID)
	client.Travel(24 * time.Hour)
	paused, err := model.Find[models.DripCampaign](ctx, drip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.ArchiveDrip(ctx, &paused, true); err != nil {
		t.Fatal(err)
	}

	after := enrollment(t, client, drip.ID, contacts[0].ID)
	if moved := after.StartedAt.Sub(before.StartedAt); moved < 24*time.Hour-time.Minute || moved > 24*time.Hour+time.Minute {
		t.Errorf("the clock moved %s", moved)
	}
}

func TestPeoplePreviewAContactsPathThroughADripCampaign(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	user := client.Create(factories.User.State(factories.Marketing))
	ctx := client.Context()
	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "funded_date", Label: "Funded date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	longtime := client.Create(factories.Contact, func(contact *models.Contact) {
		name := "Ada Lovelace"
		contact.Name = &name
		contact.CustomFields = db.NewJSON(map[string]any{"funded_date": "2020-03-01"})
	})
	outsider := client.Create(factories.Contact)

	drip, _ := readyDrip(t, client, []models.Contact{longtime}, 0, 2)
	second, err := model.Query[models.DripEmail]().WhereEq("drip_campaign_id", drip.ID).WhereEq("delay_minutes", 2*24*60).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &second, db.Values{
		"condition":           db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{Match: models.MatchAll, Conditions: []models.Condition{{Field: "custom.funded_date", Operator: "not_within", Value: 1095}}}}}),
		"variant_subject":     "Thanks for three years, {{contact.first_name}}",
		"variant_template_id": second.TemplateID,
	}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)
	preview := func(contact models.Contact) string {
		return path + "?preview_contact=" + itoa(contact.ID)
	}

	as.Get(path).AssertOK().AssertPropMissing("path").AssertPropMissing("contactOptions")
	as.Get(path+"/edit?preview_contact="+itoa(longtime.ID)).ReloadOnly("path").
		AssertProp("path.basis", "starts_now").
		AssertProp("path.upcoming.1.subject", "Thanks for three years, Ada").
		AssertProp("path.upcoming.1.variant", "matched")

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)

	as.Get(preview(longtime)).ReloadOnly("path").
		AssertProp("path.basis", "enrolled").
		AssertProp("path.status", "active").
		AssertProp("path.past.0.position", float64(1)).
		AssertProp("path.past.0.status", "sent").
		AssertProp("path.upcoming.0.position", float64(2)).
		AssertProp("path.upcoming.0.status", "upcoming")
	as.Get(preview(outsider)).ReloadOnly("path").
		AssertProp("path.basis", "joins_now").
		AssertProp("path.upcoming.1.variant", "default").
		AssertProp("path.upcoming.1.subject", "Email 2")

	if err := actions.SetSubscription(ctx, outsider.ID, *drip.SubscriptionTypeID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}
	as.Get(preview(outsider)).ReloadOnly("path").
		AssertProp("path.upcoming.0.status", "skip").
		AssertProp("path.upcoming.0.detail", "The contact opted out of this email type.")
	as.Get(path+"?contact_search=ada").ReloadOnly("contactOptions").
		AssertProp("contactOptions.0.id", float64(longtime.ID))
	client.AssertDatabaseCount("drip_deliveries", 1)
}

func TestDripDeliveriesKeepTheBodyTheyWereSentWith(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	user := client.Create(factories.User)
	contacts := client.CreateMany(2, factories.Contact, func(contact *models.Contact) { contact.Name = new("Dana Kim") })
	drip, _ := readyDrip(t, client, contacts, 0, 1)
	ctx := client.Context()

	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)
	client.AssertDatabaseCount("drip_bodies", 1)

	first, err := model.Query[models.DripDelivery]().WhereEq("contact_id", contacts[0].ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	used := db.Table("drip_emails").Select("template_id").WhereEq("drip_campaign_id", drip.ID)
	if _, err := db.Table("templates").WhereIn("id", used).Update(ctx, db.Values{
		"html": `<html><body><p>Changed for {{contact.first_name}}</p><a href="{{unsubscribe_url}}">Leave</a></body></html>`,
	}); err != nil {
		t.Fatal(err)
	}
	client.Travel(24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)
	client.AssertDatabaseCount("drip_bodies", 2)

	client.Get("/w/" + first.Token).AssertOK().AssertSee("Hi Dana").AssertDontSee("Changed")

	path := "/drip-campaigns/" + itoa(drip.ID) + "/deliveries/" + itoa(first.ID)
	client.ActingAs(&user).Get(path).AssertOK().
		AssertSee("Hi Dana").
		AssertHeaderContains("Content-Security-Policy", "sandbox").
		AssertDontSee("/u/" + first.Token)
	client.ActingAs(&user).Get("/drip-campaigns/" + itoa(drip.ID+1) + "/deliveries/" + itoa(first.ID)).AssertNotFound()
}
