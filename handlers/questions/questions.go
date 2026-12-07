// Package questions lets teachers add sanitized questions to a tryout package.
package questions

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/support/httpx"
	"app/support/security"
)

type optionInput struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type storeForm struct {
	PackagePublicID string        `json:"package_public_id"`
	Stem            string        `json:"stem"`
	Options         []optionInput `json:"options"`
	CorrectKey      string        `json:"correct_key"`
	Explanation     string        `json:"explanation"`
	Difficulty      string        `json:"difficulty"`
}

// Store sanitizes teacher-authored content (bluemonday strict allowlist)
// before persisting it.
func Store(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleTeacher, models.RoleAdmin) {
		return web.Abort(403)
	}
	form, err := r.Bind[storeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Options) < 2 || len(form.Options) > 5 {
		return httpx.JSONError(422, "options_must_be_2_to_5")
	}
	var pkg struct {
		ID int64 `db:"id"`
	}
	if err := db.SelectOneInto(r, &pkg, "select id from exam_packages where public_id = ?", form.PackagePublicID); err != nil {
		return web.Abort(404)
	}
	optsJSON := "["
	for i, o := range form.Options {
		if i > 0 {
			optsJSON += ","
		}
		optsJSON += `{"key":` + jsonString(o.Key) + `,"text":` + jsonString(security.SanitizeHTML(o.Text)) + `}`
	}
	optsJSON += "]"
	publicID := security.NewUUIDv7()
	difficulty := form.Difficulty
	if difficulty == "" {
		difficulty = "medium"
	}
	if _, err := db.Exec(r, `insert into questions (public_id, package_id, stem, options, correct_key, explanation, difficulty, created_at, updated_at)
		values (?, ?, ?, ?::jsonb, ?, ?, ?, now(), now())`,
		publicID, pkg.ID, security.SanitizeHTML(form.Stem), optsJSON,
		form.CorrectKey, security.SanitizeHTML(form.Explanation), difficulty); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "public_id": publicID})
}

func jsonString(s string) string {
	out := ""
	for _, c := range s {
		switch c {
		case '"':
			out += `\"`
		case '\\':
			out += `\\`
		case '\n':
			out += `\n`
		default:
			out += string(c)
		}
	}
	return `"` + out + `"`
}
