package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type MetricStat struct {
	Value    float64 `json:"value"`
	Previous float64 `json:"previous"`
	Format   string  `json:"format"`
}

type MetricChart struct {
	Index      string           `json:"index"`
	Categories []ChartCategory  `json:"categories"`
	Rows       []map[string]any `json:"rows"`
	Stacked    bool             `json:"stacked"`
}

type MetricColumn struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Format string `json:"format"`
}

type MetricTable struct {
	Columns []MetricColumn   `json:"columns"`
	Rows    []map[string]any `json:"rows"`
}

type Metric struct {
	Key     string       `json:"key"`
	Label   string       `json:"label"`
	Area    string       `json:"area"`
	Summary string       `json:"summary"`
	Stat    *MetricStat  `json:"stat"`
	Chart   *MetricChart `json:"chart"`
	Table   *MetricTable `json:"table"`
}

// metricShapes says which ways each metric can be shown, so widgets can be checked without running the reports.
var metricShapes = map[string]struct{ stat, chart, table bool }{
	"email_sent":            {true, true, false},
	"email_open_rate":       {true, false, false},
	"email_click_rate":      {true, false, false},
	"email_engagement":      {false, true, false},
	"email_problems":        {false, true, false},
	"broadcast_performance": {false, false, true},
	"contacts_total":        {true, true, false},
	"contacts_added":        {true, false, false},
	"list_sizes":            {false, true, true},
	"rep_activity":          {false, true, true},
	"sequence_replies":      {true, false, false},
	"tasks_completed":       {true, false, false},
	"lifecycle_funnel":      {false, true, true},
	"new_customers":         {true, false, false},
	"lead_to_customer":      {true, false, false},
}

var Visualizations = []string{"stat", "line", "area", "bar", "table"}

var WidgetSizes = []string{"small", "wide"}

// ValidWidget reports whether the metric exists and can be shown as the visualization.
func ValidWidget(metric, visualization string) bool {
	shape, ok := metricShapes[metric]
	if !ok {
		return false
	}
	switch visualization {
	case "stat":
		return shape.stat
	case "line", "area", "bar":
		return shape.chart
	case "table":
		return shape.table
	}

	return false
}

type analyticsReports struct {
	email    EmailAnalytics
	audience AudienceAnalytics
	reps     RepAnalytics
	funnel   FunnelAnalytics
}

func runReports(ctx context.Context, period Period, areas map[string]bool) (analyticsReports, error) {
	var reports analyticsReports
	var err error
	if areas["Email"] {
		if reports.email, err = EmailReport(ctx, period, "all"); err != nil {
			return reports, err
		}
	}
	if areas["Audience"] {
		if reports.audience, err = AudienceReport(ctx, period); err != nil {
			return reports, err
		}
	}
	if areas["Rep activity"] {
		if reports.reps, err = RepReport(ctx, period); err != nil {
			return reports, err
		}
	}
	if areas["Lifecycle"] {
		reports.funnel, err = FunnelReport(ctx, period)
	}

	return reports, err
}

func share(part, whole int) float64 {
	if whole == 0 {
		return 0
	}

	return float64(part) / float64(whole)
}

var metricAreas = map[string]string{
	"email_sent": "Email", "email_open_rate": "Email", "email_click_rate": "Email", "email_engagement": "Email",
	"email_problems": "Email", "broadcast_performance": "Email",
	"contacts_total": "Audience", "contacts_added": "Audience", "list_sizes": "Audience",
	"rep_activity": "Rep activity", "sequence_replies": "Rep activity", "tasks_completed": "Rep activity",
	"lifecycle_funnel": "Lifecycle", "new_customers": "Lifecycle", "lead_to_customer": "Lifecycle",
}

// WidgetMetrics are the metrics the dashboard's widgets show, for people who can't change them.
func WidgetMetrics(ctx context.Context, period Period, widgets []models.DashboardWidget) ([]Metric, error) {
	used := map[string]bool{}
	for _, widget := range widgets {
		used[widget.Metric] = true
	}

	return metricsFor(ctx, period, func(key string) bool { return used[key] })
}

// DashboardMetrics are all the metrics a widget can show.
func DashboardMetrics(ctx context.Context, period Period) ([]Metric, error) {
	return metricsFor(ctx, period, func(string) bool { return true })
}

