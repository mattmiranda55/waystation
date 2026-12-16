package deliveryreviews

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	recipient, err := model.Query[models.BroadcastRecipient]().WhereEq("broadcast_id", broadcast.ID).FromRoute(r, "recipient")
	if err != nil {
		return web.Fail(err)
	}
	closed, err := actions.CloseDeliveryReview(r, &recipient)
	if err != nil {
		return web.Fail(err)
	}
	if closed {
		inertia.Flash(r, "toast", map[string]string{"title": "Review closed without resending", "color": "success"})
	} else {
		inertia.Flash(r, "toast", map[string]string{"title": "This delivery no longer needs review.", "color": "info"})
	}
	return web.Back()
}
