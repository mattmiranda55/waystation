package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/slack"
	"go.laravel.com/slacktest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const slackSecret = "slack-signing-secret"

func slackClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"SLACK_BOT_TOKEN":      "xoxb-test",
		"SLACK_SIGNING_SECRET": slackSecret,
	}))
}

func slackOK(body map[string]any) httpclienttest.Response {
	body["ok"] = true

	return httpclienttest.JSON(body)
}

func fakeSlackAPI(client *laraveltest.Client) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("slack.com/api/auth.test", slackOK(map[string]any{
			"team": "Northwind", "url": "https://northwind.slack.com/", "user_id": "UBOT", "bot_id": "B01",
		})).
		Respond("slack.com/api/bots.info", slackOK(map[string]any{"bot": map[string]any{"app_id": "A07NW"}})).
		Respond("slack.com/api/conversations.list", slackOK(map[string]any{"channels": []map[string]any{
			{"id": "C02SALES", "name": "sales", "is_private": false},
			{"id": "C01LEADS", "name": "leads", "is_private": false},
			{"id": "G03DELIV", "name": "deliverability", "is_private": true},
		}})).
		Respond("slack.com/api/users.list", slackOK(map[string]any{"members": []map[string]any{
			{"id": "U01ANA", "name": "ana", "profile": map[string]any{"real_name": "Ana Costa", "email": "Ana@Northwind.io"}},
			{"id": "U02LEO", "name": "leo", "profile": map[string]any{"real_name": "Leo Martins", "email": "leo@northwind.io"}},
			{"id": "U03BOT", "name": "deploys", "is_bot": true, "profile": map[string]any{"real_name": "Deploys"}},
		}})).
		Respond("slack.com/api/users.info", slackOK(map[string]any{"user": map[string]any{
			"id": "U09NEW", "name": "grace", "profile": map[string]any{"real_name": "Grace Lin", "email": "grace@northwind.io"},
		}}))
}

func matchSlackUser(t *testing.T, client *laraveltest.Client, slackID string, user *models.User) {
	person := models.SlackUser{SlackID: slackID, Name: slackID, Handle: slackID}
	if user != nil {
		person.Name, person.Email, person.UserID = user.Name, &user.Email, &user.ID
	}
	if err := model.Create(client.Context(), &person); err != nil {
		t.Fatal(err)
	}
}

func slackRule(t *testing.T, client *laraveltest.Client, event, channel string) models.SlackRule {
	rule := models.SlackRule{Event: event, ChannelID: channel, ChannelName: channel, Active: true}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	return rule
}

func TestSlackSettingsShowSetupUntilTheEnvHasKeys(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/settings/slack").
		AssertProp("connected", false).
		AssertProp("workspace", nil).
		AssertProp("command", "/waystation")
}

