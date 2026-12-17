package dripcampaigns

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/props"
	"app/support/tables"
)

// ContactFilters narrow the drip campaign's contact table. Group is "all", "none" for contacts in no group, or a
// group number.
type ContactFilters struct {
	Status  string `json:"status"`
	Group   string `json:"group"`
	Search  string `json:"search"`
	PerPage int    `json:"per_page"`
}

func (f *ContactFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", "active", "finished", "left", "removed")),
		rule.Field(&f.Group, rule.Regex(`^(all|none|[1-9][0-9]?)$`)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

type contactRow struct {
	ID         int64                       `json:"id"`
	Contact    props.Ref                   `json:"contact"`
	Email      string                      `json:"email"`
	Status     models.DripEnrollmentStatus `json:"status"`
	Group      *int                        `json:"group"`
	StartedAt  time.Time                   `json:"started_at"`
	NextSendAt *time.Time                  `json:"next_send_at"`
}

func contactPage(r *web.Request, drip *models.DripCampaign, filters ContactFilters) (tables.Page[contactRow], error) {
	query := model.Query[models.DripEnrollment]().With("contact").WhereEq("drip_campaign_id", drip.ID)
	if filters.Status != "all" {
		query = query.WhereEq("status", filters.Status)
	}
	switch filters.Group {
	case "all":
	case "none":
		query = query.WhereNull("stagger_group")
	default:
		group, err := strconv.Atoi(filters.Group)
		if err != nil {
			return tables.Page[contactRow]{}, err
		}
		query = query.WhereEq("stagger_group", group)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereIn("contact_id", db.Table("contacts").Select("id").WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		}))
	}
	enrollments, err := query.OrderBy("started_at").OrderBy("id").Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return tables.Page[contactRow]{}, err
	}

	return tables.From(enrollments, func(enrollment models.DripEnrollment) contactRow {
		return contactRow{
			ID:         enrollment.ID,
			Contact:    props.Ref{ID: enrollment.Contact.ID, Name: enrollment.Contact.DisplayName()},
			Email:      enrollment.Contact.Email,
			Status:     enrollment.Status,
			Group:      enrollment.StaggerGroup,
			StartedAt:  enrollment.StartedAt,
			NextSendAt: enrollment.NextSendAt,
		}
	}), nil
}

// groupStats breaks one email's results down by stagger group, with contacts in no group last when there are any.
func groupStats(ctx context.Context, drip *models.DripCampaign, emailID int64, ungrouped bool) ([]map[string]any, error) {
	enrollments := func() *db.Query {
		return db.Table("drip_enrollments").Select("id").WhereEq("drip_campaign_id", drip.ID)
	}
	deliveries := func(in *db.Query) *db.Query {
		return db.Table("drip_deliveries").WhereEq("drip_email_id", emailID).WhereIn("drip_enrollment_id", in)
	}
	rows := []map[string]any{}
	for group := 1; group <= drip.StaggerGroups; group++ {
		stats, err := emailStats(ctx, deliveries(enrollments().WhereEq("stagger_group", group)))
		if err != nil {
			return nil, err
		}
		stats["group"] = group
		rows = append(rows, stats)
	}
	if ungrouped {
		stats, err := emailStats(ctx, deliveries(enrollments().WhereNull("stagger_group")))
		if err != nil {
			return nil, err
		}
		stats["group"] = nil
		rows = append(rows, stats)
	}

	return rows, nil
}
