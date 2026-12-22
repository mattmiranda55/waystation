// Package notifications lists what the bell shows the signed-in user and opens each entry's page.
package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	latest, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"unread": unread, "notifications": latest})
}

// Show marks the notification read and opens the page it's about.
func Show(r *web.Request) *web.Response {
	notification, err := model.Query[models.Notification]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "notification")
	if err != nil {
		return web.Fail(err)
	}
	if notification.ReadAt == nil {
		if err := model.Update(r, &notification, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect(notification.Path)
}
