// Package slacksettings shows the Slack connection, its channel rules, people and message buttons.
package slacksettings

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const manifest = `display_information:
  name: Waystation
features:
  bot_user:
    display_name: Waystation
    always_online: true
  slash_commands:
    - command: %[1]s
      url: %[2]s
      description: Look up a contact or company
      usage_hint: email, name or company
      should_escape: false
oauth_config:
  scopes:
    bot:
      - chat:write
      - commands
      - channels:read
      - groups:read
      - users:read
      - users:read.email
settings:
  interactivity:
    is_enabled: true
    request_url: %[3]s
`

var buttons = []map[string]any{
	{"key": models.ClaimLeadAction, "label": "Claim lead", "icon": "i-lucide-hand", "appears_on": []string{"New lead"}},
	{"key": models.AssignLeadAction, "label": "Assign lead", "icon": "i-lucide-user-round-plus", "appears_on": []string{"New lead", "Lead assigned", "Lookup"}},
	{"key": models.CompleteTaskAction, "label": "Complete task", "icon": "i-lucide-circle-check", "appears_on": []string{"Task overdue"}},
	{"key": models.EnrollAction, "label": "Enroll in sequence", "icon": "i-lucide-route", "appears_on": []string{"Reply received", "Lookup"}},
}

func Show(r *web.Request) *web.Response {
	props := inertia.Props{
		"connected": actions.SlackReady(r),
		"problem":   nil,
		"workspace": nil,
		"setup": map[string]any{
			"manifest":  fmt.Sprintf(manifest, actions.SlackCommand, urls.To(r, "/slack/commands"), urls.To(r, "/slack/interactions")),
			"slack_url": "https://api.slack.com/apps?new_app=1",
		},
		"events":   models.SlackEvents,
		"channels": []actions.SlackChannel{},
		"rules":    []models.SlackRule{},
		"people":   []models.SlackUser{},
		"command":  actions.SlackCommand,
		"actions":  []map[string]any{},
	}
	if !actions.SlackReady(r) {
		return inertia.Render("Settings/Slack", props)
	}

	workspace, err := actions.CurrentSlackWorkspace(r)
	var refused *actions.SlackError
	if errors.As(err, &refused) {
		props["problem"] = refused.Code
		return inertia.Render("Settings/Slack", props)
	}
	if err != nil {
		return web.Fail(err)
	}
	props["workspace"] = workspace

	channels, err := actions.SlackChannels(r)
	if err != nil {
		return web.Fail(err)
	}
	rules, err := model.Query[models.SlackRule]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	people, err := model.Query[models.SlackUser]().With("user").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	states := make([]map[string]any, len(buttons))
	for i, button := range buttons {
		states[i] = map[string]any{"enabled": settings.AllowsSlack(button["key"].(string))}
		for key, value := range button {
			states[i][key] = value
		}
	}

	props["channels"] = channels
	props["rules"] = rules
	props["people"] = people
	props["actions"] = states

	return inertia.Render("Settings/Slack", props)
}
