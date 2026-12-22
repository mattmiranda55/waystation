package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func setColumns(t *testing.T, client *laraveltest.Client, table string, id int64, values db.Values) {
	t.Helper()
	if _, err := db.Table(table).WhereEq("id", id).Update(client.Context(), values); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyticsCountsBroadcastAndDripEmails(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	mailtest.New(client)
	ctx := client.Context()
	now := date.Now(ctx)
	member := client.Create(factories.User)

	jobs := queuetest.New(client, queuetest.Only(actions.SendBroadcastBatch{}, actions.SendDripEmail{}))
	broadcast := readyBroadcast(t, client, client.CreateMany(2, factories.Contact))
	if err := model.Update(ctx, &broadcast, db.Values{"status": string(models.BroadcastScheduled)}); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartBroadcast(ctx, &broadcast); err != nil {
		t.Fatal(err)
	}
	recipients, err := model.Query[models.BroadcastRecipient]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	setColumns(t, client, "broadcast_recipients", recipients[0].ID, db.Values{
		"status": string(models.RecipientDelivered), "sent_at": now.Add(-48 * time.Hour), "delivered_at": now.Add(-48 * time.Hour),
		"opened_at": now.Add(-24 * time.Hour), "machine_open": false, "clicked_at": now.Add(-24 * time.Hour),
	})
	setColumns(t, client, "broadcast_recipients", recipients[1].ID, db.Values{
		"status": string(models.RecipientBounced), "sent_at": now.Add(-48 * time.Hour), "opened_at": now.Add(-47 * time.Hour), "machine_open": true,
	})

	drip := models.DripCampaign{
		Name: "Welcome", Status: models.DripDraft, ListID: broadcast.ListID, StartType: models.AfterJoining,
		SubscriptionTypeID: broadcast.SubscriptionTypeID, FromName: "Northwind", FromLocal: "news", FromDomain: "mail.example.com",
	}
	if err := model.Create(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.DripEmail{DripCampaignID: drip.ID, DelayUnit: models.Days, Subject: "Hi", Preheader: "Hello", TemplateID: broadcast.TemplateID}); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartDrip(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	handled := 0
	sendDue(t, client, jobs, &handled)
	delivery, err := model.Query[models.DripDelivery]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	setColumns(t, client, "drip_deliveries", delivery.ID, db.Values{"unsubscribed_at": now})

	page := client.ActingAs(&member).Get("/analytics").AssertOK().
		AssertProp("filters.range", "30d").
		AssertProp("email.totals.sent", 4).
		AssertProp("email.totals.delivered", 1).
		AssertProp("email.totals.unique_opens", 2).
		AssertProp("email.totals.unique_opens_human", 1).
		AssertProp("email.totals.unique_clicks", 1).
		AssertProp("email.totals.bounces", 1).
		AssertProp("email.totals.unsubscribes", 1).
		AssertProp("email.broadcasts.0.sent", 2)
	if days := page.Prop[[]any]("email.daily"); len(days) != 30 {
		t.Errorf("%d days in the 30 day chart", len(days))
	}

	client.ActingAs(&member).Get("/analytics?source=broadcasts").AssertProp("email.totals.sent", 2).AssertProp("email.totals.unsubscribes", 0)
	client.ActingAs(&member).Get("/analytics?source=drips").AssertProp("email.totals.sent", 2).AssertProp("email.broadcasts", []any{})
	if weeks := client.ActingAs(&member).Get("/analytics?range=90d").Prop[[]any]("email.daily"); len(weeks) != 13 {
		t.Errorf("%d weeks in the 90 day chart", len(weeks))
	}
	if months := client.ActingAs(&member).Get("/analytics?range=12m").Prop[[]any]("email.daily"); len(months) != 12 {
		t.Errorf("%d months in the 12 month chart", len(months))
	}
}

func TestAudienceCountsDeletedContactsUntilTheyWereDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	tenDaysAgo := date.Now(client.Context()).Add(-10 * 24 * time.Hour)
	contacts := client.CreateMany(3, factories.Contact, func(contact *models.Contact) { contact.CreatedAt = tenDaysAgo })
	client.Create(factories.Contact, func(contact *models.Contact) { contact.CreatedAt = tenDaysAgo.Add(-60 * 24 * time.Hour) })

	client.ActingAs(&admin).Delete("/contacts/" + itoa(contacts[0].ID))

	page := client.ActingAs(&admin).Get("/analytics").AssertOK().
		AssertProp("audience.totals.contacts", 3).
		AssertProp("audience.totals.added", 3).
		AssertProp("audience.totals.removed", 1)
	points := page.Prop[[]map[string]any]("audience.contacts")
	if first, yesterday, today := points[0]["contacts"], points[len(points)-2]["contacts"], points[len(points)-1]["contacts"]; first != 1.0 || yesterday != 4.0 || today != 3.0 {
		t.Errorf("contacts went %v, then %v yesterday and %v today", first, yesterday, today)
	}
}

func TestRepActivityGroupsPeopleByTheirManagersTeam(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	team := "Sales EMEA"
	manager := client.Create(factories.User.State(factories.Manager), func(user *models.User) { user.Name, user.Team = "Priya Shah", &team })
	rep := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	other := client.Create(factories.User.State(factories.Manager), func(user *models.User) { user.Name = "Leo Park" })
	client.Create(factories.User, func(user *models.User) { user.ManagerID = &other.ID })
	client.Create(factories.Task.State(factories.Completed), func(task *models.Task) { task.AssigneeID = rep.ID })

	page := client.ActingAs(&rep).Get("/analytics").AssertOK()
	teams := page.Prop[[]map[string]any]("reps.teams")
	names := map[float64]any{}
	for _, team := range teams {
		names[team["id"].(float64)] = team["name"]
	}
	if names[float64(manager.ID)] != "Sales EMEA" || names[float64(other.ID)] != "Leo Park's team" || len(teams) != 2 {
		t.Errorf("teams %v", teams)
	}
	for _, row := range page.Prop[[]map[string]any]("reps.reps") {
		if row["id"] == float64(rep.ID) && (row["team_id"] != float64(manager.ID) || row["tasks_completed"] != 1.0) {
			t.Errorf("rep row %v", row)
		}
	}
}

func TestTheFunnelFollowsEachContactsStages(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	ctx := client.Context()
	day := 24 * time.Hour
	now := date.Now(ctx)

	won := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CreatedAt, contact.LifecycleStage = now.Add(-20*day), models.Customer
	})
	fresh := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CreatedAt, contact.LifecycleStage = now.Add(-3*day), models.Lead
	})
	for _, change := range []models.LifecycleChange{
		{ContactID: won.ID, ToStage: models.Subscriber, ChangedAt: now.Add(-20 * day)},
		{ContactID: won.ID, FromStage: new(models.Subscriber), ToStage: models.Lead, ChangedAt: now.Add(-10 * day)},
		{ContactID: won.ID, FromStage: new(models.Lead), ToStage: models.Customer, ChangedAt: now.Add(-5 * day)},
		{ContactID: fresh.ID, ToStage: models.Lead, ChangedAt: now.Add(-3 * day)},
	} {
		if err := model.Create(ctx, &change); err != nil {
			t.Fatal(err)
		}
	}
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CreatedAt, contact.LifecycleStage = now.Add(-2*day), models.Subscriber
	})

	client.ActingAs(&member).Get("/analytics").AssertOK().
		AssertProp("funnel.stages.0.stage", "subscriber").
		AssertProp("funnel.stages.0.entered", 2).
		AssertProp("funnel.stages.0.converted", 1).
		AssertProp("funnel.stages.0.median_days", 10).
		AssertProp("funnel.stages.1.entered", 2).
		AssertProp("funnel.stages.1.converted", 1).
		AssertProp("funnel.stages.1.median_days", 5).
		AssertProp("funnel.stages.5.entered", 1).
		AssertProp("funnel.stages.5.converted", nil).
		AssertProp("funnel.lead_to_customer_days", 5).
		AssertProp("funnel.new_leads", 2).
		AssertProp("funnel.leads_won_over", 1)
}

