package suppressions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
	"app/support/tables"
)

var sorts = []string{"email", "-email", "reason", "-reason", "source", "-source", "suppressed_at", "-suppressed_at"}

var periods = map[string]time.Duration{
	"7d":  7 * 24 * time.Hour,
	"30d": 30 * 24 * time.Hour,
	"90d": 90 * 24 * time.Hour,
	"12m": 365 * 24 * time.Hour,
}

type Filters struct {
	Search  string                     `json:"search"`
	Reasons []models.SuppressionReason `json:"reasons"`
	Sources []models.SourceType        `json:"sources"`
	Period  string                     `json:"period"`
	Sort    string                     `json:"sort"`
	PerPage int                        `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reasons, rule.Each(rule.In(models.SuppressionReasons...))),
		rule.Field(&f.Period, rule.In("all", "7d", "30d", "90d", "12m")),
		rule.Field(&f.Sort, rule.In(sorts...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

type contactRef struct {
	ID      int64      `json:"id"`
	Name    string     `json:"name"`
	Company *props.Ref `json:"company"`
}

type row struct {
	ID           int64                    `json:"id"`
	Email        string                   `json:"email"`
	Domain       string                   `json:"domain"`
	Reason       models.SuppressionReason `json:"reason"`
	Source       string                   `json:"source"`
	SourceType   models.SourceType        `json:"source_type"`
	SuppressedAt time.Time                `json:"suppressed_at"`
	Contact      *contactRef              `json:"contact"`
	Trigger      *triggerRef              `json:"trigger"`
	Detail       *string                  `json:"detail"`
}

var ExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "reason", Label: "Reason"},
	{Key: "source", Label: "Source"},
	{Key: "suppressed_at", Label: "Suppressed"},
	{Key: "detail", Label: "Bounce or complaint detail"},
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Period: "all", Sort: "-suppressed_at", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query, err := Filtered(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	column, descending := strings.TrimPrefix(filters.Sort, "-"), strings.HasPrefix(filters.Sort, "-")
	if column == "source" {
		column = "source_name"
	}
	if descending {
		query = query.OrderByDesc(column)
	} else {
		query = query.OrderBy(column)
	}

	paginator, err := query.OrderByDesc("id").Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := contactsFor(r, paginator.Items())
	if err != nil {
		return web.Fail(err)
	}
	summary, err := summarize(r)
	if err != nil {
		return web.Fail(err)
	}

	broadcasts, err := model.Query[models.Broadcast]().
		WhereIn("id", db.Table("suppressions").Select("broadcast_id")).
		OrderByDesc("started_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	triggers := make([]*triggerRef, len(broadcasts))
	for i, broadcast := range broadcasts {
		triggers[i] = trigger(&broadcast)
	}

	sources := []map[string]string{}
	for _, source := range []models.SourceType{models.DeliverySource, models.UnsubscribeSource, models.ImportSource, models.ManualSource} {
		sources = append(sources, map[string]string{"value": string(source), "label": actions.SourceName(source)})
	}
	webhookSources, err := model.Query[models.WebhookSource]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, source := range webhookSources {
		sources = append(sources, map[string]string{"value": fmt.Sprintf("webhook:%d", source.ID), "label": source.Name})
	}

	return inertia.Render("Suppressions/Index", inertia.Props{
		"canRemove":     models.RemoveSuppressions(r, models.CurrentUser(r)) == nil,
		"filters":       filters,
		"sources":       sources,
		"summary":       summary,
		"triggers":      triggers,
		"exportColumns": ExportColumns,
		"suppressions": tables.From(paginator, func(suppression models.Suppression) row {
			return toRow(suppression, contacts[suppression.Email])
		}),
	})
}

func Show(r *web.Request) *web.Response {
	suppression, err := model.Query[models.Suppression]().With("broadcast").FromRoute(r, "suppression")
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := contactsFor(r, []models.Suppression{suppression})
	if err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.SuppressionEvent]().
		With("user", "broadcast").
		WhereEq("email", suppression.Email).
		OrderByDesc("at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	history := make([]map[string]any, len(events))
	for i, event := range events {
		history[i] = map[string]any{
			"id":            event.ID,
			"action":        event.Action,
			"reason":        event.Reason,
			"source":        event.SourceName,
			"user":          props.UserRef(event.User),
			"note":          event.Note,
			"trigger":       trigger(event.Broadcast),
			"webhooks_sent": event.WebhooksSent,
			"at":            event.At,
		}
	}

	payload := map[string]any{}
	if suppression.Payload != nil {
		payload = suppression.Payload.V
	}

	return inertia.Render("Suppressions/Show", inertia.Props{
		"canRemove":   models.RemoveSuppressions(r, models.CurrentUser(r)) == nil,
		"suppression": toRow(suppression, contacts[suppression.Email]),
		"history":     history,
		"payload":     payload,
	})
}

type SuppressionForm struct {
	Emails  []string                 `json:"emails"`
	Reason  models.SuppressionReason `json:"reason"`
	Note    *string                  `json:"note"`
	Trigger *string                  `json:"trigger"`
}

func (f *SuppressionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Emails,
			rule.Message(rule.Required, "Enter at least one email address."),
			rule.Max(1000).Message("Add 1,000 addresses at a time at most."),
			rule.Each(rule.Email.Message("Line :position isn't a valid email address.")),
		),
		rule.Field(&f.Reason, rule.Required, rule.In(models.SuppressionReasons...)),
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.Trigger, rule.Regex(`^broadcast:\d+$`)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SuppressionForm]()
	if err != nil {
		return web.Fail(err)
	}

	var broadcastID *int64
	if form.Trigger != nil {
		id, err := strconv.ParseInt(strings.TrimPrefix(*form.Trigger, "broadcast:"), 10, 64)
		if err != nil {
			return web.Fail(err)
		}
		if _, err := model.Find[models.Broadcast](r, id); err != nil {
			return web.Fail(err)
		}
		broadcastID = &id
	}

	user := models.CurrentUser(r)
	added := 0
	err = db.Transaction(r, func(tx context.Context) error {
		for _, email := range form.Emails {
			ok, err := actions.Suppress(tx, actions.NewSuppression{
				Email:       email,
				Reason:      form.Reason,
				SourceType:  models.ManualSource,
				Detail:      form.Note,
				User:        user,
				Note:        form.Note,
				BroadcastID: broadcastID,
			})
			if err != nil {
				return err
			}
			if ok {
				added++
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	title := "Those addresses are already suppressed"
	if added == 1 {
		title = "Suppressed 1 address"
	} else if added > 1 {
		title = fmt.Sprintf("Suppressed %d addresses", added)
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

func toRow(suppression models.Suppression, contact *contactRef) row {
	_, domain, _ := strings.Cut(suppression.Email, "@")

	return row{
		ID:           suppression.ID,
		Email:        suppression.Email,
		Domain:       domain,
		Reason:       suppression.Reason,
		Source:       suppression.SourceName,
		SourceType:   suppression.SourceType,
		SuppressedAt: suppression.SuppressedAt,
		Contact:      contact,
		Trigger:      trigger(suppression.Broadcast),
		Detail:       suppression.Detail,
	}
}

type triggerRef struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func trigger(broadcast *models.Broadcast) *triggerRef {
	if broadcast == nil {
		return nil
	}

	return &triggerRef{Type: "broadcast", ID: broadcast.ID, Name: broadcast.Name}
}

func contactsFor(r *web.Request, suppressions []models.Suppression) (map[string]*contactRef, error) {
	emails := make([]string, len(suppressions))
	for i, suppression := range suppressions {
		emails[i] = suppression.Email
	}

	contacts, err := model.Query[models.Contact]().With("company").WhereIn("normalized_email", emails).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}

	refs := map[string]*contactRef{}
	for _, contact := range contacts {
		if refs[contact.NormalizedEmail] == nil {
			refs[contact.NormalizedEmail] = &contactRef{ID: contact.ID, Name: contact.DisplayName(), Company: props.CompanyRef(contact.Company)}
		}
	}

	return refs, nil
}

type reasonSummary struct {
	Reason models.SuppressionReason `json:"reason"`
	Count  int                      `json:"count"`
	Trend  []int                    `json:"trend"`
}

type sourceSummary struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

func summarize(r *web.Request) (map[string]any, error) {
	now := date.Now(r)

	total := 0
	counts := map[models.SuppressionReason]int{}
	for _, reason := range models.SuppressionReasons {
		count, err := db.Table("suppressions").WhereEq("reason", reason).Count(r)
		if err != nil {
			return nil, err
		}
		counts[reason] = count
		total += count
	}

	type recent struct {
		ID           int64                    `db:"id"`
		Reason       models.SuppressionReason `db:"reason"`
		SuppressedAt time.Time                `db:"suppressed_at"`
	}
	added := map[models.SuppressionReason]map[int]int{}
	lastWeeks := db.Table("suppressions").Select("id", "reason", "suppressed_at").WhereGt("suppressed_at", now.Add(-12*week))
	for rows, err := range lastWeeks.ChunkByID[recent](r, 1000, "id") {
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if added[row.Reason] == nil {
				added[row.Reason] = map[int]int{}
			}
			added[row.Reason][int(now.Sub(row.SuppressedAt)/week)]++
		}
	}

	reasons := make([]reasonSummary, len(models.SuppressionReasons))
	for i, reason := range models.SuppressionReasons {
		reasons[i] = reasonSummary{Reason: reason, Count: counts[reason], Trend: trend(counts[reason], added[reason])}
	}

	names, err := db.Table("suppressions").Distinct().Pluck[string](r, "source_name")
	if err != nil {
		return nil, err
	}
	sources := []sourceSummary{}
	for _, name := range names {
		count, err := db.Table("suppressions").WhereEq("source_name", name).Count(r)
		if err != nil {
			return nil, err
		}
		sources = append(sources, sourceSummary{Label: name, Count: count})
	}
	slices.SortFunc(sources, func(a, b sourceSummary) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Label, b.Label))
	})

	return map[string]any{"total": total, "reasons": reasons, "sources": sources}, nil
}

const week = 7 * 24 * time.Hour

// trend is the reason's size at the end of each of the last 12 weeks, as a percentage of the largest.
func trend(current int, added map[int]int) []int {
	sizes := make([]int, 12)
	count := current
	for k := range 12 {
		sizes[11-k] = count
		count -= added[k]
	}

	largest := max(sizes[11], 1)
	for i, size := range sizes {
		sizes[i] = size * 100 / largest
	}

	return sizes
}

func stringsOf[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}

	return out
}

type RemovalForm struct {
	Note string `json:"note"`
}

func (f *RemovalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Message(rule.Required, "Add a note so others know why it was removed."), rule.Max(1000)),
	)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := models.RemoveSuppressions(r, user); err != nil {
		return web.Fail(err)
	}

	suppression, err := model.FromRoute[models.Suppression](r, "suppression")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RemovalForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Unsuppress(r, &suppression, user, form.Note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Removed " + suppression.Email + " from the suppression list", "color": "success"})

	return web.Redirect("/suppressions")
}

// Filtered is the suppressions the filters match.
func Filtered(r *web.Request, filters Filters) (*model.Builder[models.Suppression], error) {
	query := model.Query[models.Suppression]().With("broadcast")
	if search := strings.TrimSpace(filters.Search); search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	if len(filters.Reasons) > 0 {
		query = query.WhereIn("reason", stringsOf(filters.Reasons))
	}
	if len(filters.Sources) > 0 {
		types, webhookIDs := []string{}, []int64{}
		for _, source := range filters.Sources {
			if id, ok := strings.CutPrefix(string(source), "webhook:"); ok {
				parsed, err := strconv.ParseInt(id, 10, 64)
				if err != nil {
					return nil, actions.Invalid("sources", "Choose a source from the list.")
				}
				webhookIDs = append(webhookIDs, parsed)
			} else {
				types = append(types, string(source))
			}
		}
		query = query.WhereGroup(func(q *model.Builder[models.Suppression]) *model.Builder[models.Suppression] {
			return q.WhereIn("source_type", types).OrWhereGroup(func(q *model.Builder[models.Suppression]) *model.Builder[models.Suppression] {
				return q.WhereIn("webhook_source_id", webhookIDs)
			})
		})
	}
	if span, ok := periods[filters.Period]; ok {
		query = query.Where("suppressed_at", ">=", date.Now(r).Add(-span))
	}

	return query, nil
}
