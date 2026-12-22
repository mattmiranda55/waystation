package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

type graphCall struct {
	Method string
	Path   string
	Body   map[string]any
}

type fakeGraph struct {
	mu       sync.Mutex
	calls    []graphCall
	sent     int
	refusing bool
	inbox    []map[string]any
	// bodies are the full texts of inbox messages, by ID.
	bodies  map[string]string
	expired bool
	// sending runs while Microsoft is still handling a send, like a second worker overlapping the first.
	sending func()
	// delivered are the drafts that were sent. With losesAnswers set, the caller gets an error after a send.
	delivered    map[string]bool
	losesAnswers bool
	// gone are messages the rep deleted.
	gone map[string]bool
}

func (g *fakeGraph) record(r *http.Request) graphCall {
	call := graphCall{Method: r.Method, Path: r.URL.Path + "?" + r.URL.RawQuery}
	call.Path = strings.TrimSuffix(call.Path, "?")
	_ = json.NewDecoder(r.Body).Decode(&call.Body)
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls = append(g.calls, call)

	return call
}

func (g *fakeGraph) find(t *testing.T, method, suffix string) []graphCall {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	var found []graphCall
	for _, call := range g.calls {
		if call.Method == method && strings.HasSuffix(call.Path, suffix) {
			found = append(found, call)
		}
	}

	return found
}

// monday is 10:00 UTC on a Monday, inside the default business hours.
var monday = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

func sendingClient(t *testing.T, env ...map[string]string) (*laraveltest.Client, *fakeGraph) {
	vars := map[string]string{
		"MICROSOFT_CLIENT_ID":     "client-id",
		"MICROSOFT_CLIENT_SECRET": "client-secret",
		"MICROSOFT_TENANT":        "contoso-tenant",
	}
	for _, extra := range env {
		for key, value := range extra {
			vars[key] = value
		}
	}
	client := tests.New(t, laraveltest.Env(vars))
	setUp(client)
	client.TravelTo(monday)

	graph := &fakeGraph{delivered: map[string]bool{}, gone: map[string]bool{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := graph.record(r)
		if call.Path == "/contoso-tenant/oauth2/v2.0/token" {
			if graph.refusing {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "fresh-access", "refresh_token": "fresh-refresh", "expires_in": 3600})
			return
		}
		switch {
		case call.Method == http.MethodGet && strings.HasPrefix(call.Path, "/me/messages?"):
			_ = json.NewEncoder(w).Encode(map[string]any{"value": graph.inbox})
		case call.Method == http.MethodGet && strings.HasSuffix(call.Path, "?$select=body"):
			id := strings.TrimSuffix(strings.TrimPrefix(call.Path, "/me/messages/"), "?$select=body")
			_ = json.NewEncoder(w).Encode(map[string]any{"body": map[string]string{"contentType": "text", "content": graph.bodies[id]}})
		case call.Method == http.MethodPost && call.Path == "/subscriptions":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sub-1", "expirationDateTime": call.Body["expirationDateTime"]})
		case call.Method == http.MethodPatch && strings.HasPrefix(call.Path, "/subscriptions/"):
			if graph.expired {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sub-1", "expirationDateTime": call.Body["expirationDateTime"]})
		case strings.HasSuffix(call.Path, "/send"):
			graph.mu.Lock()
			graph.delivered[strings.TrimSuffix(strings.TrimPrefix(call.Path, "/me/messages/"), "/send")] = true
			graph.mu.Unlock()
			if graph.losesAnswers {
				w.WriteHeader(http.StatusGatewayTimeout)
				return
			}
			w.WriteHeader(http.StatusAccepted)
		case call.Method == http.MethodGet && strings.Contains(call.Path, "isDraft"):
			id, _, _ := strings.Cut(strings.TrimPrefix(call.Path, "/me/messages/"), "?")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "conversationId": "conv-1", "internetMessageId": "<" + id + "@contoso.com>", "subject": "Hello", "isDraft": !graph.delivered[id]})
		case call.Method == http.MethodDelete && strings.HasPrefix(call.Path, "/me/messages/"):
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(call.Path, "/createReply") && graph.gone[strings.TrimSuffix(strings.TrimPrefix(call.Path, "/me/messages/"), "/createReply")]:
			w.WriteHeader(http.StatusNotFound)
		case call.Path == "/me/messages" || strings.HasSuffix(call.Path, "/createReply"):
			if sending := graph.sending; sending != nil {
				graph.sending = nil
				sending()
			}
			graph.mu.Lock()
			graph.sent++
			id := fmt.Sprintf("msg-%d", graph.sent)
			graph.mu.Unlock()
			subject, _ := call.Body["subject"].(string)
			if subject == "" {
				subject = "RE: thread"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "conversationId": "conv-1", "internetMessageId": "<" + id + "@contoso.com>", "subject": subject})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	svc := services.From(client.Context())
	svc.HTTP = server.Client()
	svc.GraphURL = server.URL
	svc.MicrosoftLoginURL = server.URL

	return client, graph
}