func dashboardID(t *testing.T, client *laraveltest.Client, owner models.User, name string) int64 {
	t.Helper()
	dashboard, err := model.Query[models.Dashboard]().WhereEq("owner_id", owner.ID).WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return dashboard.ID
}

func TestPeopleBuildTheirOwnDashboards(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	someone := client.Create(factories.User)
	as := client.ActingAs(&member)

	as.From("/dashboards").Post("/dashboards", url.Values{"name": {""}}).AssertInvalidMessage("name", "Enter a name for the dashboard.")
	as.Post("/dashboards", url.Values{"name": {"Marketing overview"}})
	id := dashboardID(t, client, member, "Marketing overview")
	path := "/dashboards/" + itoa(id)

	as.From("/analytics").Post(path+"/widgets", url.Values{"metric": {"email_sent"}, "visualization": {"stat"}}).
		AssertFlash("toast.title", "Added to Marketing overview")
	as.From("/analytics").Post(path+"/widgets", url.Values{"metric": {"email_open_rate"}, "visualization": {"line"}}).AssertInvalid("metric")
	as.Get("/analytics").AssertProp("dashboards.0.widgets_count", 1)

	as.From(path).PutJSON(path+"/layout", map[string]any{"widgets": []map[string]string{
		{"metric": "lifecycle_funnel", "visualization": "table", "size": "wide"},
		{"metric": "email_sent", "visualization": "stat", "size": "small"},
	}}).AssertFlash("toast.title", "Dashboard saved")

	page := as.Get(path).AssertOK().
		AssertProp("dashboard.can_edit", true).
		AssertProp("dashboard.can_share", false).
		AssertProp("widgets.0.metric", "lifecycle_funnel").
		AssertProp("widgets.1.metric", "email_sent")
	if metrics := page.Prop[[]any]("metrics"); len(metrics) != 15 {
		t.Errorf("%d metrics", len(metrics))
	}
	as.PutJSON(path+"/sharing", map[string]any{"sharing": "everyone"}).AssertForbidden()

	client.ActingAs(&someone).Get(path).AssertForbidden()
	client.ActingAs(&someone).Post(path+"/copies", nil).AssertForbidden()
	client.ActingAs(&someone).Delete(path).AssertForbidden()

	as.Delete(path).AssertRedirect("/dashboards")
	if exists, err := db.Table("dashboard_widgets").WhereEq("dashboard_id", id).Exists(client.Context()); err != nil || exists {
		t.Errorf("widgets left behind: %v %v", exists, err)
	}
}

