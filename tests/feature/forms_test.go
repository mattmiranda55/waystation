package feature_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMarketingBuildsSignupForms(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	marketer := client.Create(factories.User.State(factories.Marketing))
	member := client.Create(factories.User)
	list := client.Create(factories.List)
	segment := client.Create(factories.List, func(list *models.List) { list.Kind = models.SegmentList })
	updates := models.SubscriptionType{Name: "Product updates"}
	if err := model.Create(client.Context(), &updates); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Post("/forms", nil).AssertForbidden()

	as := client.ActingAs(&marketer).From("/forms")
	as.Post("/forms", nil)
	created, err := model.Query[models.Form]().WhereEq("name", "Untitled form").WhereEq("kind", models.FormSource).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("/forms/%d", created.ID)
	as.Post("/forms", nil).AssertRedirect(fmt.Sprintf("/forms/%d/edit", created.ID+1))
	as.Get(url+"/edit").AssertOK().AssertProp("form.subscriptions.0.mode", "off")

	form := map[string]any{
		"name":    "Demo request",
		"heading": "Book a demo",
		"fields": []map[string]any{
			{"key": "email", "label": "Work email", "placeholder": "name@company.com", "required": false},
			{"key": "company", "label": "Company", "required": true},
		},
		"list_id": list.ID,
		"subscriptions": []map[string]any{
			{"subscription_type_id": updates.ID, "mode": "checkbox", "label": "Send me product updates"},
		},
		"lifecycle_stage": "mql",
		"after_submit":    "message",
		"success_message": "Thanks. We'll email you.",
		"redirect_url":    "",
		"submit_label":    "Request a demo",
		"allowed_domains": []string{"Northwind.io", "*.northwind.io"},
	}
	as.PatchJSON(url, form).AssertFlash("toast.title", "Form saved")
	saved, err := model.Find[models.Form](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Fields.V[0].Required || saved.AllowedDomains.V[0] != "northwind.io" || *saved.ListID != list.ID {
		t.Errorf("the saved form is %+v", saved)
	}

	form["fields"] = []map[string]any{{"key": "company", "label": "Company"}}
	as.PatchJSON(url, form).AssertInvalid("fields")
	form["fields"] = []map[string]any{{"key": "email", "label": "Email"}}
	form["list_id"] = segment.ID
	as.PatchJSON(url, form).AssertInvalid("list_id")
	form["list_id"] = nil
	form["subscriptions"] = []map[string]any{{"subscription_type_id": updates.ID, "mode": "checkbox", "label": " "}}
	as.PatchJSON(url, form).AssertInvalid("subscriptions.0.label")
	form["subscriptions"] = []map[string]any{}
	form["after_submit"], form["redirect_url"] = "redirect", "northwind.io/thanks"
	as.PatchJSON(url, form).AssertInvalid("redirect_url")
	form["redirect_url"] = "https://northwind.io/thanks"
	form["allowed_domains"] = []string{"localhost"}
	as.PatchJSON(url, form).AssertInvalid("allowed_domains")

	as.Post(url+"/pause", nil).AssertFlash("toast.title", "Form paused")
	client.AssertDatabaseHas("lead_sources", db.Values{"id": created.ID, "status": "paused"})
	as.Delete(url+"/pause").AssertFlash("toast.title", "Form resumed")
	client.AssertDatabaseHas("lead_sources", db.Values{"id": created.ID, "status": "active"})

	client.ActingAs(&member).Get("/forms").AssertOK().AssertProp("forms.0.name", "Demo request")
}

func TestVisitorsSubmitSignupForms(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	marketer := client.Create(factories.User.State(factories.Marketing))
	list := client.Create(factories.List)
	updates := models.SubscriptionType{Name: "Product updates"}
	if err := model.Create(client.Context(), &updates); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "country", "Country", models.DropdownField
		field.Options = new(db.NewJSON([]string{"Germany", "Portugal"}))
	})
	form := client.Create(factories.Form, func(form *models.Form) {
		form.Name = "Demo request"
		form.Fields = db.NewJSON([]models.FormField{
			{Key: "email", Label: "Work email", Required: true},
			{Key: "first_name", Label: "First name", Required: true},
			{Key: "country", Label: "Where are you based"},
		})
		form.ListID = &list.ID
		form.Subscriptions = db.NewJSON([]models.FormSubscription{
			{SubscriptionTypeID: updates.ID, Mode: models.CheckboxOptIn, Label: "Send me product updates"},
		})
		form.LifecycleStage = models.MQL
		form.AllowedDomains = db.NewJSON([]string{"northwind.io"})
	})
	url := fmt.Sprintf("/f/%d", form.ID)

	page := client.Get(url+"?embed=1").AssertOK().
		AssertProp("embedded", true).
		AssertProp("form.fields.2.type", "dropdown").
		AssertProp("form.consents.0.label", "Send me product updates")
	if csp := page.Header.Get("Content-Security-Policy"); csp != "frame-ancestors 'self' https://northwind.io" {
		t.Errorf("the form's CSP is %q", csp)
	}
	client.Get("/f/embed.js").AssertOK().AssertHeader("Content-Type", "text/javascript; charset=utf-8")

	client.PostJSON(url, map[string]any{"values": map[string]any{"email": "marta@litware.pt"}}).AssertInvalid("first_name")
	client.PostJSON(url, map[string]any{"values": map[string]any{"email": "marta@litware.pt", "first_name": "Marta", "country": "Spain"}}).
		AssertInvalid("country")

	client.PostJSON(url, map[string]any{
		"values":   map[string]any{"email": "Marta@Litware.pt", "first_name": "Marta", "country": "Portugal"},
		"consents": []int64{},
		"page_url": "https://northwind.io/pricing",
	}).AssertCreated()

	contact, err := model.Query[models.Contact]().WhereEq("normalized_email", "marta@litware.pt").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *contact.Name != "Marta" || contact.LifecycleStage != models.MQL || *contact.Source != "Demo request" || contact.CustomFields.V["country"] != "Portugal" {
		t.Errorf("the contact is %q, a %s from %q in %v", *contact.Name, contact.LifecycleStage, *contact.Source, contact.CustomFields.V["country"])
	}
	client.AssertDatabaseHas("list_members", db.Values{"list_id": list.ID, "contact_id": contact.ID})
	client.AssertDatabaseHas("list_events", db.Values{"list_id": list.ID, "contact_id": contact.ID, "via": "Signup form"})
	client.AssertDatabaseHas("leads", db.Values{"contact_id": contact.ID, "lead_source_id": form.ID, "page_url": "https://northwind.io/pricing", "existing": false})

	if err := db.Table("contact_subscriptions").Insert(client.Context(), db.Values{
		"contact_id": contact.ID, "subscription_type_id": updates.ID, "subscribed": false, "source": "Preference center",
		"changed_at": contact.CreatedAt,
	}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(url, map[string]any{
		"values":   map[string]any{"email": "marta@litware.pt", "first_name": "Marta"},
		"consents": []int64{updates.ID},
	}).AssertCreated()
	client.AssertDatabaseHas("contact_subscriptions", db.Values{"contact_id": contact.ID, "subscription_type_id": updates.ID, "subscribed": true})
	client.AssertDatabaseCount("list_members", 1)

	as := client.ActingAs(&marketer)
	as.Get(fmt.Sprintf("/forms/%d", form.ID)).AssertOK().
		AssertProp("counts.all", float64(2)).
		AssertProp("counts.updated", float64(1)).
		AssertProp("stats.new_contacts_30d", float64(1)).
		AssertProp("submissions.data.0.outcome", "updated").
		AssertProp("submissions.data.1.fields.1.label", "Where are you based")

	export := as.Get(fmt.Sprintf("/forms/%d/export?columns[]=email&columns[]=country&columns[]=subscription_%d&columns[]=page_url", form.ID, updates.ID))
	export.AssertOK()
	want := "Email,Where are you based,Opted in to Product updates,Page URL\nMarta@Litware.pt,Portugal,No,https://northwind.io/pricing\nMarta@Litware.pt,,Yes,\n"
	if export.Body != want {
		t.Errorf("the export is:\n%s\nwant:\n%s", export.Body, want)
	}

	as.Post(fmt.Sprintf("/forms/%d/pause", form.ID), nil)
	client.PostJSON(url, map[string]any{"values": map[string]any{"email": "dana@contoso.com", "first_name": "Dana"}}).
		AssertStatus(http.StatusGone)
	client.Get(url).AssertOK().AssertProp("form.closed", true)
}

