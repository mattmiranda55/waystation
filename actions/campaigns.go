package actions

import (
	"context"
	"html"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"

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
	type size struct {
		ID         int64
		Kind       models.ListKind
		Name       string
		Contacts   int
		Suppressed int
	}
	sizes, err := db.Select[size](ctx, `
		select lists.id, lists.kind, lists.name,
			count(contacts.id)::int as contacts,
			count(contacts.id) filter (where contacts.normalized_email in (select email from suppressions))::int as suppressed
		from lists
		left join list_members on list_members.list_id = lists.id
		left join contacts on contacts.id = list_members.contact_id
		group by lists.id
		order by lists.name`)
	if err != nil {
		return nil, err
	}

	type optOut struct {
		ListID             int64
		SubscriptionTypeID int64
		Count              int
	}
	optOuts, err := db.Select[optOut](ctx, `
		select list_members.list_id, contact_subscriptions.subscription_type_id, count(*)::int as count
		from list_members
		join contacts on contacts.id = list_members.contact_id
		join contact_subscriptions on contact_subscriptions.contact_id = contacts.id
		where not contact_subscriptions.subscribed
			and contacts.normalized_email not in (select email from suppressions)
		group by 1, 2`)
	if err != nil {
		return nil, err
	}

	types, err := db.Table("subscription_types").Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}

	audiences := make([]Audience, len(sizes))
	index := map[int64]int{}
	for i, list := range sizes {
		audiences[i] = Audience{
			Key:        AudienceKey(&models.List{ID: list.ID, Kind: list.Kind}),
			Type:       AudienceType(list.Kind),
			ID:         list.ID,
			Name:       list.Name,
			Contacts:   list.Contacts,
			Suppressed: list.Suppressed,
			OptedOut:   map[int64]int{},
		}
		for _, id := range types {
			audiences[i].OptedOut[id] = 0
		}
		index[list.ID] = i
	}
	for _, row := range optOuts {
		audiences[index[row.ListID]].OptedOut[row.SubscriptionTypeID] = row.Count
	}

	return audiences, nil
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
