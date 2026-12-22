package actions

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var AnalyticsRanges = []string{"30d", "90d", "12m"}

var EmailSources = []string{"all", "broadcasts", "drips"}

type Bucket struct {
	Label string
	Start time.Time
	End   time.Time
}

// Period is an analytics date range split into days for 7 and 30 days, weeks for 90 days and months for 12 months, in the
// install's timezone.
type Period struct {
	Start   time.Time
	End     time.Time
	Buckets []Bucket
	months  int
	days    int
}

func AnalyticsPeriod(ctx context.Context, key string) (Period, error) {
	location, err := InstallLocation(ctx)
	if err != nil {
		return Period{}, err
	}
	now := date.Now(ctx).In(location)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, location)

	buckets := []Bucket{}
	months, days := 0, 0
	switch key {
	case "7d", "30d":
		days = map[string]int{"7d": 7, "30d": 30}[key]
		for i := days; i > 0; i-- {
			start := tomorrow.AddDate(0, 0, -i)
			buckets = append(buckets, Bucket{start.Format("Jan 2"), start, start.AddDate(0, 0, 1)})
		}
	case "90d":
		for i := 13; i > 0; i-- {
			start := tomorrow.AddDate(0, 0, -7*i)
			buckets = append(buckets, Bucket{start.Format("Jan 2"), start, start.AddDate(0, 0, 7)})
		}
		days = 91
	case "12m":
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, location)
		for i := 11; i >= 0; i-- {
			start := month.AddDate(0, -i, 0)
			buckets = append(buckets, Bucket{start.Format("Jan 2006"), start, start.AddDate(0, 1, 0)})
		}
		months = 12
	default:
		return Period{}, fmt.Errorf("unknown analytics range %q", key)
	}

	return Period{Start: buckets[0].Start, End: buckets[len(buckets)-1].End, Buckets: buckets, months: months, days: days}, nil
}

// Previous is the period of the same length just before this one, for comparing totals.
func (p Period) Previous() Period {
	shift := func(at time.Time) time.Time { return at.AddDate(0, -p.months, -p.days) }
	previous := Period{Start: shift(p.Start), End: p.Start, months: p.months, days: p.days}
	for _, bucket := range p.Buckets {
		previous.Buckets = append(previous.Buckets, Bucket{bucket.Label, shift(bucket.Start), shift(bucket.End)})
	}
	previous.Buckets[len(previous.Buckets)-1].End = p.Start

	return previous
}

func (p Period) Contains(at time.Time) bool {
	return !at.Before(p.Start) && at.Before(p.End)
}

// bucket is the index of the bucket holding at, or -1 outside the period.
func (p Period) bucket(at time.Time) int {
	if !p.Contains(at) {
		return -1
	}

	return sort.Search(len(p.Buckets), func(i int) bool { return at.Before(p.Buckets[i].End) })
}

func (p Period) count(times []time.Time) []int {
	counts := make([]int, len(p.Buckets))
	for _, at := range times {
		if i := p.bucket(at); i >= 0 {
			counts[i]++
		}
	}

	return counts
}

func (p Period) within(query *db.Query, column string) *db.Query {
	return query.Where(column, ">=", p.Start.UTC()).Where(column, "<", p.End.UTC())
}

// countBy counts the query's rows for each value of an ID column.
func countBy(ctx context.Context, query *db.Query, column string) (map[int64]int, error) {
	type group struct {
		ID    int64
		Total int
	}
	groups, err := query.Select(column + " as id").SelectRaw("count(*) as total").GroupBy(column).Get[group](ctx)
	counts := map[int64]int{}
	for _, group := range groups {
		counts[group.ID] = group.Total
	}

	return counts, err
}

type EmailTotals struct {
	Sent             int `json:"sent"`
	Delivered        int `json:"delivered"`
	UniqueOpens      int `json:"unique_opens"`
	UniqueOpensHuman int `json:"unique_opens_human"`
	UniqueClicks     int `json:"unique_clicks"`
	Bounces          int `json:"bounces"`
	Unsubscribes     int `json:"unsubscribes"`
	Complaints       int `json:"complaints"`
}

