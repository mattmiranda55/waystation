package models

import (
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"
)

type CustomFieldEntity string

const (
	ContactField CustomFieldEntity = "contact"
	CompanyField CustomFieldEntity = "company"
)

type CustomFieldType string

const (
	TextField     CustomFieldType = "text"
	NumberField   CustomFieldType = "number"
	DateField     CustomFieldType = "date"
	DropdownField CustomFieldType = "dropdown"
	BooleanField  CustomFieldType = "boolean"
)

type CustomField struct {
	ID        int64              `json:"id"`
	Entity    CustomFieldEntity  `json:"entity"`
	Key       string             `json:"key"`
	Label     string             `json:"label"`
	Type      CustomFieldType    `json:"type"`
	Options   *db.JSON[[]string] `json:"options"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// Problem describes why value doesn't fit the field, or returns "" when it does.
func (f *CustomField) Problem(value any) string {
	switch f.Type {
	case NumberField:
		if _, ok := value.(float64); !ok {
			return fmt.Sprintf("The %s field must be a number.", f.Label)
		}
	case BooleanField:
		if _, ok := value.(bool); !ok {
			return fmt.Sprintf("The %s field must be true or false.", f.Label)
		}
	case DateField:
		text, ok := value.(string)
		if _, err := time.Parse(time.DateOnly, text); !ok || err != nil {
			return fmt.Sprintf("The %s field must be a date like 2026-12-31.", f.Label)
		}
	case DropdownField:
		text, ok := value.(string)
		if !ok || f.Options == nil || !slices.Contains(f.Options.V, text) {
			return fmt.Sprintf("The %s field must be one of its options.", f.Label)
		}
	default:
		if _, ok := value.(string); !ok {
			return fmt.Sprintf("The %s field must be text.", f.Label)
		}
	}

	return ""
}
