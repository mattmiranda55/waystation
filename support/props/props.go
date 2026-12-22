// Package props builds the small shapes several Inertia pages share.
package props

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/model"

	"app/models"
)

type Ref struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ExportColumn struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Default *bool  `json:"default,omitzero"`
}

func UserRef(user *models.User) *Ref {
	if user == nil {
		return nil
	}

	return &Ref{ID: user.ID, Name: user.Name}
}

func CompanyRef(company *models.Company) *Ref {
	if company == nil {
		return nil
	}

	return &Ref{ID: company.ID, Name: company.Name}
}

// Owners lists the users who can own records: everyone who isn't deactivated.
func Owners(ctx context.Context) ([]Ref, error) {
	users, err := model.Query[models.User]().WhereEq("status", models.Active).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	refs := make([]Ref, len(users))
	for i, user := range users {
		refs[i] = Ref{ID: user.ID, Name: user.Name}
	}

	return refs, nil
}

// Companies lists every company, alphabetically.
func Companies(ctx context.Context) ([]Ref, error) {
	companies, err := model.Query[models.Company]().OrderBy("normalized_name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	refs := make([]Ref, len(companies))
	for i, company := range companies {
		refs[i] = *CompanyRef(&company)
	}

	return refs, nil
}

// CustomValues maps the label of each custom field that has a value to that value, ready to show.
func CustomValues(ctx context.Context, entity models.CustomFieldEntity, values map[string]any) (map[string]string, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", entity).Get(ctx)
	if err != nil {
		return nil, err
	}

	shown := map[string]string{}
	for _, field := range fields {
		value, ok := values[field.Key]
		if !ok {
			continue
		}

		switch value := value.(type) {
		case bool:
			shown[field.Label] = map[bool]string{true: "Yes", false: "No"}[value]
		case float64:
			shown[field.Label] = strconv.FormatFloat(value, 'f', -1, 64)
		default:
			shown[field.Label] = fmt.Sprint(value)
		}
	}

	return shown, nil
}

type CustomInput struct {
	Key     string                 `json:"key"`
	Label   string                 `json:"label"`
	Type    models.CustomFieldType `json:"type"`
	Options []string               `json:"options"`
	Value   any                    `json:"value"`
}

// CustomInputs lists every custom field of the entity with its raw value, for an edit form.
func CustomInputs(ctx context.Context, entity models.CustomFieldEntity, values map[string]any) ([]CustomInput, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", entity).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}

	inputs := make([]CustomInput, len(fields))
	for i, field := range fields {
		inputs[i] = CustomInput{Key: field.Key, Label: field.Label, Type: field.Type, Options: []string{}, Value: values[field.Key]}
		if field.Options != nil {
			inputs[i].Options = field.Options.V
		}
	}

	return inputs, nil
}

// ExportColumns appends the entity's custom fields to its standard columns.
func ExportColumns(ctx context.Context, entity models.CustomFieldEntity, standard []ExportColumn) ([]ExportColumn, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", entity).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}

	columns := slices.Clone(standard)
	for _, field := range fields {
		columns = append(columns, ExportColumn{Key: field.Key, Label: field.Label})
	}

	return columns, nil
}

// TagNames lists every tag, alphabetically.
func TagNames(ctx context.Context) ([]string, error) {
	return model.Query[models.Tag]().OrderBy("name").Pluck[string](ctx, "name")
}

func StageCounts(counts map[models.LifecycleStage]int) []StageCount {
	rows := []StageCount{}
	for _, stage := range models.LifecycleStages {
		if counts[stage] > 0 {
			rows = append(rows, StageCount{Stage: stage, Count: counts[stage]})
		}
	}

	return rows
}

type StageCount struct {
	Stage models.LifecycleStage `json:"stage"`
	Count int                   `json:"count"`
}
