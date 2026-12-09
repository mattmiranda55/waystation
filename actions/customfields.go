package actions

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// MergeCustomFields applies input over current. A null value clears the field.
func MergeCustomFields(ctx context.Context, entity models.CustomFieldEntity, current, input map[string]any) (map[string]any, validation.Errors, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", entity).Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("loading %s custom fields: %w", entity, err)
	}

	byKey := make(map[string]models.CustomField, len(fields))
	for _, field := range fields {
		byKey[field.Key] = field
	}

	merged := maps.Clone(current)
	if merged == nil {
		merged = map[string]any{}
	}

	var invalid validation.Errors
	for _, key := range slices.Sorted(maps.Keys(input)) {
		value := input[key]
		path := "custom_fields." + key

		field, ok := byKey[key]
		if !ok {
			invalid.Add(path, fmt.Sprintf("There's no %s custom field with the key %s.", entity, key))
			continue
		}

		if value == nil {
			delete(merged, key)
			continue
		}

		if problem := field.Problem(value); problem != "" {
			invalid.Add(path, problem)
			continue
		}

		merged[key] = value
	}

	return merged, invalid, nil
}

func mergeCustomFields(ctx context.Context, entity models.CustomFieldEntity, current, input map[string]any) (map[string]any, error) {
	merged, problems, err := MergeCustomFields(ctx, entity, current, input)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		return nil, &web.InputError{Fields: problems}
	}

	return merged, nil
}
