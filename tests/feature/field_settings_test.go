package feature_test

import (
	"context"
	"net/url"
	"reflect"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsCanAddCustomFields(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin).From("/settings/fields")

	as.Post("/settings/fields", url.Values{
		"entity":    {"company"},
		"label":     {"Plan tier"},
		"type":      {"dropdown"},
		"options[]": {"Starter", "Growth"},
	}).AssertRedirect("/settings/fields").AssertFlash("toast.title", "Plan tier added")

	field, err := model.Query[models.CustomField]().WhereEq("key", "plan_tier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if field.Entity != models.CompanyField || field.Type != models.DropdownField || len(field.Options.V) != 2 {
		t.Errorf("the field is %+v", field)
	}

	as.Post("/settings/fields", url.Values{"entity": {"company"}, "label": {"Plan  Tier"}, "type": {"text"}}).
		AssertInvalidMessage("label", "A company field already uses {{company.plan_tier}}.")
	as.Post("/settings/fields", url.Values{"entity": {"contact"}, "label": {"Email"}, "type": {"text"}}).
		AssertInvalidMessage("label", "{{contact.email}} is already a standard merge field. Pick another name.")
	as.Post("/settings/fields", url.Values{"entity": {"contact"}, "label": {"Size"}, "type": {"dropdown"}, "options[]": {"Big"}}).
		AssertInvalidMessage("options", "Add at least two options.")
}

func TestFieldsInUseKeepTheirTypeAndOptions(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	field := client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key = "size"
		field.Label = "Size"
		field.Type = models.DropdownField
		field.Options = new(db.NewJSON([]string{"Small", "Big"}))
	})
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CustomFields = db.NewJSON(map[string]any{"size": "Big"})
	})
	as := client.ActingAs(&admin)

	as.Get("/settings/fields").AssertProp("contactFields.0.filled_count", 1)

	path := "/settings/fields/" + itoa(field.ID)
	as.Patch(path, url.Values{"label": {"Size"}, "type": {"text"}}).
		AssertInvalidMessage("type", "The type can't change once records have a value.")
	as.Patch(path, url.Values{"label": {"Size"}, "type": {"dropdown"}, "options[]": {"Small", "Medium"}}).
		AssertInvalidMessage("options", "Some contacts still use Big. Change them before removing it.")
	as.Patch(path, url.Values{"label": {"Company size"}, "type": {"dropdown"}, "options[]": {"Small", "Big", "Huge"}}).
		AssertFlash("toast.title", "Company size saved")
}

func TestDeletingAFieldClearsItsValues(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	field := client.Create(factories.CustomField, func(field *models.CustomField) { field.Key = "seats" })
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.CustomFields = db.NewJSON(map[string]any{"seats": "12", "other": "kept"})
	})

	client.ActingAs(&admin).Delete("/settings/fields/"+itoa(field.ID)).AssertFlash("toast.title", field.Label+" deleted")

	reloaded, err := model.Find[models.Contact](client.Context(), contact.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reloaded.CustomFields.V["seats"]; ok || reloaded.CustomFields.V["other"] != "kept" {
		t.Errorf("the custom fields are %v", reloaded.CustomFields.V)
	}
}

func TestRenamingATagToAnExistingNameMergesThem(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	vip := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "VIP" })
	shouting := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "vip!" })
	both := client.Create(factories.Contact)
	only := client.Create(factories.Contact)
	attach(t, client.Context(), both.ID, vip.ID, shouting.ID)
	attach(t, client.Context(), only.ID, shouting.ID)
	as := client.ActingAs(&admin)

	as.Patch("/settings/tags/"+itoa(shouting.ID), url.Values{"name": {"Hot"}}).AssertFlash("toast.title", "Renamed to Hot")
	as.Patch("/settings/tags/"+itoa(shouting.ID), url.Values{"name": {"vip"}}).AssertFlash("toast.title", "Hot merged into VIP")

	as.Get("/settings/fields").
		AssertProp("tags.0.name", "VIP").
		AssertProp("tags.0.contact_count", 2)

	as.Delete("/settings/tags/"+itoa(vip.ID)).AssertFlash("toast.title", "VIP deleted")
	as.Get("/settings/fields").AssertProp("tags", []any{})
}

