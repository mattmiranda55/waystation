package feature_test

import (
	"context"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleCreateStaticListsAndAddContactsByEmail(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	known := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email = "dana@contoso.com"
		contact.NormalizedEmail = contact.Email
	})
	as := client.ActingAs(&user)

	res := as.Post("/lists", url.Values{"name": {"Webinar"}}).AssertFlash("toast.title", "Created Webinar")
	list, err := model.Query[models.List]().WhereEq("name", "Webinar").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect("/lists/" + itoa(list.ID))
	path := "/lists/" + itoa(list.ID) + "/members"

	as.From("/lists/"+itoa(list.ID)).Post(path, url.Values{"emails[]": {"Dana@Contoso.com", "new@example.com"}}).
		AssertFlash("toast.title", "Added 2 contacts to Webinar")
	as.Post(path, url.Values{"emails[]": {"dana@contoso.com"}}).
		AssertFlash("toast.title", "Those contacts are already on Webinar")
	as.Post(path, url.Values{"emails[]": {"not an email"}}).
		AssertInvalidMessage("emails.0", "Line 1 isn't a valid email address.")
	as.Post(path, nil).AssertInvalidMessage("emails", "Enter at least one email address.")

	created, err := model.Query[models.Contact]().WhereEq("email", "new@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *created.OwnerID != user.ID || *created.Source != "Added to Webinar" {
		t.Errorf("the new contact is %+v", created)
	}

	as.Get("/lists/"+itoa(list.ID)).
		AssertProp("list.member_count", 2).
		AssertProp("stats.joined_30d", 2).
		AssertProp("members.total", 2).
		AssertProp("history.0.via", actions.ViaHand).
		AssertProp("history.0.user.name", user.Name)
	as.Get("/contacts/"+itoa(known.ID)).AssertProp("memberships.0.name", "Webinar")
}

func TestRemovingContactsFromAListKeepsTheHistory(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	list := client.Create(factories.List, func(list *models.List) { list.OwnerID = user.ID })
	contacts := client.CreateMany(3, factories.Contact.State(factories.ContactOwnedBy(user)))
	ids := []int64{contacts[0].ID, contacts[1].ID, contacts[2].ID}
	if _, err := actions.AddToList(client.Context(), &list, ids, &user); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&user)

	as.DeleteJSON("/lists/"+itoa(list.ID)+"/members", map[string]any{"contacts": ids[:2]}).AssertRedirect("/")

	as.Get("/lists/"+itoa(list.ID)).
		AssertProp("list.member_count", 1).
		AssertProp("stats.joined_30d", 3).
		AssertProp("stats.left_30d", 2).
		AssertProp("history.0.action", "left").
		AssertProp("history.0.via", actions.ViaHandRemoval)

	as.From("/contacts/" + itoa(ids[2])).Delete("/contacts/" + itoa(ids[2])).AssertRedirect("/contacts")

	event, err := model.Query[models.ListEvent]().WhereEq("via", actions.ViaContactDelete).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.ContactID != nil || event.ContactEmail != contacts[2].Email {
		t.Errorf("the event is %+v", event)
	}
}

func TestMembersViewListsButDontChangeThem(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	theirs := client.Create(factories.List, func(list *models.List) { list.OwnerID = member.ID })
	contact := client.Create(factories.Contact)
	as := client.ActingAs(&member)

	as.Get("/lists/" + itoa(theirs.ID)).AssertOK()
	as.Post("/lists/"+itoa(theirs.ID)+"/members", url.Values{"contacts[]": {itoa(contact.ID)}}).AssertForbidden()
	as.Post("/lists", url.Values{"name": {"Mine"}}).AssertForbidden()
	as.Get("/segments/create").AssertForbidden()
	as.Post("/broadcasts", nil).AssertForbidden()
	as.Get("/templates/create").AssertForbidden()
	as.Post("/suppressions", url.Values{"emails[]": {"a@example.com"}, "reason": {"manual"}}).AssertForbidden()
	as.Get("/contacts").AssertProp("lists", []any{})

	marketer := client.Create(factories.User.State(factories.Marketing))
	client.ActingAs(&marketer).Post("/lists/"+itoa(theirs.ID)+"/members", url.Values{"contacts[]": {itoa(contact.ID)}}).
		AssertFlash("toast.title", "Added 1 contact to "+theirs.Name)
}

