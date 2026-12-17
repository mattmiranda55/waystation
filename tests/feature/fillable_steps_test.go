package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func bankTemplate(t *testing.T, client *laraveltest.Client, owner models.User, name string, versions ...[2]string) models.SalesTemplate {
	t.Helper()
	ctx := client.Context()
	template := models.SalesTemplate{OwnerID: owner.ID, Name: name, Shared: true, DraftSubject: "Draft", DraftBody: "Draft"}
	if err := model.Create(ctx, &template); err != nil {
		t.Fatal(err)
	}
	for i, version := range versions {
		publishVersion(t, client, template, i+1, version)
	}

	return template
}

func publishVersion(t *testing.T, client *laraveltest.Client, template models.SalesTemplate, number int, content [2]string) {
	t.Helper()
	version := models.SalesTemplateVersion{SalesTemplateID: template.ID, Number: number, Subject: content[0], Body: content[1]}
	if err := model.Create(client.Context(), &version); err != nil {
		t.Fatal(err)
	}
}

func TestRepsSwapRemoveAndAddFillableSteps(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), func(contact *models.Contact) {
		contact.Name = new("Dana Kim")
		contact.Email = "dana@northwind.io"
		contact.NormalizedEmail = "dana@northwind.io"
	})
	intro := bankTemplate(t, client, rep, "Intro",
		[2]string{"Intro for {{contact.first_name}}", "Version one intro"},
		[2]string{"Newer intro", "Version two intro"},
	)
	followUp := bankTemplate(t, client, rep, "Follow-up", [2]string{"Following up", "Default follow-up"})
	caseStudy := bankTemplate(t, client, rep, "Case study", [2]string{"A case study", "Case study one"})
	last := "Last note"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, SalesTemplateID: &intro.ID, TemplateVersion: new(1)},
		models.SequenceStep{Type: models.WaitStep, Days: 2},
		models.SequenceStep{Type: models.EmailStep, Fillable: true, SalesTemplateID: &followUp.ID, TemplateVersion: new(1)},
		models.SequenceStep{Type: models.WaitStep, Days: 3},
		models.SequenceStep{Type: models.EmailStep, Fillable: true, SameThread: true, Body: &last},
	)
	steps, err := model.Query[models.SequenceStep]().WhereEq("sequence_id", sequence.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	enrollment := enroll(t, client, sequence, contact)

	enrollment = advance(t, client, enrollment)
	created := graph.find(t, http.MethodPost, "/me/messages")
	if len(created) != 1 || created[0].Body["subject"] != "Intro for Dana" {
		t.Fatalf("graph got %+v", created)
	}
	client.AssertDatabaseHas("sequence_messages", db.Values{"sequence_step_id": steps[0].ID, "sales_template_id": intro.ID, "template_version": 1})

	as := client.ActingAs(&rep)
	page := "/sequences/" + itoa(sequence.ID)
	changes := page + "/enrollments/" + itoa(enrollment.ID) + "/steps"
	as.From(page).PostJSON(changes, map[string]any{"kind": "swap", "step_id": steps[0].ID, "sales_template_id": caseStudy.ID}).
		AssertInvalidMessage("step_id", "Only fillable steps can be changed for one contact.")
	as.From(page).PostJSON(changes, map[string]any{"kind": "swap", "step_id": steps[2].ID, "sales_template_id": caseStudy.ID, "locked_version": 4}).
		AssertInvalidMessage("locked_version", "Pick a published version.")
	as.From(page).PostJSON(changes, map[string]any{"kind": "add", "step_id": steps[2].ID, "days": 1}).
		AssertInvalidMessage("sales_template_id", "Pick a template from the bank.")

	as.From(page).PostJSON(changes, map[string]any{"kind": "swap", "step_id": steps[2].ID, "sales_template_id": caseStudy.ID}).
		AssertRedirect(page).AssertFlash("toast.title", "Template swapped for Dana Kim")
	as.From(page).PostJSON(changes, map[string]any{"kind": "add", "step_id": steps[2].ID, "days": 1, "sales_template_id": followUp.ID, "locked_version": 1}).
		AssertRedirect(page)
	as.From(page).PostJSON(changes, map[string]any{"kind": "remove", "step_id": steps[4].ID}).AssertRedirect(page)

	as.Get(page+"?plan="+itoa(enrollment.ID)).ReloadOnly("plan").
		AssertProp("plan.can_change", true).
		AssertProp("plan.steps.0.done", true).
		AssertProp("plan.steps.0.add_after", true).
		AssertProp("plan.steps.0.template.name", "Intro").
		AssertProp("plan.steps.2.change", "swap").
		AssertProp("plan.steps.2.template.name", "Case study").
		AssertProp("plan.steps.2.template.locked", false).
		AssertProp("plan.steps.3.added", true).
		AssertProp("plan.steps.3.template.version", float64(1)).
		AssertProp("plan.steps.5.change", "remove")

	publishVersion(t, client, caseStudy, 2, [2]string{"A newer case study", "Case study two"})

	enrollment = advance(t, client, enrollment)
	if !enrollment.NextStepAt.Equal(monday.AddDate(0, 0, 2)) {
		t.Errorf("after the first wait the enrollment is %+v", enrollment)
	}
	client.TravelTo(monday.AddDate(0, 0, 2).Add(time.Minute))
	enrollment = advance(t, client, enrollment)
	created = graph.find(t, http.MethodPost, "/me/messages")
	if len(created) != 2 || created[1].Body["subject"] != "A newer case study" {
		t.Fatalf("graph got %+v", created)
	}
	client.AssertDatabaseHas("sequence_messages", db.Values{"sequence_step_id": steps[2].ID, "sales_template_id": caseStudy.ID, "template_version": 2})

	as.From(page).PostJSON(changes, map[string]any{"kind": "swap", "step_id": steps[2].ID, "sales_template_id": followUp.ID}).
		AssertInvalidMessage("step_id", "This step already went out.")

	enrollment = advance(t, client, enrollment)
	wednesday := monday.AddDate(0, 0, 3).Add(time.Minute)
	if !enrollment.NextStepAt.Equal(wednesday) {
		t.Errorf("the added step waits until %v", enrollment.NextStepAt)
	}
	client.TravelTo(wednesday)
	enrollment = advance(t, client, enrollment)
	replies := graph.find(t, http.MethodPost, "/createReply")
	if len(replies) != 1 || !strings.Contains(replies[0].Body["comment"].(string), "Default follow-up") {
		t.Fatalf("graph got replies %+v", replies)
	}
	if enrollment.StepsDone != 2 {
		t.Errorf("the enrollment counted %d steps", enrollment.StepsDone)
	}

	enrollment = advance(t, client, enrollment)
	if enrollment.Status != models.EnrollmentFinished {
		t.Errorf("the removed step and its wait weren't skipped: %+v", enrollment)
	}
	client.AssertDatabaseCount("sequence_messages", 3)

	as.Get(page).
		AssertProp("steps.1.fillable", true).
		AssertProp("steps.1.label", "Follow-up").
		AssertProp("steps.1.templates.0.name", "Case study").
		AssertProp("steps.1.templates.0.sent", float64(1))
	as.Get("/sales-templates/"+itoa(followUp.ID)+"/edit").
		AssertProp("versions.0.number", float64(1)).
		AssertProp("versions.0.sent", float64(1)).
		AssertProp("versions.0.replied", float64(0))
}

