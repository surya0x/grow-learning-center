// Package reports serves exam reports with strict ownership checks:
// a parent may only view their own children's reports (IDOR-safe: 404
// otherwise), a student only their own.
package reports

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
	"app/support/httpx"
)

type sessionRow struct {
	PublicID  string `json:"public_id" db:"public_id"`
	Title     string `json:"title" db:"title"`
	Status    string `json:"status" db:"status"`
	Score     *int   `json:"score" db:"score"`
	StartedAt string `json:"started_at" db:"started_at"`
}

// Show renders a student's report card with progress semantics.
func Show(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	studentPublicID := r.PathValue("student")
	var student struct {
		ID       int64  `db:"id"`
		PublicID string `db:"public_id"`
		Name     string `db:"name"`
		ParentID *int64 `db:"parent_id"`
		Role     string `db:"role"`
	}
	if err := db.SelectOneInto(r, &student, "select id, public_id, name, parent_id, role from users where public_id = ?", studentPublicID); err != nil {
		return web.Abort(404)
	}
	allowed := false
	switch {
	case user.Is(models.RoleAdmin, models.RoleTeacher):
		allowed = true
	case user.Is(models.RoleStudent) && user.PublicID == studentPublicID:
		allowed = true
	case user.Is(models.RoleParent) && student.ParentID != nil && *student.ParentID == user.ID:
		allowed = true
	}
	if !allowed || student.Role != models.RoleStudent {
		return web.Abort(404)
	}
	var sessions []sessionRow
	_ = db.SelectInto(r, &sessions, `select es.public_id, ep.title, es.status, es.score,
		to_char(es.started_at, 'YYYY-MM-DD HH24:MI') as started_at
		from exam_sessions es join exam_packages ep on ep.id = es.package_id
		where es.user_id = ? order by es.started_at desc`, student.ID)
	props := inertia.Props{
		"student":  map[string]any{"public_id": student.PublicID, "name": student.Name},
		"sessions": sessions,
	}
	if httpx.WantsJSON(r) {
		return web.JSON(props)
	}
	return inertia.Render("Reports/Show", props)
}

type scoreForm struct {
	SessionPublicID string `json:"session_public_id"`
	Score           int    `json:"score"`
}

// UpdateScore lets a teacher correct a score manually; the change is audited.
func UpdateScore(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleTeacher, models.RoleAdmin) {
		return web.Abort(403)
	}
	form, err := r.Bind[scoreForm]()
	if err != nil {
		return web.Fail(err)
	}
	var row struct {
		ID     int64 `db:"id"`
		UserID int64 `db:"user_id"`
	}
	if err := db.SelectOneInto(r, &row, "select id, user_id from exam_sessions where public_id = ?", form.SessionPublicID); err != nil {
		return web.Abort(404)
	}
	if _, err := db.Exec(r, "update exam_sessions set score = ?, updated_at = now() where id = ?", form.Score, row.ID); err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &user.ID, "manual_score_change", "exam_session", form.SessionPublicID,
		"new_score="+itoa(form.Score), r.IP())
	return web.JSON(map[string]any{"ok": true})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
