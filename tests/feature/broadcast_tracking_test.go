package feature_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// startedBroadcast starts a broadcast to the given contacts and returns their recipients in order, without sending.
func startedBroadcast(t *testing.T, client *laraveltest.Client, contacts []models.Contact) (models.Broadcast, []models.BroadcastRecipient) {
	queuetest.New(client, queuetest.Only(actions.SendBroadcastBatch{}))
	broadcast := readyBroadcast(t, client, contacts)
	ctx := client.Context()

	if err := model.Update(ctx, &broadcast, db.Values{"status": string(models.BroadcastScheduled)}); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartBroadcast(ctx, &broadcast); err != nil {
		t.Fatal(err)
	}

	recipients := make([]models.BroadcastRecipient, len(contacts))
	for i, contact := range contacts {
		recipient, err := model.Query[models.BroadcastRecipient]().WhereEq("email", contact.Email).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		recipients[i] = recipient
	}

	return broadcast, recipients
}

func reloadRecipient(t *testing.T, client *laraveltest.Client, id int64) models.BroadcastRecipient {
	recipient, err := model.Find[models.BroadcastRecipient](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return recipient
}

func TestBroadcastOpensClicksAndUnsubscribes(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	contacts := client.CreateMany(1, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts)
	token := recipients[0].Token

	client.WithHeader("User-Agent", "Mozilla/5.0 (Macintosh)").Get("/o/"+token).
		AssertOK().
		AssertHeader("Content-Type", "image/gif")
	opened := reloadRecipient(t, client, recipients[0].ID)
	if opened.OpenedAt == nil || opened.MachineOpen {
		t.Errorf("opened at %v, machine open %v", opened.OpenedAt, opened.MachineOpen)
	}

	client.WithoutRedirects().Get("/c/" + token + "/1").AssertRedirect("https://example.com/news")
	client.Get("/c/" + token + "/2").AssertNotFound()
	clicked := reloadRecipient(t, client, recipients[0].ID)
	if clicked.ClickedAt == nil || clicked.Clicks != 1 {
		t.Errorf("clicked at %v, %d clicks", clicked.ClickedAt, clicked.Clicks)
	}
	client.AssertDatabaseCount("broadcast_events", 2)

	client.WithoutRedirects().Get("/u/" + token).AssertRedirect("/preferences/" + token)
	client.Post("/u/"+token, nil).AssertNoContent()
	client.AssertDatabaseHas("contact_subscriptions", db.Values{
		"contact_id": contacts[0].ID, "subscription_type_id": *broadcast.SubscriptionTypeID, "subscribed": false,
	})
	if reloadRecipient(t, client, recipients[0].ID).UnsubscribedAt == nil {
		t.Error("the recipient isn't marked unsubscribed")
	}
}

func TestContactsManageTheirPreferences(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	contacts := client.CreateMany(1, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts)
	token := recipients[0].Token
	page := "/preferences/" + token
	typeID := strconv.FormatInt(*broadcast.SubscriptionTypeID, 10)

	client.Get(page).
		AssertInertia("Preferences/Show").
		AssertProp("token", token).
		AssertProp("contact.email", contacts[0].Email).
		AssertProp("subscriptionTypes.0.subscribed", true).
		AssertProp("unsubscribedFromAll", false)

	client.From(page).PatchJSON(page, map[string]any{"subscriptions": map[string]bool{typeID: false}}).AssertRedirect(page)
	client.AssertDatabaseHas("contact_subscriptions", db.Values{
		"contact_id": contacts[0].ID, "subscription_type_id": *broadcast.SubscriptionTypeID, "subscribed": false, "source": "Preference center",
	})

	client.From(page).Post(page+"/suppression", nil).AssertRedirect(page)
	client.AssertDatabaseHas("suppressions", db.Values{"email": contacts[0].Email, "reason": "unsubscribe", "broadcast_id": broadcast.ID})
	client.Get(page).AssertProp("unsubscribedFromAll", true)

	client.From(page).Delete(page + "/suppression").AssertRedirect(page)
	client.AssertDatabaseMissing("suppressions", db.Values{"email": contacts[0].Email})

	if _, err := actions.Suppress(client.Context(), actions.NewSuppression{
		Email: contacts[0].Email, Reason: models.HardBounce, SourceType: models.DeliverySource,
	}); err != nil {
		t.Fatal(err)
	}
	client.From(page).Delete(page + "/suppression").AssertRedirect(page)
	client.AssertDatabaseHas("suppressions", db.Values{"email": contacts[0].Email, "reason": "hard_bounce"})

	client.Get("/preferences/unknown").AssertNotFound()

	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/preferences/preview").
		AssertInertia("Preferences/Show").
		AssertProp("token", nil)
}

type snsSigner struct {
	key     *rsa.PrivateKey
	certURL string
	topic   string
}

func newSNSSigner(t *testing.T, client *laraveltest.Client) *snsSigner {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sns.amazonaws.com"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	signer := &snsSigner{
		key:     key,
		certURL: "https://sns.us-east-1.amazonaws.com/SimpleNotificationService-test.pem",
		topic:   "arn:aws:sns:us-east-1:123456789012:ses-events",
	}
	ctx := client.Context()
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	if err := cache.Put(ctx, "sns:cert:"+signer.certURL, certPEM, time.Hour); err != nil {
		t.Fatal(err)
	}
	services.From(ctx).SESTopicARN = signer.topic

	return signer
}