func sendingSequence(t *testing.T, client *laraveltest.Client, owner models.User, steps ...models.SequenceStep) models.Sequence {
	t.Helper()
	sequence := models.Sequence{Name: "Trial follow-up", Status: models.SequenceActive, OwnerID: owner.ID, StopOnReply: true, IncludeUnsubscribeLink: true}
	if err := model.Create(client.Context(), &sequence); err != nil {
		t.Fatal(err)
	}
	for i := range steps {
		steps[i].SequenceID = sequence.ID
		steps[i].Position = i + 1
		if err := model.Create(client.Context(), &steps[i]); err != nil {
			t.Fatal(err)
		}
	}

	return sequence
}

func enroll(t *testing.T, client *laraveltest.Client, sequence models.Sequence, contact models.Contact) models.Enrollment {
	t.Helper()
	enrollment := models.Enrollment{
		SequenceID: sequence.ID, ContactID: contact.ID, Status: models.EnrollmentActive, NextPosition: 1, NextStepAt: &monday,
	}
	if err := model.Create(client.Context(), &enrollment); err != nil {
		t.Fatal(err)
	}

	return enrollment
}

func advance(t *testing.T, client *laraveltest.Client, enrollment models.Enrollment) models.Enrollment {
	t.Helper()
	if err := actions.AdvanceDueEnrollments(client.Context()); err != nil {
		t.Fatal(err)
	}
	fresh, err := model.Find[models.Enrollment](client.Context(), enrollment.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func repWithMailbox(t *testing.T, client *laraveltest.Client, expires time.Time) (models.User, models.Mailbox) {
	t.Helper()
	rep := client.Create(factories.User, func(user *models.User) {
		user.Name = "Ria Patel"
		user.Signature = "Ria\nContoso"
	})
	mailbox := models.Mailbox{
		UserID: rep.ID, Address: "ria@contoso.com", Status: models.MailboxConnected, ConnectedAt: monday,
		Token: crypt.Encrypted[social.Token]{Value: social.Token{Access: "old-access", Refresh: "old-refresh", ExpiresAt: expires}},
	}
	if err := model.Create(client.Context(), &mailbox); err != nil {
		t.Fatal(err)
	}

	return rep, mailbox
}

func TestSequencesSendFromTheOwnersMailboxInOneThread(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(time.Minute))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), func(contact *models.Contact) {
		contact.Name = new("Dana Kim")
		contact.Email = "dana@northwind.io"
		contact.NormalizedEmail = "dana@northwind.io"
	})
	first := "Hi {{contact.first_name}},\nChecking in.\n{{owner.signature}}"
	second := "Any thoughts?"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Hi {{contact.first_name}}", Body: &first},
		models.SequenceStep{Type: models.WaitStep, Days: 2},
		models.SequenceStep{Type: models.EmailStep, SameThread: true, Body: &second},
	)
	enrollment := enroll(t, client, sequence, contact)

	enrollment = advance(t, client, enrollment)
	created := graph.find(t, http.MethodPost, "/me/messages")
	if len(created) != 1 || created[0].Body["subject"] != "Hi Dana" {
		t.Fatalf("graph got %+v", created)
	}
	content := created[0].Body["body"].(map[string]any)["content"].(string)
	if !strings.Contains(content, "Hi Dana,<br>Checking in.<br>Ria<br>Contoso") || !strings.Contains(content, ">Unsubscribe</a>") {
		t.Errorf("the body is %s", content)
	}
	if len(graph.find(t, http.MethodPost, "/token")) != 1 {
		t.Error("the expiring token wasn't refreshed")
	}
	saved, err := model.Find[models.Mailbox](client.Context(), mailbox.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Token.Value.Access != "fresh-access" || saved.Token.Value.Refresh != "fresh-refresh" {
		t.Errorf("the mailbox token is %+v", saved.Token.Value)
	}
	if enrollment.NextPosition != 2 || enrollment.StepsDone != 1 || *enrollment.ThreadMessageID != "msg-1" {
		t.Errorf("after the first email the enrollment is %+v", enrollment)
	}

	enrollment = advance(t, client, enrollment)
	if !enrollment.NextStepAt.Equal(monday.AddDate(0, 0, 2)) || enrollment.NextPosition != 3 {
		t.Errorf("after the wait the enrollment is %+v", enrollment)
	}

	client.TravelTo(monday.AddDate(0, 0, 2).Add(time.Minute))
	enrollment = advance(t, client, enrollment)
	replies := graph.find(t, http.MethodPost, "/me/messages/msg-1/createReply")
	if len(replies) != 1 || !strings.Contains(replies[0].Body["comment"].(string), "Any thoughts?") {
		t.Fatalf("graph got replies %+v", replies)
	}

	enrollment = advance(t, client, enrollment)
	if enrollment.Status != models.EnrollmentFinished {
		t.Errorf("the enrollment is %s", enrollment.Status)
	}
	client.AssertDatabaseCount("sequence_messages", 2)
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "finished_count": 1, "active_count": 0})
	client.ActingAs(&rep).Get("/sequences/"+itoa(sequence.ID)).
		AssertProp("steps.0.sent", 1).
		AssertProp("steps.1.label", "Reply in the same thread").
		AssertProp("steps.1.sent", 1)

	message, err := model.Query[models.SequenceMessage]().OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/preferences/"+message.Token).AssertProp("contact.email", "dana@northwind.io")
	client.Post("/preferences/"+message.Token+"/suppression", nil)
	client.AssertDatabaseHas("suppressions", db.Values{"email": "dana@northwind.io", "reason": "unsubscribe", "sequence_id": sequence.ID})
}

