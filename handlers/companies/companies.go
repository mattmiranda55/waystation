package companies

import (
	"fmt"
	"slices"
	"strings"
	"time"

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

var sorts = []string{"name", "-name", "contacts_count", "-contacts_count", "last_activity_at", "-last_activity_at"}

type Filters struct {
	Search  string `json:"search"`
	Sort    string `json:"sort"`
	PerPage int    `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sort, rule.In(sorts...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

type row struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Domain         *string    `json:"domain"`
	ContactsCount  int        `json:"contacts_count"`
	Owner          *props.Ref `json:"owner"`
	LastActivityAt *time.Time `json:"last_activity_at"`
}

var ExportColumns = []props.ExportColumn{
	{Key: "name", Label: "Name"},
	{Key: "domain", Label: "Domain"},
	{Key: "owner", Label: "Owner"},
	{Key: "contacts_count", Label: "Contacts"},
	{Key: "created_at", Label: "Created"},
	{Key: "last_activity_at", Label: "Last activity"},
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Sort: "name", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := Filtered(filters)

	column, desc := strings.CutPrefix(filters.Sort, "-")
	direction := map[bool]string{false: "asc", true: "desc"}[desc]
	switch column {
	case "name":
		query = query.OrderByRaw("lower(name) " + direction)
	case "contacts_count":
		if desc {
			query = query.OrderByCountDesc("contacts")
		} else {
			query = query.OrderByCount("contacts")
		}
	case "last_activity_at":
		query = query.OrderByRaw("(select max(last_activity_at) from contacts where contacts.company_id = companies.id) " + direction + " nulls last")
	}

	paginator, err := query.OrderBy("id").Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	columns, err := props.ExportColumns(r, models.CompanyField, ExportColumns)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Companies/Index", inertia.Props{
		"filters":       filters,
		"exportColumns": columns,
		"companies": tables.From(paginator, func(company models.Company) row {
			return row{
				ID:             company.ID,
				Name:           company.Name,
				Domain:         company.Domain,
				ContactsCount:  *company.ContactsCount,
				Owner:          props.UserRef(company.Owner),
				LastActivityAt: company.LastActivityAt,
			}
		}),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.NewCompany]()
	if err != nil {
		return web.Fail(err)
	}

	company, err := actions.CreateCompany(r, form)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Company created", "color": "success"})

	return web.Redirect(fmt.Sprintf("/companies/%d", company.ID))
}

type contact struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	JobTitle       *string               `json:"job_title"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	Owner          *props.Ref            `json:"owner"`
	LastActivityAt *time.Time            `json:"last_activity_at"`
}

type chartContact struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	JobTitle    *string `json:"job_title"`
	ReportsToID *int64  `json:"reports_to_id"`
}

type activity struct {
	ID      int64     `json:"id"`
	Contact props.Ref `json:"contact"`
	Title   string    `json:"title"`
	At      time.Time `json:"at"`
}

// Show lists a company's most recently active contacts, its whole org chart, and its latest activity.
func Show(r *web.Request) *web.Response {
	company, err := model.Query[models.Company]().With("owner").WithCount("contacts").FromRoute(r, "company")
	if err != nil {
		return web.Fail(err)
	}

	custom, err := props.CustomValues(r, models.CompanyField, company.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}

	everyone, err := model.Query[models.Contact]().
		With("owner").
		WhereEq("company_id", company.ID).
		OrderByRaw("last_activity_at desc nulls last").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[models.LifecycleStage]int{}
	chart := make([]chartContact, len(everyone))
	recent := []contact{}
	latest := []activity{}
	for i, person := range everyone {
		counts[person.LifecycleStage]++
		chart[i] = chartContact{ID: person.ID, Name: person.DisplayName(), JobTitle: person.JobTitle, ReportsToID: person.ReportsToID}

		if len(recent) < 10 {
			recent = append(recent, contact{
				ID:             person.ID,
				Name:           person.DisplayName(),
				Email:          person.Email,
				JobTitle:       person.JobTitle,
				LifecycleStage: person.LifecycleStage,
				Owner:          props.UserRef(person.Owner),
				LastActivityAt: person.LastActivityAt,
			})
		}
		if len(latest) < 10 && person.LastActivity != nil {
			latest = append(latest, activity{
				ID:      person.ID,
				Contact: props.Ref{ID: person.ID, Name: person.DisplayName()},
				Title:   strings.ToLower((*person.LastActivity)[:1]) + (*person.LastActivity)[1:],
				At:      *person.LastActivityAt,
			})
		}
	}
	slices.SortStableFunc(chart, func(a, b chartContact) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })

	return inertia.Render("Companies/Show", inertia.Props{
		"company": map[string]any{
			"id":             company.ID,
			"name":           company.Name,
			"domain":         company.Domain,
			"owner":          props.UserRef(company.Owner),
			"created_at":     company.CreatedAt,
			"contacts_count": *company.ContactsCount,
			"custom":         custom,
		},
		"stageCounts": props.StageCounts(counts),
		"contacts":    recent,
		"orgChart":    chart,
		"activity":    latest,
	})
}

// Filtered is the companies the filters match, with their owner, contact count and latest contact activity.
func Filtered(filters Filters) *model.Builder[models.Company] {
	query := model.Query[models.Company]().With("owner").WithCount("contacts").WithMax("contacts", "last_activity_at")
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Company]) *model.Builder[models.Company] {
			return q.WhereLike("name", pattern, false).OrWhereLike("domain", pattern, false)
		})
	}

	return query
}
