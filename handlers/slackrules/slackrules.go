// Package slackrules adds, edits and deletes the rules that post events to Slack channels.
package slackrules

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type RuleForm struct {
	Event   string `json:"event"`
	Channel string `json:"channel"`
}

func (f *RuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Event, rule.Message(rule.Required, "Pick an event."), rule.In(models.SlackEventValues()...)),
		rule.Field(&f.Channel, rule.Message(rule.Required, "Pick a channel.")),
	)
}

// channel checks the form against Slack and the other rules, and returns the channel it names.
func (f RuleForm) channel(r *web.Request, ruleID int64) (*actions.SlackChannel, *web.Response) {
	channels, err := actions.SlackChannels(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	var found *actions.SlackChannel
	for _, channel := range channels {
		if channel.ID == f.Channel {
			found = &channel
		}
	}
	if found == nil {
		return nil, web.Invalid("channel", "Pick a channel from the list. Invite the Waystation app to a private channel first.")
	}

	taken, err := model.Query[models.SlackRule]().WhereEq("event", f.Event).WhereEq("channel_id", f.Channel).WhereNe("id", ruleID).Exists(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	if taken {
		return nil, web.Invalid("channel", fmt.Sprintf("%s already posts to #%s.", models.SlackEventLabel(f.Event), found.Name))
	}

	return found, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	channel, problem := form.channel(r, 0)
	if problem != nil {
		return problem
	}

	slackRule := models.SlackRule{Event: form.Event, ChannelID: channel.ID, ChannelName: channel.Name, Active: true}
	if err := model.Create(r, &slackRule); err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("%s now posts to #%s", models.SlackEventLabel(form.Event), channel.Name)
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	slackRule, err := model.FromRoute[models.SlackRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	channel, problem := form.channel(r, slackRule.ID)
	if problem != nil {
		return problem
	}

	err = model.Update(r, &models.SlackRule{ID: slackRule.ID}, db.Values{"event": form.Event, "channel_id": channel.ID, "channel_name": channel.Name})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Rule saved", "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	slackRule, err := model.FromRoute[models.SlackRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &slackRule); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Rule removed", "color": "neutral"})

	return web.Back()
}
