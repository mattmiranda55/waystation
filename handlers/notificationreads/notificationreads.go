// Package notificationreads marks everything behind the user's bell as read.
package notificationreads

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	_, err := db.Table("user_notifications").
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
