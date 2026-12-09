// Package sesevents receives SES delivery, bounce and complaint events from Amazon SNS.
package sesevents

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.Fail(err)
	}

	var message actions.SNSMessage
	if err := json.Unmarshal(body, &message); err != nil {
		return web.Text("Not an SNS message").WithStatus(http.StatusBadRequest)
	}

	err = actions.VerifySNS(r, &message)
	if errors.Is(err, actions.ErrUntrustedSNS) {
		return web.Text(err.Error()).WithStatus(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	switch message.Type {
	case "SubscriptionConfirmation":
		err = actions.ConfirmSNSSubscription(r, &message)
	case "Notification":
		err = actions.HandleSESEvent(r, message.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