func TestSequenceEmailsWaitForBusinessHoursAndTheDailyLimit(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))

	saturday := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	client.TravelTo(saturday)
	enrollment := enroll(t, client, sequence, contact)
	if _, err := db.Table("enrollments").WhereEq("id", enrollment.ID).Update(client.Context(), db.Values{"next_step_at": saturday}); err != nil {
		t.Fatal(err)
	}
	enrollment = advance(t, client, enrollment)
	nextMonday := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	if !enrollment.NextStepAt.Equal(nextMonday) {
		t.Errorf("the weekend send moved to %s", enrollment.NextStepAt)
	}

	if err := model.Update(client.Context(), &mailbox, db.Values{"daily_limit": 1}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(nextMonday.Add(time.Hour))
	other := enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep))))
	if _, err := db.Table("enrollments").WhereEq("id", other.ID).Update(client.Context(), db.Values{"next_step_at": nextMonday.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := actions.AdvanceDueEnrollments(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(graph.find(t, http.MethodPost, "/me/messages")); got != 1 {
		t.Errorf("%d emails went out, want the daily limit of 1", got)
	}
	waiting, err := model.Query[models.Enrollment]().WhereEq("status", models.EnrollmentActive).WhereEq("steps_done", 0).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !waiting.NextStepAt.Equal(nextMonday.AddDate(0, 0, 1)) {
		t.Errorf("the enrollment over the limit waits until %s", waiting.NextStepAt)
	}
}

func TestSequencesStopForSuppressionsAndLostMailboxes(t *testing.T) {
	client, graph := sendingClient(t)
	emails := mailtest.New(client)
	rep, mailbox := repWithMailbox(t, client, monday.Add(time.Minute))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})

	bounced := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	err := model.Create(client.Context(), &models.Suppression{
		Email: bounced.NormalizedEmail, Reason: models.HardBounce, SourceType: models.DeliverySource, SourceName: "SES", SuppressedAt: monday,
	})
	if err != nil {
		t.Fatal(err)
	}
	if enrollment := advance(t, client, enroll(t, client, sequence, bounced)); enrollment.Status != models.EnrollmentBounced {
		t.Errorf("the suppressed contact's enrollment is %s", enrollment.Status)
	}

	graph.refusing = true
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	enrollment := advance(t, client, enroll(t, client, sequence, contact))
	if enrollment.Status != models.EnrollmentPaused || *enrollment.Note != actions.MailboxMissing {
		t.Errorf("the enrollment is %s with note %v", enrollment.Status, enrollment.Note)
	}
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "status": "disconnected"})
	emails.AssertQueuedTimes[mails.MailboxDisconnected](1)
	client.AssertDatabaseHas("user_notifications", db.Values{"user_id": rep.ID, "kind": "mailbox", "path": "/account"})

	if err := actions.ResumeForMailbox(client.Context(), &rep); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "status": "active", "note": nil})
}

