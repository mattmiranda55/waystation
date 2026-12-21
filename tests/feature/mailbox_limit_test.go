package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestOverlappingWorkersStayUnderTheDailyLimit(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(time.Hour))
	if err := model.Update(client.Context(), &mailbox, db.Values{"daily_limit": 1}); err != nil {
		t.Fatal(err)
	}
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	first := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))
	second := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))

	graph.sending = func() {
		if err := (actions.AdvanceEnrollment{EnrollmentID: second.ID}).Handle(client.Context()); err != nil {
			t.Error(err)
		}
	}
	if err := (actions.AdvanceEnrollment{EnrollmentID: first.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	if got := len(graph.find(t, http.MethodPost, "/me/messages")); got != 1 {
		t.Errorf("%d emails went out, want the daily limit of 1", got)
	}
	waiting, err := model.Find[models.Enrollment](client.Context(), second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if waiting.StepsDone != 0 || !waiting.NextStepAt.Equal(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("the enrollment over the limit is %+v", waiting)
	}
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "sent_on": "2026-12-14", "sent_today": 1})
	client.ActingAs(&rep).Get("/account").AssertProp("mailbox.sent_today", 1)

	client.TravelTo(monday.AddDate(0, 0, 1).Add(time.Hour))
	advance(t, client, waiting)
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "sent_on": "2026-12-15", "sent_today": 1})
}

func TestAFailedSendGivesItsPlaceBack(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(time.Minute))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	enrollment := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))

	graph.refusing = true
	if paused := advance(t, client, enrollment); paused.Status != models.EnrollmentPaused {
		t.Fatalf("the enrollment is %s", paused.Status)
	}
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "sent_on": "2026-12-14", "sent_today": 0})
}
