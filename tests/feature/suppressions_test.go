package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleAddSuppressionsByHand(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email = "Dana@Contoso.com"
		contact.NormalizedEmail = "dana@contoso.com"
	})
	as := client.ActingAs(&user)

	as.Post("/suppressions", url.Values{
		"emails[]": {"dana@contoso.com", "nope"},
		"reason":   {"manual"},
	}).AssertInvalidMessage("emails.1", "Line 2 isn't a valid email address.")

	as.Post("/suppressions", url.Values{
		"emails[]": {"DANA@contoso.com", "sam@example.com"},
		"reason":   {"complaint"},
		"note":     {"Asked by phone"},
	}).AssertFlash("toast.title", "Suppressed 2 addresses")
	as.Post("/suppressions", url.Values{"emails[]": {"sam@example.com"}, "reason": {"manual"}}).
		AssertFlash("toast.title", "Those addresses are already suppressed")

	as.Get("/suppressions?reasons[]=complaint&sort=email").
		AssertProp("suppressions.total", float64(2)).
		AssertProp("suppressions.data.0.email", "dana@contoso.com").
		AssertProp("suppressions.data.0.contact.id", float64(contact.ID)).
		AssertProp("suppressions.data.1.contact", nil).
		AssertProp("summary.total", float64(2)).
		AssertProp("canRemove", true)

	as.Get("/contacts/"+itoa(contact.ID)).AssertProp("suppression.reason", "complaint")

	suppression, err := actions.FindSuppression(client.Context(), "dana@contoso.com")
	if err != nil {
		t.Fatal(err)
	}
	as.Get("/suppressions/"+itoa(suppression.ID)).
		AssertProp("history.0.action", "added").
		AssertProp("history.0.note", "Asked by phone").
		AssertProp("history.0.user.id", float64(user.ID))
}

func TestMembersDontRemoveSuppressions(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Marketing))
	for _, email := range []string{"a@example.com", "b@example.com"} {
		if _, err := actions.Suppress(client.Context(), actions.NewSuppression{
			Email: email, Reason: models.HardBounce, SourceType: models.DeliverySource,
		}); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := model.Query[models.Suppression]().OrderBy("email").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Post("/suppression-removal", url.Values{"suppressions[]": {itoa(ids[0])}, "note": {"x"}}).
		AssertForbidden()

	as := client.ActingAs(&admin)
	as.DeleteJSON("/suppressions/"+itoa(ids[0]), map[string]any{}).AssertInvalidMessage("note", "Add a note so others know why it was removed.")
	as.DeleteJSON("/suppressions/"+itoa(ids[0]), map[string]any{"note": "Mailbox is back"}).
		AssertRedirect("/suppressions").
		AssertFlash("toast.title", "Removed a@example.com from the suppression list")
	as.Post("/suppression-removal", url.Values{"suppressions[]": {itoa(ids[1])}, "note": {"Fixed"}}).
		AssertFlash("toast.title", "Removed 1 address from the suppression list")

	left, err := db.Table("suppressions").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	removed, err := db.Table("suppression_events").WhereEq("action", "removed").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if left != 0 || removed != 2 {
		t.Errorf("%d suppressions left and %d removals recorded", left, removed)
	}
}

func TestAdminsManageSubscriptionTypes(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	contacts := client.CreateMany(3, factories.Contact)
	as := client.ActingAs(&admin)

	as.Post("/settings/subscription-types", url.Values{"name": {""}}).
		AssertInvalidMessage("name", "Enter a name contacts will recognize.")
	as.Post("/settings/subscription-types", url.Values{"name": {"Newsletter"}}).AssertFlash("toast.title", "Newsletter created")

	newsletter, err := model.Query[models.SubscriptionType]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.SetSubscription(client.Context(), contacts[0].ID, newsletter.ID, false, "Preference center"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.Suppress(client.Context(), actions.NewSuppression{
		Email: contacts[1].Email, Reason: models.Unsubscribed, SourceType: models.UnsubscribeSource,
	}); err != nil {
		t.Fatal(err)
	}

	as.Get("/settings/subscription-types").
		AssertProp("subscriptionTypes.0.subscribed_count", float64(1)).
		AssertProp("subscriptionTypes.0.opted_out_count", float64(1)).
		AssertProp("unsubscribedFromAll", float64(1))

	as.Patch("/settings/subscription-types/"+itoa(newsletter.ID), url.Values{"name": {"Monthly news"}}).
		AssertFlash("toast.title", "Monthly news saved")
	as.Get("/contacts/"+itoa(contacts[0].ID)).
		AssertProp("subscriptions.0.name", "Monthly news").
		AssertProp("subscriptions.0.status", "unsubscribed")
}
