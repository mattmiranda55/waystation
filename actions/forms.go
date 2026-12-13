package actions

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type FormFieldType string

const (
	EmailFormField    FormFieldType = "email"
	TextFormField     FormFieldType = "text"
	DropdownFormField FormFieldType = "dropdown"
	NumberFormField   FormFieldType = "number"
	DateFormField     FormFieldType = "date"
	CheckboxFormField FormFieldType = "checkbox"
)

// AvailableFormField is a contact field a form can ask for.
type AvailableFormField struct {
	Key     string        `json:"key"`
	Label   string        `json:"label"`
	Type    FormFieldType `json:"type"`
	Group   string        `json:"group"`
	Options []string      `json:"options"`
}

// AvailableFormFields is the built-in contact fields and every contact custom field.
func AvailableFormFields(ctx context.Context) ([]AvailableFormField, error) {
	fields := []AvailableFormField{
		{Key: "email", Label: "Email", Type: EmailFormField, Group: "contact", Options: []string{}},
		{Key: "first_name", Label: "First name", Type: TextFormField, Group: "contact", Options: []string{}},
		{Key: "last_name", Label: "Last name", Type: TextFormField, Group: "contact", Options: []string{}},
		{Key: "company", Label: "Company", Type: TextFormField, Group: "contact", Options: []string{}},
		{Key: "job_title", Label: "Job title", Type: TextFormField, Group: "contact", Options: []string{}},
	}

	custom, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	types := map[models.CustomFieldType]FormFieldType{
		models.TextField:     TextFormField,
		models.NumberField:   NumberFormField,
		models.DateField:     DateFormField,
		models.DropdownField: DropdownFormField,
		models.BooleanField:  CheckboxFormField,
	}
	for _, field := range custom {
		options := []string{}
		if field.Options != nil {
			options = field.Options.V
		}
		fields = append(fields, AvailableFormField{Key: field.Key, Label: field.Label, Type: types[field.Type], Group: "custom", Options: options})
	}

	return fields, nil
}

var allowedDomainPattern = regexp.MustCompile(`(?i)^(\*\.)?([a-z0-9-]+\.)+[a-z]{2,}$`)

// CheckForm rejects a form that can't take submissions as configured.
func CheckForm(ctx context.Context, form *models.Form) error {
	available, err := AvailableFormFields(ctx)
	if err != nil {
		return err
	}

	seen := map[string]bool{}
	for i, field := range form.Fields.V {
		if !slices.ContainsFunc(available, func(item AvailableFormField) bool { return item.Key == field.Key }) || seen[field.Key] {
			return invalid(fmt.Sprintf("fields.%d.label", i), "Pick a field that isn't on the form yet.")
		}
		seen[field.Key] = true
		if strings.TrimSpace(field.Label) == "" {
			return invalid(fmt.Sprintf("fields.%d.label", i), "Add a label.")
		}
		if field.Key == "email" {
			form.Fields.V[i].Required = true
		}
	}
	if !seen["email"] {
		return invalid("fields", "Keep the email field. Every submission needs one.")
	}

	if form.ListID != nil {
		static, err := model.Query[models.List]().WhereEq("id", *form.ListID).WhereEq("kind", models.StaticList).Exists(ctx)
		if err != nil {
			return err
		}
		if !static {
			return invalid("list_id", "Choose a static list.")
		}
	}
	if !slices.Contains(models.LifecycleStages, form.LifecycleStage) {
		return invalid("lifecycle_stage", "Choose a lifecycle stage.")
	}
	for i, item := range form.Subscriptions.V {
		if !slices.Contains([]models.OptInMode{models.NoOptIn, models.CheckboxOptIn, models.AutoOptIn}, item.Mode) {
			return invalid(fmt.Sprintf("subscriptions.%d.mode", i), "Choose how this form opts people in.")
		}
		if item.Mode == models.CheckboxOptIn && strings.TrimSpace(item.Label) == "" {
			return invalid(fmt.Sprintf("subscriptions.%d.label", i), "Add the text shown next to the checkbox.")
		}
	}

	switch form.AfterSubmit {
	case "message":
		if strings.TrimSpace(form.SuccessMessage) == "" {
			return invalid("success_message", "Write the message visitors see.")
		}
	case "redirect":
		target, err := url.Parse(form.RedirectURL)
		if err != nil || (target.Scheme != "https" && target.Scheme != "http") || target.Host == "" {
			return invalid("redirect_url", "Enter a full URL, like https://northwind.io/thanks.")
		}
	default:
		return invalid("after_submit", "Choose what happens after someone submits.")
	}

	for _, domain := range form.AllowedDomains.V {
		if !allowedDomainPattern.MatchString(domain) {
			return invalid("allowed_domains", "Check "+domain+".")
		}
	}

	return nil
}

