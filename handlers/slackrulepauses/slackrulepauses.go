// Package slackrulepauses pauses a Slack rule and resumes it.
package slackrulepauses

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setActive(r, false, "paused")
}

func Destroy(r *web.Request) *web.Response {
	return setActive(r, true, "resumed")
}

func setActive(r *web.Request, active bool, verb string) *web.Response {
	slackRule, err := model.FromRoute[models.SlackRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &slackRule, db.Values{"active": active}); err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("%s posts to #%s %s", models.SlackEventLabel(slackRule.Event), slackRule.ChannelName, verb)
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
