// Package auth handles sign-in, sign-out and TOTP MFA enrolment/verification.
package auth

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
	"app/support/httpx"
	"app/support/security"
)

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userRow struct {
	ID            int64  `db:"id"`
	PublicID      string `db:"public_id"`
	Name          string `db:"name"`
	Email         string `db:"email"`
	Password      string `db:"password"`
	Role          string `db:"role"`
	ParentID      *int64 `db:"parent_id"`
	TotpSecretEnc string `db:"totp_secret_enc"`
	TotpEnabled   bool   `db:"totp_enabled"`
}

// Show renders the login page.
func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/dashboard")
	}
	return inertia.Render("Auth/Login")
}

// Store verifies credentials (Argon2id) and creates the session. Admin and
// teacher accounts with TOTP enrolled must pass the MFA step next.
func Store(r *web.Request) *web.Response {
	form, err := r.Bind[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))

	var row userRow
	err = db.SelectOneInto(r, &row, "select id, public_id, name, email, password, role, parent_id, totp_secret_enc, totp_enabled from users where email = ?", form.Email)
	if err != nil {
		_ = audit.Record(r, nil, "login_failed", "user", "", "email="+form.Email, r.IP())
		return httpx.JSONError(422, "invalid_credentials")
	}
	if !security.VerifyPassword(form.Password, row.Password) {
		_ = audit.Record(r, &row.ID, "login_failed", "user", row.PublicID, "wrong password", r.IP())
		return httpx.JSONError(422, "invalid_credentials")
	}

	user := models.User{
		ID: row.ID, PublicID: row.PublicID, Name: row.Name, Email: row.Email,
		Password: row.Password, Role: row.Role, ParentID: row.ParentID,
		TotpSecretEnc: row.TotpSecretEnc, TotpEnabled: row.TotpEnabled,
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &row.ID, "login", "user", row.PublicID, "role="+row.Role, r.IP())

	if user.Is(models.RoleAdmin, models.RoleTeacher) && user.TotpEnabled {
		r.Session().Put("mfa_verified", false)
		if httpx.WantsJSON(r) {
			return web.JSON(map[string]any{"mfa_required": true, "redirect": "/mfa"})
		}
		return web.Redirect("/mfa")
	}
	r.Session().Put("mfa_verified", true)
	if httpx.WantsJSON(r) {
		return web.JSON(map[string]any{"ok": true, "redirect": "/dashboard"})
	}
	return web.Redirect("/dashboard")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	_ = auth.Logout(r)
	if httpx.WantsJSON(r) {
		return web.JSON(map[string]any{"ok": true})
	}
	return web.Redirect("/login")
}

// ShowMFA renders the TOTP verification page.
func ShowMFA(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleAdmin, models.RoleTeacher) || !user.TotpEnabled {
		return web.Redirect("/dashboard")
	}
	return inertia.Render("Auth/MFA")
}

type mfaForm struct {
	Code string `json:"code"`
}

// VerifyMFA checks the TOTP code and marks the session MFA-verified.
func VerifyMFA(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[mfaForm]()
	if err != nil {
		return web.Fail(err)
	}
	secret, err := security.Decrypt(user.TotpSecretEnc)
	if err != nil || !security.VerifyTOTP(secret, form.Code, time.Now().Unix(), 30) {
		_ = audit.Record(r, &user.ID, "login_failed", "user", user.PublicID, "mfa code rejected", r.IP())
		return httpx.JSONError(422, "invalid_totp")
	}
	r.Session().Put("mfa_verified", true)
	_ = audit.Record(r, &user.ID, "login_mfa_success", "user", user.PublicID, "", r.IP())
	if httpx.WantsJSON(r) {
		return web.JSON(map[string]any{"ok": true, "redirect": "/dashboard"})
	}
	return web.Redirect("/dashboard")
}

type enrolResponse struct {
	Secret string `json:"secret"`
	URI    string `json:"otpauth_uri"`
}

// ShowEnrol renders the MFA enrolment page (admin/teacher only).
func ShowEnrol(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleAdmin, models.RoleTeacher) {
		return web.Abort(403)
	}
	return inertia.Render("Auth/MFAEnrol")
}

// Enrol generates a TOTP secret, stores it encrypted (disabled until
// verified) and returns the otpauth URI once.
func Enrol(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleAdmin, models.RoleTeacher) {
		return web.Abort(403)
	}
	secret, err := security.NewTOTPSecret()
	if err != nil {
		return web.Fail(err)
	}
	enc, err := security.Encrypt(secret)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "update users set totp_secret_enc = ?, totp_enabled = false, updated_at = now() where id = ?", enc, user.ID); err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &user.ID, "mfa_enrolled", "user", user.PublicID, "", r.IP())
	return web.JSON(enrolResponse{
		Secret: secret,
		URI:    security.TOTPProvisioningURI(secret, user.Email, "GrowLearningCenter"),
	})
}

// ConfirmEnrol verifies the first TOTP code and enables MFA.
func ConfirmEnrol(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleAdmin, models.RoleTeacher) {
		return web.Abort(403)
	}
	form, err := r.Bind[mfaForm]()
	if err != nil {
		return web.Fail(err)
	}
	var enc string
	if err := db.SelectOneInto(r, &enc, "select totp_secret_enc from users where id = ?", user.ID); err != nil {
		return web.Fail(err)
	}
	secret, err := security.Decrypt(enc)
	if err != nil || !security.VerifyTOTP(secret, form.Code, time.Now().Unix(), 30) {
		return httpx.JSONError(422, "invalid_totp")
	}
	if _, err := db.Exec(r, "update users set totp_enabled = true, updated_at = now() where id = ?", user.ID); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("mfa_verified", true)
	_ = audit.Record(r, &user.ID, "mfa_enabled", "user", user.PublicID, "", r.IP())
	return web.JSON(map[string]any{"ok": true, "redirect": "/dashboard"})
}

var _ = errors.Is