func TestAdminsManageSlackRulesPeopleAndButtons(t *testing.T) {
	client := slackClient(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	ana := client.Create(factories.User, func(user *models.User) { user.Name, user.Email = "Ana Costa", "ana@northwind.io" })
	manager := client.Create(factories.User.State(factories.Manager))
	api := fakeSlackAPI(client)
	as := client.ActingAs(&admin).From("/settings/slack")

	as.Get("/settings/slack").
		AssertProp("workspace.name", "Northwind").
		AssertProp("workspace.domain", "northwind.slack.com").
		AssertProp("workspace.app_id", "A07NW").
		AssertProp("channels.0.name", "deliverability").
		AssertProp("actions.3.enabled", false)

	as.PostJSON("/settings/slack/rules", map[string]any{"event": "lead.created", "channel": "C01LEADS"}).
		AssertFlash("toast.title", "New lead now posts to #leads")
	client.AssertDatabaseHas("slack_rules", db.Values{"event": "lead.created", "channel_id": "C01LEADS", "channel_name": "leads", "active": true})
	as.PostJSON("/settings/slack/rules", map[string]any{"event": "lead.created", "channel": "C01LEADS"}).AssertInvalid("channel")
	as.PostJSON("/settings/slack/rules", map[string]any{"event": "lead.created", "channel": "C99GONE"}).AssertInvalid("channel")
	as.PostJSON("/settings/slack/rules", map[string]any{"event": "deal.won", "channel": "C01LEADS"}).AssertInvalid("event")

	rule, err := model.Query[models.SlackRule]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.PatchJSON("/settings/slack/rules/"+itoa(rule.ID), map[string]any{"event": "lead.assigned", "channel": "C02SALES"}).
		AssertFlash("toast.title", "Rule saved")
	client.AssertDatabaseHas("slack_rules", db.Values{"id": rule.ID, "event": "lead.assigned", "channel_name": "sales"})
	as.Post("/settings/slack/rules/"+itoa(rule.ID)+"/pause", nil).AssertFlash("toast.title", "Lead assigned posts to #sales paused")
	client.AssertDatabaseHas("slack_rules", db.Values{"id": rule.ID, "active": false})
	as.Delete("/settings/slack/rules/"+itoa(rule.ID)+"/pause").AssertFlash("toast.title", "Lead assigned posts to #sales resumed")

	as.PostJSON("/settings/slack/test", map[string]any{"event": "broadcast.sent", "channel": "C02SALES"}).
		AssertFlash("toast.title", "Nothing to test with yet. A test uses the latest broadcast sent.")

	as.Post("/settings/slack/people", nil).AssertFlash("toast.title", "People refreshed from Slack")
	client.AssertDatabaseHas("slack_users", db.Values{"slack_id": "U01ANA", "name": "Ana Costa", "user_id": ana.ID})
	client.AssertDatabaseHas("slack_users", db.Values{"slack_id": "U02LEO", "user_id": nil})
	client.AssertDatabaseMissing("slack_users", db.Values{"slack_id": "U03BOT"})
	api.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/users.list") && req.HasHeader("Authorization", "Bearer xoxb-test")
	})

	as.PatchJSON("/settings/slack/buttons", map[string]any{"key": "enroll", "enabled": true}).
		AssertFlash("toast.title", "Enroll in sequence buttons turned on")
	as.PatchJSON("/settings/slack/buttons", map[string]any{"key": "claim_lead", "enabled": false}).
		AssertFlash("toast.title", "Claim lead buttons turned off")
	settings, err := models.CurrentSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !settings.AllowsSlack(models.EnrollAction) || settings.AllowsSlack(models.ClaimLeadAction) {
		t.Errorf("slack actions are %v", settings.SlackActions.V)
	}

	as.Delete("/settings/slack/rules/"+itoa(rule.ID)).AssertFlash("toast.title", "Rule removed")
	client.AssertDatabaseMissing("slack_rules", db.Values{"id": rule.ID})

	client.ActingAs(&manager).Get("/settings/slack").AssertForbidden()
	client.ActingAs(&manager).PostJSON("/settings/slack/rules", map[string]any{"event": "lead.created", "channel": "C01LEADS"}).AssertForbidden()
}

