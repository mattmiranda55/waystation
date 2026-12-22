package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsManageRoutingRules(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	org := buildOrg(client)
	source := client.Create(factories.LeadSource)
	as := client.ActingAs(&admin).From("/settings/lead-routing")

	rule := map[string]any{
		"name":  "EMEA demo requests",
		"match": "all",
		"conditions": []map[string]any{
			{"field": "source", "operator": "in", "value": []string{source.Value()}},
			{"field": "email_domain", "operator": "ends_with", "value": ".de"},
		},
		"method":          "round_robin",
		"team_id":         org.manager.ID,
		"include_manager": true,
		"user_id":         org.peer.ID,
	}
	as.PostJSON("/settings/lead-routing/rules", rule).AssertFlash("toast.title", "Added EMEA demo requests")
	client.AssertDatabaseHas("routing_rules", db.Values{
		"name": "EMEA demo requests", "position": 0, "team_id": org.manager.ID, "user_id": nil, "active": true,
	})

	rule["conditions"] = []map[string]any{{"field": "source", "operator": "in", "value": []string{"api:999"}}}
	as.PostJSON("/settings/lead-routing/rules", rule).AssertInvalid("conditions")
	rule["conditions"] = []map[string]any{{"field": "employees", "operator": "gt", "value": 50}}
	as.PostJSON("/settings/lead-routing/rules", rule).AssertInvalid("conditions")
	rule["conditions"] = []map[string]any{{"field": "job_title", "operator": "contains", "value": "Director"}}
	rule["team_id"] = org.rep.ID
	as.PostJSON("/settings/lead-routing/rules", rule).AssertInvalid("team_id")

	rule["name"], rule["method"], rule["team_id"] = "Directors", "fixed", nil
	as.PostJSON("/settings/lead-routing/rules", rule).AssertFlash("toast.title", "Added Directors")

	rules, err := model.Query[models.RoutingRule]().OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.PutJSON("/settings/lead-routing", map[string]any{
		"order":             []int64{rules[1].ID, rules[0].ID},
		"fallback_owner_id": org.manager.ID,
	}).AssertFlash("toast.title", "Lead routing saved")
	client.AssertDatabaseHas("routing_rules", db.Values{"id": rules[1].ID, "position": 0})
	client.AssertDatabaseHas("settings", db.Values{"lead_fallback_owner_id": org.manager.ID})

	rule["name"] = "Senior directors"
	as.PutJSON("/settings/lead-routing/rules/"+itoa(rules[1].ID), rule).AssertFlash("toast.title", "Saved Senior directors")
	client.AssertDatabaseHas("routing_rules", db.Values{"id": rules[1].ID, "name": "Senior directors"})

	as.Post("/settings/lead-routing/rules/"+itoa(rules[0].ID)+"/pause", nil).
		AssertFlash("toast.title", "EMEA demo requests paused")
	client.AssertDatabaseHas("routing_rules", db.Values{"id": rules[0].ID, "active": false})
	as.Delete("/settings/lead-routing/rules/"+itoa(rules[0].ID)).AssertFlash("toast.title", "EMEA demo requests deleted")

	client.ActingAs(&admin).Get("/settings/lead-routing").
		AssertProp("rules.0.name", "Senior directors").
		AssertProp("teams.0.id", org.manager.ID).
		AssertProp("fallbackOwner", org.manager.ID)

	client.ActingAs(&org.manager).Get("/settings/lead-routing").AssertForbidden()
	client.ActingAs(&org.manager).PostJSON("/settings/lead-routing/rules", rule).AssertForbidden()
}

func TestAPISourceKeysAreShownOnceAndCanBeRotated(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin).From("/settings/lead-routing")

	first := as.PostJSON("/settings/lead-routing/sources", map[string]any{"name": "Website chat"}).
		AssertFlash("leadKey.source", "Website chat").
		Flash[string]("leadKey.key")
	client.WithToken(first).PostJSON("/api/v1/leads", map[string]any{"email": "a@example.com"}).AssertCreated()

	source, err := model.Query[models.LeadSource]().WhereEq("name", "Website chat").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	second := as.Put("/settings/lead-routing/sources/"+itoa(source.ID)+"/key", nil).Flash[string]("leadKey.key")
	client.WithToken(first).PostJSON("/api/v1/leads", map[string]any{"email": "b@example.com"}).AssertUnauthorized()
	client.WithToken(second).PostJSON("/api/v1/leads", map[string]any{"email": "b@example.com"}).AssertCreated()

	as.PutJSON("/settings/lead-routing/sources/"+itoa(source.ID), map[string]any{"name": ""}).AssertInvalid("name")
	as.PutJSON("/settings/lead-routing/sources/"+itoa(source.ID), map[string]any{"name": "Support chat"}).AssertFlash("toast.title", "Source renamed")

	client.ActingAs(&admin).Get("/settings/lead-routing").
		AssertProp("apiSources.0.name", "Support chat").
		AssertProp("apiSources.0.leads_30d", 2).
		AssertProp("apiSources.0.key_hint", second[:8])

	as.Delete("/settings/lead-routing/sources/"+itoa(source.ID)).AssertFlash("toast.title", "Support chat deleted")
	client.WithToken(second).PostJSON("/api/v1/leads", map[string]any{"email": "c@example.com"}).AssertUnauthorized()
	client.AssertDatabaseCount("leads", 2)
}
