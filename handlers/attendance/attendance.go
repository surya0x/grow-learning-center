// Package attendance implements dynamic-QR check-in: the teacher displays a
// TOTP token that rotates every 15 seconds; the student submits it and the
// check-in is validated server-side, then StudentCheckedIn notifies the parent.
package attendance

import (
	"crypto/sha256"
	"encoding/base32"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/support/audit"
	"app/support/httpx"
	"app/support/security"
)

// classSecret derives a stable per-class TOTP secret from the HMAC secret.
func classSecret(classPublicID string) (string, error) {
	key, err := security.PIIKey()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append(append([]byte{}, key...), []byte("attendance:"+classPublicID)...))
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:20]), nil
}

type tokenResponse struct {
	Token      string `json:"token"`
	ValidUntil int64  `json:"valid_until_unix"`
	Period     int64  `json:"period_seconds"`
}

// Token returns the current 15-second QR token for a class (teacher/admin).
func Token(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleTeacher, models.RoleAdmin) {
		return web.Abort(403)
	}
	classPublicID := r.PathValue("class")
	var exists int
	if err := db.SelectOneInto(r, &exists, "select count(*) from classes where public_id = ?", classPublicID); err != nil || exists == 0 {
		return web.Abort(404)
	}
	secret, err := classSecret(classPublicID)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now().Unix()
	code, err := security.TOTPCode(secret, now, 15)
	if err != nil {
		return web.Fail(err)
	}
	validUntil := (now/15 + 1) * 15
	return web.JSON(tokenResponse{Token: code, ValidUntil: validUntil, Period: 15})
}

type checkinForm struct {
	ClassPublicID string `json:"class_public_id"`
	Token         string `json:"token"`
}

// CheckIn validates the rotating token and records attendance.
func CheckIn(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleStudent) {
		return web.Abort(403)
	}
	form, err := r.Bind[checkinForm]()
	if err != nil {
		return web.Fail(err)
	}
	var cls struct {
		ID       int64  `db:"id"`
		PublicID string `db:"public_id"`
	}
	if err := db.SelectOneInto(r, &cls, "select id, public_id from classes where public_id = ?", form.ClassPublicID); err != nil {
		return web.Abort(404)
	}
	secret, err := classSecret(cls.PublicID)
	if err != nil {
		return web.Fail(err)
	}
	if !security.VerifyTOTPStrict(secret, form.Token, time.Now().Unix(), 15) {
		_ = audit.Record(r, &user.ID, "attendance_rejected", "class", cls.PublicID, "expired/invalid qr token", r.IP())
		return httpx.JSONError(403, "invalid_or_expired_token")
	}
	var recent int
	_ = db.SelectOneInto(r, &recent, "select count(*) from attendance where user_id = ? and class_id = ? and checked_in_at > now() - interval '15 minutes'", user.ID, cls.ID)
	if recent > 0 {
		return httpx.JSONError(409, "already_checked_in")
	}
	if _, err := db.Exec(r, "insert into attendance (public_id, user_id, class_id, checked_in_at, method, created_at) values (?, ?, ?, now(), 'qr', now())",
		security.NewUUIDv7(), user.ID, cls.ID); err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &user.ID, "student_checked_in", "class", cls.PublicID, "qr", r.IP())
	_ = event.Dispatch(r, events.StudentCheckedIn{UserID: user.ID, ClassID: cls.ID})
	return web.JSON(map[string]any{"ok": true, "checked_in": true})
}
