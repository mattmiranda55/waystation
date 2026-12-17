package actions

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

var (
	sendyTag      = regexp.MustCompile(`\[([A-Za-z0-9_ -]+?)(?:,\s*fallback=([^\]]*))?\]`)
	sendyLinkPair = regexp.MustCompile(`(?is)<(unsubscribe|webversion)>(.*?)</(unsubscribe|webversion)>`)
)

var sendyFields = map[string]string{
	"Name":               "contact.first_name",
	"Email":              "contact.email",
	"unsubscribe":        "unsubscribe_url",
	"webversion":         "webversion_url",
	"currentdaynumber":   "date.day",
	"currentday":         "date.weekday",
	"currentmonthnumber": "date.month_number",
	"currentmonth":       "date.month",
	"currentyear":        "date.year",
}

// SendyTags rewrites Sendy's tags, as pasted from Sendy or from an email builder set up for it, into merge tags.
// A custom field tag matches a contact custom field by its label. Other bracketed text stays as it is.
func SendyTags(ctx context.Context, sources ...*string) error {
	custom, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).Get(ctx)
	if err != nil {
		return err
	}
	field := func(name string) string {
		if key, ok := sendyFields[name]; ok {
			return key
		}
		for _, c := range custom {
			if strings.EqualFold(c.Label, name) || c.Key == name {
				return "contact.custom." + c.Key
			}
		}

		return ""
	}

	for _, source := range sources {
		if source == nil {
			continue
		}
		converted := sendyLinkPair.ReplaceAllStringFunc(*source, func(pair string) string {
			parts := sendyLinkPair.FindStringSubmatch(pair)
			if !strings.EqualFold(parts[1], parts[3]) {
				return pair
			}

			return `<a href="{{` + sendyFields[strings.ToLower(parts[1])] + `}}">` + parts[2] + `</a>`
		})
		*source = sendyTag.ReplaceAllStringFunc(converted, func(tag string) string {
			parts := sendyTag.FindStringSubmatch(tag)
			key := field(strings.TrimSpace(parts[1]))
			switch {
			case key == "":
				return tag
			case strings.TrimSpace(parts[2]) == "":
				return "{{" + key + "}}"
			default:
				return "{{" + key + "|" + strings.NewReplacer("{", "", "}", "").Replace(parts[2]) + "}}"
			}
		})
	}

	return nil
}
