package feature_test

import (
	"context"
	"net/url"
	"slices"
	"testing"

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
	user := client.Create(factories.User)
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
	user := client.Create(factories.User)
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

func TestMembersOnlyChangeTheirOwnLists(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	theirs := client.Create(factories.List, func(list *models.List) { list.OwnerID = member.ID })
	other := client.Create(factories.List)
	contact := client.Create(factories.Contact)
	as := client.ActingAs(&member)

	as.Post("/lists/"+itoa(other.ID)+"/members", url.Values{"contacts[]": {itoa(contact.ID)}}).AssertForbidden()
	as.Get("/contacts").AssertProp("lists", []any{map[string]any{"id": float64(theirs.ID), "name": theirs.Name}})

	manager := client.Create(factories.User.State(factories.Manager))
	client.ActingAs(&manager).Post("/lists/"+itoa(other.ID)+"/members", url.Values{"contacts[]": {itoa(contact.ID)}}).
		AssertFlash("toast.title", "Added 1 contact to "+other.Name)
}

func TestSegmentsKeepTheirMembersInLineWithTheirRules(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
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
	user := client.Create(factories.User)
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
	as.PatchJSON("/segments/"+itoa(segment.ID), map[string]any{"name": "Theirs", "match": "all", "groups": []any{}}).
		AssertForbidden()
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
