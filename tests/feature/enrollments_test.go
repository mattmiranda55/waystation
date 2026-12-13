package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func sequenceClient(t *testing.T) *laraveltest.Client {
	client := tests.New(t)
	setUp(client)

	return client
}

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}

	return location
}

func assertEnrollments(t *testing.T, client *laraveltest.Client, status models.EnrollmentStatus, want int) {
	t.Helper()
	got, err := db.Table("enrollments").WhereEq("status", status).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("%d enrollments are %s, want %d", got, status, want)
	}
}

func activeSequence(t *testing.T, client *laraveltest.Client, owner models.User) models.Sequence {
	t.Helper()
	sequence := models.Sequence{Name: "Trial follow-up", Status: models.SequenceActive, OwnerID: owner.ID, StopOnReply: true}
	if err := model.Create(client.Context(), &sequence); err != nil {
		t.Fatal(err)
	}
	body := "Checking in."
	steps := []models.SequenceStep{
		{SequenceID: sequence.ID, Position: 1, Type: models.EmailStep, Subject: "Hi {{contact.first_name}}", Body: &body},
		{SequenceID: sequence.ID, Position: 2, Type: models.WaitStep, Days: 2},
		{SequenceID: sequence.ID, Position: 3, Type: models.EmailStep, SameThread: true, Body: &body},
	}
	for i := range steps {
		if err := model.Create(client.Context(), &steps[i]); err != nil {
			t.Fatal(err)
		}
	}

	return sequence
}

func connectMailbox(t *testing.T, client *laraveltest.Client, user models.User) models.Mailbox {
	t.Helper()
	mailbox := models.Mailbox{
		UserID:      user.ID,
		Address:     user.Email,
		Token:       crypt.Encrypted[social.Token]{Value: social.Token{Access: "graph-access", Refresh: "graph-refresh", ExpiresAt: time.Now().Add(time.Hour)}},
		Status:      models.MailboxConnected,
		ConnectedAt: time.Now(),
	}
	if err := model.Create(client.Context(), &mailbox); err != nil {
		t.Fatal(err)
	}

	return mailbox
}

func TestRepsEnrollContactsTheyCanSendTo(t *testing.T) {
	client := sequenceClient(t)
	rep := client.Create(factories.User)
	connectMailbox(t, client, rep)
	sequence := activeSequence(t, client, rep)
	other := activeSequence(t, client, rep)
	noMailbox := client.Create(factories.User)

	ready := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	suppressed := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	busy := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	orphan := client.Create(factories.Contact.State(factories.ContactOwnedBy(noMailbox)))
	err := model.Create(client.Context(), &models.Suppression{
		Email: suppressed.NormalizedEmail, Reason: models.Unsubscribed, SourceType: models.ManualSource, SourceName: "Test", SuppressedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("enrollments").Insert(client.Context(), db.Values{
		"sequence_id": other.ID, "contact_id": busy.ID, "status": "active", "next_position": 1, "created_at": time.Now(), "updated_at": time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}

	page := "/sequences/" + itoa(sequence.ID)
	admin := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&admin).Get(page+"?contact_search="+orphan.Email).
		AssertProp("contactOptions.0.skip", "no_mailbox").
		AssertProp("contactOptions.0.skip_detail", noMailbox.Name)
	as := client.ActingAs(&rep)
	as.Get(page+"?contact_search="+busy.Email).
		AssertProp("contactOptions.0.skip", "in_sequence").
		AssertProp("contactOptions.0.skip_detail", "Trial follow-up")

	today := time.Now().In(mustLocation(t, rep.Timezone)).Format(time.DateOnly)
	as.From(page).PostJSON(page+"/enrollments", map[string]any{
		"source": "contacts", "contacts": []int64{ready.ID, suppressed.ID, busy.ID, orphan.ID}, "start": today,
	}).AssertRedirect(page).AssertFlash("toast.title", "1 contact enrolled")

	enrollment, err := model.Query[models.Enrollment]().WhereEq("sequence_id", sequence.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if enrollment.ContactID != ready.ID || enrollment.NextPosition != 1 || enrollment.NextStepAt == nil || time.Since(*enrollment.NextStepAt) > time.Minute {
		t.Errorf("the enrollment is %+v", enrollment)
	}
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "enrolled_count": 1, "active_count": 1})

	as.PostJSON(page+"/enrollments", map[string]any{"source": "contacts", "contacts": []int64{ready.ID}, "start": today}).
		AssertInvalidMessage("contacts", "None of these contacts can be enrolled right now.")
	as.PostJSON(page+"/enrollments", map[string]any{"source": "contacts", "contacts": []int64{ready.ID}, "start": "2020-01-01"}).
		AssertInvalidMessage("start", "Pick today or a later day.")

	as.From(page).Delete(page+"/enrollments/"+itoa(enrollment.ID)).AssertFlash("toast.title", ready.DisplayName()+" unenrolled")
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "status": "unenrolled"})
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "enrolled_count": 0, "active_count": 0})
}