// metricsFor runs the reports the wanted metrics need, for the period and the one before it.
func metricsFor(ctx context.Context, period Period, wanted func(key string) bool) ([]Metric, error) {
	areas := map[string]bool{}
	for key, area := range metricAreas {
		if wanted(key) {
			areas[area] = true
		}
	}
	now, err := runReports(ctx, period, areas)
	if err != nil {
		return nil, err
	}
	before, err := runReports(ctx, period.Previous(), areas)
	if err != nil {
		return nil, err
	}
	number := func(value, previous int) *MetricStat {
		return &MetricStat{Value: float64(value), Previous: float64(previous), Format: "number"}
	}
	percent := func(value, previous float64) *MetricStat {
		return &MetricStat{Value: value, Previous: previous, Format: "percent"}
	}
	emailChart := func(keys ...string) *MetricChart {
		labels := map[string]string{"sent": "Sent", "opens": "Opens", "clicks": "Clicks", "bounces": "Bounces", "unsubscribes": "Unsubscribes", "complaints": "Spam complaints"}
		chart := &MetricChart{Index: "label", Rows: []map[string]any{}}
		for _, key := range keys {
			chart.Categories = append(chart.Categories, ChartCategory{Key: key, Label: labels[key]})
		}
		for _, point := range now.email.Daily {
			values := map[string]any{"label": point.Label, "sent": point.Sent, "opens": point.OpensHuman, "clicks": point.Clicks,
				"bounces": point.Bounces, "unsubscribes": point.Unsubscribes, "complaints": point.Complaints}
			row := map[string]any{"label": point.Label}
			for _, key := range keys {
				row[key] = values[key]
			}
			chart.Rows = append(chart.Rows, row)
		}
		return chart
	}

	broadcastRows := []map[string]any{}
	for _, broadcast := range now.email.Broadcasts {
		broadcastRows = append(broadcastRows, map[string]any{"name": broadcast.Name, "sent": broadcast.Sent,
			"open_rate": broadcast.OpenRate, "click_rate": broadcast.ClickRate, "unsubscribes": broadcast.Unsubscribes})
	}
	contactRows := []map[string]any{}
	for _, point := range now.audience.Contacts {
		contactRows = append(contactRows, map[string]any{"label": point.Label, "contacts": point.Contacts})
	}
	listRows := []map[string]any{}
	for _, list := range now.audience.Lists {
		listRows = append(listRows, map[string]any{"name": list.Name, "end": list.End, "joined": list.Joined, "left": list.Left})
	}

	teamNames := map[int64]string{}
	for _, team := range now.reps.Teams {
		teamNames[team.ID] = team.Name
	}
	repChart, repTable := []map[string]any{}, []map[string]any{}
	replies, tasks, priorReplies, priorTasks := 0, 0, 0, 0
	for _, rep := range now.reps.Reps {
		repChart = append(repChart, map[string]any{"name": rep.Name, "emails_sent": rep.EmailsSent, "replies": rep.Replies})
		var replyRate any
		if rep.EmailsSent > 0 {
			replyRate = share(rep.Replies, rep.EmailsSent)
		}
		repTable = append(repTable, map[string]any{"name": rep.Name, "team": teamNames[rep.TeamID], "emails_sent": rep.EmailsSent,
			"reply_rate": replyRate, "tasks_completed": rep.TasksCompleted, "leads_worked": rep.LeadsWorked})
		replies += rep.Replies
		tasks += rep.TasksCompleted
	}
	for _, rep := range before.reps.Reps {
		priorReplies += rep.Replies
		priorTasks += rep.TasksCompleted
	}

	funnelChart, funnelTable := []map[string]any{}, []map[string]any{}
	stageEntered := func(report FunnelAnalytics, stage models.LifecycleStage) int {
		for _, row := range report.Stages {
			if row.Stage == stage {
				return row.Entered
			}
		}
		return 0
	}
	for _, stage := range now.funnel.Stages {
		label := stageLabel(stage.Stage)
		funnelChart = append(funnelChart, map[string]any{"stage": label, "entered": stage.Entered})
		var conversion any
		if stage.Converted != nil && stage.Entered > 0 {
			conversion = share(*stage.Converted, stage.Entered)
		}
		funnelTable = append(funnelTable, map[string]any{"stage": label, "entered": stage.Entered, "conversion": conversion, "median_days": stage.MedianDays})
	}

	metrics := []Metric{
		{Key: "email_sent", Label: "Emails sent", Area: "Email", Summary: "Broadcast and drip campaign emails sent.",
			Stat: number(now.email.Totals.Sent, before.email.Totals.Sent), Chart: emailChart("sent")},
		{Key: "email_open_rate", Label: "Open rate", Area: "Email", Summary: "Unique opens as a share of delivered emails, likely machine opens excluded.",
			Stat: percent(share(now.email.Totals.UniqueOpensHuman, now.email.Totals.Delivered), share(before.email.Totals.UniqueOpensHuman, before.email.Totals.Delivered))},
		{Key: "email_click_rate", Label: "Click rate", Area: "Email", Summary: "Unique clicks as a share of delivered emails.",
			Stat: percent(share(now.email.Totals.UniqueClicks, now.email.Totals.Delivered), share(before.email.Totals.UniqueClicks, before.email.Totals.Delivered))},
		{Key: "email_engagement", Label: "Sends, opens and clicks", Area: "Email", Summary: "Emails sent, unique opens and unique clicks, likely machine opens excluded.",
			Chart: emailChart("sent", "opens", "clicks")},
		{Key: "email_problems", Label: "Bounces and unsubscribes", Area: "Email", Summary: "Bounces, unsubscribes and spam complaints.",
			Chart: func() *MetricChart {
				c := emailChart("bounces", "unsubscribes", "complaints")
				c.Stacked = true
				return c
			}()},
		{Key: "broadcast_performance", Label: "Broadcasts", Area: "Email", Summary: "Broadcasts started in this period with open and click rates.",
			Table: &MetricTable{Columns: []MetricColumn{{"name", "Broadcast", "text"}, {"sent", "Sent", "number"}, {"open_rate", "Open rate", "percent"},
				{"click_rate", "Click rate", "percent"}, {"unsubscribes", "Unsubscribes", "number"}}, Rows: broadcastRows}},
		{Key: "contacts_total", Label: "Contacts", Area: "Audience", Summary: "Total contacts at the end of each period.",
			Stat:  number(lastContacts(now.audience), lastContacts(before.audience)),
			Chart: &MetricChart{Index: "label", Categories: []ChartCategory{{"contacts", "Contacts"}}, Rows: contactRows}},
		{Key: "contacts_added", Label: "Contacts added", Area: "Audience", Summary: "New contacts created by import, forms, the API or by hand.",
			Stat: number(now.audience.Totals.Added, before.audience.Totals.Added)},
		{Key: "list_sizes", Label: "List and segment size", Area: "Audience", Summary: "Member count from membership history for the largest lists and segments.",
			Chart: &MetricChart{Index: "label", Categories: now.audience.ListGrowth.Categories, Rows: now.audience.ListGrowth.Rows},
			Table: &MetricTable{Columns: []MetricColumn{{"name", "List or segment", "text"}, {"end", "Members", "number"}, {"joined", "Joined", "number"},
				{"left", "Left", "number"}}, Rows: listRows}},
		{Key: "rep_activity", Label: "Rep activity", Area: "Rep activity", Summary: "Sequence emails sent and replies received per rep.",
			Chart: &MetricChart{Index: "name", Categories: []ChartCategory{{"emails_sent", "Sequence emails"}, {"replies", "Replies"}}, Rows: repChart},
			Table: &MetricTable{Columns: []MetricColumn{{"name", "Rep", "text"}, {"team", "Team", "text"}, {"emails_sent", "Sequence emails", "number"},
				{"reply_rate", "Reply rate", "percent"}, {"tasks_completed", "Tasks done", "number"}, {"leads_worked", "Leads worked", "number"}}, Rows: repTable}},
		{Key: "sequence_replies", Label: "Sequence replies", Area: "Rep activity", Summary: "Replies to sequence emails across all teams.",
			Stat: number(replies, priorReplies)},
		{Key: "tasks_completed", Label: "Tasks completed", Area: "Rep activity", Summary: "Call, email and to-do tasks completed across all teams.",
			Stat: number(tasks, priorTasks)},
		{Key: "lifecycle_funnel", Label: "Lifecycle funnel", Area: "Lifecycle", Summary: "Contacts entering each lifecycle stage, from subscriber to customer.",
			Chart: &MetricChart{Index: "stage", Categories: []ChartCategory{{"entered", "Entered stage"}}, Rows: funnelChart},
			Table: &MetricTable{Columns: []MetricColumn{{"stage", "Stage", "text"}, {"entered", "Entered", "number"}, {"conversion", "To next stage", "percent"},
				{"median_days", "Median time", "days"}}, Rows: funnelTable}},
		{Key: "new_customers", Label: "New customers", Area: "Lifecycle", Summary: "Contacts that moved to the customer stage.",
			Stat: number(stageEntered(now.funnel, models.Customer), stageEntered(before.funnel, models.Customer))},
		{Key: "lead_to_customer", Label: "Lead to customer", Area: "Lifecycle", Summary: "New leads that became customers.",
			Stat: percent(share(now.funnel.LeadsWonOver, now.funnel.NewLeads), share(before.funnel.LeadsWonOver, before.funnel.NewLeads))},
	}

	return slices.DeleteFunc(metrics, func(metric Metric) bool { return !wanted(metric.Key) }), nil
}