type EmailPoint struct {
	Label        string `json:"label"`
	Sent         int    `json:"sent"`
	Opens        int    `json:"opens"`
	OpensHuman   int    `json:"opens_human"`
	Clicks       int    `json:"clicks"`
	Bounces      int    `json:"bounces"`
	Unsubscribes int    `json:"unsubscribes"`
	Complaints   int    `json:"complaints"`
}

type BroadcastPerformance struct {
	ID           int64                  `json:"id"`
	Name         string                 `json:"name"`
	Status       models.BroadcastStatus `json:"status"`
	SentAt       *time.Time             `json:"sent_at"`
	Sent         int                    `json:"sent"`
	OpenRate     float64                `json:"open_rate"`
	ClickRate    float64                `json:"click_rate"`
	Bounces      int                    `json:"bounces"`
	Unsubscribes int                    `json:"unsubscribes"`
}

type EmailAnalytics struct {
	Totals     EmailTotals            `json:"totals"`
	Daily      []EmailPoint           `json:"daily"`
	Broadcasts []BroadcastPerformance `json:"broadcasts"`
}

// EmailReport counts broadcast and drip campaign emails in the period. Each email counts once per kind of activity, on
// the day it first happened. Bounces count on the day the email was sent.
func EmailReport(ctx context.Context, period Period, source string) (EmailAnalytics, error) {
	tables := map[string][]string{
		"all":        {"broadcast_recipients", "drip_deliveries"},
		"broadcasts": {"broadcast_recipients"},
		"drips":      {"drip_deliveries"},
	}[source]
	if tables == nil {
		return EmailAnalytics{}, fmt.Errorf("unknown email source %q", source)
	}

	series := func(column string, filter func(*db.Query) *db.Query) ([]int, error) {
		times := []time.Time{}
		for _, table := range tables {
			plucked, err := filter(period.within(db.Table(table), column)).Pluck[time.Time](ctx, column)
			if err != nil {
				return nil, err
			}
			times = append(times, plucked...)
		}
		return period.count(times), nil
	}
	all := func(query *db.Query) *db.Query { return query }

	columns := []struct {
		column string
		filter func(*db.Query) *db.Query
		set    func(*EmailPoint, int)
	}{
		{"sent_at", all, func(p *EmailPoint, n int) { p.Sent = n }},
		{"opened_at", all, func(p *EmailPoint, n int) { p.Opens = n }},
		{"opened_at", func(q *db.Query) *db.Query { return q.WhereEq("machine_open", false) }, func(p *EmailPoint, n int) { p.OpensHuman = n }},
		{"clicked_at", all, func(p *EmailPoint, n int) { p.Clicks = n }},
		{"sent_at", func(q *db.Query) *db.Query { return q.WhereEq("status", models.RecipientBounced) }, func(p *EmailPoint, n int) { p.Bounces = n }},
		{"unsubscribed_at", all, func(p *EmailPoint, n int) { p.Unsubscribes = n }},
		{"complained_at", all, func(p *EmailPoint, n int) { p.Complaints = n }},
	}
	points := make([]EmailPoint, len(period.Buckets))
	for i, bucket := range period.Buckets {
		points[i].Label = bucket.Label
	}
	for _, c := range columns {
		counts, err := series(c.column, c.filter)
		if err != nil {
			return EmailAnalytics{}, err
		}
		for i, n := range counts {
			c.set(&points[i], n)
		}
	}

	report := EmailAnalytics{Daily: points, Broadcasts: []BroadcastPerformance{}}
	for _, point := range points {
		report.Totals.Sent += point.Sent
		report.Totals.UniqueOpens += point.Opens
		report.Totals.UniqueOpensHuman += point.OpensHuman
		report.Totals.UniqueClicks += point.Clicks
		report.Totals.Bounces += point.Bounces
		report.Totals.Unsubscribes += point.Unsubscribes
		report.Totals.Complaints += point.Complaints
	}
	delivered, err := series("delivered_at", all)
	if err != nil {
		return EmailAnalytics{}, err
	}
	for _, n := range delivered {
		report.Totals.Delivered += n
	}

	if source == "drips" {
		return report, nil
	}
	broadcasts, err := model.Query[models.Broadcast]().
		Where("started_at", ">=", period.Start.UTC()).Where("started_at", "<", period.End.UTC()).
		OrderByDesc("started_at").Get(ctx)
	if err != nil {
		return EmailAnalytics{}, err
	}
	recipients := db.Table("broadcast_recipients").WhereIn("broadcast_id", model.Keys(broadcasts))
	sent, err := countBy(ctx, recipients.WhereNotNull("sent_at"), "broadcast_id")
	if err != nil {
		return EmailAnalytics{}, err
	}
	bounced, err := countBy(ctx, recipients.WhereEq("status", models.RecipientBounced), "broadcast_id")
	if err != nil {
		return EmailAnalytics{}, err
	}
	unsubscribed, err := countBy(ctx, recipients.WhereNotNull("unsubscribed_at"), "broadcast_id")
	if err != nil {
		return EmailAnalytics{}, err
	}
	for _, broadcast := range broadcasts {
		row := BroadcastPerformance{
			ID: broadcast.ID, Name: broadcast.Name, Status: broadcast.Status, SentAt: broadcast.StartedAt,
			Sent: sent[broadcast.ID], Bounces: bounced[broadcast.ID], Unsubscribes: unsubscribed[broadcast.ID],
		}
		if broadcast.OpenRate != nil {
			row.OpenRate = *broadcast.OpenRate
		}
		if broadcast.ClickRate != nil {
			row.ClickRate = *broadcast.ClickRate
		}
		report.Broadcasts = append(report.Broadcasts, row)
	}

	return report, nil
}

