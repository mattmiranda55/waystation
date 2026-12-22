// Package fields lists, adds, edits and deletes custom fields, and shows the tag list beside them.
package fields

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

var tables = map[models.CustomFieldEntity]string{models.ContactField: "contacts", models.CompanyField: "companies"}

// Merge fields for these keys already come from the standard columns.
var reserved = map[models.CustomFieldEntity][]string{
	models.ContactField: {"id", "name", "email", "job_title", "company", "reports_to", "owner", "lifecycle_stage", "source", "tags"},
	models.CompanyField: {"id", "name", "domain", "owner"},
}

func Index(r *web.Request) *web.Response {
	fields, err := model.Query[models.CustomField]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	groups := map[models.CustomFieldEntity][]map[string]any{models.ContactField: {}, models.CompanyField: {}}
	for _, field := range fields {
		filled, err := filledCount(r, &field)
		if err != nil {
			return web.Fail(err)
		}

		options := []string{}
		if field.Options != nil {
			options = field.Options.V
		}

		groups[field.Entity] = append(groups[field.Entity], map[string]any{
			"id":           field.ID,
			"label":        field.Label,
			"key":          field.Key,
			"type":         field.Type,
			"options":      options,
			"filled_count": filled,
		})
	}

	tags, err := model.Query[models.Tag]().WithCountQuery("contacts", models.VisibleContacts).OrderBy("normalized_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tagRows := make([]map[string]any, len(tags))
	for i, tag := range tags {
		tagRows[i] = map[string]any{"id": tag.ID, "name": tag.Name, "contact_count": *tag.ContactsCount}
	}

	return inertia.Render("Settings/Fields", inertia.Props{
		"contactFields": groups[models.ContactField],
		"companyFields": groups[models.CompanyField],
		"tags":          tagRows,
	})
}

type NewField struct {
	Entity  models.CustomFieldEntity `json:"entity"`
	Label   string                   `json:"label"`
	Type    models.CustomFieldType   `json:"type"`
	Options []string                 `json:"options"`
}

func (f *NewField) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Entity, rule.Required, rule.In(models.ContactField, models.CompanyField)),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(models.TextField, models.NumberField, models.DateField, models.DropdownField, models.BooleanField)),
		rule.Field(&f.Options, rule.Max(200), rule.Each(rule.Required, rule.Max(100), rule.Distinct)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewField]()
	if err != nil {
		return web.Fail(err)
	}

	key := keyFor(form.Label)
	if key == "" {
		return web.Invalid("label", "Use at least one letter or number in the name.")
	}
	if slices.Contains(reserved[form.Entity], key) {
		return web.Invalid("label", fmt.Sprintf("{{%s.%s}} is already a standard merge field. Pick another name.", form.Entity, key))
	}
	taken, err := model.Query[models.CustomField]().WhereEq("entity", form.Entity).WhereEq("key", key).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("label", fmt.Sprintf("A %s field already uses {{%s.%s}}.", form.Entity, form.Entity, key))
	}

	options, problem := optionsFor(form.Type, form.Options)
	if problem != "" {
		return web.Invalid("options", problem)
	}

	field := models.CustomField{Entity: form.Entity, Key: key, Label: strings.TrimSpace(form.Label), Type: form.Type, Options: options}
	if err := model.Create(r, &field); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": field.Label + " added", "color": "success"})

	return web.Back()
}

type Changes struct {
	Label   string                 `json:"label"`
	Type    models.CustomFieldType `json:"type"`
	Options []string               `json:"options"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(models.TextField, models.NumberField, models.DateField, models.DropdownField, models.BooleanField)),
		rule.Field(&f.Options, rule.Max(200), rule.Each(rule.Required, rule.Max(100), rule.Distinct)),
	)
}

func Update(r *web.Request) *web.Response {
	field, err := model.FromRoute[models.CustomField](r, "field")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Type != field.Type {
		filled, err := filledCount(r, &field)
		if err != nil {
			return web.Fail(err)
		}
		if filled > 0 {
			return web.Invalid("type", "The type can't change once records have a value.")
		}
		if problem, err := inUse(r, &field); err != nil {
			return web.Fail(err)
		} else if problem != "" {
			return web.Invalid("type", problem)
		}
	}

	options, problem := optionsFor(form.Type, form.Options)
	if problem != "" {
		return web.Invalid("options", problem)
	}
	if field.Type == models.DropdownField && form.Type == models.DropdownField {
		for _, removed := range field.Options.V {
			if slices.Contains(options.V, removed) {
				continue
			}
			used, err := db.Table(tables[field.Entity]).WhereEq("custom_fields->"+field.Key, removed).Exists(r)
			if err != nil {
				return web.Fail(err)
			}
			if used {
				return web.Invalid("options", fmt.Sprintf("Some %s still use %s. Change them before removing it.", tables[field.Entity], removed))
			}
		}
	}

	err = model.Update(r, &field, db.Values{"label": strings.TrimSpace(form.Label), "type": form.Type, "options": options})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": field.Label + " saved", "color": "success"})

	return web.Back()
}

// Destroy deletes the field and removes its value from every record.
func Destroy(r *web.Request) *web.Response {
	field, err := model.FromRoute[models.CustomField](r, "field")
	if err != nil {
		return web.Fail(err)
	}

	if problem, err := inUse(r, &field); err != nil {
		return web.Fail(err)
	} else if problem != "" {
		return web.Invalid("field", field.Label+" can't be deleted. "+problem)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		type record struct {
			ID           int64                   `db:"id"`
			CustomFields db.JSON[map[string]any] `db:"custom_fields"`
		}
		filled := db.Table(tables[field.Entity]).Select("id", "custom_fields").WhereJSONContainsKey("custom_fields->" + field.Key)
		for records, err := range filled.ChunkByID[record](tx, 500, "id") {
			if err != nil {
				return err
			}
			for _, record := range records {
				delete(record.CustomFields.V, field.Key)
				if _, err := db.Table(tables[field.Entity]).WhereEq("id", record.ID).Update(tx, db.Values{"custom_fields": record.CustomFields}); err != nil {
					return err
				}
			}
		}

		return model.Delete(tx, &field)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": field.Label + " deleted", "color": "success"})

	return web.Back()
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

func keyFor(label string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(label), "_"), "_")
}

func optionsFor(fieldType models.CustomFieldType, options []string) (*db.JSON[[]string], string) {
	if fieldType != models.DropdownField {
		return nil, ""
	}

	trimmed := []string{}
	for _, option := range options {
		trimmed = append(trimmed, strings.TrimSpace(option))
	}
	if len(trimmed) < 2 {
		return nil, "Add at least two options."
	}

	return new(db.NewJSON(trimmed)), ""
}

func inUse(ctx context.Context, field *models.CustomField) (string, error) {
	uses, err := actions.ContactFieldUses(ctx, field)
	if err != nil || len(uses) == 0 {
		return "", err
	}

	return actions.InUse(uses), nil
}

func filledCount(ctx context.Context, field *models.CustomField) (int, error) {
	return db.Table(tables[field.Entity]).WhereNotNull("custom_fields->" + field.Key).Count(ctx)
}
