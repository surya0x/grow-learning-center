// Package linking implements parent-child account linking: the student
// generates an 8-digit code (10 minutes, max 3 wrong attempts), the parent
// claims it, then confirms a simulated WhatsApp OTP (shown once for demo;
// no real gateway in this MVP).
package linking

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/redis"
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
	"app/support/httpx"
	"app/support/security"
)

func hashCode(code string) string {
	sum := sha256.Sum256([]byte("grow-linking:" + code))
	return hex.EncodeToString(sum[:])
}

// Generate creates a fresh 8-digit linking code for the signed-in student.
func Generate(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleStudent) {
		return web.Abort(403)
	}
	code, err := security.RandomDigits(8)
	if err != nil {
		return web.Fail(err)
	}
	_, _ = db.Exec(r, "update linking_codes set used = true where student_id = ? and used = false", user.ID)
	if _, err := db.Exec(r, `insert into linking_codes (student_id, code_hash, expires_at, attempts, used, created_at)
		values (?, ?, ?, 0, false, now())`, user.ID, hashCode(code), time.Now().UTC().Add(10*time.Minute)); err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &user.ID, "linking_code_generated", "user", user.PublicID, "", r.IP())
	return web.JSON(map[string]any{"code": code, "expires_in_seconds": 600})
}

type claimForm struct {
	Code string `json:"code"`
}

// Claim validates the linking code and issues a simulated OTP to the parent.
func Claim(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleParent) {
		return web.Abort(403)
	}
	form, err := r.Bind[claimForm]()
	if err != nil {
		return web.Fail(err)
	}
	var row struct {
		ID        int64 `db:"id"`
		StudentID int64 `db:"student_id"`
		Attempts  int   `db:"attempts"`
		ExpiresAt time.Time `db:"expires_at"`
	}
	err = db.SelectOneInto(r, &row, `select id, student_id, attempts, expires_at from linking_codes
		where code_hash = ? and used = false order by created_at desc limit 1`, hashCode(form.Code))
	if err != nil {
		_ = audit.Record(r, &user.ID, "linking_failed", "user", user.PublicID, "unknown code", r.IP())
		return httpx.JSONError(422, "invalid_code")
	}
	if time.Now().UTC().After(row.ExpiresAt) {
		_, _ = db.Exec(r, "update linking_codes set used = true where id = ?", row.ID)
		return httpx.JSONError(422, "code_expired")
	}
	if row.Attempts >= 3 {
		_, _ = db.Exec(r, "update linking_codes set used = true where id = ?", row.ID)
		return httpx.JSONError(429, "too_many_attempts")
	}
	otp, err := security.RandomDigits(6)
	if err != nil {
		return web.Fail(err)
	}
	pendingKey := "grow:linking:pending:" + itoa64(user.ID)
	_ = redis.From(r).Set(r, pendingKey, itoa64(row.StudentID), 10*time.Minute).Err()
	_ = redis.From(r).Set(r, "grow:linking:otp:"+itoa64(user.ID), otp, 10*time.Minute).Err()
	_ = redis.From(r).Set(r, "grow:linking:otp_attempts:"+itoa64(user.ID), 0, 10*time.Minute).Err()
	_ = redis.From(r).Set(r, "grow:linking:code_id:"+itoa64(user.ID), itoa64(row.ID), 10*time.Minute).Err()
	// Simulated WhatsApp delivery: written to the WA log, OTP shown once for demo.
	_ = audit.NotifyParent(r, user.ID, "Kode OTP penautan akun Grow Learning Center: "+otp+" (berlaku 10 menit).")
	return web.JSON(map[string]any{"otp_sent": true, "demo_otp": otp, "expires_in_seconds": 600})
}

type otpForm struct {
	OTP string `json:"otp"`
}

// VerifyOTP completes the linking after the parent confirms the OTP.
func VerifyOTP(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleParent) {
		return web.Abort(403)
	}
	form, err := r.Bind[otpForm]()
	if err != nil {
		return web.Fail(err)
	}
	want, err := redis.From(r).Get(r, "grow:linking:otp:"+itoa64(user.ID)).Result()
	if err != nil || want == "" {
		return httpx.JSONError(422, "otp_expired")
	}
	attempts, _ := redis.From(r).Get(r, "grow:linking:otp_attempts:"+itoa64(user.ID)).Int64()
	if attempts >= 3 {
		return httpx.JSONError(429, "too_many_attempts")
	}
	if form.OTP != want {
		_ = redis.From(r).Incr(r, "grow:linking:otp_attempts:"+itoa64(user.ID)).Err()
		_ = audit.Record(r, &user.ID, "linking_failed", "user", user.PublicID, "wrong otp", r.IP())
		return httpx.JSONError(422, "invalid_otp")
	}
	studentIDStr, err := redis.From(r).Get(r, "grow:linking:pending:"+itoa64(user.ID)).Result()
	if err != nil {
		return httpx.JSONError(422, "otp_expired")
	}
	codeIDStr, _ := redis.From(r).Get(r, "grow:linking:code_id:"+itoa64(user.ID)).Result()
	var studentID int64
	_, _ = parseInt(studentIDStr, &studentID)
	var codeID int64
	_, _ = parseInt(codeIDStr, &codeID)
	if _, err := db.Exec(r, "update users set parent_id = ?, updated_at = now() where id = ?", user.ID, studentID); err != nil {
		return web.Fail(err)
	}
	_, _ = db.Exec(r, "update linking_codes set used = true where id = ?", codeID)
	for _, k := range []string{"grow:linking:pending:", "grow:linking:otp:", "grow:linking:otp_attempts:", "grow:linking:code_id:"} {
		_ = redis.From(r).Del(r, k+itoa64(user.ID)).Err()
	}
	_ = audit.Record(r, &user.ID, "parent_linked", "user", user.PublicID, "student_id="+studentIDStr, r.IP())
	return web.JSON(map[string]any{"ok": true, "linked": true})
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }

func parseInt(s string, out *int64) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	*out = n
	return n, nil
}