type AudienceTotals struct {
	Contacts int `json:"contacts"`
	Added    int `json:"added"`
	Removed  int `json:"removed"`
	Joined   int `json:"joined"`
	Left     int `json:"left"`
}

type ContactPoint struct {
	Label    string `json:"label"`
	Contacts int    `json:"contacts"`
}

type ChartCategory struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type ListChange struct {
	ID     int64           `json:"id"`
	Kind   models.ListKind `json:"kind"`
	Name   string          `json:"name"`
	Start  int             `json:"start"`
	End    int             `json:"end"`
	Joined int             `json:"joined"`
	Left   int             `json:"left"`
}

type ListGrowth struct {
	Categories []ChartCategory  `json:"categories"`
	Rows       []map[string]any `json:"rows"`
}

type AudienceAnalytics struct {
	Totals     AudienceTotals `json:"totals"`
	Contacts   []ContactPoint `json:"contacts"`
	ListGrowth ListGrowth     `json:"list_growth"`
	Lists      []ListChange   `json:"lists"`
}

// listGrowthLimit is how many of the largest lists and segments the growth chart draws.
const listGrowthLimit = 4

// AudienceReport counts contacts and list membership at the end of each bucket. Deleted contacts count until the
// day they were deleted. Contacts hidden with a rejected lead never count.
func AudienceReport(ctx context.Context, period Period) (AudienceAnalytics, error) {
	start := period.Start.UTC()
	base, err := db.Table("contacts").WhereNull("hidden_at").Where("created_at", "<", start).Count(ctx)
	if err != nil {
		return AudienceAnalytics{}, err
	}
	stillThere, err := db.Table("contact_deletions").Where("contact_created_at", "<", start).Where("deleted_at", ">=", start).Count(ctx)
	if err != nil {
		return AudienceAnalytics{}, err
	}
	created, err := period.within(db.Table("contacts").WhereNull("hidden_at"), "created_at").Pluck[time.Time](ctx, "created_at")
	if err != nil {
		return AudienceAnalytics{}, err
	}
	createdThenDeleted, err := period.within(db.Table("contact_deletions"), "contact_created_at").Pluck[time.Time](ctx, "contact_created_at")
	if err != nil {
		return AudienceAnalytics{}, err
	}
	deleted, err := period.within(db.Table("contact_deletions"), "deleted_at").Pluck[time.Time](ctx, "deleted_at")
	if err != nil {
		return AudienceAnalytics{}, err
	}
	current, err := db.Table("contacts").WhereNull("hidden_at").Count(ctx)
	if err != nil {
		return AudienceAnalytics{}, err
	}

	report := AudienceAnalytics{
		Totals: AudienceTotals{Contacts: current, Added: len(created) + len(createdThenDeleted), Removed: len(deleted)},
	}
	added := period.count(append(created, createdThenDeleted...))
	removed := period.count(deleted)
	total := base + stillThere
	for i, bucket := range period.Buckets {
		total += added[i] - removed[i]
		report.Contacts = append(report.Contacts, ContactPoint{Label: bucket.Label, Contacts: total})
	}

	lists, err := model.Query[models.List]().OrderBy("name").Get(ctx)
	if err != nil {
		return AudienceAnalytics{}, err
	}
	type event struct {
		ListID int64
		Action models.ListAction
		At     time.Time
	}
	events, err := db.Table("list_events").Select("list_id", "action", "at").Where("at", ">=", start).Get[event](ctx)
	if err != nil {
		return AudienceAnalytics{}, err
	}
	byList := map[int64][]event{}
	for _, e := range events {
		byList[e.ListID] = append(byList[e.ListID], e)
		if e.Action == models.Joined {
			report.Totals.Joined++
		} else {
			report.Totals.Left++
		}
	}

	sizes, err := countBy(ctx, db.Table("list_members"), "list_id")
	if err != nil {
		return AudienceAnalytics{}, err
	}

	report.Lists = []ListChange{}
	for _, list := range lists {
		row := ListChange{ID: list.ID, Kind: list.Kind, Name: list.Name, End: sizes[list.ID]}
		for _, e := range byList[list.ID] {
			if e.Action == models.Joined {
				row.Joined++
			} else {
				row.Left++
			}
		}
		row.Start = row.End - row.Joined + row.Left
		report.Lists = append(report.Lists, row)
	}
	slices.SortStableFunc(report.Lists, func(a, b ListChange) int { return b.End - a.End })

	report.ListGrowth = ListGrowth{Categories: []ChartCategory{}, Rows: []map[string]any{}}
	charted := report.Lists[:min(listGrowthLimit, len(report.Lists))]
	for _, list := range charted {
		report.ListGrowth.Categories = append(report.ListGrowth.Categories, ChartCategory{Key: fmt.Sprintf("list_%d", list.ID), Label: list.Name})
	}
	for _, bucket := range period.Buckets {
		row := map[string]any{"label": bucket.Label}
		for _, list := range charted {
			size := list.End
			for _, e := range byList[list.ID] {
				if !e.At.Before(bucket.End) {
					if e.Action == models.Joined {
						size--
					} else {
						size++
					}
				}
			}
			row[fmt.Sprintf("list_%d", list.ID)] = size
		}
		report.ListGrowth.Rows = append(report.ListGrowth.Rows, row)
	}

	return report, nil
}