func (s *snsSigner) notification(t *testing.T, event any) actions.SNSMessage {
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	message := actions.SNSMessage{
		Type: "Notification", MessageId: "msg-1", TopicArn: s.topic, Message: string(body),
		Timestamp: "2026-12-09T12:00:00.000Z", SignatureVersion: "2", SigningCertURL: s.certURL,
	}
	digest := sha256.Sum256([]byte("Message\n" + message.Message + "\nMessageId\n" + message.MessageId +
		"\nTimestamp\n" + message.Timestamp + "\nTopicArn\n" + message.TopicArn + "\nType\n" + message.Type + "\n"))
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	message.Signature = base64.StdEncoding.EncodeToString(signature)

	return message
}

func postSNS(t *testing.T, client *laraveltest.Client, message actions.SNSMessage) *webtest.Response {
	body, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}

	return client.PostBody("/api/v1/webhooks/ses", "text/plain; charset=UTF-8", body)
}

func TestSESEventsUpdateRecipientsAndSuppressAddresses(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	contacts := client.CreateMany(3, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts)
	signer := newSNSSigner(t, client)
	tags := func(recipient models.BroadcastRecipient) map[string]any {
		return map[string]any{"tags": map[string][]string{"waystation_recipient": {recipient.Token}}}
	}

	postSNS(t, client, signer.notification(t, map[string]any{
		"eventType": "Delivery", "mail": tags(recipients[0]),
	})).AssertNoContent()
	if delivered := reloadRecipient(t, client, recipients[0].ID); delivered.Status != models.RecipientDelivered || delivered.DeliveredAt == nil {
		t.Errorf("the recipient is %s, delivered at %v", delivered.Status, delivered.DeliveredAt)
	}

	postSNS(t, client, signer.notification(t, map[string]any{
		"eventType": "Bounce", "mail": tags(recipients[1]),
		"bounce": map[string]any{"bounceType": "Permanent", "bouncedRecipients": []map[string]string{
			{"emailAddress": contacts[1].Email, "diagnosticCode": "smtp; 550 5.1.1 user unknown"},
		}},
	})).AssertNoContent()
	client.AssertDatabaseHas("suppressions", db.Values{
		"email": contacts[1].Email, "reason": "hard_bounce", "source_type": "delivery", "broadcast_id": broadcast.ID,
		"detail": "smtp; 550 5.1.1 user unknown",
	})
	if bounced := reloadRecipient(t, client, recipients[1].ID); bounced.Status != models.RecipientBounced {
		t.Errorf("the recipient is %s", bounced.Status)
	}

	postSNS(t, client, signer.notification(t, map[string]any{
		"eventType": "Complaint", "mail": tags(recipients[2]),
		"complaint": map[string]any{"complaintFeedbackType": "abuse", "complainedRecipients": []map[string]string{
			{"emailAddress": contacts[2].Email},
		}},
	})).AssertNoContent()
	client.AssertDatabaseHas("suppressions", db.Values{"email": contacts[2].Email, "reason": "complaint", "broadcast_id": broadcast.ID})
	if complained := reloadRecipient(t, client, recipients[2].ID); complained.ComplainedAt == nil {
		t.Error("the complaint wasn't recorded")
	}

	forged := signer.notification(t, map[string]any{"eventType": "Delivery"})
	forged.Message = `{"eventType":"Complaint"}`
	postSNS(t, client, forged).AssertForbidden()

	otherTopic := signer.notification(t, map[string]any{"eventType": "Delivery"})
	otherTopic.TopicArn = "arn:aws:sns:us-east-1:999999999999:other"
	postSNS(t, client, otherTopic).AssertForbidden()

	sha1 := signer.notification(t, map[string]any{"eventType": "Delivery"})
	sha1.SignatureVersion = "1"
	postSNS(t, client, sha1).AssertForbidden()
}

