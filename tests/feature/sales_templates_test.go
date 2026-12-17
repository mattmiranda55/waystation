package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRepsDraftPublishAndShareSalesTemplates(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	ctx := client.Context()
	manager := client.Create(factories.User.State(factories.Manager))
	rep := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	other := client.Create(factories.User)
	otherManager := client.Create(factories.User.State(factories.Manager))
	tag := client.Create(factories.Tag)
	as := client.ActingAs(&rep)

	as.PostJSON("/sales-templates", map[string]any{"shared": true}).AssertForbidden()
	as.Post("/sales-templates", nil).AssertRedirectContains("/edit")
	template, err := model.Query[models.SalesTemplate]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if template.OwnerID != rep.ID || template.Shared {
		t.Fatalf("the new template is %+v", template)
	}
	page := "/sales-templates/" + itoa(template.ID)
	client.ActingAs(&other).Get(page).AssertForbidden()
	client.ActingAs(&manager).Get(page + "/edit").AssertForbidden()

	as.From(page+"/edit").PatchJSON(page, map[string]any{
		"name": "Healthcare intro", "subject": "Hi {{contact.first_name}}", "body": "We help clinics.",
		"tag_ids": []int64{tag.ID},
		"rules": map[string]any{"match": "all", "groups": []map[string]any{
			{"match": "all", "conditions": []map[string]any{{"field": "job_title", "operator": "contains", "value": "nurse"}}},
		}},
	}).AssertFlash("toast.title", "Draft saved")
	as.Get(page+"/edit").AssertProp("draft.name", "Healthcare intro").AssertProp("draft.tag_ids", []any{float64(tag.ID)}).
		AssertProp("draft.rules.groups.0.conditions.0.field", "job_title").AssertProp("versions", []any{})

	as.From(page+"/edit").Post(page+"/share", nil).AssertInvalidMessage("template", "Publish the template before sharing it.")
	as.From(page+"/edit").Post(page+"/publication", nil).AssertFlash("toast.title", "Published version 1")
	as.From(page+"/edit").Post(page+"/publication", nil).AssertInvalidMessage("subject", "Nothing changed since version 1.")

	as.From(page+"/edit").PatchJSON(page, map[string]any{"name": "Healthcare intro", "subject": "Quick idea", "body": "We help clinics.", "tag_ids": []int64{tag.ID}})
	as.From(page+"/edit").Post(page+"/publication", nil).AssertFlash("toast.title", "Published version 2")
	client.AssertDatabaseCount("sales_template_versions", 2)

	as.From(page+"/edit").PatchJSON(page, map[string]any{"name": "Healthcare intro", "subject": "Unpublished words", "body": "Draft.", "tag_ids": []int64{tag.ID}})
	as.From(page+"/edit").Post(page+"/share", nil).AssertFlash("toast.title", "Shared Healthcare intro to the bank")

	client.ActingAs(&other).Get(page).AssertInertia("SalesTemplates/Show").AssertProp("versions.0.subject", "Quick idea")
	client.ActingAs(&other).Get(page + "/edit").AssertForbidden()
	client.ActingAs(&other).Get("/sales-templates").AssertProp("templates.0.subject", "Quick idea").
		AssertProp("templates.0.can_edit", false)
	client.ActingAs(&otherManager).Get(page + "/edit").AssertForbidden()
	client.ActingAs(&manager).Get(page + "/edit").AssertOK()
	as.Get("/sales-templates?view=mine").AssertProp("templates.0.unpublished", true)

	client.ActingAs(&other).Post(page+"/copy", nil).AssertRedirectContains("/edit")
	copied, err := model.Query[models.SalesTemplate]().WhereEq("owner_id", other.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if copied.Shared || copied.DraftSubject != "Quick idea" || copied.Name != "Copy of Healthcare intro" || *copied.CopiedFromID != template.ID {
		t.Errorf("the copy is %+v", copied)
	}
	client.AssertDatabaseHas("sales_template_tag", map[string]any{"sales_template_id": copied.ID, "tag_id": tag.ID})

	as.From("/sales-templates").Delete(page).AssertInvalidMessage("template", "Templates in the bank can't be deleted.")
	client.ActingAs(&other).Delete("/sales-templates/" + itoa(copied.ID)).AssertRedirect("/sales-templates?view=mine")
	client.AssertDatabaseCount("sales_templates", 1)

	client.ActingAs(&manager).PostJSON("/sales-templates", map[string]any{"shared": true}).AssertRedirectContains("/edit")
	client.AssertDatabaseHas("sales_templates", map[string]any{"owner_id": manager.ID, "shared": true})
	as.Get("/sales-templates").AssertProp("counts.bank", float64(1))
}

func TestSalesTemplatesAreRecommendedForAContact(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	ctx := client.Context()
	rep := client.Create(factories.User)
	healthcare := client.Create(factories.Tag)
	contact := client.Create(factories.Contact.Attach("tags", healthcare), func(contact *models.Contact) {
		contact.JobTitle = new("Head nurse")
	})

	rules := models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{
		{Match: models.MatchAll, Conditions: []models.Condition{{Field: "job_title", Operator: "contains", Value: "nurse"}}},
	}}
	templates := []struct {
		name  string
		tags  []int64
		rules *models.SegmentRules
	}{
		{name: "A generic intro"},
		{name: "B nurse intro", rules: &rules},
		{name: "C clinic intro", tags: []int64{healthcare.ID}, rules: &rules},
	}
	for _, spec := range templates {
		template := models.SalesTemplate{OwnerID: rep.ID, Name: spec.name, DraftSubject: "Hi", DraftBody: "Hello."}
		if spec.rules != nil {
			template.Rules = new(db.NewJSON(*spec.rules))
		}
		if err := model.Create(ctx, &template); err != nil {
			t.Fatal(err)
		}
		if len(spec.tags) > 0 {
			if err := model.Attach(ctx, &template, "tags", spec.tags...); err != nil {
				t.Fatal(err)
			}
		}
	}

	client.ActingAs(&rep).Get("/sales-templates?view=mine&contact="+itoa(contact.ID)).
		AssertProp("templates.0.name", "C clinic intro").
		AssertProp("templates.0.match.tags", []any{healthcare.Name}).
		AssertProp("templates.0.match.rules", true).
		AssertProp("templates.1.name", "B nurse intro").
		AssertProp("templates.2.name", "A generic intro").
		AssertProp("templates.2.match", nil)
}