func TestEventsPostToTheirSlackChannels(t *testing.T) {
	client := slackClient(t)
	posts := slacktest.New(client)
	fallback := client.Create(factories.User, func(user *models.User) { user.Name = "Priya Shah" })
	settings := setUp(client)
	if err := model.Update(client.Context(), &settings, db.Values{"lead_fallback_owner_id": fallback.ID}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.LeadSource.State(factories.LeadKey(chatKey)), func(source *models.LeadSource) {
		source.Name = "Website chat"
	})
	matchSlackUser(t, client, "U02PRIYA", &fallback)
	slackRule(t, client, models.SlackLeadCreated, "C01LEADS")
	slackRule(t, client, models.SlackLeadAssigned, "C02SALES")
	paused := slackRule(t, client, models.SlackSuppressionAdded, "C03OLD")
	if err := model.Update(client.Context(), &paused, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	slackRule(t, client, models.SlackSuppressionAdded, "G04DELIV")

	postLead(client, map[string]any{"email": "hannah@contoso.com", "first_name": "Hannah", "last_name": "Fischer", "company": "Contoso"}).
		AssertCreated()

	posts.AssertSent(func(post slack.Post) bool {
		return post.Route.Channel == "C01LEADS" && post.Message.Text == "New lead: Hannah Fischer at Contoso"
	})
	posts.AssertSent(func(post slack.Post) bool {
		return post.Route.Channel == "C02SALES" && post.Message.Text == "Hannah Fischer was assigned to <@U02PRIYA>"
	})
	client.AssertDatabaseMissing("slack_rules", db.Values{"channel_id": "C01LEADS", "last_posted_at": nil})

	_, err := actions.Suppress(client.Context(), actions.NewSuppression{
		Email: "j.alvarez@northwind.io", Reason: models.HardBounce, SourceType: models.DeliverySource,
	})
	if err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(func(post slack.Post) bool {
		return post.Route.Channel == "G04DELIV" && post.Message.Text == "j.alvarez@northwind.io was suppressed"
	})
	posts.AssertSentTimes(3)

	slackRule(t, client, models.SlackTaskOverdue, "C02SALES")
	now := time.Now()
	overdue := client.Create(factories.Task, func(task *models.Task) {
		task.Title, task.DueAt = "Call about EU data residency", new(now.Add(-time.Hour))
	})
	client.Create(factories.Task, func(task *models.Task) { task.DueAt = new(now.Add(-48 * time.Hour)) })
	client.Create(factories.Task.State(factories.Completed), func(task *models.Task) { task.DueAt = new(now.Add(-time.Hour)) })
	client.Create(factories.Task, func(task *models.Task) { task.DueAt = new(now.Add(time.Hour)) })

	for range 2 {
		if err := actions.PostOverdueTasks(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	posts.AssertSent(func(post slack.Post) bool {
		return post.Route.Channel == "C02SALES" && post.Message.Text == "Overdue: Call about EU data residency"
	})
	posts.AssertSentTimes(4)
	client.AssertDatabaseMissing("tasks", db.Values{"id": overdue.ID, "overdue_posted_at": nil})
}

func TestSlackButtonsActInWaystation(t *testing.T) {
	client := slackClient(t)
	setUp(client)
	posts := slacktest.New(client)
	fakeSlackAPI(client)
	ana := client.Create(factories.User, func(user *models.User) { user.Name = "Ana Costa" })
	leo := client.Create(factories.User, func(user *models.User) { user.Name = "Leo Martins" })
	matchSlackUser(t, client, "U01ANA", &ana)
	matchSlackUser(t, client, "U02LEO", &leo)
	matchSlackUser(t, client, "U05NOBODY", nil)
	ctx := client.Context()

	lead := client.Create(factories.Lead, func(lead *models.InboundLead) { lead.Routing = models.RoutedFallback })
	contactID := lead.ContactID
	if _, err := db.Table("contacts").WhereEq("id", contactID).Update(ctx, db.Values{"owner_id": nil}); err != nil {
		t.Fatal(err)
	}
	replied := func(text string) func(slack.Post) bool {
		return func(post slack.Post) bool { return post.Response == slack.Replied && string(post.Message.Text) == text }
	}

	if err := (actions.ClaimLead{LeadID: lead.ID}).Handle(ctx, &slack.Interaction{UserID: "U05NOBODY"}); err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(replied(actions.UnknownSlackUser))

	if err := (actions.ClaimLead{LeadID: lead.ID}).Handle(ctx, &slack.Interaction{UserID: "U01ANA"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": contactID, "owner_id": ana.ID})
	client.AssertDatabaseHas("leads", db.Values{"id": lead.ID, "routing": models.Reassigned, "routing_label": "Ana Costa"})
	posts.AssertSent(func(post slack.Post) bool {
		if post.Response != slack.Updated {
			return false
		}
		context, ok := post.Message.Blocks[len(post.Message.Blocks)-1].(slack.Context)
		return ok && strings.HasPrefix(string(context.Elements[0].(slack.Markdown)), "Claimed by <@U01ANA> at ")
	})

	if err := (actions.ClaimLead{LeadID: lead.ID}).Handle(ctx, &slack.Interaction{UserID: "U02LEO"}); err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(replied("Ana Costa already owns this lead."))

	err := (actions.AssignLead{LeadID: lead.ID, Event: models.SlackLeadCreated}).
		Handle(ctx, &slack.Interaction{UserID: "U02LEO", SelectedUser: "U02LEO"})
	if err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(replied("You can't reassign " + lead.Contact.DisplayName() + ". Only people who can edit the contact can."))

	err = (actions.AssignLead{LeadID: lead.ID, Event: models.SlackLeadCreated}).
		Handle(ctx, &slack.Interaction{UserID: "U01ANA", SelectedUser: "U02LEO"})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": contactID, "owner_id": leo.ID})

	task := client.Create(factories.Task.For("assignee", ana), func(task *models.Task) {
		task.Title, task.DueAt = "Send the hosting details", new(time.Now().Add(-time.Hour))
	})
	if err := (actions.CompleteTask{TaskID: task.ID}).Handle(ctx, &slack.Interaction{UserID: "U02LEO"}); err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(replied("You can only complete your own tasks, or your team's if you manage it."))
	if err := (actions.CompleteTask{TaskID: task.ID}).Handle(ctx, &slack.Interaction{UserID: "U01ANA"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("tasks", db.Values{"id": task.ID, "completed_at": nil})
	posts.AssertSent(func(post slack.Post) bool {
		return post.Response == slack.Updated && post.Message.Text == "Done: Send the hosting details"
	})

	err = (actions.EnrollContact{ContactID: contactID, SequenceID: 1}).Handle(ctx, &slack.Interaction{UserID: "U01ANA"})
	if err != nil {
		t.Fatal(err)
	}
	posts.AssertSent(replied("An admin turned this button off in Waystation."))
}

func slackCommand(client *laraveltest.Client, user, text string, signed bool) *webtest.Response {
	body := url.Values{"command": {"/waystation"}, "user_id": {user}, "text": {text}}.Encode()
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(slackSecret))
	mac.Write([]byte("v0:" + timestamp + ":" + body))
	signature := "v0=" + hex.EncodeToString(mac.Sum(nil))
	if !signed {
		signature = "v0=00"
	}

	return client.WithHeader("X-Slack-Request-Timestamp", timestamp).
		WithHeader("X-Slack-Signature", signature).
		PostBody("/slack/commands", "application/x-www-form-urlencoded", []byte(body))
}

func TestTheSlashCommandLooksUpContactsAndCompanies(t *testing.T) {
	client := slackClient(t)
	setUp(client)
	fakeSlackAPI(client)
	ana := client.Create(factories.User, func(user *models.User) { user.Name = "Ana Costa" })
	matchSlackUser(t, client, "U01ANA", &ana)
	northwind := client.Create(factories.Company, func(company *models.Company) {
		company.Name, company.Domain = "Northwind", new("northwind.io")
	})
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Name, contact.Email, contact.NormalizedEmail = new("Javier Alvarez"), "j.alvarez@northwind.io", "j.alvarez@northwind.io"
		contact.CompanyID, contact.OwnerID, contact.JobTitle = &northwind.ID, &ana.ID, new("VP Operations")
	})
	client.Create(factories.Contact, func(contact *models.Contact) { contact.Name = new("Javier Ortiz") })

	slackCommand(client, "U01ANA", "j.alvarez@northwind.io", false).AssertUnauthorized()
	client.PostBody("/slack/interactions", "application/x-www-form-urlencoded", []byte("payload={}")).AssertUnauthorized()

	res := slackCommand(client, "U01ANA", "J.Alvarez@Northwind.io", true).AssertOK()
	for _, want := range []string{"*Javier Alvarez*", "VP Operations at Northwind. j.alvarez@northwind.io", "<@U01ANA>", "None active", "Not suppressed"} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("lookup is missing %q: %s", want, res.Body)
		}
	}

	res = slackCommand(client, "U01ANA", "javier", true).AssertOK()
	if !strings.Contains(res.Body, "Matches for javier") || !strings.Contains(res.Body, "Javier Ortiz") {
		t.Errorf("name search returned %s", res.Body)
	}
	res = slackCommand(client, "U01ANA", "northwind.io", true).AssertOK()
	if !strings.Contains(res.Body, "*Northwind*") {
		t.Errorf("domain search returned %s", res.Body)
	}
	res = slackCommand(client, "U01ANA", "nobody@nowhere.test", true).AssertOK()
	if !strings.Contains(res.Body, "No contact has the email nobody@nowhere.test.") {
		t.Errorf("missing contact returned %s", res.Body)
	}

	res = slackCommand(client, "U09NEW", "northwind.io", true).AssertOK()
	if !strings.Contains(res.Body, "Waystation doesn't know your Slack email") {
		t.Errorf("unknown user got %s", res.Body)
	}
	client.AssertDatabaseHas("slack_users", db.Values{"slack_id": "U09NEW", "user_id": nil})
}

func TestSlackRequestsAreRefusedWithoutASigningSecret(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SLACK_SIGNING_SECRET": ""}))
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, nil)
	mac.Write([]byte("v0:" + timestamp + ":body"))
	header := http.Header{}
	header.Set("X-Slack-Request-Timestamp", timestamp)
	header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))

	if actions.VerifySlackRequest(client.Context(), header, []byte("body")) {
		t.Error("a request signed with an empty secret was accepted")
	}
}
