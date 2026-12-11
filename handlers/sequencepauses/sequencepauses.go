// Package sequencepauses pauses an active sequence and resumes it.
package sequencepauses

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setStatus(r, models.SequenceActive, models.SequencePaused, "Sequence paused")
}

func Destroy(r *web.Request) *web.Response {
	return setStatus(r, models.SequencePaused, models.SequenceActive, "Sequence resumed")
}

func setStatus(r *web.Request, from, to models.SequenceStatus, title string) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSequence(&sequence)); err != nil {
		return web.Fail(err)
	}
	if sequence.Status != from {
		return web.Back()
	}

	if err := model.Update(r, &sequence, db.Values{"status": string(to)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
