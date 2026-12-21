package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestReorderedSequencesDontRepeatSentSteps(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(time.Hour))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	intro, follow := "Checking in.", "Any thoughts?"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Intro", Body: &intro},
		models.SequenceStep{Type: models.WaitStep, Days: 2},
		models.SequenceStep{Type: models.EmailStep, Subject: "Follow-up", Body: &follow},
	)
	enrollment := advance(t, client, enroll(t, client, sequence, contact))
	if enrollment.NextPosition != 2 {
		t.Fatalf("after the intro the enrollment is at %d", enrollment.NextPosition)
	}
	steps, err := model.Query[models.SequenceStep]().WhereEq("sequence_id", sequence.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&rep)
	page := "/sequences/" + itoa(sequence.ID)
	as.From(page+"/edit").PatchJSON(page, map[string]any{
		"name": "Trial follow-up", "stop_on_reply": true,
		"steps": []map[string]any{
			{"id": steps[2].ID, "type": "email", "subject": "Follow-up", "body": follow},
			{"id": steps[1].ID, "type": "wait", "days": 2},
			{"id": steps[0].ID, "type": "email", "subject": "Intro", "body": intro},
		},
	}).AssertFlash("toast.title", "Changes saved")

	as.Get(page+"?plan="+itoa(enrollment.ID)).ReloadOnly("plan").
		AssertProp("plan.steps.2.step_id", float64(steps[0].ID)).
		AssertProp("plan.steps.2.done", true)

	client.TravelTo(monday.AddDate(0, 0, 3).Add(time.Hour))
	enrollment = advance(t, client, enrollment)
	if sent := len(graph.find(t, http.MethodPost, "/me/messages")); sent != 1 {
		t.Errorf("%d emails went out, want only the first intro", sent)
	}
	if enrollment.Status != models.EnrollmentFinished {
		t.Errorf("the enrollment is %s", enrollment.Status)
	}
}