func lastContacts(report AudienceAnalytics) int {
	if len(report.Contacts) == 0 {
		return 0
	}

	return report.Contacts[len(report.Contacts)-1].Contacts
}

func stageLabel(stage models.LifecycleStage) string {
	labels := map[models.LifecycleStage]string{models.MQL: "MQL", models.SQL: "SQL"}
	if label, ok := labels[stage]; ok {
		return label
	}

	return strings.ToUpper(string(stage[:1])) + string(stage[1:])
}

type DashboardSummary struct {
	ID           int64                   `json:"id"`
	Name         string                  `json:"name"`
	WidgetsCount int                     `json:"widgets_count"`
	Owner        TeamManager             `json:"owner"`
	Sharing      models.DashboardSharing `json:"sharing"`
	Team         *ChartTeam              `json:"team"`
	UpdatedAt    string                  `json:"updated_at"`
}

type ChartTeam struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// VisibleDashboards splits the dashboards the user can see into their own and the ones shared with them.
func VisibleDashboards(ctx context.Context, user *models.User) (mine, shared []DashboardSummary, err error) {
	dashboards, err := model.Query[models.Dashboard]().With("owner", "widgets").
		WhereGroup(func(q *model.Builder[models.Dashboard]) *model.Builder[models.Dashboard] {
			return q.WhereEq("owner_id", user.ID).OrWhereNe("sharing", models.SharedPrivately)
		}).OrderByDesc("updated_at").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	teams, err := teamNames(ctx)
	if err != nil {
		return nil, nil, err
	}
	mine, shared = []DashboardSummary{}, []DashboardSummary{}
	for _, dashboard := range dashboards {
		if !dashboard.VisibleTo(user) {
			continue
		}
		summary := Summarize(&dashboard, teams)
		if dashboard.OwnerID == user.ID {
			mine = append(mine, summary)
		} else {
			shared = append(shared, summary)
		}
	}

	return mine, shared, nil
}