type TeamManager struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Team struct {
	ID      int64        `json:"id"`
	Name    string       `json:"name"`
	Manager *TeamManager `json:"manager"`
}

type RepActivity struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	TeamID         int64  `json:"team_id"`
	EmailsSent     int    `json:"emails_sent"`
	Replies        int    `json:"replies"`
	TasksCompleted int    `json:"tasks_completed"`
	LeadsWorked    int    `json:"leads_worked"`
}

type RepAnalytics struct {
	Teams []Team        `json:"teams"`
	Reps  []RepActivity `json:"reps"`
}

// NoTeam groups the people who neither manage anyone nor have a manager.
const NoTeam int64 = 0

// Teams names each manager's team after the Team field on the manager, or after the manager when it's blank. A team
// is a manager and their direct reports; a manager counts on their own team.
func Teams(ctx context.Context) ([]Team, map[int64]int64, error) {
	users, err := model.Query[models.User]().WhereNe("status", models.Invited).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	managers := map[int64]bool{}
	for _, user := range users {
		if user.ManagerID != nil {
			managers[*user.ManagerID] = true
		}
	}

	teams := []Team{}
	teamOf := map[int64]int64{}
	for _, user := range users {
		switch {
		case managers[user.ID]:
			name := user.Name + "'s team"
			if user.Team != nil && *user.Team != "" {
				name = *user.Team
			}
			teams = append(teams, Team{ID: user.ID, Name: name, Manager: &TeamManager{ID: user.ID, Name: user.Name}})
			teamOf[user.ID] = user.ID
		case user.ManagerID != nil:
			teamOf[user.ID] = *user.ManagerID
		default:
			teamOf[user.ID] = NoTeam
		}
	}

	return teams, teamOf, nil
}

