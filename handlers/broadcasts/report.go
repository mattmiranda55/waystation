package broadcasts

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
	"app/support/order"
	"app/support/props"
)

type stats struct {
	Sent             int `json:"sent"`
	Delivered        int `json:"delivered"`
	Skipped          int `json:"skipped"`
	UniqueOpens      int `json:"unique_opens"`
	UniqueOpensHuman int `json:"unique_opens_human"`
	UniqueClicks     int `json:"unique_clicks"`
	HardBounces      int `json:"hard_bounces"`
	SoftBounces      int `json:"soft_bounces"`
	Unsubscribes     int `json:"unsubscribes"`
	Complaints       int `json:"complaints"`
}

func broadcastStats(ctx context.Context, broadcast *models.Broadcast) (stats, error) {
	recipients := func() *db.Query { return db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcast.ID) }
	counts := []struct {
		into  *int
		query *db.Query
	}{}
	var result stats
	add := func(into *int, query *db.Query) {
		counts = append(counts, struct {
			into  *int
			query *db.Query
		}{into, query})
	}
	add(&result.Sent, recipients().WhereIn("status", []models.RecipientStatus{models.RecipientSent, models.RecipientDelivered, models.RecipientBounced, models.RecipientSoftBounce}))
	add(&result.Delivered, recipients().WhereEq("status", models.RecipientDelivered))
	add(&result.UniqueOpens, recipients().WhereNotNull("opened_at"))
	add(&result.UniqueOpensHuman, opened(recipients()))
	add(&result.UniqueClicks, recipients().WhereNotNull("clicked_at"))
	add(&result.HardBounces, recipients().WhereEq("status", models.RecipientBounced))
	add(&result.SoftBounces, recipients().WhereEq("status", models.RecipientSoftBounce))
	add(&result.Unsubscribes, recipients().WhereNotNull("unsubscribed_at"))
	add(&result.Complaints, recipients().WhereNotNull("complained_at"))
	for _, count := range counts {
		n, err := count.query.Count(ctx)
		if err != nil {
			return stats{}, err
		}
		*count.into = n
	}
	result.Skipped = broadcast.SkippedCount

	return result, nil
}

type point struct {
	Label      string `json:"label"`
	Opens      int    `json:"opens"`
	OpensHuman int    `json:"opens_human"`
	Clicks     int    `json:"clicks"`
}

// timeline counts opens and clicks per hour in the install's timezone, or per day once activity runs past two days.
func timeline(ctx context.Context, broadcastID int64, timezone string) ([]point, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, err
	}
	type event struct {
		ID      int64     `db:"id"`
		Type    string    `db:"type"`
		Machine bool      `db:"machine"`
		At      time.Time `db:"at"`
	}
	events := []event{}
	query := db.Table("broadcast_events").Select("id", "type", "machine", "at").WhereEq("broadcast_id", broadcastID)
	for chunk, err := range query.ChunkByID[event](ctx, 1000, "id") {
		if err != nil {
			return nil, err
		}
		events = append(events, chunk...)
	}
	if len(events) == 0 {
		return []point{}, nil
	}

	first, last := events[0].At, events[0].At
	for _, e := range events {
		if e.At.Before(first) {
			first = e.At
		}
		if e.At.After(last) {
			last = e.At
		}
	}
	daily := last.Sub(first) > 48*time.Hour
	period := func(at time.Time) time.Time {
		at = at.In(loc)
		if daily {
			return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, loc)
		}
		return time.Date(at.Year(), at.Month(), at.Day(), at.Hour(), 0, 0, 0, loc)
	}
	next := func(at time.Time) time.Time {
		if daily {
			return at.AddDate(0, 0, 1)
		}
		return at.Add(time.Hour)
	}

	byPeriod := map[int64]*point{}
	for _, e := range events {
		key := period(e.At).Unix()
		if byPeriod[key] == nil {
			byPeriod[key] = &point{}
		}
		switch {
		case e.Type == "click":
			byPeriod[key].Clicks++
		case e.Type == "open":
			byPeriod[key].Opens++
			if !e.Machine {
				byPeriod[key].OpensHuman++
			}
		}
	}

	points := []point{}
	var previous time.Time
	for at := period(first); !at.After(period(last)); at = next(at) {
		p := point{}
		if counted := byPeriod[at.Unix()]; counted != nil {
			p = *counted
		}
		p.Label = at.Format("Jan 2")
		if !daily {
			p.Label = at.Format("3 PM")
			if previous.IsZero() || at.YearDay() != previous.YearDay() {
				p.Label = at.Format("Jan 2, 3 PM")
			}
		}
		points = append(points, p)
		previous = at
	}

	return points, nil
}

type link struct {
	URL          string `json:"url"`
	Clicks       int    `json:"clicks"`
	UniqueClicks int    `json:"unique_clicks"`
}

func topLinks(ctx context.Context, broadcastID int64) ([]link, error) {
	clicks := func() *db.Query {
		return db.Table("broadcast_events").WhereEq("broadcast_id", broadcastID).WhereEq("type", "click")
	}
	urls, err := clicks().Distinct().Pluck[string](ctx, "url")
	if err != nil {
		return nil, err
	}

	links := []link{}
	for _, url := range urls {
		total, err := clicks().WhereEq("url", url).Count(ctx)
		if err != nil {
			return nil, err
		}
		unique, err := clicks().WhereEq("url", url).CountDistinct(ctx, "broadcast_recipient_id")
		if err != nil {
			return nil, err
		}
		links = append(links, link{URL: url, Clicks: total, UniqueClicks: unique})
	}
	slices.SortFunc(links, func(a, b link) int {
		return cmp.Or(cmp.Compare(b.Clicks, a.Clicks), strings.Compare(a.URL, b.URL))
	})

	return links[:min(len(links), 10)], nil
}

