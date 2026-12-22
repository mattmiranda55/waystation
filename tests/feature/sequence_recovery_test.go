package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestJobsQueuedTwiceForAStepRunItOnce(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	first, second := "Hello", "Any thoughts?"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &first},
		models.SequenceStep{Type: models.WaitStep, Days: 3},
		models.SequenceStep{Type: models.EmailStep, SameThread: true, Body: &second},
	)
	enrollment := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))

	jobs := queuetest.New(client, queuetest.Only(actions.AdvanceEnrollment{}))
	for i := range 3 {
		client.TravelTo(monday.Add(time.Duration(i) * 16 * time.Minute))
		if err := actions.AdvanceDueEnrollments(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	pushed := jobs.Pushed[actions.AdvanceEnrollment]()
	if len(pushed) != 3 {
		t.Fatalf("%d jobs were queued, want 3", len(pushed))
	}
	for _, job := range pushed {
		if err := job.Job.Handle(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	if got := len(graph.find(t, http.MethodPost, "/send")); got != 1 {
		t.Errorf("%d emails went out, want 1", got)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "next_position": 2, "sending_since": nil, "draft_message_id": nil})
}

func TestOverlappingWorkersSendAStepOnce(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	enrollment := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))

	job := actions.AdvanceEnrollment{EnrollmentID: enrollment.ID}
	graph.sending = func() {
		if err := job.Handle(client.Context()); err != nil {
			t.Error(err)
		}
	}
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(graph.find(t, http.MethodPost, "/send")); got != 1 {
		t.Errorf("%d emails went out, want 1", got)
	}
	client.AssertDatabaseCount("sequence_messages", 1)
}

func TestARetryFindsTheEmailMicrosoftAlreadySent(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	enrollment := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))
	job := actions.AdvanceEnrollment{EnrollmentID: enrollment.ID}

	graph.losesAnswers = true
	if err := job.Handle(client.Context()); err == nil {
		t.Fatal("the lost answer wasn't reported")
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "next_position": 1, "sending_since": nil, "draft_message_id": "msg-1"})
	client.AssertDatabaseCount("sequence_messages", 0)

	graph.losesAnswers = false
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(graph.find(t, http.MethodPost, "/send")); got != 1 {
		t.Errorf("%d emails went out, want 1", got)
	}
	client.AssertDatabaseHas("sequence_messages", db.Values{"enrollment_id": enrollment.ID, "graph_message_id": "msg-1", "subject": "Hello"})
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "steps_done": 1, "draft_message_id": nil})
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "sent_today": 1})
}

func TestAReplyStepStartsANewThreadWhenTheFirstEmailWasDeleted(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	first, second := "Hello", "Any thoughts?"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Your trial", Body: &first},
		models.SequenceStep{Type: models.EmailStep, SameThread: true, Body: &second},
	)
	enrollment := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))
	enrollment = advance(t, client, enrollment)
	graph.gone["msg-1"] = true
	enrollment = advance(t, client, enrollment)

	if enrollment.StepsDone != 2 {
		t.Errorf("the enrollment is stuck: %+v", enrollment)
	}
	created := graph.find(t, http.MethodPost, "/me/messages")
	if len(created) != 2 || created[1].Body["subject"] != "Your trial" {
		t.Errorf("graph got %+v", created)
	}
}

func TestAReplyToTheLastEmailCounts(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	enrollment := advance(t, client, enroll(t, client, sequence, contact))
	enrollment = advance(t, client, enrollment)
	if enrollment.Status != models.EnrollmentFinished {
		t.Fatalf("the enrollment is %s", enrollment.Status)
	}

	graph.inbox = []map[string]any{inboundMail("in-1", contact.Email, "Re: Hello", monday.Add(time.Hour))}
	client.TravelTo(monday.Add(2 * time.Hour))
	if err := (actions.CheckInbox{MailboxID: mailbox.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "status": "replied"})
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "replied_count": 1, "finished_count": 0})
	client.AssertDatabaseHas("user_notifications", db.Values{"user_id": rep.ID, "kind": "reply"})
}

func TestEveryOwnerChangeResumesPausedEnrollments(t *testing.T) {
	client, _ := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	admin := client.Create(factories.User.State(factories.Admin))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	as := client.ActingAs(&admin)

	for note, change := range map[string]func(models.Contact){
		actions.OwnerLeft: func(contact models.Contact) {
			as.From("/contacts").PatchJSON("/contact-owner", map[string]any{"contacts": []int64{contact.ID}, "owner_id": rep.ID}).AssertRedirect("/contacts")
		},
		actions.NoOwner: func(contact models.Contact) {
			as.From("/contacts").PatchJSON("/contacts/"+itoa(contact.ID), map[string]any{"owner_id": rep.ID}).AssertRedirect("/contacts")
		},
		actions.MailboxMissing: func(contact models.Contact) {
			as.From("/contacts").PatchJSON("/contacts/"+itoa(contact.ID), map[string]any{"owner_id": rep.ID}).AssertRedirect("/contacts")
		},
	} {
		contact := client.Create(factories.Contact)
		enrollment := enroll(t, client, sequence, contact)
		if err := model.Update(client.Context(), &enrollment, db.Values{"status": models.EnrollmentPaused, "note": note, "next_step_at": nil}); err != nil {
			t.Fatal(err)
		}
		change(contact)
		fresh, err := model.Find[models.Enrollment](client.Context(), enrollment.ID)
		if err != nil {
			t.Fatal(err)
		}
		if fresh.Status != models.EnrollmentActive || fresh.Note != nil || fresh.NextStepAt == nil {
			t.Errorf("%q: the enrollment is %+v", note, fresh)
		}
	}
}

func TestTrackedLinksLeaveOutBracketsAndQuotes(t *testing.T) {
	client, _ := sendingClient(t)
	text := `See <https://x.example/a>, "https://x.example/b?c=1&d=2" or 'https://x.example/e'.`
	html, links := actions.SequenceHTML(client.Context(), text, map[string]string{}, &models.Sequence{TrackClicks: true}, "token")

	want := []string{"https://x.example/a", "https://x.example/b?c=1&d=2", "https://x.example/e"}
	if !slices.Equal(links, want) {
		t.Errorf("the links are %q", links)
	}
	if !strings.Contains(html, "https://x.example/a</a>&gt;,") {
		t.Errorf("the body is %s", html)
	}
}
