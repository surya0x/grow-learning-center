// Package dashboard renders the per-role dashboard.
package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/support/httpx"
)

// Show returns role-specific dashboard data.
func Show(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	props := inertia.Props{
		"user": map[string]any{
			"public_id": user.PublicID, "name": user.Name, "email": user.Email, "role": user.Role,
		},
	}
	switch user.Role {
	case models.RoleAdmin:
		var counts struct {
			Users    int `db:"users"`
			Classes  int `db:"classes"`
			Packages int `db:"packages"`
			Unpaid   int `db:"unpaid"`
		}
		_ = db.SelectOneInto(r, &counts, `select
			(select count(*) from users) as users,
			(select count(*) from classes) as classes,
			(select count(*) from exam_packages) as packages,
			(select count(*) from invoices where status = 'UNPAID') as unpaid`)
		props["stats"] = counts
	case models.RoleTeacher:
		var classes []struct {
			PublicID string `json:"public_id" db:"public_id"`
			Name     string `json:"name" db:"name"`
		}
		_ = db.SelectInto(r, &classes, "select public_id, name from classes where teacher_id = ? order by id", user.ID)
		props["classes"] = classes
	case models.RoleStudent:
		var pkgs []struct {
			PublicID string `json:"public_id" db:"public_id"`
			Title    string `json:"title" db:"title"`
		}
		_ = db.SelectInto(r, &pkgs, "select public_id, title from exam_packages order by id")
		props["packages"] = pkgs
		var sessions []struct {
			Title  string `json:"title" db:"title"`
			Score  *int   `json:"score" db:"score"`
			Status string `json:"status" db:"status"`
		}
		_ = db.SelectInto(r, &sessions, `select ep.title, es.score, es.status from exam_sessions es
			join exam_packages ep on ep.id = es.package_id where es.user_id = ? order by es.started_at desc limit 10`, user.ID)
		props["sessions"] = sessions
	case models.RoleParent:
		var children []struct {
			PublicID string `json:"public_id" db:"public_id"`
			Name     string `json:"name" db:"name"`
		}
		_ = db.SelectInto(r, &children, "select public_id, name from users where parent_id = ? order by id", user.ID)
		props["children"] = children
		var invoices []struct {
			PublicID string `json:"public_id" db:"public_id"`
			Amount   int    `json:"amount" db:"amount"`
			Status   string `json:"status" db:"status"`
		}
		_ = db.SelectInto(r, &invoices, `select public_id, amount, status from invoices
			where user_id = ? or user_id in (select id from users where parent_id = ?) order by id desc`, user.ID, user.ID)
		props["invoices"] = invoices
	}
	if httpx.WantsJSON(r) {
		return web.JSON(props)
	}
	return inertia.Render("Dashboard", props)
}
