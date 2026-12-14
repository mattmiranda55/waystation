// Package imports lists imports and shows each one's report.
package imports

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"slices"

	"app/actions"
	"app/models"
	"app/support/tables"
)

func Index(r *web.Request) *web.Response {
	imports, err := model.Query[models.Import]().With("user").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lists, err := model.Query[models.List]().WhereEq("kind", models.StaticList).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	listOptions := []map[string]any{}
	for _, list := range lists {
		listOptions = append(listOptions, map[string]any{"id": list.ID, "name": list.Name})
	}

	fields, err := actions.MappingFields(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := []map[string]any{}
	for _, imp := range imports {
		rows = append(rows, importRow(r, imp))
	}

	return inertia.Render("Settings/Imports", inertia.Props{
		"imports": rows,
		"lists":   listOptions,
		"fields":  fields,
	})
}

type SkipFilters struct {
	Reason  string `json:"reason"`
	PerPage int    `json:"per_page"`
}

func (f *SkipFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)))
}

func Show(r *web.Request) *web.Response {
	imp, err := model.FromRoute[models.Import](r, "import")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &imp, "user"); err != nil {
		return web.Fail(err)
	}

	filters := SkipFilters{Reason: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	skipReasons, err := db.Table("import_skips").WhereEq("import_id", imp.ID).Distinct().Pluck[models.SkipReason](r, "reason")
	if err != nil {
		return web.Fail(err)
	}
	reasons := []map[string]any{}
	for _, reason := range skipReasons {
		count, err := db.Table("import_skips").WhereEq("import_id", imp.ID).WhereEq("reason", reason).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		reasons = append(reasons, map[string]any{"value": reason, "label": reason.Label(), "count": count})
	}
	slices.SortStableFunc(reasons, func(a, b map[string]any) int { return b["count"].(int) - a["count"].(int) })

	skips := model.Query[models.ImportSkip]().WhereEq("import_id", imp.ID).OrderBy("id")
	if filters.Reason != "all" {
		skips = skips.WhereEq("reason", filters.Reason)
	}
	skipped, err := skips.Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	owners, err := ownerRows(r, imp)
	if err != nil {
		return web.Fail(err)
	}

	breakdown := imp.Breakdown.V
	if breakdown == nil {
		breakdown = []models.ImportTally{}
	}

	return inertia.Render("ImportReports/Show", inertia.Props{
		"report":    importRow(r, imp),
		"breakdown": breakdown,
		"owners":    owners,
		"reasons":   reasons,
		"filters":   filters,
		"skipped": tables.From(skipped, func(skip models.ImportSkip) map[string]any {
			return map[string]any{
				"id":        skip.ID,
				"record":    skip.Record,
				"type":      skip.Type,
				"source_id": skip.SourceID,
				"reason":    skip.Reason.Label(),
				"detail":    skip.Detail,
			}
		}),
	})
}

func ownerRows(r *web.Request, imp models.Import) ([]map[string]any, error) {
	rows := []map[string]any{}
	if imp.Owners == nil {
		return rows, nil
	}

	ids := []int64{}
	for _, owner := range imp.Owners.V {
		if owner.UserID != nil {
			ids = append(ids, *owner.UserID)
		}
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, user := range users {
		names[user.ID] = user.Name
	}

	for _, owner := range imp.Owners.V {
		var user any
		if owner.UserID != nil {
			user = map[string]any{"id": *owner.UserID, "name": names[*owner.UserID]}
		}
		rows = append(rows, map[string]any{"source_email": owner.SourceEmail, "user": user, "contacts": owner.Contacts})
	}

	return rows, nil
}

func importRow(r *web.Request, imp models.Import) map[string]any {
	var startedBy any
	if imp.User != nil {
		startedBy = map[string]any{"id": imp.User.ID, "name": imp.User.Name}
	}

	status := string(imp.Status)
	if imp.Status == models.ImportRunning && date.Now(r).Sub(imp.UpdatedAt) >= actions.ImportStallInterval {
		status = "stalled"
	}

	return map[string]any{
		"id":          imp.ID,
		"source":      imp.Source,
		"name":        imp.Name,
		"status":      status,
		"progress":    imp.Progress,
		"started_by":  startedBy,
		"started_at":  imp.StartedAt,
		"finished_at": imp.FinishedAt,
		"error":       imp.Error,
		"counts": map[string]int{
			"created":    imp.Created,
			"updated":    imp.Updated,
			"skipped":    imp.Skipped,
			"suppressed": imp.Suppressed,
		},
	}
}
