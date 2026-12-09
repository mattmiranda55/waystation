package feature_test

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestTheDevSeederAddsASentCampaignWithActivity(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	campaign, err := model.Query[models.Campaign]().WhereEq("name", "November newsletter").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/campaigns/"+itoa(campaign.ID)).
		AssertInertia("Campaigns/Show").
		AssertProp("campaign.status", "sent").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where[float64]("stats.unique_opens", func(opens float64) bool { return opens > 0 }).
				Where[float64]("stats.unique_clicks", func(clicks float64) bool { return clicks > 0 }).
				CountBetween("links", 1, 2).
				CountBetween("timeline", 1, 200)
		})
}
