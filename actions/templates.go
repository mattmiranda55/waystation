package actions

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/order"
)

type MergeField struct {
	Group  string `json:"group"`
	Key    string `json:"key"`
	Label  string `json:"label"`
	Sample string `json:"sample"`
}

// mergeTag matches {{contact.first_name}}, or {{contact.first_name|there}} with the text to use when the value is empty.
var mergeTag = regexp.MustCompile(`\{\{\s*([a-z0-9_.]+)\s*(?:\|([^{}]*))?\}\}`)

// MergeFields lists every merge field a template may use. Samples come from a recently active contact.
func MergeFields(ctx context.Context) ([]MergeField, error) {
	contact, err := order.NullsLast(model.Query[models.Contact]().WhereNull("hidden_at").With("company").WhereNotNull("company_id"), "last_activity_at", db.Desc).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	samples := MergeValues(&contact, contact.Company)

	fields := []MergeField{
		{Group: "Contact", Key: "contact.first_name", Label: "First name"},
		{Group: "Contact", Key: "contact.last_name", Label: "Last name"},
		{Group: "Contact", Key: "contact.email", Label: "Email"},
		{Group: "Contact", Key: "contact.job_title", Label: "Job title"},
	}

	custom, err := model.Query[models.CustomField]().OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range custom {
		if field.Entity == models.ContactField {
			fields = append(fields, MergeField{Group: "Contact", Key: "contact.custom." + field.Key, Label: field.Label + " (custom field)"})
		}
	}

	fields = append(fields,
		MergeField{Group: "Company", Key: "company.name", Label: "Company name"},
		MergeField{Group: "Company", Key: "company.domain", Label: "Company domain"},
	)
	for _, field := range custom {
		if field.Entity == models.CompanyField {
			fields = append(fields, MergeField{Group: "Company", Key: "company.custom." + field.Key, Label: field.Label + " (custom field)"})
		}
	}

	for i, field := range fields {
		fields[i].Sample = samples[field.Key]
		if contact.ID == 0 || fields[i].Sample == "" {
			fields[i].Sample = "[" + field.Label + "]"
		}
	}

	location, err := InstallLocation(ctx)
	if err != nil {
		return nil, err
	}
	today := DateValues(date.Now(ctx).In(location))
	brand, err := CurrentBrand(ctx)
	if err != nil {
		return nil, err
	}
	brandValues := BrandValues(brand)

	return append(fields,
		MergeField{Group: "Email", Key: "email.subject", Label: "Subject"},
		MergeField{Group: "Date sent", Key: "date.day", Label: "Day of the month", Sample: today["date.day"]},
		MergeField{Group: "Date sent", Key: "date.weekday", Label: "Day of the week", Sample: today["date.weekday"]},
		MergeField{Group: "Date sent", Key: "date.month_number", Label: "Month number", Sample: today["date.month_number"]},
		MergeField{Group: "Date sent", Key: "date.month", Label: "Month", Sample: today["date.month"]},
		MergeField{Group: "Date sent", Key: "date.year", Label: "Year", Sample: today["date.year"]},
		MergeField{Group: "Links", Key: "unsubscribe_url", Label: "Unsubscribe link", Sample: "#unsubscribe"},
		MergeField{Group: "Links", Key: "preferences_url", Label: "Preferences link", Sample: "#preferences"},
		MergeField{Group: "Links", Key: "webversion_url", Label: "Web version link", Sample: "#webversion"},
		MergeField{Group: "Brand", Key: "brand.logo_url", Label: "Logo link", Sample: brandValues["brand.logo_url"]},
		MergeField{Group: "Brand", Key: "brand.color", Label: "Brand color", Sample: brandValues["brand.color"]},
	), nil
}

// DateValues fills the date merge fields for the given moment.
func DateValues(at time.Time) map[string]string {
	return map[string]string{
		"date.day":          strconv.Itoa(at.Day()),
		"date.weekday":      at.Weekday().String(),
		"date.month_number": strconv.Itoa(int(at.Month())),
		"date.month":        at.Month().String(),
		"date.year":         strconv.Itoa(at.Year()),
	}
}

// MergeValues maps the contact and company merge fields to their values.
func MergeValues(contact *models.Contact, company *models.Company) map[string]string {
	values := map[string]string{"contact.email": contact.Email}

	if contact.Name != nil {
		first, last, _ := strings.Cut(strings.TrimSpace(*contact.Name), " ")
		values["contact.first_name"] = first
		values["contact.last_name"] = strings.TrimSpace(last)
	}
	if contact.JobTitle != nil {
		values["contact.job_title"] = *contact.JobTitle
	}
	for key, value := range contact.CustomFields.V {
		values["contact.custom."+key] = mergeText(value)
	}

	if company != nil {
		values["company.name"] = company.Name
		if company.Domain != nil {
			values["company.domain"] = *company.Domain
		}
		for key, value := range company.CustomFields.V {
			values["company.custom."+key] = mergeText(value)
		}
	}

	return values
}

func mergeText(value any) string {
	switch value := value.(type) {
	case bool:
		return map[bool]string{true: "Yes", false: "No"}[value]
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	default:
		return fmt.Sprint(value)
	}
}

// Merge replaces each merge tag with its value, escaped for HTML when the source is HTML. An empty value uses the tag's
// fallback, which is part of the source and so isn't escaped. Unknown tags become empty.
func Merge(source string, values map[string]string, isHTML bool) string {
	return mergeTag.ReplaceAllStringFunc(source, func(tag string) string {
		parts := mergeTag.FindStringSubmatch(tag)
		value := values[parts[1]]
		if value == "" {
			return parts[2]
		}
		if isHTML {
			return html.EscapeString(value)
		}

		return value
	})
}

// UnknownMergeTags lists the tags in the sources that aren't merge fields, in the order they first appear.
func UnknownMergeTags(fields []MergeField, sources ...string) []string {
	unknown := []string{}
	for _, source := range sources {
		for _, match := range mergeTag.FindAllStringSubmatch(source, -1) {
			key := match[1]
			known := slices.ContainsFunc(fields, func(field MergeField) bool { return field.Key == key })
			if !known && !slices.Contains(unknown, key) {
				unknown = append(unknown, key)
			}
		}
	}

	return unknown
}

// SampleValues maps each merge field to its sample, for previews and test sends.
func SampleValues(fields []MergeField, subject string) map[string]string {
	values := map[string]string{}
	for _, field := range fields {
		values[field.Key] = field.Sample
	}
	values["email.subject"] = subject

	return values
}

// TestRecipients are the addresses the user last sent a test to, or their own address.
func TestRecipients(user *models.User) []string {
	if user.TestRecipients == nil {
		return []string{user.Email}
	}

	return user.TestRecipients.V
}