func attach(t *testing.T, ctx context.Context, contactID int64, tagIDs ...int64) {
	t.Helper()
	for _, tagID := range tagIDs {
		if err := db.Table("contact_tag").Insert(ctx, db.Values{"contact_id": contactID, "tag_id": tagID}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFieldsUsedByRulesCannotBeDeletedOrRetyped(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	field := client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "seats", "Seats", models.NumberField
	})
	segment := client.Create(factories.List, func(list *models.List) {
		list.Name, list.Kind = "Big teams", models.SegmentList
		list.Rules = new(db.NewJSON(rulesFor("custom.seats", "gt", 10)))
	})
	form := client.Create(factories.Form, func(form *models.Form) {
		form.Name = "Contact us"
		form.Fields = db.NewJSON([]models.FormField{{Key: "email", Label: "Email", Required: true}, {Key: "seats", Label: "Seats"}})
	})
	as := client.ActingAs(&admin)
	path := "/settings/fields/" + itoa(field.ID)

	as.Delete(path).AssertInvalidMessage("field", "Seats can't be deleted. The segment Big teams and the form Contact us use it. Remove it there first.")
	as.Patch(path, url.Values{"label": {"Seats"}, "type": {"text"}}).
		AssertInvalidMessage("type", "The segment Big teams and the form Contact us use it. Remove it there first.")
	as.Patch(path, url.Values{"label": {"Seat count"}, "type": {"number"}}).AssertFlash("toast.title", "Seat count saved")

	as.Delete("/lists/" + itoa(segment.ID))
	as.Delete("/forms/" + itoa(form.ID))
	as.Delete(path).AssertFlash("toast.title", "Seat count deleted")
}

func TestABrokenSegmentStillOpensAndDoesNotStopTheOthers(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	contact := client.Create(factories.Contact, func(contact *models.Contact) { contact.JobTitle = new("CTO") })
	broken := client.Create(factories.List, func(list *models.List) {
		list.Kind, list.Rules = models.SegmentList, new(db.NewJSON(rulesFor("custom.gone", "gt", 10)))
	})
	working := client.Create(factories.List, func(list *models.List) {
		list.Kind, list.Rules = models.SegmentList, new(db.NewJSON(rulesFor("job_title", "is", "CTO")))
	})

	if err := actions.RefreshSegments(client.Context()); err == nil {
		t.Error("the broken segment wasn't reported")
	}
	client.AssertDatabaseHas("list_members", db.Values{"list_id": working.ID, "contact_id": contact.ID})
	client.ActingAs(&admin).Get("/segments/"+itoa(broken.ID)+"/edit").
		AssertOK().
		AssertProp("problems", map[string]any{"groups.0.conditions.0": "Choose a field."}).
		AssertProp("preview.count", 0)
}

func TestRenamingAndMergingTagsUpdatesSavedRules(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.Context()
	trial := models.Tag{Name: "Trial"}
	vip := models.Tag{Name: "VIP"}
	for _, tag := range []*models.Tag{&trial, &vip} {
		if err := model.Create(ctx, tag); err != nil {
			t.Fatal(err)
		}
	}
	segment := client.Create(factories.List, func(list *models.List) {
		list.Kind, list.Rules = models.SegmentList, new(db.NewJSON(rulesFor("tags", "any", []string{"trial", "VIP"})))
	})
	as := client.ActingAs(&admin).From("/settings/fields")
	tags := func() any {
		t.Helper()
		fresh, err := model.Find[models.List](ctx, segment.ID)
		if err != nil {
			t.Fatal(err)
		}
		return fresh.Rules.V.Groups[0].Conditions[0].Value
	}

	as.Patch("/settings/tags/"+itoa(trial.ID), url.Values{"name": {"Evaluating"}}).AssertRedirect("/settings/fields")
	if got := tags(); !reflect.DeepEqual(got, []any{"Evaluating", "VIP"}) {
		t.Errorf("after the rename the rule has %v", got)
	}
	as.Patch("/settings/tags/"+itoa(trial.ID), url.Values{"name": {"vip"}}).AssertRedirect("/settings/fields")
	if got := tags(); !reflect.DeepEqual(got, []any{"VIP"}) {
		t.Errorf("after the merge the rule has %v", got)
	}
}

func rulesFor(field, operator string, value any) models.SegmentRules {
	return models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{{
		Match: models.MatchAll, Conditions: []models.Condition{{Field: field, Operator: operator, Value: value}},
	}}}
}