// RepReport counts each person's sequence emails, replies, completed tasks and leads qualified or rejected on
// contacts they own.
func RepReport(ctx context.Context, period Period) (RepAnalytics, error) {
	teams, teamOf, err := Teams(ctx)
	if err != nil {
		return RepAnalytics{}, err
	}
	users, err := model.Query[models.User]().WhereNe("status", models.Invited).OrderBy("name").Get(ctx)
	if err != nil {
		return RepAnalytics{}, err
	}

	tally := func(query *db.Query, column string) (map[int64]int, error) {
		return countBy(ctx, query.WhereNotNull(column), column)
	}
	sent, err := tally(period.within(db.Table("sequence_messages"), "sent_at"), "user_id")
	if err != nil {
		return RepAnalytics{}, err
	}
	replies, err := tally(period.within(db.Table("sequence_messages"), "replied_at"), "user_id")
	if err != nil {
		return RepAnalytics{}, err
	}
	tasks, err := tally(period.within(db.Table("tasks"), "completed_at"), "assignee_id")
	if err != nil {
		return RepAnalytics{}, err
	}
	leads, err := tally(period.within(db.Table("leads"), "leads.status_changed_at").
		Join("contacts", "contacts.id", "=", "leads.contact_id").
		WhereNe("leads.status", models.NewLead), "contacts.owner_id")
	if err != nil {
		return RepAnalytics{}, err
	}

	report := RepAnalytics{Teams: teams, Reps: []RepActivity{}}
	noTeam := false
	for _, user := range users {
		rep := RepActivity{
			ID: user.ID, Name: user.Name, TeamID: teamOf[user.ID],
			EmailsSent: sent[user.ID], Replies: replies[user.ID], TasksCompleted: tasks[user.ID], LeadsWorked: leads[user.ID],
		}
		if rep.TeamID == NoTeam {
			if rep.EmailsSent+rep.Replies+rep.TasksCompleted+rep.LeadsWorked == 0 {
				continue
			}
			noTeam = true
		}
		report.Reps = append(report.Reps, rep)
	}
	if noTeam {
		report.Teams = append(report.Teams, Team{ID: NoTeam, Name: "No team"})
	}

	return report, nil
}

type StageReport struct {
	Stage      models.LifecycleStage `json:"stage"`
	Entered    int                   `json:"entered"`
	Converted  *int                  `json:"converted"`
	MedianDays *int                  `json:"median_days"`
}

type FunnelAnalytics struct {
	Stages             []StageReport `json:"stages"`
	LeadToCustomerDays *int          `json:"lead_to_customer_days"`
	NewLeads           int           `json:"new_leads"`
	LeadsWonOver       int           `json:"leads_won_over"`
}

var FunnelStages = []models.LifecycleStage{models.Subscriber, models.Lead, models.MQL, models.SQL, models.Opportunity, models.Customer}

type stageEntry struct {
	stage models.LifecycleStage
	at    time.Time
}

