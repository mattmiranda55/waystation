package companies

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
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
	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[desc]
	switch column {
	case "name":
		query = query.OrderByDirection("normalized_name", direction)
	case "contacts_count":
		count := db.Table("contacts").
			SelectRaw("count(*)").
			WhereNull("hidden_at").
			WhereColumn("contacts.company_id", "=", "companies.id")
		if desc {
			query = query.OrderBySubDesc(count)
		} else {
			query = query.OrderBySub(count)
		}
	case "last_activity_at":
		latest := db.Table("contacts").
			Select("last_activity_at").
			WhereColumn("contacts.company_id", "=", "companies.id").
			WhereNull("hidden_at").
			WhereNotNull("last_activity_at").
			OrderByDesc("last_activity_at").
			Limit(1)
		// Databases disagree on where NULL sorts and the builder can't order by a subquery being NULL, so this line is raw.
		query = query.OrderByRaw("not exists (select 1 from contacts where contacts.company_id = companies.id and hidden_at is null and last_activity_at is not null)")
		if desc {
			query = query.OrderBySubDesc(latest)
		} else {
			query = query.OrderBySub(latest)
		}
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

func Update(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateCompany(&company)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.CompanyChanges]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateCompany(r, &company, form); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Company saved", "color": "success"})

	return web.Back()
}

// Destroy deletes the company. Its contacts stay, with no company.
func Destroy(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteCompany(&company)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &company); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Deleted " + company.Name})

	return web.Redirect("/companies")
}

type contact struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	JobTitle       *string               `json:"job_title"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	Owner          *props.Ref            `json:"owner"`
	LastActivityAt *time.Time            `json:"last_activity_at"`
	Suppressed     bool                  `json:"suppressed"`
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
	company, err := model.Query[models.Company]().With("owner").WithCountQuery("contacts", models.VisibleContacts).FromRoute(r, "company")
	if err != nil {
		return web.Fail(err)
	}

	custom, err := props.CustomValues(r, models.CompanyField, company.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}

	fields, err := props.CustomInputs(r, models.CompanyField, company.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}
	canEdit, err := auth.Can(r, models.UpdateCompany(&company))
	if err != nil {
		return web.Fail(err)
	}
	owners, err := props.Owners(r)
	if err != nil {
		return web.Fail(err)
	}

	everyone, err := model.Query[models.Contact]().
		With("owner").
		WhereNull("hidden_at").
		WhereEq("company_id", company.ID).
		Scope(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return order.NullsLast(q, "last_activity_at", db.Desc)
		}).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	suppressed, err := actions.SuppressedContacts(r, everyone[:min(len(everyone), 10)])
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
				Suppressed:     suppressed[person.ID],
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
		"can_edit":    canEdit,
		"fields":      fields,
		"owners":      owners,
		"stageCounts": props.StageCounts(counts),
		"contacts":    recent,
		"orgChart":    chart,
		"activity":    latest,
	})
}

// Filtered is the companies the filters match, with their owner, contact count and latest contact activity.
func Filtered(filters Filters) *model.Builder[models.Company] {
	query := model.Query[models.Company]().With("owner").WithCountQuery("contacts", models.VisibleContacts).WithMax("visible_contacts", "last_activity_at")
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Company]) *model.Builder[models.Company] {
			return q.WhereLike("name", pattern, false).OrWhereLike("domain", pattern, false)
		})
	}

	return query
}
