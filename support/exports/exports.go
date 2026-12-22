// Package exports streams table views to CSV downloads.
package exports

import (
	"fmt"
	"io"
	"iter"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
)

// Selection is what the export dialog sends along with the page's filters.
type Selection struct {
	Columns []string `json:"columns"`
	IDs     []int64  `json:"ids"`
}

// Columns picks the requested columns from those the page offers, in the order offered.
func Columns(available []props.ExportColumn, keys []string) ([]props.ExportColumn, error) {
	if len(keys) == 0 {
		return nil, actions.Invalid("columns", "Pick at least one column.")
	}

	picked := []props.ExportColumn{}
	for _, column := range available {
		if slices.Contains(keys, column.Key) {
			picked = append(picked, column)
		}
	}
	if len(picked) != len(slices.Compact(slices.Sorted(slices.Values(keys)))) {
		return nil, actions.Invalid("columns", "Pick columns from the list.")
	}

	return picked, nil
}

// Download streams the rows as a CSV file named after base and today's date.
func Download[T any](r *web.Request, base string, columns []props.ExportColumn, chunks iter.Seq2[[]T, error], rows func([]T) ([][]string, error)) *web.Response {
	name := fmt.Sprintf("%s-%s.csv", base, date.Now(r).Format(time.DateOnly))

	return web.StreamDownload(name, func(w io.Writer) error {
		out := actions.NewCSVWriter(w)
		header := make([]string, len(columns))
		for i, column := range columns {
			header[i] = column.Label
		}
		if err := out.WriteRow(header); err != nil {
			return err
		}

		for chunk, err := range chunks {
			if err != nil {
				return err
			}
			lines, err := rows(chunk)
			if err != nil {
				return err
			}
			for _, line := range lines {
				if err := out.WriteRow(line); err != nil {
					return err
				}
			}
		}
		out.Flush()

		return out.Error()
	})
}

// Location is the signed-in user's timezone, which export dates are written in.
func Location(r *web.Request) (*time.Location, error) {
	return time.LoadLocation(models.CurrentUser(r).Timezone)
}

func Time(at *time.Time, loc *time.Location) string {
	if at == nil {
		return ""
	}

	return at.In(loc).Format("2006-01-02 15:04")
}

func Text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// Custom writes a custom field value the way people typed it in.
func Custom(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case bool:
		return map[bool]string{true: "Yes", false: "No"}[value]
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	default:
		return fmt.Sprint(value)
	}
}

// ContactCell is one column of a contact. The contact needs its company, owner and tags loaded.
func ContactCell(contact *models.Contact, key string, loc *time.Location) string {
	switch key {
	case "email":
		return contact.Email
	case "name":
		return Text(contact.Name)
	case "job_title":
		return Text(contact.JobTitle)
	case "company":
		if contact.Company == nil {
			return ""
		}
		return contact.Company.Name
	case "lifecycle_stage":
		return contact.LifecycleStage.Label()
	case "owner":
		if contact.Owner == nil {
			return ""
		}
		return contact.Owner.Name
	case "tags":
		names := make([]string, len(contact.Tags))
		for i, tag := range contact.Tags {
			names[i] = tag.Name
		}
		return strings.Join(names, ", ")
	case "source":
		return Text(contact.Source)
	case "created_at":
		return Time(&contact.CreatedAt, loc)
	case "last_activity_at":
		return Time(contact.LastActivityAt, loc)
	}

	return Custom(contact.CustomFields.V[key])
}

// Slug turns a name into a file name part, like "Trade show leads" into "trade-show-leads".
func Slug(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return "export"
	}

	return strings.Join(words, "-")
}

// Label turns a stored value like "soft_bounced" into "Soft bounced".
func Label(value string) string {
	if value == "" {
		return ""
	}
	text := strings.ReplaceAll(value, "_", " ")

	return strings.ToUpper(text[:1]) + text[1:]
}