func teamNames(ctx context.Context) (map[int64]string, error) {
	teams, _, err := Teams(ctx)
	names := map[int64]string{}
	for _, team := range teams {
		names[team.ID] = team.Name
	}

	return names, err
}

// Summarize needs the dashboard's owner and widgets loaded.
func Summarize(dashboard *models.Dashboard, teams map[int64]string) DashboardSummary {
	summary := DashboardSummary{
		ID: dashboard.ID, Name: dashboard.Name, WidgetsCount: len(dashboard.Widgets),
		Owner:   TeamManager{ID: dashboard.Owner.ID, Name: dashboard.Owner.Name},
		Sharing: dashboard.Sharing, UpdatedAt: dashboard.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if dashboard.Sharing == models.SharedWithTeam && dashboard.TeamID != nil {
		summary.Team = &ChartTeam{ID: *dashboard.TeamID, Name: teams[*dashboard.TeamID]}
	}

	return summary
}

type DashboardChoice struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	WidgetsCount int    `json:"widgets_count"`
}

// EditableDashboards are the user's own dashboards, which the analytics page can add widgets to.
func EditableDashboards(ctx context.Context, user *models.User) ([]DashboardChoice, error) {
	dashboards, err := model.Query[models.Dashboard]().With("widgets").WhereEq("owner_id", user.ID).OrderBy("name").Get(ctx)
	choices := []DashboardChoice{}
	for _, dashboard := range dashboards {
		choices = append(choices, DashboardChoice{ID: dashboard.ID, Name: dashboard.Name, WidgetsCount: len(dashboard.Widgets)})
	}

	return choices, err
}