func TestSegmentsKeepTheirMembersInLineWithTheirRules(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	partner := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "Partner" })
	customer := client.Create(factories.Contact, func(contact *models.Contact) { contact.LifecycleStage = models.Customer })
	tagged := client.Create(factories.Contact, func(contact *models.Contact) { contact.LifecycleStage = models.Lead })
	client.Create(factories.Contact, func(contact *models.Contact) { contact.LifecycleStage = models.Lead })
	attach(t, client.Context(), tagged.ID, partner.ID)
	as := client.ActingAs(&user)

	rules := map[string]any{
		"name":  "Customers and partners",
		"match": "any",
		"groups": []any{
			map[string]any{"match": "all", "conditions": []any{
				map[string]any{"field": "lifecycle_stage", "operator": "in", "value": []string{"customer"}},
			}},
			map[string]any{"match": "all", "conditions": []any{
				map[string]any{"field": "tags", "operator": "any", "value": []string{"partner"}},
			}},
		},
	}

	as.PostJSON("/segment-preview", rules).AssertOK().AssertJSONPath("count", 2).AssertJSONPath("total_contacts", 3)

	as.PostJSON("/segments", rules).AssertRedirectContains("/segments/").AssertFlash("toast.title", "Saved Customers and partners")
	segment, err := model.Query[models.List]().WhereEq("kind", models.SegmentList).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertMembers(t, client.Context(), segment.ID, customer.ID, tagged.ID)

	if err := model.Update(client.Context(), &customer, db.Values{"lifecycle_stage": models.Lead}); err != nil {
		t.Fatal(err)
	}
	if err := actions.RefreshSegments(client.Context()); err != nil {
		t.Fatal(err)
	}
	assertMembers(t, client.Context(), segment.ID, tagged.ID)

	as.Get("/segments/"+itoa(segment.ID)+"/edit").
		AssertProp("preview.count", 1).
		AssertProp("preview.saved_count", 1).
		AssertProp("segment.groups.1.conditions.0.field", "tags")
	as.Get("/lists").AssertProp("lists.0.member_count", 1).AssertProp("lists.0.change_30d", 1)
}

func TestSegmentsNeedCompleteConditions(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)

	as.PostJSON("/segments", map[string]any{
		"name":  "Empty values",
		"match": "all",
		"groups": []any{map[string]any{"match": "all", "conditions": []any{
			map[string]any{"field": "lifecycle_stage", "operator": "in", "value": []string{}},
			map[string]any{"field": "email", "operator": "contains", "value": ""},
			map[string]any{"field": "created_at", "operator": "within", "value": 0},
		}}},
	}).
		AssertInvalidMessage("groups.0.conditions.0", "Choose at least one value.").
		AssertInvalidMessage("groups.0.conditions.1", "Enter a value.").
		AssertInvalidMessage("groups.0.conditions.2", "Enter a number of days, 1 or more.")

	segment := client.Create(factories.List, func(list *models.List) {
		list.Kind = models.SegmentList
		list.Rules = new(db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{}}))
	})
	member := client.Create(factories.User)
	client.ActingAs(&member).PatchJSON("/segments/"+itoa(segment.ID), map[string]any{"name": "Theirs", "match": "all", "groups": []any{}}).
		AssertForbidden()
}

func TestSegmentsFilterOnEmailActivity(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	ctx := client.Context()

	contacts := client.CreateMany(6, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts[:5])
	drip := models.DripCampaign{Name: "Welcome", Status: models.DripDraft, StartType: models.AfterJoining}
	if err := model.Create(ctx, &drip); err != nil {
		t.Fatal(err)
	}
	email := models.DripEmail{DripCampaignID: drip.ID, DelayAmount: 1, DelayUnit: models.Days, DelayMinutes: 1440, Subject: "Hello"}
	if err := model.Create(ctx, &email); err != nil {
		t.Fatal(err)
	}

	now := date.Now(ctx)
	// In order: opened last week, clicked 60 days ago, opened by a mail app, never opened, bounced. The sixth was never sent anything.
	for i, values := range []db.Values{
		{"opened_at": now.AddDate(0, 0, -7)},
		{"opened_at": now.AddDate(0, 0, -60), "clicked_at": now.AddDate(0, 0, -60)},
		{"opened_at": now, "machine_open": true},
		{},
		{"status": string(models.RecipientBounced)},
	} {
		sent := db.Values{"status": string(models.RecipientDelivered), "sent_at": now.AddDate(0, 0, -61)}
		for column, value := range values {
			sent[column] = value
		}
		if err := model.Update(ctx, &recipients[i], sent); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Create(ctx, &models.Suppression{Email: contacts[5].NormalizedEmail, Reason: models.HardBounce, SourceType: models.ImportSource, SourceName: "Import", SuppressedAt: now}); err != nil {
		t.Fatal(err)
	}

	sent := []string{itoa(broadcast.ID)}
	for _, test := range []struct {
		field, operator string
		value           any
		want            []int
	}{
		{"broadcast", "opened", sent, []int{0, 1}},
		{"broadcast", "clicked", sent, []int{1}},
		{"broadcast", "not_opened", sent, []int{2, 3}},
		{"broadcast", "opened", []string{}, []int{}},
		{"drip_email", "opened", []string{itoa(email.ID)}, []int{}},
		{"last_opened_at", "within", 30, []int{0}},
		{"last_opened_at", "not_within", 30, []int{1, 2, 3, 4, 5}},
		{"last_clicked_at", "within", 90, []int{1}},
		{"never_opened", "true", nil, []int{2, 3}},
		{"never_opened", "false", nil, []int{0, 1, 4, 5}},
		{"bounced", "true", nil, []int{4, 5}},
		{"bounced", "false", nil, []int{0, 1, 2, 3}},
	} {
		names := make([]string, len(test.want))
		for i, index := range test.want {
			names[i] = contacts[index].Email
		}
		slices.Sort(names)
		body := as.PostJSON("/segment-preview", map[string]any{"match": "all", "groups": []any{map[string]any{
			"match": "all", "conditions": []any{map[string]any{"field": test.field, "operator": test.operator, "value": test.value}},
		}}}).AssertOK().JSON[actions.SegmentPreview]()
		got := []string{}
		for _, contact := range body.Sample {
			got = append(got, contact.Email)
		}
		slices.Sort(got)
		if !slices.Equal(got, names) {
			t.Errorf("%s %s %v matches %v, want %v", test.field, test.operator, test.value, got, names)
		}
	}
}

func TestSegmentsShowTheirBroadcastsAndCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	broadcast := readyBroadcast(t, client, client.CreateMany(1, factories.Contact))
	ctx := client.Context()
	segment := client.Create(factories.List, func(list *models.List) {
		list.Kind, list.OwnerID = models.SegmentList, user.ID
		list.Rules = new(db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{}}))
	})
	as := client.ActingAs(&user)
	path := "/segments/" + itoa(segment.ID) + "/edit"

	as.Get(path).AssertProp("segment.used_by", []any{})
	if err := model.Update(ctx, &broadcast, db.Values{"list_id": segment.ID, "status": string(models.BroadcastScheduled)}); err != nil {
		t.Fatal(err)
	}
	as.Get(path).AssertProp("segment.used_by.0.name", broadcast.Name)
	as.From(path).Delete("/lists/"+itoa(segment.ID)).AssertRedirect(path).AssertFlash("toast.title", segment.Name+" wasn't deleted")

	if err := model.Update(ctx, &broadcast, db.Values{"status": string(models.BroadcastDraft)}); err != nil {
		t.Fatal(err)
	}
	as.Delete("/lists/"+itoa(segment.ID)).AssertRedirect("/lists").AssertFlash("toast.title", segment.Name+" deleted")
	client.AssertModelMissing(&segment)
}

