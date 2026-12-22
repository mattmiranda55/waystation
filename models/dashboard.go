package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type DashboardSharing string

const (
	SharedPrivately    DashboardSharing = "private"
	SharedWithTeam     DashboardSharing = "team"
	SharedWithEveryone DashboardSharing = "everyone"
)

var DashboardSharings = []DashboardSharing{SharedPrivately, SharedWithTeam, SharedWithEveryone}

// Dashboard is a user's set of analytics widgets. A shared team dashboard names the team by its manager.
type Dashboard struct {
	ID        int64             `json:"id"`
	OwnerID   int64             `json:"owner_id"`
	Name      string            `json:"name"`
	Sharing   DashboardSharing  `json:"sharing"`
	TeamID    *int64            `json:"team_id"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Owner     *User             `json:"owner,omitzero" model:"belongs_to"`
	Widgets   []DashboardWidget `json:"widgets,omitzero" model:"has_many"`
}

type DashboardWidget struct {
	ID            int64  `json:"id"`
	DashboardID   int64  `json:"-"`
	Metric        string `json:"metric"`
	Visualization string `json:"visualization"`
	Size          string `json:"size"`
	Position      int    `json:"-"`
}

// VisibleTo reports whether the user owns the dashboard or it's shared with them. A team dashboard is shared with
// the team's manager and their direct reports.
func (d *Dashboard) VisibleTo(user *User) bool {
	switch {
	case d.OwnerID == user.ID, d.Sharing == SharedWithEveryone:
		return true
	case d.Sharing == SharedWithTeam && d.TeamID != nil:
		return *d.TeamID == user.ID || (user.ManagerID != nil && *user.ManagerID == *d.TeamID)
	}

	return false
}

func ViewDashboard(dashboard *Dashboard) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(dashboard.VisibleTo(user))
	}
}

// EditDashboard lets only the owner change a dashboard's widgets or delete it. Others duplicate it instead.
func EditDashboard(dashboard *Dashboard) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(dashboard.OwnerID == user.ID)
	}
}

// ShareDashboard lets an owner who is an admin or manager publish their dashboard. An owner who lost that role can
// still make a shared dashboard private.
func ShareDashboard(dashboard *Dashboard) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(dashboard.OwnerID == user.ID && (user.LeadsTeam() || dashboard.Sharing != SharedPrivately))
	}
}