// ShareableTeams are the teams the user may share a dashboard with: any team for admins, their own for managers.
func ShareableTeams(ctx context.Context, user *models.User) ([]ChartTeam, error) {
	teams, _, err := Teams(ctx)
	if err != nil {
		return nil, err
	}
	shareable := []ChartTeam{}
	for _, team := range teams {
		if user.Role == models.Admin || team.ID == user.ID {
			shareable = append(shareable, ChartTeam{ID: team.ID, Name: team.Name})
		}
	}

	return shareable, nil
}

type WidgetForm struct {
	ID            *int64 `json:"id"`
	Metric        string `json:"metric"`
	Visualization string `json:"visualization"`
	Size          string `json:"size"`
}

func (f *WidgetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Metric, rule.Required),
		rule.Field(&f.Visualization, rule.Required, rule.In(Visualizations...)),
		rule.Field(&f.Size, rule.In(WidgetSizes...)),
	)
}

func widgetValues(dashboardID int64, position int, widget WidgetForm) (db.Values, error) {
	if !ValidWidget(widget.Metric, widget.Visualization) {
		return nil, fmt.Errorf("%s can't be shown as %s", widget.Metric, widget.Visualization)
	}
	size := widget.Size
	if size == "" {
		size = "wide"
		if widget.Visualization == "stat" {
			size = "small"
		}
	}

	return db.Values{"dashboard_id": dashboardID, "metric": widget.Metric, "visualization": widget.Visualization, "size": size, "position": position}, nil
}

// AddWidget puts the widget at the end of the dashboard.
func AddWidget(ctx context.Context, dashboard *models.Dashboard, widget WidgetForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		count, err := db.Table("dashboard_widgets").WhereEq("dashboard_id", dashboard.ID).Count(ctx)
		if err != nil {
			return err
		}
		values, err := widgetValues(dashboard.ID, count, widget)
		if err != nil {
			return err
		}
		if err := db.Table("dashboard_widgets").Insert(ctx, values); err != nil {
			return err
		}

		return model.Update(ctx, dashboard, db.Values{"updated_at": date.Now(ctx)})
	})
}

// SaveLayout replaces the dashboard's widgets with the given ones, in order.
func SaveLayout(ctx context.Context, dashboard *models.Dashboard, widgets []WidgetForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.Table("dashboard_widgets").WhereEq("dashboard_id", dashboard.ID).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		// Widgets keep their IDs so embedded widget URLs keep working.
		kept := []int64{}
		for _, widget := range widgets {
			if widget.ID != nil && slices.Contains(existing, *widget.ID) {
				kept = append(kept, *widget.ID)
			}
		}
		removed := db.Table("dashboard_widgets").WhereEq("dashboard_id", dashboard.ID)
		if len(kept) > 0 {
			removed = removed.WhereNotIn("id", kept)
		}
		if _, err := removed.Delete(ctx); err != nil {
			return err
		}

		for i, widget := range widgets {
			values, err := widgetValues(dashboard.ID, i, widget)
			if err != nil {
				return err
			}
			if widget.ID != nil && slices.Contains(kept, *widget.ID) {
				_, err = db.Table("dashboard_widgets").WhereEq("id", *widget.ID).Update(ctx, values)
			} else {
				err = db.Table("dashboard_widgets").Insert(ctx, values)
			}
			if err != nil {
				return err
			}
		}

		return model.Update(ctx, dashboard, db.Values{"updated_at": date.Now(ctx)})
	})
}

// DuplicateDashboard copies the dashboard and its widgets into a private dashboard the user owns.
func DuplicateDashboard(ctx context.Context, dashboard *models.Dashboard, user *models.User) (*models.Dashboard, error) {
	copied := &models.Dashboard{OwnerID: user.ID, Name: truncate(dashboard.Name, 248) + " (copy)", Sharing: models.SharedPrivately}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, copied); err != nil {
			return err
		}
		SortWidgets(dashboard)
		widgets := []WidgetForm{}
		for _, widget := range dashboard.Widgets {
			widgets = append(widgets, WidgetForm{Metric: widget.Metric, Visualization: widget.Visualization, Size: widget.Size})
		}
		return SaveLayout(ctx, copied, widgets)
	})

	return copied, err
}

// SortWidgets orders loaded widgets by position.
func SortWidgets(dashboard *models.Dashboard) {
	slices.SortFunc(dashboard.Widgets, func(a, b models.DashboardWidget) int { return a.Position - b.Position })
}
