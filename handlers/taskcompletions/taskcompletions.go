// Package taskcompletions marks tasks done, and undoes it.
package taskcompletions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setCompletedAt(r, new(date.Now(r)))
}

func Destroy(r *web.Request) *web.Response {
	return setCompletedAt(r, nil)
}

func setCompletedAt(r *web.Request, at *time.Time) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{"completed_at": at}); err != nil {
		return web.Fail(err)
	}
	if at != nil {
		if err := actions.ContinueAfterTask(r, &task); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