func TestTaskStepsWaitForTheTaskToBeDone(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Following up on my call."
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.TaskStep, TaskType: models.CallTask, Title: "Call them"},
		models.SequenceStep{Type: models.EmailStep, Subject: "After our call", Body: &body},
	)
	enrollment := advance(t, client, enroll(t, client, sequence, client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))))

	task, err := model.Query[models.Task]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if task.AssigneeID != rep.ID || task.Title != "Call them" || enrollment.NextStepAt != nil {
		t.Fatalf("the task is %+v and the enrollment is %+v", task, enrollment)
	}
	if enrollment = advance(t, client, enrollment); len(graph.find(t, http.MethodPost, "/me/messages")) != 0 {
		t.Fatal("the email went out before the task was done")
	}

	client.ActingAs(&rep).Post("/tasks/"+itoa(task.ID)+"/completion", nil)
	advance(t, client, enrollment)
	if len(graph.find(t, http.MethodPost, "/me/messages")) != 1 {
		t.Error("the email didn't go out after the task was done")
	}
	client.ActingAs(&rep).Get("/sequences/"+itoa(sequence.ID)).AssertProp("steps.0.sent", 1).AssertProp("steps.0.completed", 1)
}

func inboundMail(id, from, subject string, at time.Time, headers ...map[string]string) map[string]any {
	return map[string]any{
		"id": id, "conversationId": "conv-1", "subject": subject, "bodyPreview": "Sounds good, call me Thursday.",
		"receivedDateTime":       at.Format(time.RFC3339),
		"from":                   map[string]any{"emailAddress": map[string]string{"address": from}},
		"internetMessageHeaders": headers,
	}
}