func TestManagersShareDashboardsWithTheirTeamAndAdminsWithEveryone(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	manager := client.Create(factories.User.State(factories.Manager))
	rep := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	otherManager := client.Create(factories.User.State(factories.Manager))
	outsider := client.Create(factories.User, func(user *models.User) { user.ManagerID = &otherManager.ID })

	client.ActingAs(&manager).Post("/dashboards", url.Values{"name": {"Team weekly"}})
	id := dashboardID(t, client, manager, "Team weekly")
	path := "/dashboards/" + itoa(id)
	client.ActingAs(&manager).Post(path+"/widgets", url.Values{"metric": {"tasks_completed"}, "visualization": {"stat"}})
	client.ActingAs(&manager).Get(path).AssertProp("dashboard.can_share", true).AssertProp("teams.0.id", manager.ID)

	client.ActingAs(&manager).From(path).PutJSON(path+"/sharing", map[string]any{"sharing": "everyone"}).AssertInvalid("sharing")
	client.ActingAs(&manager).From(path).PutJSON(path+"/sharing", map[string]any{"sharing": "team", "team_id": otherManager.ID}).AssertInvalid("team_id")
	client.ActingAs(&manager).From(path).PutJSON(path+"/sharing", map[string]any{"sharing": "team", "team_id": manager.ID}).
		AssertFlash("toast.title", "Sharing saved")

	client.ActingAs(&rep).Get("/dashboards").AssertProp("shared.0.id", id).AssertProp("shared.0.team.id", manager.ID)
	client.ActingAs(&rep).Get(path).AssertOK().AssertProp("dashboard.can_edit", false)
	client.ActingAs(&rep).PutJSON(path+"/layout", map[string]any{"widgets": []any{}}).AssertForbidden()
	client.ActingAs(&outsider).Get(path).AssertForbidden()
	client.ActingAs(&outsider).Get("/dashboards").AssertProp("shared", []any{})

	client.ActingAs(&rep).Post(path+"/copies", nil)
	copied := dashboardID(t, client, rep, "Team weekly (copy)")
	client.ActingAs(&rep).Get("/dashboards/"+itoa(copied)).AssertProp("widgets.0.metric", "tasks_completed").AssertProp("dashboard.sharing", "private")

	client.ActingAs(&admin).Post("/dashboards", url.Values{"name": {"Company"}})
	companyPath := "/dashboards/" + itoa(dashboardID(t, client, admin, "Company"))
	client.ActingAs(&admin).From(companyPath).PutJSON(companyPath+"/sharing", map[string]any{"sharing": "everyone"}).AssertFlash("toast.title", "Sharing saved")
	client.ActingAs(&outsider).Get(companyPath).AssertOK()
}

