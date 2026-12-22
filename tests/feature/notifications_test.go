package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheBellListsAndOpensNotifications(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	for _, title := range []string{"First", "Second"} {
		if err := actions.Notify(client.Context(), user.ID, models.ImportNotice, title, "", "/tasks"); err != nil {
			t.Fatal(err)
		}
	}
	first, err := model.Query[models.Notification]().OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&user)
	as.Get("/notifications").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "last_active_at": nil})
	as.Get("/contacts").AssertProp("unread", 2)
	as.Get("/notifications").AssertOK().
		AssertJSONPath("unread", 2).
		AssertJSONPath("notifications.0.title", "Second").
		AssertJSONPath("notifications.1.read_at", nil)
	client.ActingAs(&other).Get("/notifications").AssertJSONPath("unread", 0)
	client.ActingAs(&other).Get("/notifications/" + itoa(first.ID)).AssertNotFound()

	as = client.ActingAs(&user)
	as.Get("/notifications/" + itoa(first.ID)).AssertRedirect("/tasks")
	as.Get("/contacts").AssertProp("unread", 1)
	as.Post("/notification-reads", nil).AssertNoContent()
	as.Get("/contacts").AssertProp("unread", 0)
}

func TestNewOwnersAreNotifiedOfLeads(t *testing.T) {
	client := tests.New(t)
	fallback := client.Create(factories.User)
	settings := setUp(client)
	if err := model.Update(client.Context(), &settings, db.Values{"lead_fallback_owner_id": fallback.ID}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)))
	admin := client.Create(factories.User.State(factories.Admin))

	postLead(client, map[string]any{"email": "ana@example.net", "name": "Ana Silva"}).AssertCreated()
	postLead(client, map[string]any{"email": "ana@example.net"}).AssertCreated()
	client.AssertDatabaseCount("user_notifications", 1)
	client.AssertDatabaseHas("user_notifications", db.Values{
		"user_id": fallback.ID, "kind": "lead", "title": "Ana Silva was assigned to you as a lead", "detail": "ana@example.net",
	})

	leads, err := model.Query[models.InboundLead]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reassign := func(owner models.User, ids ...int64) {
		client.ActingAs(&admin).PatchJSON("/lead-owner", map[string]any{"leads": ids, "owner_id": owner.ID})
	}
	reassign(admin, leads[0].ID)
	client.AssertDatabaseMissing("user_notifications", db.Values{"user_id": admin.ID})

	rep := client.Create(factories.User)
	reassign(rep, leads[0].ID)
	client.AssertDatabaseHas("user_notifications", db.Values{"user_id": rep.ID, "title": "Ana Silva was assigned to you as a lead"})
}

func TestOldNotificationsArePruned(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.TravelTo(monday)
	if err := actions.Notify(client.Context(), user.ID, models.ReplyNotice, "Old", "", "/tasks"); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(monday.Add(91 * 24 * time.Hour))
	if err := actions.Notify(client.Context(), user.ID, models.ReplyNotice, "New", "", "/tasks"); err != nil {
		t.Fatal(err)
	}
	if err := actions.PruneNotifications(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("user_notifications", 1)
	client.AssertDatabaseHas("user_notifications", db.Values{"title": "New"})
}
