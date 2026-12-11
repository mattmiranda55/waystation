// Package microsoftnotifications receives Graph change notifications for new mail in connected mailboxes.
package microsoftnotifications

import (
	"encoding/json"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	// Graph checks the URL when a subscription is created by posting a token it expects back as plain text.
	if token := r.URL.Query().Get("validationToken"); token != "" {
		return web.Text(token)
	}

	var body struct {
		Value []actions.MailNotification `json:"value"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		return web.Text("Not a Graph notification").WithStatus(http.StatusBadRequest)
	}
	if err := actions.QueueNotifiedInboxes(r, body.Value); err != nil {
		return web.Fail(err)
	}

	return web.NoContent().WithStatus(http.StatusAccepted)
}