func assertMembers(t *testing.T, ctx context.Context, listID int64, want ...int64) {
	t.Helper()
	got, err := db.Table("list_members").WhereEq("list_id", listID).OrderBy("contact_id").Pluck[int64](ctx, "contact_id")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("members are %v, want %v", got, want)
	}
}

func TestMarketingRenamesAndDeletesLists(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	marketer := client.Create(factories.User.State(factories.Marketing))
	member := client.Create(factories.User)
	theirs := client.Create(factories.List, func(list *models.List) { list.Name, list.OwnerID = "Trade show", member.ID })
	other := client.Create(factories.List)
	as := client.ActingAs(&marketer).From("/lists/" + itoa(theirs.ID))

	as.PutJSON("/lists/"+itoa(theirs.ID), map[string]any{"name": ""}).AssertInvalidMessage("name", "Enter a name for the list.")
	as.PutJSON("/lists/"+itoa(theirs.ID), map[string]any{"name": " Trade show 2026 ", "description": "Met at the booth"}).AssertFlash("toast.title", "List saved")
	client.ActingAs(&member).PutJSON("/lists/"+itoa(other.ID), map[string]any{"name": "Mine now"}).AssertForbidden()
	client.ActingAs(&member).Delete("/lists/" + itoa(theirs.ID)).AssertForbidden()

	renamed, err := model.Find[models.List](client.Context(), theirs.ID)
	if err != nil || renamed.Name != "Trade show 2026" || renamed.Description == nil || *renamed.Description != "Met at the booth" {
		t.Errorf("the list is %+v: %v", renamed, err)
	}

	as.Delete("/lists/"+itoa(theirs.ID)).AssertRedirect("/lists").AssertFlash("toast.title", "Trade show 2026 deleted")
	if exists, _ := model.Query[models.List]().WhereEq("id", theirs.ID).Exists(client.Context()); exists {
		t.Error("the list wasn't deleted")
	}
}

func TestListsScheduledBroadcastsSendToCantBeDeleted(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	broadcast := readyBroadcast(t, client, nil)
	as := client.ActingAs(&admin).From("/lists/" + itoa(*broadcast.ListID))

	as.Get("/lists/"+itoa(*broadcast.ListID)).AssertProp("list.used_by.0.name", "December news")

	if err := model.Update(client.Context(), &broadcast, db.Values{"status": string(models.BroadcastScheduled)}); err != nil {
		t.Fatal(err)
	}
	as.Delete("/lists/"+itoa(*broadcast.ListID)).
		AssertFlash("toast.description", "December news is scheduled to send to it. Change that broadcast's audience first.")

	if err := model.Update(client.Context(), &broadcast, db.Values{"status": string(models.BroadcastSent)}); err != nil {
		t.Fatal(err)
	}
	as.Delete("/lists/" + itoa(*broadcast.ListID)).AssertRedirect("/lists")
	sent, err := model.Find[models.Broadcast](client.Context(), broadcast.ID)
	if err != nil || sent.ListID != nil {
		t.Errorf("the sent broadcast still points at list %v: %v", sent.ListID, err)
	}
}
