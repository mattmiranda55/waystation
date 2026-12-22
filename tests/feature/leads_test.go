package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const chatKey = "wsk_chat0000000000000000000000000000"

func postLead(client *laraveltest.Client, body map[string]any) *webtest.Response {
	return client.WithToken(chatKey).PostJSON("/api/v1/leads", body)
}

func TestAPISourcesSendLeadsToTheInbox(t *testing.T) {
	client := tests.New(t)
	fallback := client.Create(factories.User)
	settings := setUp(client)
	if err := model.Update(client.Context(), &settings, db.Values{"lead_fallback_owner_id": fallback.ID}); err != nil {
		t.Fatal(err)
	}
	source := client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)), func(source *models.LeadSource) {
		source.Name = "Website chat"
	})
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "country", "Country", models.DropdownField
		field.Options = new(db.NewJSON([]string{"DE", "US"}))
	})

	postLead(client, map[string]any{
		"email":      "Hannah@Fabrikam.co",
		"first_name": "Hannah",
		"last_name":  "Becker",
		"company":    "Fabrikam",
		"job_title":  "Head of Marketing Ops",
		"country":    "de",
		"message":    "We want to move off HubSpot.",
	}).AssertCreated().
		AssertJSONPath("data.status", "new").
		AssertJSONPath("data.routing", "fallback").
		AssertJSONPath("data.existing", false)

	contact, err := model.Query[models.Contact]().WhereEq("normalized_email", "hannah@fabrikam.co").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *contact.Name != "Hannah Becker" || *contact.Source != "Website chat" || *contact.OwnerID != fallback.ID {
		t.Errorf("the contact is %q from %q owned by %d", *contact.Name, *contact.Source, *contact.OwnerID)
	}
	if contact.LifecycleStage != models.Lead || contact.CustomFields.V["country"] != "DE" {
		t.Errorf("the contact is a %s with country %v", contact.LifecycleStage, contact.CustomFields.V["country"])
	}
	client.AssertDatabaseHas("companies", db.Values{"id": *contact.CompanyID, "name": "Fabrikam"})

	lead, err := model.Query[models.InboundLead]().WhereEq("contact_id", contact.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	labels := []string{}
	for _, field := range lead.Fields.V {
		labels = append(labels, field.Label)
	}
	if len(labels) != 4 {
		t.Errorf("the lead has the fields %v, want company, job title, country and message", labels)
	}
	client.AssertDatabaseMissing("lead_sources", db.Values{"id": source.ID, "last_received_at": nil})

	postLead(client, map[string]any{"email": " hannah@fabrikam.co ", "message": "Following up."}).
		AssertCreated().
		AssertJSONPath("data.existing", true).
		AssertJSONPath("data.routing", "existing_owner")
	client.AssertDatabaseCount("contacts", 1)

	postLead(client, map[string]any{"first_name": "No email"}).AssertInvalid("email")
	client.WithToken("wsk_wrong").PostJSON("/api/v1/leads", map[string]any{"email": "a@b.co"}).AssertUnauthorized()
	if err := model.Update(client.Context(), &source, db.Values{"deleted_at": source.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	postLead(client, map[string]any{"email": "a@b.co"}).AssertUnauthorized()
}

func TestRoutingRulesPickTheOwner(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	source := client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)))
	org := buildOrg(client)
	gone := client.Create(factories.User.State(factories.Deactivated), func(user *models.User) {
		user.ManagerID = &org.otherManager.ID
	})
	rules := []models.RoutingRule{
		{Name: "Paused", Match: models.MatchAll, Method: models.FixedUser, UserID: &org.peer.ID,
			Conditions: db.NewJSON([]models.RoutingCondition{{Field: "source", Operator: "in", Value: []any{source.Value()}}})},
		{Name: "Government", Active: true, Match: models.MatchAny, Method: models.FixedUser, UserID: &org.manager.ID,
			Conditions: db.NewJSON([]models.RoutingCondition{
				{Field: "email_domain", Operator: "ends_with", Value: ".gov"},
				{Field: "job_title", Operator: "contains", Value: "minister"},
			})},
		{Name: "Germany", Active: true, Match: models.MatchAll, Method: models.RoundRobin, TeamID: &org.otherManager.ID,
			Conditions: db.NewJSON([]models.RoutingCondition{
				{Field: "source", Operator: "in", Value: []any{source.Value()}},
				{Field: "email_domain", Operator: "ends_with", Value: ".de"},
			})},
	}
	for i := range rules {
		rules[i].Position = i
		if err := model.Create(client.Context(), &rules[i]); err != nil {
			t.Fatal(err)
		}
	}
	// Active defaults to true on insert, so the paused rule is paused afterwards.
	if err := model.Update(client.Context(), &rules[0], db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	second := client.Create(factories.User, func(user *models.User) { user.ManagerID = &org.otherManager.ID })

	ownerOf := func(email string) int64 {
		t.Helper()
		contact, err := model.Query[models.Contact]().WhereEq("normalized_email", email).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return *contact.OwnerID
	}

	postLead(client, map[string]any{"email": "a@agency.gov"}).AssertJSONPath("data.routing_label", "Government")
	postLead(client, map[string]any{"email": "b@example.com", "job_title": "Deputy Minister"})
	for _, email := range []string{"c@firma.de", "d@firma.de", "e@firma.de"} {
		postLead(client, map[string]any{"email": email}).AssertJSONPath("data.routing_label", "Germany")
	}
	postLead(client, map[string]any{"email": "f@example.com"}).AssertJSONPath("data.routing", "fallback")

	want := map[string]int64{
		"a@agency.gov": org.manager.ID, "b@example.com": org.manager.ID,
		"c@firma.de": org.otherRep.ID, "d@firma.de": second.ID, "e@firma.de": org.otherRep.ID,
	}
	for email, owner := range want {
		if got := ownerOf(email); got != owner {
			t.Errorf("%s went to user %d, want %d", email, got, owner)
		}
	}
	client.AssertDatabaseHas("contacts", db.Values{"normalized_email": "f@example.com", "owner_id": nil})
	client.AssertDatabaseMissing("contacts", db.Values{"owner_id": gone.ID})
}

