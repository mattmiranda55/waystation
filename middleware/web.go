package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Admin lets only admins through. Settings pages sit behind it.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
