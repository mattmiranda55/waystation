package middleware

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Admin lets only admins through. Settings pages sit behind it.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

// Marketing lets admins, managers and marketing users through.
type Marketing struct{}

func (Marketing) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).CanManageMarketing() {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

// TrackActivity records when each user was last active, at most every five minutes. Open pages check the bell by
// themselves, so that request doesn't count.
type TrackActivity struct{}

func (TrackActivity) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)
	stale := user.LastActiveAt == nil || now.Sub(*user.LastActiveAt) >= 5*time.Minute
	if stale && r.URL.Path != "/notifications" {
		_, err := model.Query[models.User]().WhereEq("id", user.ID).Update(r, db.Values{"last_active_at": now})
		if err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}
