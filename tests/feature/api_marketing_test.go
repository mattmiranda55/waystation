package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAPIReadsListsSegmentsAndTheirContacts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	contacts := client.CreateMany(3, factories.Contact)
	list := client.Create(factories.List)
	segment := client.Create(factories.List, func(list *models.List) {
		list.Kind = models.SegmentList
		list.Rules = new(db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{}}))
	})
	if _, err := actions.AddToList(client.Context(), &list, []int64{contacts[0].ID, contacts[2].ID}, &user); err != nil {
		t.Fatal(err)
	}
	api := client.WithToken(tests.Token(client, user, "lists:read", "contacts:read"))

	api.GetJSON("/api/v1/lists").
		AssertOK().
		AssertJSONPath("data.0.id", list.ID).
		AssertJSONPath("data.0.members_count", 2).
		AssertJSONPath("data.1.id", segment.ID)
	api.GetJSON("/api/v1/lists?kind=segment").
		AssertJSONPath("data.0.rules.match", "all").
		AssertJSONMissingPath("data.1")
	api.GetJSON("/api/v1/lists/"+itoa(list.ID)).AssertJSONPath("data.members_count", 2)
	api.GetJSON("/api/v1/lists/"+itoa(list.ID)+"/contacts?limit=1").
		AssertJSONPath("data.0.email", contacts[0].Email).
		AssertJSONMissingPath("data.1")
	api.GetJSON("/api/v1/lists/999/contacts").AssertNotFound()

	listsOnly := client.WithToken(tests.Token(client, user, "lists:read"))
	listsOnly.GetJSON("/api/v1/lists").AssertOK()
	listsOnly.GetJSON("/api/v1/lists/" + itoa(list.ID) + "/contacts").AssertForbidden()
	client.WithToken(tests.Token(client, user, "contacts:read")).GetJSON("/api/v1/lists").AssertForbidden()
}

func TestTheAPIReadsBroadcastsSequencesAndReports(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	contact := client.Create(factories.Contact)
	broadcast := readyBroadcast(t, client, []models.Contact{contact})
	ctx := client.Context()
	sequence := models.Sequence{Name: "Outbound", OwnerID: user.ID}
	if err := model.Create(ctx, &sequence); err != nil {
		t.Fatal(err)
	}
	for _, step := range []models.SequenceStep{
		{SequenceID: sequence.ID, Position: 2, Type: models.WaitStep, Days: 2},
		{SequenceID: sequence.ID, Position: 1, Type: models.EmailStep, Subject: "Hello", Body: new("Hi")},
	} {
		if err := model.Create(ctx, &step); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Create(ctx, &models.Enrollment{SequenceID: sequence.ID, ContactID: contact.ID}); err != nil {
		t.Fatal(err)
	}
	api := client.WithToken(tests.Token(client, user, "broadcasts:read", "sequences:read", "reports:read"))

	api.GetJSON("/api/v1/broadcasts?status=draft").
		AssertJSONPath("data.0.id", broadcast.ID).
		AssertJSONPath("data.0.recipients_count", 0).
		AssertJSONMissingPath("data.0.html")
	api.GetJSON("/api/v1/broadcasts?status=sent").AssertJSONMissingPath("data.0")
	api.GetJSON("/api/v1/broadcasts/"+itoa(broadcast.ID)).AssertJSONPath("data.name", broadcast.Name)

	api.GetJSON("/api/v1/sequences").
		AssertJSONPath("data.0.enrolled_count", 0).
		AssertJSONMissingPath("data.0.steps")
	api.GetJSON("/api/v1/sequences/"+itoa(sequence.ID)).
		AssertJSONPath("data.steps.0.subject", "Hello").
		AssertJSONPath("data.steps.1.type", "wait")
	api.GetJSON("/api/v1/sequences/"+itoa(sequence.ID)+"/enrollments?status=active").AssertJSONPath("data.0.contact_id", contact.ID)
	api.GetJSON("/api/v1/sequences/" + itoa(sequence.ID) + "/enrollments?status=replied").AssertJSONMissingPath("data.0")

	api.GetJSON("/api/v1/reports/email?range=90d&source=drips").AssertJSONPath("data.totals.sent", 0)
	api.GetJSON("/api/v1/reports/audience").AssertJSONPath("data.totals.contacts", 1)
	api.GetJSON("/api/v1/reports/reps").AssertOK()
	api.GetJSON("/api/v1/reports/funnel").AssertOK()

	contactsOnly := client.WithToken(tests.Token(client, user, "contacts:read"))
	for _, path := range []string{"/broadcasts", "/sequences", "/reports/email"} {
		contactsOnly.GetJSON("/api/v1" + path).AssertForbidden()
	}
}
