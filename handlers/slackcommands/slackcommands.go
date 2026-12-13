// Package slackcommands answers the /waystation slash command with a reply only the person who ran it sees.
package slackcommands

import (
	"io"
	"net/http"
	"net/url"

	"go.laravel.com/slack"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return web.Fail(err)
	}
	if !actions.VerifySlackRequest(r, r.Header, body) {
		return web.Abortf(http.StatusUnauthorized, "The request isn't signed by Slack.")
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		return web.Abortf(http.StatusBadRequest, "The command is malformed.")
	}

	user, err := actions.SlackUserFor(r, form.Get("user_id"))
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.JSON(slack.Message{Text: actions.UnknownSlackUser})
	}

	message, err := actions.SlackSearch(r, form.Get("text"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(message)
}
