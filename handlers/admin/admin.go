// Package admin serves the admin operations console: audit log review and
// user listing (password hashes and encrypted PII are never exposed).
package admin

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/support/httpx"
)

type auditRow struct {
	Action    string `json:"action" db:"action"`
	Entity    string `json:"entity" db:"entity"`
	EntityID  string `json:"entity_id" db:"entity_id"`
	Detail    string `json:"detail" db:"detail"`
	IPAddress string `json:"ip_address" db:"ip_address"`
	CreatedAt string `json:"created_at" db:"created_at"`
}

// AuditLog lists recent audit entries (newest first).
func AuditLog(r *web.Request) *web.Response {
	if _, res := httpx.User(r); res != nil {
		return res
	}
	var rows []auditRow
	if err := db.SelectInto(r, &rows, `select action, entity, entity_id, detail, ip_address,
		to_char(created_at, 'YYYY-MM-DD HH24:MI:SS') as created_at
		from audit_logs order by id desc limit 200`); err != nil {
		return web.Fail(err)
	}
	if httpx.WantsJSON(r) {
		return web.JSON(map[string]any{"audit_logs": rows})
	}
	return inertia.Render("Admin/AuditLog", inertia.Props{"auditLogs": rows})
}

type userRow struct {
	PublicID string `json:"public_id" db:"public_id"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Role     string `json:"role" db:"role"`
}

// Users lists all accounts without secrets.
func Users(r *web.Request) *web.Response {
	if _, res := httpx.User(r); res != nil {
		return res
	}
	var rows []userRow
	if err := db.SelectInto(r, &rows, "select public_id, name, email, role from users order by id"); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"users": rows})
}