func TestRepliesStopTheSequenceAndShowOnTheTimeline(t *testing.T) {
	client, graph := sendingClient(t)
	rep, mailbox := repWithMailbox(t, client, monday.Add(24*time.Hour))
	company := client.Create(factories.Company)
	atCompany := func(name, email string) func(*models.Contact) {
		return func(contact *models.Contact) {
			contact.Name = new(name)
			contact.Email, contact.NormalizedEmail = email, email
			contact.CompanyID = &company.ID
		}
	}
	dana := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), atCompany("Dana Kim", "dana@northwind.io"))
	colleague := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), atCompany("Sam Ortiz", "sam@northwind.io"))
	body := "Hi {{contact.first_name}}"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Hi {{contact.first_name}}", Body: &body},
		models.SequenceStep{Type: models.WaitStep, Days: 2},
	)
	if _, err := db.Table("sequences").WhereEq("id", sequence.ID).Update(client.Context(), db.Values{"unenroll_company_on_reply": true}); err != nil {
		t.Fatal(err)
	}
	danaEnrollment := enroll(t, client, sequence, dana)
	colleagueEnrollment := enroll(t, client, sequence, colleague)
	advance(t, client, danaEnrollment)

	graph.inbox = []map[string]any{
		inboundMail("in-1", "Dana@Northwind.io", "Automatic reply: Hi Dana", monday.Add(time.Hour), map[string]string{"name": "Auto-Submitted", "value": "auto-replied"}),
	}
	client.TravelTo(monday.Add(2 * time.Hour))
	if err := actions.CheckInboxes(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": danaEnrollment.ID, "status": "active"})
	client.AssertDatabaseHas("inbound_messages", db.Values{"graph_message_id": "in-1", "contact_id": dana.ID, "auto_reply": true})

	graph.inbox = append(graph.inbox,
		inboundMail("in-2", "dana@northwind.io", "RE: Hi Dana", monday.Add(90*time.Minute)),
		inboundMail("in-3", "ria@contoso.com", "RE: Hi Dana", monday.Add(100*time.Minute)),
		inboundMail("in-4", "someone@elsewhere.com", "Unrelated", monday.Add(110*time.Minute)),
	)
	graph.inbox[3]["conversationId"] = "conv-other"
	for range 2 {
		if err := actions.CheckInboxes(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("inbound_messages", 2)
	client.AssertDatabaseHas("enrollments", db.Values{"id": danaEnrollment.ID, "status": "replied"})
	client.AssertDatabaseHas("user_notifications", db.Values{"user_id": rep.ID, "kind": "reply", "path": "/contacts/" + itoa(danaEnrollment.ContactID)})
	client.AssertDatabaseHas("enrollments", db.Values{"id": colleagueEnrollment.ID, "status": "unenrolled", "note": "Dana Kim replied"})
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "replied_count": 1, "active_count": 0})
	client.AssertDatabaseHas("mailboxes", db.Values{"id": mailbox.ID, "inbox_checked_at": monday.Add(2 * time.Hour)})
	client.ActingAs(&rep).Get("/sequences/"+itoa(sequence.ID)).AssertProp("steps.0.replied", 1)
	client.ActingAs(&rep).Get("/contacts/"+itoa(dana.ID)).
		AssertProp("activity.0.title", "Email received: RE: Hi Dana").
		AssertProp("activity.1.title", "Automatic reply received: Automatic reply: Hi Dana").
		AssertProp("activity.3.title", "Sequence email sent: Hi Dana").
		AssertProp("activity.3.link.label", "Trial follow-up")
}

func TestBouncesEndTheEnrollmentAndSuppressTheAddress(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body},
		models.SequenceStep{Type: models.WaitStep, Days: 2},
	)
	addressed := func(email string) models.Contact {
		return client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), func(contact *models.Contact) {
			contact.Email, contact.NormalizedEmail = email, email
		})
	}
	gone, full, other := addressed("gone@northwind.io"), addressed("full@northwind.io"), addressed("fine@northwind.io")
	enrollments := map[int64]models.Enrollment{}
	for _, contact := range []models.Contact{gone, full, other} {
		enrollments[contact.ID] = advance(t, client, enroll(t, client, sequence, contact))
	}

	report := "MicrosoftExchange329e71ec88ae4615bbc36ab6ce41109e@contoso.onmicrosoft.com"
	graph.inbox = []map[string]any{
		inboundMail("ndr-full", report, "Undeliverable: Hello", monday.Add(time.Hour)),
		inboundMail("ndr-gone", "mailer-daemon@googlemail.com", "Delivery Status Notification (Failure)", monday.Add(time.Hour),
			map[string]string{"name": "X-Failed-Recipients", "value": "gone@northwind.io"}),
		inboundMail("ndr-else", "postmaster@elsewhere.com", "Undeliverable: Lunch", monday.Add(time.Hour)),
	}
	graph.inbox[1]["conversationId"] = "conv-other"
	graph.bodies = map[string]string{
		"ndr-full": "Your message to full@northwind.io couldn't be delivered.\r\n\r\nRemote server returned '452 4.2.2 The email account is over quota'",
		"ndr-gone": "Address not found\r\n\r\n550-5.1.1 The email account that you tried to reach does not exist.",
		"ndr-else": "Your message to friend@elsewhere.com couldn't be delivered. 550 5.1.1 User unknown",
	}
	client.TravelTo(monday.Add(2 * time.Hour))
	for range 2 {
		if err := actions.CheckInboxes(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollments[gone.ID].ID, "status": "bounced", "next_step_at": nil})
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollments[full.ID].ID, "status": "active"})
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollments[other.ID].ID, "status": "active"})
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "bounced_count": 1, "active_count": 2})
	client.AssertDatabaseCount("inbound_messages", 2)
	client.AssertDatabaseCount("suppressions", 1)
	client.AssertDatabaseHas("suppressions", db.Values{
		"email": "gone@northwind.io", "reason": "hard_bounce", "sequence_id": sequence.ID,
		"detail": "550-5.1.1 The email account that you tried to reach does not exist.",
	})
	client.ActingAs(&rep).Get("/contacts/"+itoa(gone.ID)).AssertProp("activity.0.title", "Sequence email bounced: Hello")
	client.ActingAs(&rep).Get("/contacts/"+itoa(full.ID)).
		AssertProp("activity.0.title", "Sequence email delayed or refused: Hello").
		AssertProp("activity.0.detail", "Remote server returned '452 4.2.2 The email account is over quota'")
}

