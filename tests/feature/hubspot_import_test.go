package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func fakeHubSpot(t *testing.T, client *laraveltest.Client, adminEmail string) {
	pages := map[string]any{
		"GET /account-info/v3/details": map[string]any{"portalId": 4821907},
		"GET /crm/v3/owners": map[string]any{"results": []any{
			map[string]any{"id": "1", "email": adminEmail},
			map[string]any{"id": "2", "email": "d.reyes@northwind.io"},
		}},
		"GET /crm/v3/properties/contacts": map[string]any{"results": []any{
			map[string]any{"name": "email", "label": "Email", "type": "string", "hubspotDefined": true},
			map[string]any{"name": "industry_segment", "label": "Industry", "type": "enumeration", "fieldType": "select", "options": []any{
				map[string]any{"label": "Logistics", "value": "logistics"},
				map[string]any{"label": "Retail", "value": "retail"},
			}},
		}},
		"GET /crm/v3/properties/companies": map[string]any{"results": []any{
			map[string]any{"name": "employee_band", "label": "Employee band", "type": "string", "fieldType": "text"},
		}},
		"GET /crm/v3/objects/companies": map[string]any{
			"results": []any{map[string]any{"id": "10", "properties": map[string]string{"name": "Contoso", "domain": "www.contoso.com", "hubspot_owner_id": "1", "employee_band": "50-200"}}},
			"paging":  map[string]any{"next": map[string]any{"after": "10"}},
		},
		"GET /crm/v3/objects/companies?after=10": map[string]any{
			"results": []any{map[string]any{"id": "11", "properties": map[string]string{"name": "Contoso Ltd", "domain": "contoso.com"}}, map[string]any{"id": "12", "properties": map[string]string{"name": "Corner Shop"}}},
		},
		"GET /crm/v3/objects/contacts": map[string]any{"results": []any{
			map[string]any{"id": "101", "properties": map[string]string{
				"email": "Ana@Contoso.com", "firstname": "Ana", "lastname": "Costa", "lifecyclestage": "marketingqualifiedlead",
				"hubspot_owner_id": "2", "associatedcompanyid": "10", "industry_segment": "logistics",
			}},
			map[string]any{"id": "102", "properties": map[string]string{"firstname": "Hannah", "lastname": "Weiss"}},
		}},
		"GET /crm/v3/objects/notes": map[string]any{"results": []any{
			map[string]any{
				"id":           "900",
				"properties":   map[string]string{"hs_note_body": "<p>Called &amp; left a message</p>", "hs_timestamp": "2026-11-01T10:00:00Z", "hubspot_owner_id": "1"},
				"associations": map[string]any{"contacts": map[string]any{"results": []any{map[string]any{"id": "101"}}}},
			},
		}},
		"POST /crm/v3/lists/search":       map[string]any{"lists": []any{map[string]any{"listId": "7", "name": "Webinar attendees"}}, "hasMore": false, "offset": 1},
		"GET /crm/v3/lists/7/memberships": map[string]any{"results": []any{map[string]any{"recordId": "101"}, map[string]any{"recordId": "102"}}},
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer pat-na1-good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		key := r.Method + " " + r.URL.Path
		if after := r.URL.Query().Get("after"); after != "" {
			key += "?after=" + after
		}
		page, ok := pages[key]
		if !ok {
			t.Errorf("unexpected HubSpot request %s", key)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(page)
	}))
	t.Cleanup(server.Close)

	svc := services.From(client.Context())
	svc.HTTP = server.Client()
	svc.HubSpotURL = server.URL
}

func TestAdminsImportFromHubSpot(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	fakeHubSpot(t, client, admin.Email)
	as := client.ActingAs(&admin)

	as.From("/settings/imports").PostJSON("/settings/imports/hubspot", map[string]any{"token": "pat-na1-bad", "parts": actions.HubSpotParts}).
		AssertInvalidMessage("token", "HubSpot didn't accept the access token. Create a new one in the private app and import again.")
	as.PostJSON("/settings/imports/hubspot", map[string]any{"token": "pat-na1-good", "parts": []string{}}).
		AssertInvalidMessage("parts", "Pick at least one thing to import.")

	as.From("/settings/imports").Post("/settings/imports/hubspot", url.Values{"token": {"pat-na1-good"}, "parts[]": actions.HubSpotParts}).
		AssertFlash("toast.title", "HubSpot import started")

	imp, err := model.Query[models.Import]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if imp.Name != "HubSpot account 4821907" || imp.Status != models.ImportCompletedSkipping || imp.Credentials != nil {
		t.Fatalf("the import is %+v", imp)
	}

	ana, err := model.Query[models.Contact]().With("company").WhereEq("normalized_email", "ana@contoso.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *ana.Name != "Ana Costa" || ana.LifecycleStage != models.MQL || ana.Company.Name != "Contoso" ||
		*ana.Company.Domain != "contoso.com" || *ana.OwnerID != admin.ID || ana.CustomFields.V["industry"] != "Logistics" {
		t.Errorf("Ana was imported as %+v with company %+v", ana, ana.Company)
	}
	if ana.Company.CustomFields.V["employee_band"] != "50-200" {
		t.Errorf("Contoso has custom fields %v", ana.Company.CustomFields.V)
	}

	note, err := model.Query[models.Note]().WhereEq("contact_id", ana.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if note.Body != "Called & left a message" || *note.UserID != admin.ID || note.CreatedAt.Format("2006-01-02") != "2026-11-01" {
		t.Errorf("the note is %+v", note)
	}

	members, err := db.Table("list_members").
		Join("lists", "lists.id", "=", "list_members.list_id").
		WhereEq("lists.name", "Webinar attendees").
		Pluck[int64](client.Context(), "list_members.contact_id")
	if err != nil || len(members) != 1 || members[0] != ana.ID {
		t.Errorf("the list has members %v: %v", members, err)
	}

	as.Get("/settings/imports/"+itoa(imp.ID)).
		AssertProp("report.counts.created", 3).
		AssertProp("report.counts.skipped", 2).
		AssertProp("owners.0.user.name", admin.Name).
		AssertProp("owners.1.source_email", "d.reyes@northwind.io").
		AssertProp("owners.1.user", nil).
		AssertProp("owners.1.contacts", 1).
		AssertProp("reasons.0.label", "Domain already used by another company").
		AssertProp("skipped.data.0.record", "Contoso Ltd").
		AssertProp("skipped.data.0.source_id", "11").
		AssertProp("skipped.data.1.record", "Hannah Weiss").
		AssertProp("skipped.data.1.reason", "No email address")

	as.From("/settings/imports").Post("/settings/imports/hubspot", url.Values{"token": {"pat-na1-good"}, "parts[]": actions.HubSpotParts}).
		AssertFlash("toast.title", "HubSpot import started")
	client.AssertDatabaseCount("imports", 2)
	client.AssertDatabaseCount("notes", 1)
	client.AssertDatabaseCount("companies", 2)
	client.AssertDatabaseCount("contacts", 1)
}