func TestEndedEnrollmentsStayOnTheLastStepTheyRan(t *testing.T) {
	client := sequenceClient(t)
	rep := client.Create(factories.User)
	sequence := activeSequence(t, client, rep)
	page := "/sequences/" + itoa(sequence.ID)
	as := client.ActingAs(&rep)

	for _, done := range []int{2, 1} {
		contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
		err := db.Table("enrollments").Insert(client.Context(), db.Values{
			"sequence_id": sequence.ID, "contact_id": contact.ID, "status": models.EnrollmentReplied,
			"next_position": done*2 + 1, "steps_done": done, "created_at": time.Now(), "updated_at": time.Now(),
		})
		if err != nil {
			t.Fatal(err)
		}

		as.Get(page).AssertProp("enrollments.data.0.current_step", done)
		as.Get("/contacts/"+itoa(contact.ID)).AssertProp("enrollments.0.step", done)
		body := as.Get(page + "/export" + exportQuery(url.Values{"search": {contact.Email}}, "email", "current_step")).AssertOK().Body
		if !strings.HasSuffix(body, contact.Email+","+itoa(int64(done))+"\n") {
			t.Errorf("the enrollment export is:\n%s", body)
		}
	}
}

func TestRepsEnrollASegment(t *testing.T) {
	client := sequenceClient(t)
	rep := client.Create(factories.User)
	connectMailbox(t, client, rep)
	sequence := activeSequence(t, client, rep)
	contacts := client.CreateMany(3, factories.Contact.State(factories.ContactOwnedBy(rep)))
	stranger := client.Create(factories.Contact)

	segment := models.List{Name: "Trials", Kind: models.SegmentList, OwnerID: rep.ID}
	if err := model.Create(client.Context(), &segment); err != nil {
		t.Fatal(err)
	}
	for _, contact := range append(contacts, stranger) {
		if err := db.Table("list_members").Insert(client.Context(), db.Values{"list_id": segment.ID, "contact_id": contact.ID, "joined_at": time.Now()}); err != nil {
			t.Fatal(err)
		}
	}

	page := "/sequences/" + itoa(sequence.ID)
	as := client.ActingAs(&rep)
	as.Get(page).AssertProp("segments.0.contacts", 4).AssertProp("segments.0.skipped", 1)

	later := time.Now().AddDate(0, 0, 3).In(mustLocation(t, rep.Timezone)).Format(time.DateOnly)
	as.From(page).PostJSON(page+"/enrollments", map[string]any{"source": "segment", "segment_id": segment.ID, "start": later}).
		AssertFlash("toast.title", "3 contacts enrolled")
	client.AssertDatabaseCount("enrollments", 3)
}

func TestDepartedRepsContactsWaitForANewOwner(t *testing.T) {
	client := sequenceClient(t)
	admin := client.Create(factories.User.State(factories.Admin))
	leaving := client.Create(factories.User, func(user *models.User) { user.Name = "Lee Leaving" })
	staying := client.Create(factories.User, func(user *models.User) { user.Name = "Sam Staying" })
	connectMailbox(t, client, leaving)
	connectMailbox(t, client, staying)
	sequence := activeSequence(t, client, admin)
	contacts := client.CreateMany(2, factories.Contact.State(factories.ContactOwnedBy(leaving)))

	page := "/sequences/" + itoa(sequence.ID)
	as := client.ActingAs(&admin)
	today := time.Now().In(mustLocation(t, admin.Timezone)).Format(time.DateOnly)
	as.PostJSON(page+"/enrollments", map[string]any{"source": "contacts", "contacts": []int64{contacts[0].ID, contacts[1].ID}, "start": today})

	as.Post("/settings/users/"+itoa(leaving.ID)+"/deactivation", nil)
	assertEnrollments(t, client, models.EnrollmentPaused, 2)
	client.AssertDatabaseHas("enrollments", db.Values{"contact_id": contacts[0].ID, "note": "Owner left"})
	as.Get(page).
		AssertProp("pausedForDeparture.user.name", "Lee Leaving").
		AssertProp("pausedForDeparture.count", 2).
		AssertProp("reps", []any{map[string]any{"id": float64(staying.ID), "name": "Sam Staying"}})

	client.ActingAs(&staying).PostJSON(page+"/reassignment", map[string]any{"from_user_id": leaving.ID, "to_user_id": staying.ID}).
		AssertForbidden()
	as.From(page).PostJSON(page+"/reassignment", map[string]any{"from_user_id": leaving.ID, "to_user_id": staying.ID}).
		AssertFlash("toast.title", "2 contacts reassigned to Sam Staying")

	assertEnrollments(t, client, models.EnrollmentActive, 2)
	client.AssertDatabaseHas("contacts", db.Values{"id": contacts[0].ID, "owner_id": staying.ID})
	as.Get(page).AssertProp("pausedForDeparture", nil)
}