var activities = []string{"all", "opened", "clicked", "not_opened", "bounced", "unsubscribed", "complained", "review", "unknown", "stalled", "skipped"}

func opened(q *db.Query) *db.Query {
	return q.WhereNotNull("opened_at").WhereEq("machine_open", false)
}

// activityFilters are the conditions behind each recipient activity tab. Opened means a likely human open.
var activityFilters = map[string]func(*db.Query) *db.Query{
	"review":  func(q *db.Query) *db.Query { return q.WhereEq("status", models.RecipientReview) },
	"skipped": func(q *db.Query) *db.Query { return q.WhereEq("status", models.RecipientSkipped) },
	"unknown": func(q *db.Query) *db.Query { return q.WhereEq("status", models.RecipientUnknown) },
	"opened":  opened,
	"clicked": func(q *db.Query) *db.Query { return q.WhereNotNull("clicked_at") },
	"not_opened": func(q *db.Query) *db.Query {
		return q.
			WhereGroup(func(q *db.Query) *db.Query { return q.WhereNull("opened_at").OrWhereEq("machine_open", true) }).
			WhereIn("status", []models.RecipientStatus{models.RecipientQueued, models.RecipientSent, models.RecipientDelivered})
	},
	"bounced": func(q *db.Query) *db.Query {
		return q.WhereIn("status", []models.RecipientStatus{models.RecipientBounced, models.RecipientSoftBounce})
	},
	"unsubscribed": func(q *db.Query) *db.Query { return q.WhereNotNull("unsubscribed_at") },
	"complained":   func(q *db.Query) *db.Query { return q.WhereNotNull("complained_at") },
}

var recipientSorts = []string{"opened_at", "-opened_at", "clicks", "-clicks", "status", "-status"}

type RecipientFilters struct {
	Activity string `json:"activity"`
	Search   string `json:"search"`
	Sort     string `json:"sort"`
	PerPage  int    `json:"per_page"`
}

func (f *RecipientFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Activity, rule.In(activities...)),
		rule.Field(&f.Sort, rule.In(append(recipientSorts, "")...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

func activityQuery(ctx context.Context, broadcastID int64, activity string) *db.Query {
	query := db.Table("broadcast_recipients").WhereEq("broadcast_id", broadcastID)
	if activity == "stalled" {
		pending := query.WhereIn("status", []models.RecipientStatus{models.RecipientQueued, models.RecipientSending})
		return actions.StalledRecipients(pending, date.Now(ctx))
	}
	if filter, ok := activityFilters[activity]; ok {
		return query.Scope(filter)
	}
	return query
}

func activityCounts(ctx context.Context, broadcastID int64) (map[string]int, error) {
	counts := map[string]int{}
	for _, activity := range activities {
		n, err := activityQuery(ctx, broadcastID, activity).Count(ctx)
		if err != nil {
			return nil, err
		}
		counts[activity] = n
	}

	return counts, nil
}

type recipientRow struct {
	ID          int64      `json:"id"`
	Contact     *props.Ref `json:"contact"`
	Email       string     `json:"email"`
	Status      string     `json:"status"`
	OpenedAt    *time.Time `json:"opened_at"`
	MachineOpen bool       `json:"machine_open"`
	Clicks      int        `json:"clicks"`
	Detail      *string    `json:"detail"`
}

// Recipients is the broadcast's recipients that match the activity filter and search.
func Recipients(ctx context.Context, broadcastID int64, filters RecipientFilters) *model.Builder[models.BroadcastRecipient] {
	query := model.Query[models.BroadcastRecipient]().With("contact").WhereEq("broadcast_id", broadcastID)
	if filters.Activity != "" && filters.Activity != "all" {
		query = query.WhereIn("id", activityQuery(ctx, broadcastID, filters.Activity).Select("id"))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		named := db.Table("contacts").Select("id").WhereLike("name", pattern, false)
		query = query.WhereGroup(func(q *model.Builder[models.BroadcastRecipient]) *model.Builder[models.BroadcastRecipient] {
			return q.WhereLike("email", pattern, false).OrWhereGroup(func(q *model.Builder[models.BroadcastRecipient]) *model.Builder[models.BroadcastRecipient] {
				return q.WhereIn("contact_id", named)
			})
		})
	}

	return query
}

func recipientQuery(ctx context.Context, broadcastID int64, filters RecipientFilters) *model.Builder[models.BroadcastRecipient] {
	query := Recipients(ctx, broadcastID, filters)

	column, descending := strings.TrimPrefix(filters.Sort, "-"), strings.HasPrefix(filters.Sort, "-")
	if column == "" {
		return query.OrderBy("id")
	}
	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[descending]

	return order.NullsLast(query, column, direction).OrderBy("id")
}

// RecipientStatus shows a complaint or unsubscribe over the delivery status.
func RecipientStatus(recipient *models.BroadcastRecipient) string {
	switch {
	case recipient.Status == models.RecipientReview:
		return string(recipient.Status)
	case recipient.ComplainedAt != nil:
		return "complained"
	case recipient.UnsubscribedAt != nil:
		return "unsubscribed"
	}

	return string(recipient.Status)
}

func toRecipientRow(recipient models.BroadcastRecipient) recipientRow {
	status := RecipientStatus(&recipient)

	var contact *props.Ref
	if recipient.Contact != nil {
		contact = &props.Ref{ID: recipient.Contact.ID, Name: recipient.Contact.DisplayName()}
	}

	return recipientRow{
		ID: recipient.ID, Contact: contact, Email: recipient.Email, Status: status,
		OpenedAt: recipient.OpenedAt, MachineOpen: recipient.MachineOpen, Clicks: recipient.Clicks, Detail: recipient.Detail,
	}
}
