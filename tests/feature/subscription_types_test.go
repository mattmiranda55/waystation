package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSettingsCountTheBroadcastsSentAsATypeAndFromADomain(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	broadcast, _ := startedBroadcast(t, client, client.CreateMany(1, factories.Contact))
	domain, err := model.Query[models.SendingDomain]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	page := as.Get("/settings/subscription-types").AssertProp("subscriptionTypes.0.broadcast_count", 1)
	if page.Prop[any]("subscriptionTypes.0.last_sent_at") == nil {
		t.Error("the type has no last sent date")
	}
	as.Get("/settings/email-sending").AssertProp("domains.0.broadcasts_sent", 1)

	from := as.From("/settings/email-sending")
	from.Delete("/settings/sending-domains/"+itoa(domain.ID)).
		AssertFlash("toast.description", "Domains that have sent broadcasts can't be removed.")
	from.Delete("/settings/subscription-types/"+itoa(*broadcast.SubscriptionTypeID)).
		AssertFlash("toast.description", "Broadcasts were sent as this type, so its opt-outs have to stay.")
}

func TestSubscriptionTypesADraftUsesCantBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	broadcast := readyBroadcast(t, client, nil)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).From("/settings/subscription-types").
		Delete("/settings/subscription-types/"+itoa(*broadcast.SubscriptionTypeID)).
		AssertFlash("toast.description", "The broadcast December news uses it. Remove it there first.")
}

func TestUnusedSubscriptionTypesCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	events := models.SubscriptionType{Name: "Events"}
	if err := model.Create(client.Context(), &events); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).From("/settings/subscription-types").
		Delete("/settings/subscription-types/"+itoa(events.ID)).
		AssertFlash("toast.title", "Events deleted")
	client.AssertDatabaseCount("subscription_types", 0)
}
