package lists

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/props"
	"app/support/tables"
)

const week = 7 * 24 * time.Hour

type row struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Kind        models.ListKind `json:"kind"`
	Description *string         `json:"description"`
	MemberCount int             `json:"member_count"`
	Change30d   int             `json:"change_30d"`
	Trend       []int           `json:"trend"`
	Owner       *props.Ref      `json:"owner"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func Index(r *web.Request) *web.Response {
	lists, err := model.Query[models.List]().With("owner").WithCount("members").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	net, err := weeklyNet(r, now, 12)
	if err != nil {
		return web.Fail(err)
	}
	change, err := netSince(r, now.AddDate(0, 0, -30))
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, len(lists))
	for i, list := range lists {
		updatedAt := list.UpdatedAt
		last, err := db.Table("list_events").WhereEq("list_id", list.ID).Max[*time.Time](r, "at")
		if err != nil {
			return web.Fail(err)
		}
		if last != nil && last.After(updatedAt) {
			updatedAt = *last
		}

		rows[i] = row{
			ID:          list.ID,
			Name:        list.Name,
			Kind:        list.Kind,
			Description: list.Description,
			MemberCount: *list.MembersCount,
			Change30d:   change[list.ID],
			Trend:       trend(*list.MembersCount, net[list.ID]),
			Owner:       props.UserRef(list.Owner),
			UpdatedAt:   updatedAt,
		}
	}

	return inertia.Render("Lists/Index", inertia.Props{"lists": rows})
}

type NewList struct {
	Name string `json:"name"`
}

func (f *NewList) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name for the list."), rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewList]()
	if err != nil {
		return web.Fail(err)
	}

	list := models.List{Name: form.Name, Kind: models.StaticList, OwnerID: models.CurrentUser(r).ID}
	if err := model.Create(r, &list); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Created " + list.Name, "color": "success"})

	return web.Redirect(fmt.Sprintf("/lists/%d", list.ID))
}

type ShowFilters struct {
	Search  string `json:"search"`
	PerPage int    `json:"per_page"`
}

func (f *ShowFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)))
}

type member struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	Company        *string               `json:"company"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	JoinedAt       time.Time             `json:"joined_at"`
	Suppressed     bool                  `json:"suppressed"`
}

type event struct {
	ID      int64             `json:"id"`
	Contact eventContact      `json:"contact"`
	Action  models.ListAction `json:"action"`
	Via     string            `json:"via"`
	User    *props.Ref        `json:"user"`
	At      time.Time         `json:"at"`
}