func TestOnlyTheOwnerRenamesADashboard(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	dashboard := models.Dashboard{OwnerID: owner.ID, Name: "Pipeline", Sharing: models.SharedWithEveryone}
	if err := model.Create(client.Context(), &dashboard); err != nil {
		t.Fatal(err)
	}
	path := "/dashboards/" + itoa(dashboard.ID)

	client.ActingAs(&other).Patch(path, url.Values{"name": {"Mine"}}).AssertForbidden()
	as := client.ActingAs(&owner).From("/dashboards")
	as.Patch(path, url.Values{"name": {""}}).AssertRedirectBackWithErrors("name")
	as.Patch(path, url.Values{"name": {"Sales pipeline"}}).AssertRedirect("/dashboards")
	client.AssertDatabaseHas("dashboards", db.Values{"id": dashboard.ID, "name": "Sales pipeline"})
}

func TestLeadsCountAsWorkedWhenTheirStatusChanges(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	admin := client.Create(factories.User.State(factories.Admin))
	rep := client.Create(factories.User)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	lead := client.Create(factories.Lead, func(lead *models.InboundLead) { lead.ContactID = contact.ID })
	as := client.ActingAs(&admin)
	worked := func() int {
		t.Helper()
		period, err := actions.AnalyticsPeriod(client.Context(), "7d")
		if err != nil {
			t.Fatal(err)
		}
		report, err := actions.RepReport(client.Context(), period)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range report.Reps {
			if row.ID == rep.ID {
				return row.LeadsWorked
			}
		}
		return 0
	}

	as.PatchJSON("/lead-status", map[string]any{"leads": []int64{lead.ID}, "status": "qualified"})
	if got := worked(); got != 1 {
		t.Fatalf("%d leads worked, want 1", got)
	}

	client.Travel(30 * 24 * time.Hour)
	if _, err := db.Table("leads").WhereEq("id", lead.ID).Update(client.Context(), db.Values{"updated_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}
	if got := worked(); got != 0 {
		t.Errorf("a later edit counted the lead again: %d", got)
	}
}

func TestHiddenContactsStayOutOfTotals(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	admin := client.Create(factories.User.State(factories.Admin))
	company := client.Create(factories.Company)
	now := date.Now(client.Context())
	hidden := client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.HiddenAt, contact.LastActivityAt, contact.LifecycleStage = &now, &now, models.Customer
	})
	period, err := actions.AnalyticsPeriod(client.Context(), "7d")
	if err != nil {
		t.Fatal(err)
	}
	funnel, err := actions.FunnelReport(client.Context(), period)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range funnel.Stages {
		if stage.Entered != 0 {
			t.Errorf("%d contacts entered %s", stage.Entered, stage.Stage)
		}
	}
	client.ActingAs(&admin).Get("/companies").AssertProp("companies.data.0.last_activity_at", nil)
	client.ActingAs(&admin).Get("/companies?sort=last_activity_at").AssertOK()

	if err := actions.DeleteContact(client.Context(), &hidden, &admin); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("contact_deletions", 0)
}

func TestViewersOnlyLoadTheMetricsOnADashboard(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	owner := client.Create(factories.User.State(factories.Admin))
	viewer := client.Create(factories.User)
	dashboard := models.Dashboard{OwnerID: owner.ID, Name: "Pipeline", Sharing: models.SharedWithEveryone}
	if err := model.Create(client.Context(), &dashboard); err != nil {
		t.Fatal(err)
	}
	if err := actions.AddWidget(client.Context(), &dashboard, actions.WidgetForm{Metric: "contacts_total", Visualization: "stat"}); err != nil {
		t.Fatal(err)
	}
	page := client.ActingAs(&viewer).Get("/dashboards/" + itoa(dashboard.ID)).AssertProp("metrics.0.key", "contacts_total")
	if metrics := page.Prop[[]any]("metrics"); len(metrics) != 1 {
		t.Errorf("%d metrics", len(metrics))
	}
}