// FormSubmission checks what a visitor sent against the form and turns it into a lead submission, with the
// subscription types they opted in to.
func FormSubmission(ctx context.Context, form *models.Form, values map[string]any, consents []int64) (Submission, []int64, error) {
	available, err := AvailableFormFields(ctx)
	if err != nil {
		return Submission{}, nil, err
	}
	types := map[string]AvailableFormField{}
	for _, field := range available {
		types[field.Key] = field
	}

	submission := Submission{Values: map[string]any{}, Labels: map[string]string{}}
	problems := validation.Errors{}
	for _, field := range form.Fields.V {
		definition := types[field.Key]
		submission.Keys = append(submission.Keys, field.Key)
		submission.Labels[field.Key] = field.Label

		if definition.Type == CheckboxFormField {
			checked, _ := values[field.Key].(bool)
			if field.Required && !checked {
				problems = append(problems, validation.FieldError{Field: field.Key, Messages: []string{"Check this box to continue."}})
			}
			submission.Values[field.Key] = checked
			continue
		}

		text, _ := values[field.Key].(string)
		text = strings.TrimSpace(text)
		if text == "" {
			if field.Required {
				problems = append(problems, validation.FieldError{Field: field.Key, Messages: []string{"Enter your " + strings.ToLower(field.Label) + "."}})
			}
			continue
		}
		if problem := formValueProblem(definition, text); problem != "" {
			problems = append(problems, validation.FieldError{Field: field.Key, Messages: []string{problem}})
			continue
		}
		submission.Values[field.Key] = text
	}
	if len(problems) > 0 {
		return Submission{}, nil, &web.InputError{Fields: problems}
	}

	optIns := []int64{}
	for _, item := range form.Subscriptions.V {
		switch item.Mode {
		case models.AutoOptIn:
			optIns = append(optIns, item.SubscriptionTypeID)
		case models.CheckboxOptIn:
			agreed := slices.Contains(consents, item.SubscriptionTypeID)
			key := "subscription_" + strconv.FormatInt(item.SubscriptionTypeID, 10)
			submission.Keys = append(submission.Keys, key)
			submission.Labels[key] = item.Label
			submission.Values[key] = agreed
			if agreed {
				optIns = append(optIns, item.SubscriptionTypeID)
			}
		}
	}

	return submission, optIns, nil
}

func formValueProblem(field AvailableFormField, text string) string {
	switch field.Type {
	case EmailFormField:
		if !validEmail(models.NormalizeEmail(text)) {
			return "Enter a full email address, like name@company.com."
		}
	case NumberFormField:
		if _, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64); err != nil {
			return "Enter a number."
		}
	case DateFormField:
		if _, err := time.Parse(time.DateOnly, text); err != nil {
			return "Enter a date like 2026-12-31."
		}
	case DropdownFormField:
		if !slices.Contains(field.Options, text) {
			return "Choose one of the options."
		}
	}
	if len([]rune(text)) > 1000 {
		return "Keep this under 1,000 characters."
	}

	return ""
}

// FrameAncestors is the Content-Security-Policy that lets the form's allowed domains embed it, or any site
// when it has none.
func FrameAncestors(form *models.Form) string {
	if len(form.AllowedDomains.V) == 0 {
		return "frame-ancestors *"
	}

	sources := []string{"'self'"}
	for _, domain := range form.AllowedDomains.V {
		sources = append(sources, "https://"+domain)
	}

	return "frame-ancestors " + strings.Join(sources, " ")
}