func TestADeletedFormClosesAndKeepsItsLeads(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	form := client.Create(factories.Form)
	lead := client.Create(factories.Lead, func(lead *models.InboundLead) { lead.LeadSourceID = form.ID })
	marketer := client.Create(factories.User.State(factories.Marketing))

	as := client.ActingAs(&marketer)
	as.Delete("/forms/" + itoa(form.ID)).AssertRedirect("/forms")

	as.Get("/forms").AssertProp("forms", []any{})
	as.Get("/forms/" + itoa(form.ID)).AssertNotFound()
	client.Get("/f/" + itoa(form.ID)).AssertNotFound()
	client.AssertDatabaseHas("leads", db.Values{"id": lead.ID, "lead_source_id": form.ID})
}

func TestFormsOnlyFillBlankFieldsOfExistingContacts(t *testing.T) {
	client := tests.New(t)
	settings := setUp(client)
	fallback := client.Create(factories.User)
	if err := model.Update(client.Context(), &settings, db.Values{"lead_fallback_owner_id": fallback.ID}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"country", "city", "plan"} {
		client.Create(factories.CustomField, func(field *models.CustomField) { field.Key, field.Label, field.Type = key, key, models.TextField })
	}
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "marta@litware.pt", "marta@litware.pt"
		contact.Name, contact.JobTitle, contact.OwnerID, contact.CompanyID = new("Marta Reis"), nil, nil, nil
		contact.CustomFields = db.NewJSON(map[string]any{"country": "Portugal", "city": ""})
	})
	form := client.Create(factories.Form, func(form *models.Form) {
		form.Fields = db.NewJSON([]models.FormField{
			{Key: "email", Label: "Email", Required: true}, {Key: "first_name", Label: "First name"},
			{Key: "job_title", Label: "Job title"}, {Key: "company", Label: "Company"}, {Key: "country", Label: "Country"}, {Key: "city", Label: "City"}, {Key: "plan", Label: "Plan"},
		})
	})
	client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)))

	client.PostJSON(fmt.Sprintf("/f/%d", form.ID), map[string]any{
		"values": map[string]any{"email": "marta@litware.pt", "first_name": "Someone", "job_title": "CTO", "company": "Litware", "country": "Spain", "city": "Porto", "plan": "Pro"},
	}).AssertCreated()
	saved := func() map[string]any {
		fresh, err := model.Find[models.Contact](client.Context(), contact.ID)
		if err != nil {
			t.Fatal(err)
		}
		return fresh.CustomFields.V
	}
	if got := saved(); got["country"] != "Portugal" || got["city"] != "Porto" || got["plan"] != "Pro" {
		t.Errorf("after the form the contact has %v", got)
	}
	lead, err := model.Query[models.InboundLead]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(lead.Fields.V, func(field models.LeadField) bool { return field.Value == "Spain" }) {
		t.Errorf("the lead has %v", lead.Fields.V)
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "name": "Marta Reis", "job_title": "CTO", "owner_id": fallback.ID})
	company, err := model.Query[models.Company]().WhereEq("name", "Litware").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "company_id": company.ID})

	postLead(client, map[string]any{"email": "marta@litware.pt", "country": "Spain"}).AssertCreated()
	if got := saved()["country"]; got != "Spain" {
		t.Errorf("after the API lead the country is %v", got)
	}
}