func TestOtherRepsCantChangeAContactsSteps(t *testing.T) {
	client, _ := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	other := client.Create(factories.User)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	template := bankTemplate(t, client, rep, "Intro", [2]string{"Hi", "Hello"})
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Fillable: true, SalesTemplateID: &template.ID, TemplateVersion: new(1)},
	)
	enrollment := enroll(t, client, sequence, contact)

	page := "/sequences/" + itoa(sequence.ID)
	client.ActingAs(&other).From(page).
		PostJSON(page+"/enrollments/"+itoa(enrollment.ID)+"/steps", map[string]any{"kind": "remove", "step_id": 1}).
		AssertForbidden()
	client.AssertDatabaseCount("enrollment_steps", 0)
}

func TestFillableStepsNeedABankTemplate(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	owner := client.Create(factories.User)
	private := models.SalesTemplate{OwnerID: owner.ID, Name: "Mine", DraftSubject: "Hi", DraftBody: "Hello"}
	if err := model.Create(client.Context(), &private); err != nil {
		t.Fatal(err)
	}
	publishVersion(t, client, private, 1, [2]string{"Hi", "Hello"})
	shared := bankTemplate(t, client, owner, "Shared", [2]string{"Hi", "Hello"})
	sequence := models.Sequence{Name: "Outreach", Status: models.SequenceDraft, OwnerID: owner.ID}
	if err := model.Create(client.Context(), &sequence); err != nil {
		t.Fatal(err)
	}

	page := "/sequences/" + itoa(sequence.ID)
	as := client.ActingAs(&owner)
	as.Get(page+"/edit").AssertProp("templates.0.name", "Shared").AssertProp("templates.0.versions.0.number", float64(1))
	as.From(page+"/edit").PostJSON(page+"/activation", map[string]any{
		"name": "Outreach",
		"steps": []map[string]any{
			{"type": "email", "fillable": true},
			{"type": "wait", "days": 2},
			{"type": "email", "sales_template_id": private.ID, "template_version": 1},
			{"type": "wait", "days": 2},
			{"type": "email", "sales_template_id": shared.ID, "template_version": 3},
		},
	}).
		AssertInvalidMessage("steps.0.sales_template_id", "Pick a default template from the bank.").
		AssertInvalidMessage("steps.2.sales_template_id", "Pick a template from the bank.").
		AssertInvalidMessage("steps.4.template_version", "Pick a published version.")

	as.From(page+"/edit").PostJSON(page+"/activation", map[string]any{
		"name":  "Outreach",
		"steps": []map[string]any{{"type": "email", "fillable": true, "sales_template_id": shared.ID, "template_version": 1, "subject": "ignored"}},
	}).AssertRedirect(page)
	client.AssertDatabaseHas("sequence_steps", db.Values{
		"sequence_id": sequence.ID, "fillable": true, "sales_template_id": shared.ID, "template_version": 1, "subject": "",
	})
}
