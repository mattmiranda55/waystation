package suppressions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/order"
	"app/support/props"
	"app/support/tables"
)

var sorts = []string{"email", "-email", "reason", "-reason", "source", "-source", "suppressed_at", "-suppressed_at", "contact", "-contact", "trigger", "-trigger", "detail", "-detail"}

type Filters struct {
	Search   string                     `json:"search"`
	Reasons  []models.SuppressionReason `json:"reasons"`
	Sources  []models.SourceType        `json:"sources"`
	Triggers []string                   `json:"triggers"`
	Period   string                     `json:"period"`
	Sort     string                     `json:"sort"`
	PerPage  int                        `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reasons, rule.Each(rule.In(models.SuppressionReasons...))),
		rule.Field(&f.Triggers, rule.Each(rule.Regex(triggerPattern).Message("Choose a broadcast, drip campaign or sequence from the list."))),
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
	{Key: "trigger", Label: "Triggered by"},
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

	paginator, err := sorted(query, filters.Sort).
		With("broadcast", "drip_campaign", "sequence").
		OrderByDesc("id").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := contactsFor(r, paginator.Items())
	if err != nil {
		return web.Fail(err)
	}
	summary, err := summarize(r, query)
	if err != nil {
		return web.Fail(err)
	}

	history, err := historyOf(r, query, filters.Period)
	if err != nil {
		return web.Fail(err)
	}
	triggers, err := triggers(r)
	if err != nil {
		return web.Fail(err)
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
		"history":       history,
		"triggers":      triggers,
		"exportColumns": ExportColumns,
		"suppressions": tables.From(paginator, func(suppression models.Suppression) row {
			return toRow(suppression, contacts[suppression.Email])
		}),
	})
}

func Show(r *web.Request) *web.Response {
	suppression, err := model.Query[models.Suppression]().With("broadcast", "drip_campaign", "sequence").FromRoute(r, "suppression")
	if err != nil {
		return web.Fail(err)
	}

	contacts, err := contactsFor(r, []models.Suppression{suppression})
	if err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.SuppressionEvent]().
		With("user", "broadcast", "drip_campaign", "sequence").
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
			"trigger":       trigger(event.Broadcast, event.DripCampaign, event.Sequence),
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
		rule.Field(&f.Trigger, rule.Regex(triggerPattern)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SuppressionForm]()
	if err != nil {
		return web.Fail(err)
	}

	suppression := actions.NewSuppression{
		Reason:     form.Reason,
		SourceType: models.ManualSource,
		Detail:     form.Note,
		User:       models.CurrentUser(r),
		Note:       form.Note,
	}
	if form.Trigger != nil {
		if err := setTrigger(r, &suppression, *form.Trigger); err != nil {
			return web.Fail(err)
		}
	}

	added := 0
	err = db.Transaction(r, func(tx context.Context) error {
		for _, email := range form.Emails {
			suppression.Email = email
			ok, err := actions.Suppress(tx, suppression)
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
	return row{
		ID:           suppression.ID,
		Email:        suppression.Email,
		Domain:       suppression.Domain,
		Reason:       suppression.Reason,
		Source:       suppression.SourceName,
		SourceType:   suppression.SourceType,
		SuppressedAt: suppression.SuppressedAt,
		Contact:      contact,
		Trigger:      trigger(suppression.Broadcast, suppression.DripCampaign, suppression.Sequence),
		Detail:       suppression.Detail,
	}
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
	Reason models.SuppressionReason `json:"reason" db:"reason"`
	Count  int                      `json:"count" db:"total"`
}

type sourceSummary struct {
	Label string `json:"label" db:"source_name"`
	Count int    `json:"count" db:"total"`
}

// summarize counts the filtered suppressions by reason and by source.
func summarize(ctx context.Context, query *model.Builder[models.Suppression]) (map[string]any, error) {
	counts, err := query.Select("reason").SelectRaw("count(*) as total").GroupBy("reason").Get[reasonSummary](ctx)
	if err != nil {
		return nil, err
	}
	total := 0
	reasons := make([]reasonSummary, len(models.SuppressionReasons))
	for i, reason := range models.SuppressionReasons {
		reasons[i].Reason = reason
		for _, count := range counts {
			if count.Reason == reason {
				reasons[i].Count = count.Count
				total += count.Count
			}
		}
	}

	sources, err := query.Select("source_name").SelectRaw("count(*) as total").GroupBy("source_name").Get[sourceSummary](ctx)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(sources, func(a, b sourceSummary) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Label, b.Label))
	})

	return map[string]any{"total": total, "reasons": reasons, "sources": sources}, nil
}

// historyOf counts when the filtered suppressions were added, by reason. Any time shows the last 12 months.
func historyOf(ctx context.Context, query *model.Builder[models.Suppression], period string) ([]map[string]any, error) {
	if period == "all" {
		period = "12m"
	}
	span, err := actions.AnalyticsPeriod(ctx, period)
	if err != nil {
		return nil, err
	}

	points := make([]map[string]any, len(span.Buckets))
	for i, bucket := range span.Buckets {
		points[i] = map[string]any{"label": bucket.Label}
		for _, reason := range models.SuppressionReasons {
			points[i][string(reason)] = 0
		}
		counts, err := query.
			WhereGe("suppressed_at", bucket.Start.UTC()).
			WhereLt("suppressed_at", bucket.End.UTC()).
			Select("reason").SelectRaw("count(*) as total").GroupBy("reason").
			Get[reasonSummary](ctx)
		if err != nil {
			return nil, err
		}
		for _, count := range counts {
			points[i][string(count.Reason)] = count.Count
		}
	}

	return points, nil
}

func sorted(query *model.Builder[models.Suppression], sort string) *model.Builder[models.Suppression] {
	column, descending := strings.CutPrefix(sort, "-")
	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[descending]

	switch column {
	case "contact":
		name := db.Table("contacts").SelectRaw("min(sort_name)").WhereColumn("contacts.normalized_email", "=", "suppressions.email")
		query = order.UnmatchedLast(query, "contacts", "contacts.normalized_email = suppressions.email")
		if descending {
			return query.OrderBySubDesc(name)
		}
		return query.OrderBySub(name)
	case "trigger":
		return sortByTrigger(query, descending)
	case "detail":
		return order.NullsLast(query, "detail", direction)
	case "source":
		column = "source_name"
	}

	return query.OrderByDirection(column, direction)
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
	query := model.Query[models.Suppression]()
	search := strings.ToLower(strings.TrimSpace(filters.Search))
	if domain, ok := strings.CutPrefix(search, "@"); ok && strings.Contains(domain, ".") {
		query = query.WhereEq("domain", domain)
	} else if search != "" {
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
	if len(filters.Triggers) > 0 {
		query = triggeredBy(query, filters.Triggers)
	}
	if filters.Period != "" && filters.Period != "all" {
		period, err := actions.AnalyticsPeriod(r, filters.Period)
		if err != nil {
			return nil, err
		}
		query = query.WhereGe("suppressed_at", period.Start.UTC())
	}

	return query, nil
}