func TestRejectingALeadHidesItsContact(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	admin := client.Create(factories.User.State(factories.Admin))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "spam@example.net", "spam@example.net"
	})
	customer := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	lead := client.Create(factories.Lead.For("contact", contact))
	known := client.Create(factories.Lead.For("contact", customer), func(lead *models.InboundLead) { lead.Existing = true })
	list := client.Create(factories.List)
	if _, err := actions.AddToList(client.Context(), &list, []int64{contact.ID, customer.ID}, &admin); err != nil {
		t.Fatal(err)
	}
	segment := client.Create(factories.List, func(list *models.List) {
		list.Kind = models.SegmentList
		list.Rules = new(db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{
			Match: models.MatchAll, Conditions: []models.Condition{{Field: "email", Operator: "contains", Value: "@"}},
		}}}))
	})
	refresh := func() {
		t.Helper()
		if err := actions.RefreshSegment(client.Context(), &segment); err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	enrollment := enroll(t, client, sequence, contact)

	as := client.ActingAs(&admin)
	setStatus := func(status string) {
		t.Helper()
		as.From("/leads").PatchJSON("/lead-status", map[string]any{
			"leads": []int64{lead.ID, known.ID}, "status": status, "reason": "Spam or fake details",
		}).AssertRedirect("/leads")
	}

	setStatus("rejected")
	refresh()
	client.AssertDatabaseMissing("contacts", db.Values{"id": contact.ID, "hidden_at": nil})
	client.AssertDatabaseHas("contacts", db.Values{"id": customer.ID, "hidden_at": nil})
	assertMembers(t, client.Context(), list.ID, customer.ID)
	assertMembers(t, client.Context(), segment.ID, customer.ID)
	client.AssertDatabaseHas("list_events", db.Values{"list_id": list.ID, "contact_id": contact.ID, "action": "left", "via": "Lead rejected"})
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "status": "unenrolled"})
	as.Get("/contacts").AssertProp("contacts.total", 1).AssertProp("contacts.data.0.id", customer.ID)
	as.Get("/contacts/" + itoa(contact.ID)).AssertOK()
	as.Get("/leads?status=rejected&search=spam@example.net").AssertProp("leads.total", 1)
	as.PostJSON("/sequences/"+itoa(sequence.ID)+"/enrollments", map[string]any{
		"source": "contacts", "contacts": []int64{contact.ID}, "start": monday.Format(time.DateOnly),
	}).AssertInvalid("contacts")
	as.PostJSON("/lists/"+itoa(list.ID)+"/members", map[string]any{"emails": []string{"spam@example.net"}}).
		AssertFlash("toast.title", "No contacts added. Contacts whose lead was rejected can't join a list.")
	assertMembers(t, client.Context(), list.ID, customer.ID)

	setStatus("new")
	refresh()
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "hidden_at": nil})
	assertMembers(t, client.Context(), list.ID, contact.ID, customer.ID)
	assertMembers(t, client.Context(), segment.ID, contact.ID, customer.ID)
	as.Get("/contacts").AssertProp("contacts.total", 2)
}

func TestANewLeadShowsAHiddenContactAgain(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)))
	postLead(client, map[string]any{"email": "ana@example.net"}).AssertCreated()
	lead, err := model.Query[models.InboundLead]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PatchJSON("/lead-status", map[string]any{"leads": []int64{lead.ID}, "status": "rejected", "reason": "Not a fit"})
	client.AssertDatabaseMissing("contacts", db.Values{"id": lead.ContactID, "hidden_at": nil})

	postLead(client, map[string]any{"email": "ana@example.net"}).AssertCreated()
	client.AssertDatabaseHas("contacts", db.Values{"id": lead.ContactID, "hidden_at": nil})
}