type eventContact struct {
	ID    *int64 `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type growthPoint struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

var ExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "company", Label: "Company"},
	{Key: "lifecycle_stage", Label: "Lifecycle stage"},
	{Key: "owner", Label: "Owner"},
	{Key: "joined_at", Label: "Joined list"},
}

func Show(r *web.Request) *web.Response {
	list, err := model.Query[models.List]().
		With("owner").
		WithCount("members").
		WhereEq("kind", models.StaticList).
		FromRoute(r, "list")
	if err != nil {
		return web.Fail(err)
	}

	filters := ShowFilters{PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	usedBy, err := BroadcastsUsing(r, list.ID)
	if err != nil {
		return web.Fail(err)
	}
	drips, err := dripsUsing(r, list.ID)
	if err != nil {
		return web.Fail(err)
	}

	paginator, err := Members(list.ID, filters.Search).
		With("company").
		OrderBySubDesc(db.Table("list_members").Select("joined_at").WhereEq("list_id", list.ID).WhereColumn("list_members.contact_id", "=", "contacts.id")).
		OrderBy("id").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	type joined struct {
		ContactID int64
		JoinedAt  time.Time
	}
	joinedAt := map[int64]time.Time{}
	rows, err := db.Table("list_members").
		Select("contact_id", "joined_at").
		WhereEq("list_id", list.ID).
		WhereIn("contact_id", model.Keys(paginator.Items())).
		Get[joined](r)
	if err != nil {
		return web.Fail(err)
	}
	for _, row := range rows {
		joinedAt[row.ContactID] = row.JoinedAt
	}

	emails := make([]string, len(paginator.Items()))
	for i, contact := range paginator.Items() {
		emails[i] = contact.NormalizedEmail
	}
	suppressed, err := db.Table("suppressions").WhereIn("email", emails).Pluck[string](r, "email")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	stats, err := listStats(r, &list, now)
	if err != nil {
		return web.Fail(err)
	}

	history, err := model.Query[models.ListEvent]().
		With("user").
		WhereEq("list_id", list.ID).
		OrderByDesc("at").
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	events := make([]event, len(history))
	for i, item := range history {
		name := item.ContactEmail
		if item.ContactName != nil {
			name = *item.ContactName
		}
		events[i] = event{
			ID:      item.ID,
			Contact: eventContact{ID: item.ContactID, Name: name, Email: item.ContactEmail},
			Action:  item.Action,
			Via:     item.Via,
			User:    props.UserRef(item.User),
			At:      item.At,
		}
	}

	columns, err := props.ExportColumns(r, models.ContactField, ExportColumns)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lists/Show", inertia.Props{
		"filters": filters,
		"list": map[string]any{
			"id":           list.ID,
			"name":         list.Name,
			"description":  list.Description,
			"member_count": *list.MembersCount,
			"owner":        props.UserRef(list.Owner),
			"created_at":   list.CreatedAt,
			"used_by":      usedBy,
			"drips":        drips,
		},
		"stats": stats,
		"members": tables.From(paginator, func(contact models.Contact) member {
			var company *string
			if contact.Company != nil {
				company = &contact.Company.Name
			}

			return member{
				ID:             contact.ID,
				Name:           contact.DisplayName(),
				Email:          contact.Email,
				Company:        company,
				LifecycleStage: contact.LifecycleStage,
				JoinedAt:       joinedAt[contact.ID],
				Suppressed:     slices.Contains(suppressed, contact.NormalizedEmail),
			}
		}),
		"history":       events,
		"exportColumns": columns,
	})
}

func listStats(r *web.Request, list *models.List, now time.Time) (map[string]any, error) {
	recent := db.Table("list_events").WhereEq("list_id", list.ID).WhereGt("at", now.AddDate(0, 0, -30))
	joined, err := recent.WhereEq("action", models.Joined).Count(r)
	if err != nil {
		return nil, err
	}
	left, err := recent.WhereEq("action", models.Left).Count(r)
	if err != nil {
		return nil, err
	}

	weeks := min(11, int((now.Sub(list.CreatedAt)+week-1)/week))
	net, err := weeklyNet(r, now, weeks)
	if err != nil {
		return nil, err
	}

	growth := []growthPoint{}
	count := *list.MembersCount
	for k := 0; k <= weeks; k++ {
		at := now.Add(-time.Duration(k) * week)
		if at.Before(list.CreatedAt) {
			at = list.CreatedAt
		}
		growth = append([]growthPoint{{Label: at.Format("Jan 2"), Count: count}}, growth...)
		count -= net[list.ID][k]
	}

	suppressed, err := db.Table("list_members").
		Join("contacts", "contacts.id", "=", "list_members.contact_id").
		WhereEq("list_members.list_id", list.ID).
		WhereIn("contacts.normalized_email", db.Table("suppressions").Select("email")).
		Count(r)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"joined_30d": joined,
		"left_30d":   left,
		"suppressed": suppressed,
		"growth":     growth,
	}, nil
}

type listEvent struct {
	ID     int64             `db:"id"`
	ListID int64             `db:"list_id"`
	Action models.ListAction `db:"action"`
	At     time.Time         `db:"at"`
}

// eventsSince calls each with every list event after since.
func eventsSince(r *web.Request, since time.Time, each func(listEvent)) error {
	query := db.Table("list_events").Select("id", "list_id", "action", "at").WhereGt("at", since)
	for events, err := range query.ChunkByID[listEvent](r, 1000, "id") {
		if err != nil {
			return err
		}
		for _, event := range events {
			each(event)
		}
	}

	return nil
}

func (e listEvent) change() int {
	if e.Action == models.Joined {
		return 1
	}

	return -1
}

// netSince sums joins minus departures for each list since the given time.
func netSince(r *web.Request, since time.Time) (map[int64]int, error) {
	net := map[int64]int{}
	err := eventsSince(r, since, func(event listEvent) {
		net[event.ListID] += event.change()
	})

	return net, err
}

// weeklyNet sums joins minus departures for each list in each of the last few weeks. Week 0 is the seven days up to now.
func weeklyNet(r *web.Request, now time.Time, weeks int) (map[int64]map[int]int, error) {
	net := map[int64]map[int]int{}
	err := eventsSince(r, now.Add(-time.Duration(weeks)*week), func(event listEvent) {
		if net[event.ListID] == nil {
			net[event.ListID] = map[int]int{}
		}
		net[event.ListID][int(now.Sub(event.At)/week)] += event.change()
	})

	return net, err
}

// trend gives twelve weekly sizes, oldest first, as a percentage of the largest.
func trend(current int, net map[int]int) []int {
	sizes := make([]int, 12)
	count := current
	for k := range 12 {
		sizes[11-k] = count
		count -= net[k]
	}

	largest := 0
	for _, size := range sizes {
		largest = max(largest, size)
	}
	if largest == 0 {
		return sizes
	}

	for i, size := range sizes {
		sizes[i] = size * 100 / largest
	}

	return sizes
}

// Members is the list's contacts that match the search.
func Members(listID int64, search string) *model.Builder[models.Contact] {
	members := db.Table("list_members").Select("contact_id").WhereEq("list_id", listID)
	query := model.Query[models.Contact]().WhereIn("id", members)
	if search := strings.TrimSpace(search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}

	return query
}

type broadcastRef struct {
	ID     int64                  `json:"id" db:"id"`
	Name   string                 `json:"name" db:"name"`
	Status models.BroadcastStatus `json:"status" db:"status"`
}

// BroadcastsUsing is the broadcasts whose audience is the list or segment.
func BroadcastsUsing(r *web.Request, listID int64) ([]broadcastRef, error) {
	return db.Table("broadcasts").
		Select("id", "name", "status").
		WhereEq("list_id", listID).
		OrderBy("id").
		Get[broadcastRef](r)
}

type dripRef struct {
	ID     int64             `json:"id" db:"id"`
	Name   string            `json:"name" db:"name"`
	Status models.DripStatus `json:"status" db:"status"`
}

func dripsUsing(r *web.Request, listID int64) ([]dripRef, error) {
	return db.Table("drip_campaigns").
		Select("id", "name", "status").
		WhereEq("list_id", listID).
		OrderBy("id").
		Get[dripRef](r)
}

type ListDetails struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (f *ListDetails) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name for the list."), rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	list, err := model.Query[models.List]().FromRoute(r, "list")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateList(&list)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ListDetails]()
	if err != nil {
		return web.Fail(err)
	}

	var description *string
	if trimmed := strings.TrimSpace(form.Description); trimmed != "" {
		description = &trimmed
	}
	if err := model.Update(r, &list, db.Values{"name": strings.TrimSpace(form.Name), "description": description}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "List saved", "color": "success"})

	return web.Back()
}

// Destroy deletes a list and its membership history. Sent broadcasts keep their reports and lose only the audience link.
func Destroy(r *web.Request) *web.Response {
	list, err := model.Query[models.List]().FromRoute(r, "list")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteList(&list)); err != nil {
		return web.Fail(err)
	}

	usedBy, err := BroadcastsUsing(r, list.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, broadcast := range usedBy {
		reason := ""
		switch broadcast.Status {
		case models.BroadcastScheduled:
			reason = " is scheduled to send to it. Change that broadcast's audience first."
		case models.BroadcastSending:
			reason = " is sending to it. Delete it once that's done."
		default:
			continue
		}
		inertia.Flash(r, "toast", map[string]string{"title": list.Name + " wasn't deleted", "description": broadcast.Name + reason, "color": "error"})

		return web.Back()
	}
	drips, err := dripsUsing(r, list.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(drips) > 0 {
		inertia.Flash(r, "toast", map[string]string{"title": list.Name + " wasn't deleted", "description": drips[0].Name + " sends to it.", "color": "error"})

		return web.Back()
	}

	if err := model.Delete(r, &list); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": list.Name + " deleted", "color": "success"})

	return web.Redirect("/lists")
}
