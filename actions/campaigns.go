package actions

import (
	"context"
	"html"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Audience struct {
	Key        string        `json:"key"`
	Type       string        `json:"type"`
	ID         int64         `json:"id"`
	Name       string        `json:"name"`
	Contacts   int           `json:"contacts"`
	Suppressed int           `json:"suppressed"`
	OptedOut   map[int64]int `json:"opted_out"`
}

// AudienceType is what campaign pages call a list's kind: list or segment.
func AudienceType(kind models.ListKind) string {
	if kind == models.SegmentList {
		return "segment"
	}

	return "list"
}

// AudienceKey names a list or segment the way the campaign editor does, such as list:3 or segment:5.
func AudienceKey(list *models.List) string {
	return AudienceType(list.Kind) + ":" + strconv.FormatInt(list.ID, 10)
}

// Audiences lists every list and segment with how many members are suppressed and how many opted out of each subscription type.
func Audiences(ctx context.Context) ([]Audience, error) {
	lists, err := model.Query[models.List]().WithCount("members").OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	suppressed, err := memberCounts(ctx, func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
		return q.WhereIn("normalized_email", db.Table("suppressions").Select("email"))
	})
	if err != nil {
		return nil, err
	}

	types, err := db.Table("subscription_types").Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}
	optedOut := map[int64]map[int64]int{}
	for _, typeID := range types {
		optedOut[typeID], err = memberCounts(ctx, func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.
				WhereIn("id", db.Table("contact_subscriptions").Select("contact_id").WhereEq("subscription_type_id", typeID).WhereEq("subscribed", false)).
				WhereNotIn("normalized_email", db.Table("suppressions").Select("email"))
		})
		if err != nil {
			return nil, err
		}
	}

	audiences := make([]Audience, len(lists))
	for i, list := range lists {
		audiences[i] = Audience{
			Key:        AudienceKey(&list),
			Type:       AudienceType(list.Kind),
			ID:         list.ID,
			Name:       list.Name,
			Contacts:   *list.MembersCount,
			Suppressed: suppressed[list.ID],
			OptedOut:   map[int64]int{},
		}
		for _, typeID := range types {
			audiences[i].OptedOut[typeID] = optedOut[typeID][list.ID]
		}
	}

	return audiences, nil
}

// memberCounts counts each list's members that match the conditions.
func memberCounts(ctx context.Context, conditions func(*model.Builder[models.Contact]) *model.Builder[models.Contact]) (map[int64]int, error) {
	lists, err := model.Query[models.List]().WithCountQuery("members", conditions).Get(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	for _, list := range lists {
		counts[list.ID] = *list.MembersCount
	}

	return counts, nil
}

// HasUnsubscribeLink reports whether the template links to the unsubscribe or preferences page.
func HasUnsubscribeLink(html string) bool {
	for _, match := range mergeTag.FindAllStringSubmatch(html, -1) {
		if match[1] == "unsubscribe_url" || match[1] == "preferences_url" {
			return true
		}
	}

	return false
}

var bodyTag = regexp.MustCompile(`(?i)<body[^>]*>`)

// WithPreheader puts the preheader at the top of the body, hidden, so inboxes show it after the subject.
func WithPreheader(body, preheader string) string {
	if strings.TrimSpace(preheader) == "" {
		return body
	}

	hidden := `<div style="display:none;max-height:0;overflow:hidden;mso-hide:all">` + html.EscapeString(preheader) + `</div>`
	if location := bodyTag.FindStringIndex(body); location != nil {
		return body[:location[1]] + hidden + body[location[1]:]
	}

	return hidden + body
}
