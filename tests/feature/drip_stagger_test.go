package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaggeredDripsStartGroupsDaysApart(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	user := client.Create(factories.User.State(factories.Marketing))
	contacts := client.CreateMany(5, factories.Contact)
	drip, list := readyDrip(t, client, contacts, 0, 3)
	ctx := client.Context()
	start := time.Now()
	if _, err := db.Table("list_members").WhereEq("list_id", list.ID).WhereEq("contact_id", contacts[4].ID).
		Update(ctx, db.Values{"joined_at": start.AddDate(0, 0, -10)}); err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&user)
	path := "/drip-campaigns/" + itoa(drip.ID)
	settings := func(groups, days string) url.Values {
		return url.Values{
			"name": {"Welcome"}, "start_type": {"after_joining"}, "list_id": {itoa(list.ID)},
			"subscription_type_id": {itoa(*drip.SubscriptionTypeID)}, "from_name": {"Northwind"}, "from_local": {"news"},
			"from_domain": {"mail.example.com"}, "track_opens": {"true"}, "track_clicks": {"true"},
			"stagger_groups": {groups}, "stagger_days": {days},
		}
	}
	as.From(path+"/edit").Patch(path, settings("13", "7")).AssertInvalidMessage("stagger_groups", "Use 1 to 12 groups.")
	as.From(path+"/edit").Patch(path, settings("2", "7")).AssertRedirect(path + "/edit")
	as.Get(path+"/edit?preview_contact="+itoa(contacts[2].ID)).ReloadOnly("path").
		AssertProp("path.basis", "starts_now").
		AssertProp("path.group", float64(2))

	drip, err := model.Find[models.DripCampaign](ctx, drip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	week := 7 * 24 * time.Hour
	groups := map[int64]int{contacts[4].ID: 1, contacts[0].ID: 1, contacts[1].ID: 1, contacts[2].ID: 2, contacts[3].ID: 2}
	for id, group := range groups {
		found := enrollment(t, client, drip.ID, id)
		offset := time.Duration(group-1) * week
		if found.StaggerGroup == nil || *found.StaggerGroup != group || found.StartedAt.Sub(start).Round(time.Minute) != offset {
			t.Errorf("contact %d is in group %v from %v", id, found.StaggerGroup, found.StartedAt)
		}
	}
	as.From(path+"/edit").Patch(path, settings("3", "7")).
		AssertInvalidMessage("stagger_groups", "Groups can't change once the drip campaign has started.")

	handled := 0
	sendDue(t, client, jobs, &handled)
	if sent := len(emails.Emails()); sent != 3 {
		t.Fatalf("group 1 got %d emails", sent)
	}

	client.Travel(24 * time.Hour)
	waiting := client.Create(factories.Contact)
	if _, err := actions.AddToList(ctx, &list, []int64{waiting.ID}, &user); err != nil {
		t.Fatal(err)
	}
	held := enrollment(t, client, drip.ID, waiting.ID)
	if held.StaggerGroup == nil || *held.StaggerGroup != 2 || held.StartedAt.Sub(start).Round(time.Minute) != week {
		t.Errorf("a contact joining before group 2 started is in group %v from %v", held.StaggerGroup, held.StartedAt)
	}

	client.Travel(2*24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)
	if sent := len(emails.Emails()); sent != 6 {
		t.Fatalf("after group 1's second email %d went out", sent)
	}

	client.Travel(4 * 24 * time.Hour)
	sendDue(t, client, jobs, &handled)
	if sent := len(emails.Emails()); sent != 9 {
		t.Fatalf("after group 2 started %d emails went out", sent)
	}

	late := client.Create(factories.Contact)
	if _, err := actions.AddToList(ctx, &list, []int64{late.ID}, &user); err != nil {
		t.Fatal(err)
	}
	if joined := enrollment(t, client, drip.ID, late.ID); joined.StaggerGroup != nil {
		t.Errorf("a contact joining after the last group started is in group %d", *joined.StaggerGroup)
	}
	sendDue(t, client, jobs, &handled)

	as.Get(path).
		AssertProp("drip.stagger_groups", float64(2)).
		AssertProp("emails.0.groups.0.group", float64(1)).
		AssertProp("emails.0.groups.0.sent", float64(3)).
		AssertProp("emails.0.groups.1.sent", float64(3)).
		AssertProp("emails.0.groups.2.group", nil).
		AssertProp("emails.0.groups.2.sent", float64(1)).
		AssertProp("emails.1.groups.0.sent", float64(3)).
		AssertProp("emails.1.groups.1.sent", float64(0)).
		AssertProp("contacts.total", float64(7))
	as.Get(path+"?group=2").AssertProp("contacts.total", float64(3)).AssertProp("contacts.data.0.group", float64(2))
	as.Get(path+"?group=none").AssertProp("contacts.total", float64(1)).AssertProp("contacts.data.0.contact.id", float64(late.ID))
}

func TestStaggeredDateDripsSendEachGroupLater(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	jobs := queuetest.New(client, queuetest.Only(actions.SendDripEmail{}))
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(2026, time.December, 14, 14, 0, 0, 0, location))
	ctx := client.Context()
	if err := model.Create(ctx, &models.CustomField{
		Entity: models.ContactField, Key: "renewal_date", Label: "Renewal date", Type: models.DateField,
	}); err != nil {
		t.Fatal(err)
	}
	renews := func(contact *models.Contact) {
		contact.CustomFields = db.NewJSON(map[string]any{"renewal_date": "2026-12-20"})
	}
	first := client.Create(factories.Contact, renews)
	second := client.Create(factories.Contact, renews)

	drip, _ := readyDrip(t, client, []models.Contact{first, second}, 0)
	if err := model.Update(ctx, &drip, db.Values{
		"start_type": string(models.OnDate), "date_field": "renewal_date", "send_time": "09:00",
		"stagger_groups": 2, "stagger_days": 7,
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)
	if next := enrollment(t, client, drip.ID, first.ID).NextSendAt; next == nil || !next.Equal(time.Date(2026, time.December, 20, 9, 0, 0, 0, location)) {
		t.Errorf("group 1 is next due %v", next)
	}

	client.Travel(7*24*time.Hour + time.Minute)
	sendDue(t, client, jobs, &handled)
	if next := enrollment(t, client, drip.ID, second.ID).NextSendAt; next == nil || !next.Equal(time.Date(2026, time.December, 27, 9, 0, 0, 0, location)) {
		t.Errorf("group 2 is next due %v", next)
	}
}
