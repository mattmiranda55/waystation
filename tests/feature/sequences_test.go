package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleBuildAndActivateSequences(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	rep := client.Create(factories.User)
	as := client.ActingAs(&rep)

	as.Post("/sequences", nil).AssertRedirectContains("/edit")
	sequence, err := model.Query[models.Sequence]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := "/sequences/" + itoa(sequence.ID)
	if sequence.OwnerID != rep.ID || sequence.Status != models.SequenceDraft || !sequence.StopOnReply {
		t.Errorf("the new sequence is %+v", sequence)
	}
	as.Get(page+"/edit").AssertInertia("Sequences/Edit").AssertProp("steps", []any{})
	as.Get(page).AssertRedirect(page + "/edit")

	as.From(page+"/edit").PatchJSON(page, map[string]any{
		"name": "Trial follow-up",
		"steps": []map[string]any{
			{"id": 1, "type": "email", "subject": "Hi {{contact.first_name}}", "body": "Checking in."},
			{"id": 2, "type": "wait", "days": 3},
		},
		"stop_on_reply": true, "unenroll_company_on_reply": true,
	}).AssertFlash("toast.title", "Draft saved")

	steps, err := model.Query[models.SequenceStep]().WhereEq("sequence_id", sequence.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 2 || steps[0].Subject != "Hi {{contact.first_name}}" || steps[1].Days != 3 {
		t.Fatalf("the steps are %+v", steps)
	}
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "name": "Trial follow-up", "unenroll_company_on_reply": true})

	as.PostJSON(page+"/activation", map[string]any{
		"name": "Trial follow-up",
		"steps": []map[string]any{
			{"id": steps[0].ID, "type": "email", "subject": "Hi {{contact.first_name}}", "body": "Checking in."},
			{"id": steps[1].ID, "type": "wait", "days": 3},
			{"id": 99, "type": "email", "same_thread": true, "body": ""},
			{"id": 100, "type": "task", "task_type": "call", "title": ""},
		},
	}).AssertInvalidMessage("steps.2.body", "Write the message.").
		AssertInvalidMessage("steps.3.title", "Add a title so the owner knows what to do.")

	as.From(page+"/edit").PostJSON(page+"/activation", map[string]any{
		"name": "Trial follow-up",
		"steps": []map[string]any{
			{"id": steps[1].ID, "type": "wait", "days": 2},
			{"id": steps[0].ID, "type": "email", "subject": "Hi {{contact.first_name}}", "body": "Checking in."},
			{"id": 99, "type": "email", "same_thread": true, "body": "Any thoughts?"},
			{"id": 100, "type": "task", "task_type": "call", "title": "Call them"},
		},
		"stop_on_reply": true,
	}).AssertRedirect(page).AssertFlash("toast.title", "Sequence activated")

	saved, err := model.Query[models.SequenceStep]().WhereEq("sequence_id", sequence.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 4 || saved[0].ID != steps[1].ID || saved[1].ID != steps[0].ID || saved[3].TaskType != models.CallTask {
		t.Fatalf("the steps are %+v", saved)
	}

	as.Get(page).AssertInertia("Sequences/Show").
		AssertProp("sequence.steps_count", 3).
		AssertProp("steps.0.business_day", 3).
		AssertProp("steps.1.label", "Reply in the same thread").
		AssertProp("steps.2.type", "task")
	as.Get("/sequences?status=active").AssertProp("sequences.data.0.name", "Trial follow-up").AssertProp("counts.active", 1)

	as.From(page+"/edit").PatchJSON(page, map[string]any{"name": "Trial follow-up", "steps": []map[string]any{{"type": "wait", "days": 2}}}).
		AssertInvalidMessage("steps", "Add at least one email step.")

	as.From(page).Post(page+"/pause", nil).AssertFlash("toast.title", "Sequence paused")
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "status": "paused"})
	as.From(page).Delete(page+"/pause").AssertFlash("toast.title", "Sequence resumed")
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "status": "active"})
}

func TestOnlyTheCreatorOrTheirManagerEditsASequence(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	manager := client.Create(factories.User.State(factories.Manager))
	creator := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	other := client.Create(factories.User)
	otherManager := client.Create(factories.User.State(factories.Manager))
	sequence := models.Sequence{Name: "Renewals", Status: models.SequenceActive, OwnerID: creator.ID}
	if err := model.Create(client.Context(), &sequence); err != nil {
		t.Fatal(err)
	}
	page := "/sequences/" + itoa(sequence.ID)

	client.ActingAs(&other).Get(page).AssertInertia("Sequences/Show")
	client.ActingAs(&other).Get(page + "/edit").AssertForbidden()
	client.ActingAs(&other).Post(page+"/pause", nil).AssertForbidden()
	client.ActingAs(&otherManager).Get(page + "/edit").AssertForbidden()
	client.ActingAs(&manager).Get(page + "/edit").AssertInertia("Sequences/Edit")
}
