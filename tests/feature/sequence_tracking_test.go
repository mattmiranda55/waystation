package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestSequenceEmailsTrackOpensAndClicks(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	template := bankTemplate(t, client, rep, "Pricing", [2]string{"Pricing", "Prices are at https://example.com/pricing?plan=team&seats=5."})
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Fillable: true, SalesTemplateID: &template.ID, TemplateVersion: new(1)},
	)
	if err := model.Update(client.Context(), &sequence, db.Values{"track_opens": true, "track_clicks": true}); err != nil {
		t.Fatal(err)
	}
	advance(t, client, enroll(t, client, sequence, contact))

	created := graph.find(t, http.MethodPost, "/me/messages")
	if len(created) != 1 {
		t.Fatalf("graph got %+v", created)
	}
	content := created[0].Body["body"].(map[string]any)["content"].(string)
	message, err := model.Query[models.SequenceMessage]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	link := "/c/" + message.Token + `/1">https://example.com/pricing?plan=team&amp;seats=5</a>.<p`
	if !strings.Contains(content, link) || !strings.Contains(content, "/o/"+message.Token) {
		t.Errorf("the body is %s", content)
	}

	client.WithHeader("User-Agent", "Mozilla/5.0").Get("/o/" + message.Token).AssertOK()
	client.AssertDatabaseHas("sequence_messages", db.Values{"id": message.ID, "machine_open": true})
	client.ActingAs(&rep).Get("/sequences/"+itoa(sequence.ID)).AssertProp("steps.0.opened", 0)

	client.Travel(time.Hour)
	client.WithHeader("User-Agent", "Mozilla/5.0").Get("/o/" + message.Token).AssertOK()
	client.WithoutRedirects().Get("/c/" + message.Token + "/1").AssertRedirect("https://example.com/pricing?plan=team&seats=5")
	client.Get("/c/" + message.Token + "/2").AssertNotFound()
	client.AssertDatabaseHas("sequence_messages", db.Values{"id": message.ID, "machine_open": false, "clicks": 1})

	as := client.ActingAs(&rep)
	as.Get("/sequences/"+itoa(sequence.ID)).
		AssertProp("steps.0.opened", 1).
		AssertProp("steps.0.clicked", 1).
		AssertProp("steps.0.templates.0.opened", 1).
		AssertProp("steps.0.templates.0.clicked", 1)
	as.Get("/sales-templates/"+itoa(template.ID)).
		AssertProp("versions.0.opened", 1).
		AssertProp("versions.0.clicked", 1)
	page := as.Get("/contacts/" + itoa(contact.ID))
	page.AssertSee("Opened sequence email: Pricing").AssertSee("Clicked a link in sequence email: Pricing")
	if page.Prop[any]("contact.engagement.last_clicked_at") == nil {
		t.Error("the contact page doesn't show the click")
	}
}

func TestUntrackedSequenceEmailsStayPlain(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	body := "See https://example.com/pricing"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Pricing", Body: &body})
	advance(t, client, enroll(t, client, sequence, contact))

	content := graph.find(t, http.MethodPost, "/me/messages")[0].Body["body"].(map[string]any)["content"].(string)
	if !strings.Contains(content, "See https://example.com/pricing<p") || strings.Contains(content, "/o/") {
		t.Errorf("the body is %s", content)
	}
	client.ActingAs(&rep).Get("/sequences/"+itoa(sequence.ID)).
		AssertProp("steps.0.opened", nil).
		AssertProp("steps.0.clicked", nil)
}

func TestNewSequencesStartFromTheTrackingDefaults(t *testing.T) {
	client, _ := sendingClient(t)
	if _, err := db.Table("settings").Update(client.Context(), db.Values{"track_opens": true, "track_clicks": false}); err != nil {
		t.Fatal(err)
	}
	rep := client.Create(factories.User)
	as := client.ActingAs(&rep)

	as.Post("/sequences", nil).AssertRedirectContains("/edit")
	client.AssertDatabaseHas("sequences", db.Values{"owner_id": rep.ID, "track_opens": true, "track_clicks": false})
	sequence, err := model.Query[models.Sequence]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := "/sequences/" + itoa(sequence.ID)
	as.From(page+"/edit").PatchJSON(page, map[string]any{
		"name": "Trial follow-up", "steps": []map[string]any{}, "track_opens": false, "track_clicks": true,
	}).AssertFlash("toast.title", "Draft saved")
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "track_opens": false, "track_clicks": true})
}
