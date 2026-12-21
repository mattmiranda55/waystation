// Package dashboardsharing publishes a dashboard to a team or everyone, or makes it private again.
package dashboardsharing

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Sharing struct {
	Sharing models.DashboardSharing `json:"sharing"`
	TeamID  *int64                  `json:"team_id"`
}

func (f *Sharing) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sharing, rule.Required, rule.In(models.DashboardSharings...)),
	)
}

func Update(r *web.Request) *web.Response {
	dashboard, err := model.FromRoute[models.Dashboard](r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ShareDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Sharing]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	values := db.Values{"sharing": string(form.Sharing), "team_id": nil}
	switch form.Sharing {
	case models.SharedWithEveryone:
		if user.Role != models.Admin {
			return web.Invalid("sharing", "Only admins can share a dashboard with everyone.")
		}
	case models.SharedWithTeam:
		teams, err := actions.ShareableTeams(r, user)
		if err != nil {
			return web.Fail(err)
		}
		allowed := false
		for _, team := range teams {
			allowed = allowed || (form.TeamID != nil && team.ID == *form.TeamID)
		}
		if !allowed {
			return web.Invalid("team_id", "Choose a team from the list.")
		}
		values["team_id"] = *form.TeamID
	}
	if err := model.Update(r, &dashboard, values); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Sharing saved", "color": "success"})

	return web.Back()
}