func TestABounceOfTheLastEmailChangesAFinishedEnrollment(t *testing.T) {
	client, graph := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	body := "Hello"
	sequence := sendingSequence(t, client, rep, models.SequenceStep{Type: models.EmailStep, Subject: "Hello", Body: &body})
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	enrollment := enroll(t, client, sequence, contact)
	for enrollment.Status == models.EnrollmentActive {
		enrollment = advance(t, client, enrollment)
	}

	graph.inbox = []map[string]any{inboundMail("ndr", "postmaster@northwind.io", "Undeliverable: Hello", monday.Add(time.Hour))}
	graph.bodies = map[string]string{"ndr": "Delivery has failed to these recipients:\n\n" + contact.NormalizedEmail + "\n550 5.1.10 RESOLVER.ADR.RecipientNotFound"}
	client.TravelTo(monday.Add(2 * time.Hour))
	if err := actions.CheckInboxes(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "status": "bounced"})
	client.AssertDatabaseHas("sequences", db.Values{"id": sequence.ID, "bounced_count": 1, "finished_count": 0})
}

func TestGraphNotificationsCheckTheInbox(t *testing.T) {
	client, graph := sendingClient(t, map[string]string{"APP_URL": "https://crm.example.com"})
	rep, mailbox := repWithMailbox(t, client, monday.Add(24*time.Hour))
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))

	if err := actions.RenewMailSubscriptions(client.Context()); err != nil {
		t.Fatal(err)
	}
	created := graph.find(t, http.MethodPost, "/subscriptions")
	if len(created) != 1 || created[0].Body["notificationUrl"] != "https://crm.example.com/api/v1/webhooks/microsoft" {
		t.Fatalf("graph got %+v", created)
	}
	saved, err := model.Find[models.Mailbox](client.Context(), mailbox.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *saved.SubscriptionID != "sub-1" || saved.SubscriptionSecret.Value != created[0].Body["clientState"] {
		t.Fatalf("the mailbox subscription is %v", saved.SubscriptionID)
	}

	client.Post("/api/v1/webhooks/microsoft?validationToken=check-123", nil).AssertOK().AssertSee("check-123")

	graph.inbox = []map[string]any{inboundMail("in-1", contact.NormalizedEmail, "Question", monday.Add(time.Minute))}
	notify := func(secret string) {
		client.PostJSON("/api/v1/webhooks/microsoft", map[string]any{
			"value": []map[string]string{{"subscriptionId": "sub-1", "clientState": secret}},
		}).AssertAccepted()
	}
	notify("wrong")
	client.AssertDatabaseCount("inbound_messages", 0)
	notify(saved.SubscriptionSecret.Value)
	client.AssertDatabaseHas("inbound_messages", db.Values{"graph_message_id": "in-1", "contact_id": contact.ID})

	client.Travel(50 * time.Hour)
	if err := actions.RenewMailSubscriptions(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(graph.find(t, http.MethodPatch, "/subscriptions/sub-1")); got != 1 {
		t.Errorf("the subscription was renewed %d times", got)
	}

	graph.expired = true
	client.Travel(50 * time.Hour)
	if err := actions.RenewMailSubscriptions(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(graph.find(t, http.MethodPost, "/subscriptions")); got != 2 {
		t.Errorf("an expired subscription led to %d subscriptions, want a new one", got)
	}
}