// FunnelReport follows each contact through its stages. Creating a contact records its first stage as a change with
// no from_stage; a contact without that record entered its first stage when it was created.
// A stage counts as converted when the contact's next stage is further along the funnel. Contacts hidden with a rejected lead
// don't count.
func FunnelReport(ctx context.Context, period Period) (FunnelAnalytics, error) {
	start := period.Start.UTC()
	involved := db.Table("lifecycle_changes").Select("contact_id").Where("changed_at", ">=", start)
	type contactRow struct {
		ID             int64
		LifecycleStage models.LifecycleStage
		CreatedAt      time.Time
	}
	contacts, err := db.Table("contacts").Select("id", "lifecycle_stage", "created_at").WhereNull("hidden_at").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.Where("created_at", ">=", start).OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("id", involved) })
		}).Get[contactRow](ctx)
	if err != nil {
		return FunnelAnalytics{}, err
	}
	type changeRow struct {
		ContactID int64
		FromStage *models.LifecycleStage
		ToStage   models.LifecycleStage
		ChangedAt time.Time
	}
	changes, err := db.Table("lifecycle_changes").Select("contact_id", "from_stage", "to_stage", "changed_at").
		WhereIn("contact_id", db.Table("contacts").Select("id").WhereNull("hidden_at").WhereGroup(func(q *db.Query) *db.Query {
			return q.Where("created_at", ">=", start).OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("id", involved) })
		})).
		OrderBy("changed_at").OrderBy("id").Get[changeRow](ctx)
	if err != nil {
		return FunnelAnalytics{}, err
	}
	byContact := map[int64][]changeRow{}
	for _, change := range changes {
		byContact[change.ContactID] = append(byContact[change.ContactID], change)
	}

	order := map[models.LifecycleStage]int{}
	for i, stage := range FunnelStages {
		order[stage] = i + 1
	}
	entered := map[models.LifecycleStage]int{}
	converted := map[models.LifecycleStage]int{}
	durations := map[models.LifecycleStage][]float64{}
	leadToCustomer := []float64{}
	newLeads, leadsWonOver := 0, 0
	days := func(from, to time.Time) float64 { return to.Sub(from).Hours() / 24 }

	for _, contact := range contacts {
		history := byContact[contact.ID]
		entries := []stageEntry{}
		switch {
		case len(history) == 0:
			entries = append(entries, stageEntry{contact.LifecycleStage, contact.CreatedAt})
		case history[0].FromStage != nil:
			entries = append(entries, stageEntry{*history[0].FromStage, contact.CreatedAt})
		}
		for _, change := range history {
			entries = append(entries, stageEntry{change.ToStage, change.ChangedAt})
		}

		for i, entry := range entries {
			if period.Contains(entry.at) {
				entered[entry.stage]++
				if i+1 < len(entries) && order[entries[i+1].stage] > order[entry.stage] && order[entry.stage] > 0 {
					converted[entry.stage]++
				}
				if entry.stage == models.Lead {
					newLeads++
					for _, later := range entries[i+1:] {
						if later.stage == models.Customer {
							leadsWonOver++
							break
						}
					}
				}
				if entry.stage == models.Customer {
					for j := i - 1; j >= 0; j-- {
						if entries[j].stage == models.Lead {
							leadToCustomer = append(leadToCustomer, days(entries[j].at, entry.at))
							break
						}
					}
				}
			}
			if i+1 < len(entries) && period.Contains(entries[i+1].at) {
				durations[entry.stage] = append(durations[entry.stage], days(entry.at, entries[i+1].at))
			}
		}
	}

	report := FunnelAnalytics{LeadToCustomerDays: median(leadToCustomer), NewLeads: newLeads, LeadsWonOver: leadsWonOver}
	for i, stage := range FunnelStages {
		row := StageReport{Stage: stage, Entered: entered[stage], MedianDays: median(durations[stage])}
		if i < len(FunnelStages)-1 {
			row.Converted = new(converted[stage])
		}
		report.Stages = append(report.Stages, row)
	}

	return report, nil
}

func median(values []float64) *int {
	if len(values) == 0 {
		return nil
	}
	slices.Sort(values)
	middle := values[len(values)/2]
	if len(values)%2 == 0 {
		middle = (values[len(values)/2-1] + middle) / 2
	}

	return new(int(middle + 0.5))
}
