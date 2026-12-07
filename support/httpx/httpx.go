// Package httpx holds small helpers shared by handlers.
package httpx

import (
	"go.laravel.com/web"

	"app/models"
)

// User returns the signed-in user, or a 403 response when there is none.
func User(r *web.Request) (*models.User, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, web.Abort(403)
	}
	return user, nil
}

// JSONError renders a JSON error body with the given status.
func JSONError(status int, code string) *web.Response {
	return web.JSON(map[string]string{"error": code}).WithStatus(status)
}

// WantsJSON reports whether the caller expects a JSON response.
func WantsJSON(r *web.Request) bool {
	return r.ExpectsJSON() || r.IsJSON() || r.IsAJAX()
}
