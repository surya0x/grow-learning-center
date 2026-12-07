package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/attendance"
	authh "app/handlers/auth"
	"app/handlers/billing"
	"app/handlers/cbt"
	"app/handlers/dashboard"
	"app/handlers/linking"
	"app/handlers/questions"
	"app/handlers/reports"
	"app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home)
	route.Get("/csrf-token", csrfToken)
	route.Get("/login", authh.Show).Name("login")
	route.Post("/login", authh.Store)

	// Simulated payment-gateway webhook (CSRF-exempt, HMAC-verified).
	route.Post("/webhooks/payment", billing.Webhook)

	// Signed-in users.
	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Post("/logout", authh.Destroy)

	// MFA step (admin/teacher with TOTP enrolled).
	signedIn.Get("/mfa", authh.ShowMFA)
	signedIn.Post("/mfa/verify", authh.VerifyMFA)
	signedIn.Get("/mfa/enrol", authh.ShowEnrol)
	signedIn.Post("/mfa/enrol", authh.Enrol)
	signedIn.Post("/mfa/enrol/verify", authh.ConfirmEnrol)

	// Everything below requires a completed MFA step where applicable.
	app := route.Middleware(auth.Authenticate{}, middleware.RequireMFA{})
	app.Get("/dashboard", dashboard.Show).Name("dashboard")

	// CBT (students).
	student := app.Middleware(middleware.RequireRole{Roles: []string{models.RoleStudent}})
	student.Get("/cbt", cbt.List)
	student.Get("/cbt/{package}", cbt.Show)
	student.Post("/cbt/start", cbt.Start)
	student.Patch("/cbt/{session}/answers", cbt.SaveAnswers)
	student.Post("/cbt/{session}/submit", cbt.Submit)
	student.Post("/cbt/{session}/telemetry", cbt.Telemetry)
	student.Post("/linking/generate", linking.Generate)
	student.Post("/attendance/checkin", attendance.CheckIn)

	// Parents.
	parent := app.Middleware(middleware.RequireRole{Roles: []string{models.RoleParent}})
	parent.Post("/linking/claim", linking.Claim)
	parent.Post("/linking/verify-otp", linking.VerifyOTP)

	// Billing (parents + admin).
	app.Get("/billing/invoices", billing.List)
	app.Post("/billing/pay", billing.Pay)

	// Reports (ownership enforced in the handler).
	app.Get("/reports/{student}", reports.Show)
	app.Post("/reports/scores", reports.UpdateScore).Middleware(
		middleware.RequireRole{Roles: []string{models.RoleTeacher, models.RoleAdmin}})

	// Teachers.
	teacher := app.Middleware(middleware.RequireRole{Roles: []string{models.RoleTeacher, models.RoleAdmin}})
	teacher.Post("/questions", questions.Store)
	teacher.Get("/attendance/token/{class}", attendance.Token)

	// Admin.
	adminGroup := app.Prefix("/admin").Middleware(middleware.RequireRole{Roles: []string{models.RoleAdmin}})
	adminGroup.Get("/audit-logs", admin.AuditLog)
	adminGroup.Get("/users", admin.Users)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func home(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/dashboard")
	}
	return inertia.Render("Landing")
}

func csrfToken(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"csrf_token": r.Session().Token()})
}