func TestBroadcastReportsDuplicatesAndCancelledSends(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	contacts := client.CreateMany(2, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts)
	client.WithHeader("User-Agent", "Mozilla/5.0").Get("/o/" + recipients[0].Token).AssertOK()
	client.WithoutRedirects().Get("/c/" + recipients[0].Token + "/1").AssertFound()

	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	path := "/broadcasts/" + itoa(broadcast.ID)

	as.Get(path + "/edit").AssertRedirect(path)
	as.Get(path).
		AssertInertia("Broadcasts/Show").
		AssertProp("broadcast.status", "sending").
		AssertProp("stats.unique_opens", 1).
		AssertProp("stats.unique_clicks", 1).
		AssertProp("activityCounts.all", 2).
		AssertProp("activityCounts.not_opened", 1).
		AssertProp("links.0.url", "https://example.com/news").
		AssertProp("recipients.total", 2)
	as.Get(path+"?activity=clicked").AssertProp("recipients.total", 1).AssertProp("recipients.data.0.email", contacts[0].Email)

	as.Post(path+"/duplicate", nil).AssertFlash("toast.title", "Broadcast duplicated")
	copied, err := model.Query[models.Broadcast]().WhereEq("name", "December news (copy)").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if copied.Status != models.BroadcastDraft || *copied.TemplateID != *broadcast.TemplateID {
		t.Errorf("the copy is %s with template %d", copied.Status, *copied.TemplateID)
	}

	as.Delete(path+"/schedule").AssertRedirect(path).AssertFlash("toast.title", "This broadcast has already started sending.")

	copyPath := "/broadcasts/" + itoa(copied.ID)
	if err := model.Update(client.Context(), &copied, db.Values{"status": string(models.BroadcastScheduled), "scheduled_at": time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	as.Get(copyPath).AssertInertia("Broadcasts/Show").AssertProp("broadcast.status", "scheduled")
	as.Delete(copyPath+"/schedule").AssertRedirect(copyPath+"/edit").AssertFlash("toast.title", "Send cancelled")
	client.AssertDatabaseHas("broadcasts", db.Values{"id": copied.ID, "status": "draft", "scheduled_at": nil})
}

func TestOnlyDraftBroadcastsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	sending, _ := startedBroadcast(t, client, client.CreateMany(1, factories.Contact))
	draft := models.Broadcast{Name: "Never sent", Status: models.BroadcastDraft}
	if err := model.Create(client.Context(), &draft); err != nil {
		t.Fatal(err)
	}
	member := client.Create(factories.User)
	marketer := client.Create(factories.User.State(factories.Marketing))

	client.ActingAs(&member).Delete("/broadcasts/" + itoa(draft.ID)).AssertForbidden()
	as := client.ActingAs(&marketer)
	as.From("/broadcasts").Delete("/broadcasts/"+itoa(sending.ID)).AssertFlash("toast.description", "Only drafts can be deleted.")
	as.Delete("/broadcasts/" + itoa(draft.ID)).AssertRedirect("/broadcasts")

	client.AssertDatabaseHas("broadcasts", db.Values{"id": sending.ID})
	client.AssertDatabaseMissing("broadcasts", db.Values{"id": draft.ID})
}
