package campaigns

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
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

func campaignStats(ctx context.Context, campaign *models.Campaign) (stats, error) {
	rows, err := db.Select[stats](ctx, `
		select
			count(*) filter (where status not in ('queued', 'failed'))::int as sent,
			count(*) filter (where status = 'delivered')::int as delivered,
			count(*) filter (where opened_at is not null)::int as unique_opens,
			count(*) filter (where opened_at is not null and not machine_open)::int as unique_opens_human,
			count(*) filter (where clicked_at is not null)::int as unique_clicks,
			count(*) filter (where status = 'bounced')::int as hard_bounces,
			count(*) filter (where status = 'soft_bounced')::int as soft_bounces,
			count(*) filter (where unsubscribed_at is not null)::int as unsubscribes,
			count(*) filter (where complained_at is not null)::int as complaints
		from campaign_recipients where campaign_id = ?`, campaign.ID)
	if err != nil {
		return stats{}, err
	}
	rows[0].Skipped = campaign.SkippedCount

	return rows[0], nil
}

type point struct {
	Label      string `json:"label"`
	Opens      int    `json:"opens"`
	OpensHuman int    `json:"opens_human"`
	Clicks     int    `json:"clicks"`
}

// timeline counts opens and clicks per hour in the install's timezone, or per day once activity runs past two days.
func timeline(ctx context.Context, campaignID int64, timezone string) ([]point, error) {
	type bucket struct {
		Period     time.Time
		Opens      int
		OpensHuman int
		Clicks     int
	}
	count := func(unit string) ([]bucket, error) {
		return db.Select[bucket](ctx, `
			select date_trunc(?, (at at time zone 'UTC') at time zone ?) as period,
				count(*) filter (where type = 'open')::int as opens,
				count(*) filter (where type = 'open' and not machine)::int as opens_human,
				count(*) filter (where type = 'click')::int as clicks
			from campaign_events where campaign_id = ?
			group by 1 order by 1`, unit, timezone, campaignID)
	}

	step := time.Hour
	buckets, err := count("hour")
	if err != nil || len(buckets) == 0 {
		return []point{}, err
	}
	if buckets[len(buckets)-1].Period.Sub(buckets[0].Period) > 48*time.Hour {
		step = 24 * time.Hour
		if buckets, err = count("day"); err != nil {
			return nil, err
		}
	}

	byPeriod := map[time.Time]bucket{}
	for _, b := range buckets {
		byPeriod[b.Period] = b
	}
	points := []point{}
	var previous time.Time
	for period := buckets[0].Period; !period.After(buckets[len(buckets)-1].Period); period = period.Add(step) {
		b := byPeriod[period]
		label := period.Format("Jan 2")
		if step == time.Hour {
			label = period.Format("3 PM")
			if previous.IsZero() || period.YearDay() != previous.YearDay() {
				label = period.Format("Jan 2, 3 PM")
			}
		}
		points = append(points, point{Label: label, Opens: b.Opens, OpensHuman: b.OpensHuman, Clicks: b.Clicks})
		previous = period
	}

	return points, nil
}

type link struct {
	URL          string `json:"url"`
	Clicks       int    `json:"clicks"`
	UniqueClicks int    `json:"unique_clicks"`
}

func topLinks(ctx context.Context, campaignID int64) ([]link, error) {
	return db.Select[link](ctx, `
		select url, count(*)::int as clicks, count(distinct campaign_recipient_id)::int as unique_clicks
		from campaign_events where campaign_id = ? and type = 'click'
		group by url order by clicks desc, url limit 10`, campaignID)
}

var activities = []string{"all", "opened", "clicked", "not_opened", "bounced", "unsubscribed", "complained"}

// activityConditions are the SQL conditions behind each recipient activity tab. Opened means a likely human open.
var activityConditions = map[string]string{
	"opened":       "opened_at is not null and not machine_open",
	"clicked":      "clicked_at is not null",
	"not_opened":   "(opened_at is null or machine_open) and status not in ('bounced', 'soft_bounced', 'failed')",
	"bounced":      "status in ('bounced', 'soft_bounced')",
	"unsubscribed": "unsubscribed_at is not null",
	"complained":   "complained_at is not null",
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

func activityCounts(ctx context.Context, campaignID int64) (map[string]int, error) {
	type counts struct{ Total, Opened, Clicked, NotOpened, Bounced, Unsubscribed, Complained int }
	columns := []string{"count(*)::int as total"}
	for _, activity := range activities[1:] {
		columns = append(columns, "count(*) filter (where "+activityConditions[activity]+")::int as "+activity)
	}
	rows, err := db.Select[counts](ctx, "select "+strings.Join(columns, ", ")+" from campaign_recipients where campaign_id = ?", campaignID)
	if err != nil {
		return nil, err
	}
	c := rows[0]

	return map[string]int{
		"all": c.Total, "opened": c.Opened, "clicked": c.Clicked, "not_opened": c.NotOpened,
		"bounced": c.Bounced, "unsubscribed": c.Unsubscribed, "complained": c.Complained,
	}, nil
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

// Recipients is the campaign's recipients that match the activity filter and search.
func Recipients(campaignID int64, filters RecipientFilters) *model.Builder[models.CampaignRecipient] {
	query := model.Query[models.CampaignRecipient]().With("contact").WhereEq("campaign_id", campaignID)
	if condition, ok := activityConditions[filters.Activity]; ok {
		query = query.WhereRaw(condition)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereRaw("(email ilike ? or contact_id in (select id from contacts where name ilike ?))", pattern, pattern)
	}

	return query
}

func recipientQuery(campaignID int64, filters RecipientFilters) *model.Builder[models.CampaignRecipient] {
	query := Recipients(campaignID, filters)

	column, descending := strings.TrimPrefix(filters.Sort, "-"), strings.HasPrefix(filters.Sort, "-")
	if column == "" {
		return query.OrderBy("id")
	}
	direction := " asc nulls last"
	if descending {
		direction = " desc nulls last"
	}

	return query.OrderByRaw(column + direction).OrderBy("id")
}

// RecipientStatus shows a complaint or unsubscribe over the delivery status.
func RecipientStatus(recipient *models.CampaignRecipient) string {
	switch {
	case recipient.ComplainedAt != nil:
		return "complained"
	case recipient.UnsubscribedAt != nil:
		return "unsubscribed"
	}

	return string(recipient.Status)
}

func toRecipientRow(recipient models.CampaignRecipient) recipientRow {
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
