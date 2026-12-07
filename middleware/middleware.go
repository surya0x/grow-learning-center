// Package middleware holds Grow Learning Center's HTTP middleware:
// hardened security headers, role checks (deny by default) and the MFA gate
// for admin/teacher accounts.
package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// SecurityHeaders overwrites the framework defaults with the stricter set
// required by the PRD: CSP, X-Frame-Options DENY, nosniff and HSTS.
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	return res.
		WithHeader("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'").
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains").
		WithHeader("Referrer-Policy", "strict-origin-when-cross-origin")
}

// RequireRole denies by default: the user must be signed in and hold one of
// the listed roles. Guests are sent to login by auth.Authenticate first;
// here a signed-in user without the role gets 403.
type RequireRole struct {
	Roles []string
}

func (m RequireRole) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(403)
	}
	if !user.Is(m.Roles...) {
		return web.Abort(403)
	}
	return next(r)
}

// RequireMFA blocks admin/teacher accounts that enrolled TOTP until the
// current session passes the TOTP step. Pages redirect to /mfa; JSON/API
// callers get 403 with a machine-readable error.
type RequireMFA struct{}

func (RequireMFA) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}
	if !user.Is(models.RoleAdmin, models.RoleTeacher) || !user.TotpEnabled {
		return next(r)
	}
	if verified, _ := r.Session().Value[bool]("mfa_verified"); verified {
		return next(r)
	}
	if r.ExpectsJSON() || r.IsJSON() {
		return web.JSON(map[string]string{"error": "mfa_required"}).WithStatus(403)
	}
	return web.Redirect("/mfa")
}

// CurrentUserOrAbort returns the signed-in user or a 403 response.
func CurrentUserOrAbort(r *web.Request) (*models.User, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, web.Abort(403)
	}
	return user, nil
}

var _ = auth.Authenticate{}
