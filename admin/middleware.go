package admin

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// EnsureAdmin restricts web admin routes to authenticated administrator users.
type EnsureAdmin struct{}

func (EnsureAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