func TestTheLeadInboxQualifiesRejectsAndReassigns(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	org := buildOrg(client)
	chat := client.Create(factories.LeadSource, func(source *models.LeadSource) { source.Name = "Website chat" })
	lead := func(owner models.User, name string) models.InboundLead {
		contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(owner)), func(contact *models.Contact) {
			contact.Name = &name
		})
		return client.Create(factories.Lead.For("contact", contact).For("lead_source", chat))
	}
	dana := lead(org.rep, "Dana Kim")
	omar := lead(org.peer, "Omar Haddad")
	other := lead(org.otherRep, "Lena Vogel")
	client.Create(factories.Lead, func(lead *models.InboundLead) { lead.Status = models.QualifiedLead })

	as := client.ActingAs(&org.manager)
	as.Get("/leads").
		AssertProp("counts.new", 3).
		AssertProp("counts.qualified", 1).
		AssertProp("leads.total", 3)
	as.Get("/leads?search=dana").AssertProp("leads.total", 1).AssertProp("leads.data.0.contact.name", "Dana Kim")
	as.Get("/leads?owners[]="+itoa(org.otherRep.ID)).
		AssertProp("leads.data.0.contact.name", "Lena Vogel").
		AssertProp("leads.data.0.editable", false)
	as.Get("/leads?sources[]="+chat.Value()).AssertProp("leads.total", 3)

	as.From("/leads").PatchJSON("/lead-status", map[string]any{"leads": []int64{dana.ID, omar.ID}, "status": "qualified"}).
		AssertRedirect("/leads")
	client.AssertDatabaseHas("leads", db.Values{"id": omar.ID, "status": "qualified"})
	as.PatchJSON("/lead-status", map[string]any{"leads": []int64{other.ID}, "status": "qualified"}).AssertForbidden()

	as.PatchJSON("/lead-status", map[string]any{"leads": []int64{dana.ID}, "status": "rejected", "reason": "Other"}).
		AssertInvalid("note")
	as.From("/leads").PatchJSON("/lead-status", map[string]any{"leads": []int64{dana.ID}, "status": "rejected", "reason": "Not a fit"}).
		AssertRedirect("/leads")
	client.AssertDatabaseHas("leads", db.Values{"id": dana.ID, "status": "rejected", "rejection_reason": "Not a fit"})
	as.PatchJSON("/lead-status", map[string]any{"leads": []int64{dana.ID}, "status": "new"})
	client.AssertDatabaseHas("leads", db.Values{"id": dana.ID, "status": "new", "rejection_reason": nil})

	as.From("/leads").PatchJSON("/lead-owner", map[string]any{"leads": []int64{dana.ID}, "owner_id": org.peer.ID}).
		AssertFlash("toast.title", "Reassigned Dana Kim to "+org.peer.Name)
	client.AssertDatabaseHas("contacts", db.Values{"id": dana.ContactID, "owner_id": org.peer.ID})
	as.Get("/leads?search=dana").
		AssertProp("leads.data.0.routing.kind", "reassigned").
		AssertProp("leads.data.0.routing.by", org.manager.Name)
	client.ActingAs(&org.rep).PatchJSON("/lead-owner", map[string]any{"leads": []int64{omar.ID}, "owner_id": org.rep.ID}).
		AssertForbidden()

	res := as.Get("/leads/export" + exportQuery(url.Values{"status": {"qualified"}}, "name", "source", "status")).AssertOK()
	if want := "Name,Source,Status\nOmar Haddad,Website chat,Qualified\n"; !strings.HasPrefix(res.Body, want) || strings.Count(res.Body, "\n") != 3 {
		t.Errorf("the export is:\n%s\nwant it to start:\n%s", res.Body, want)
	}
}

func TestLeadsWithValuesThatDoNotFitAreRejected(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)))

	postLead(client, map[string]any{"email": "a@example.com", "job_title": strings.Repeat("a", 256)}).
		AssertUnprocessable().AssertInvalidMessage("job_title", "Keep this under 255 characters.")
	postLead(client, map[string]any{"email": "a@example.com", "first_name": strings.Repeat("a", 200), "last_name": strings.Repeat("b", 200)}).
		AssertInvalidMessage("first_name", "Keep this under 255 characters.")
	postLead(client, map[string]any{"email": "a@example.com", "name": "Ana\x00 Costa"}).AssertCreated()
	client.AssertDatabaseHas("contacts", db.Values{"email": "a@example.com", "name": "Ana Costa"})
}
