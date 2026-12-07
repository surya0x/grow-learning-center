// Package cbt implements the server-authoritative CBT engine: Redis-backed
// sessions, per-session shuffling, server-side scoring, and anti-cheat
// telemetry. Answer keys and explanations are never sent to the client
// while a session is IN_PROGRESS.
package cbt

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	mrand "math/rand/v2"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/redis"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/support/audit"
	"app/support/httpx"
	"app/support/security"
)

type option struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type questionRow struct {
	ID         int64           `db:"id"`
	PublicID   string          `db:"public_id"`
	Stem       string          `db:"stem"`
	OptionsRaw json.RawMessage `db:"options"`
}

type cbtState struct {
	SessionPublicID string              `json:"session_public_id"`
	UserID          int64               `json:"user_id"`
	PackageID       int64               `json:"package_id"`
	StartedAt       time.Time           `json:"started_at"`
	ExpiresAt       time.Time           `json:"expires_at"`
	QuestionOrder   []string            `json:"question_order"`
	OptionOrder     map[string][]string `json:"option_order"`
	Answers         map[string]string   `json:"answers"`
}

func stateKey(publicID string) string { return "grow:cbt:session:" + publicID }
func lockKey(userID int64) string     { return fmt.Sprintf("grow:cbt:lock:%d", userID) }

func shuffleKeys(keys []string) []string {
	out := append([]string(nil), keys...)
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err == nil {
		var s1, s2 uint64
		s1 = binary.LittleEndian.Uint64(seed[0:8])
		s2 = binary.LittleEndian.Uint64(seed[8:16])
		rng := mrand.New(mrand.NewPCG(s1, s2))
		rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	return out
}

func loadState(r *web.Request, publicID string) (*cbtState, error) {
	raw, err := redis.From(r).Get(r, stateKey(publicID)).Result()
	if err != nil {
		return nil, err
	}
	var st cbtState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func saveState(r *web.Request, st *cbtState) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	ttl := time.Until(st.ExpiresAt) + time.Minute
	if ttl < time.Minute {
		ttl = time.Minute
	}
	return redis.From(r).Set(r, stateKey(st.SessionPublicID), raw, ttl).Err()
}

// Show renders the distraction-free CBT page for a package.
func Show(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleStudent) {
		return web.Abort(403)
	}
	return inertia.Render("CBT/Exam", inertia.Props{
		"packagePublicId": r.PathValue("package"),
	})
}

// List renders the student's tryout package list.
func List(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleStudent) {
		return web.Abort(403)
	}
	var pkgs []struct {
		PublicID        string `json:"public_id" db:"public_id"`
		Title           string `json:"title" db:"title"`
		DurationSeconds int    `json:"duration_seconds" db:"duration_seconds"`
	}
	_ = db.SelectInto(r, &pkgs, "select public_id, title, duration_seconds from exam_packages order by id")
	return inertia.Render("CBT/List", inertia.Props{"packages": pkgs})
}

type startForm struct {
	PackagePublicID string `json:"package_public_id"`
	DurationSeconds int    `json:"duration_seconds"`
}

// Start creates a Redis-backed exam session with shuffled questions/options.
func Start(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	if !user.Is(models.RoleStudent) {
		return web.Abort(403)
	}
	form, err := r.Bind[startForm]()
	if err != nil {
		return web.Fail(err)
	}
	var pkg struct {
		ID              int64  `db:"id"`
		PublicID        string `db:"public_id"`
		Title           string `db:"title"`
		DurationSeconds int    `db:"duration_seconds"`
	}
	if err := db.SelectOneInto(r, &pkg, "select id, public_id, title, duration_seconds from exam_packages where public_id = ?", form.PackagePublicID); err != nil {
		return web.Abort(404)
	}
	duration := pkg.DurationSeconds
	if form.DurationSeconds > 0 && form.DurationSeconds < duration {
		duration = form.DurationSeconds
	}
	if duration < 5 {
		duration = 5
	}

	// Single-device exam lock: a new start cancels any previous live session.
	if old, err := redis.From(r).Get(r, lockKey(user.ID)).Result(); err == nil && old != "" {
		_, _ = db.Exec(r, "update exam_sessions set status = 'EXPIRED', updated_at = now() where public_id = ? and status = 'IN_PROGRESS'", old)
		_ = redis.From(r).Del(r, stateKey(old)).Err()
		_ = audit.Record(r, &user.ID, "exam_session_replaced", "exam_session", old, "new login/start cancelled previous session", r.IP())
	}

	var questions []questionRow
	if err := db.SelectInto(r, &questions, "select id, public_id, stem, options from questions where package_id = ? order by id", pkg.ID); err != nil {
		return web.Fail(err)
	}
	if len(questions) == 0 {
		return httpx.JSONError(422, "package_has_no_questions")
	}

	now := time.Now().UTC()
	sessionPublicID := security.NewUUIDv7()
	st := &cbtState{
		SessionPublicID: sessionPublicID,
		UserID:          user.ID,
		PackageID:       pkg.ID,
		StartedAt:       now,
		ExpiresAt:       now.Add(time.Duration(duration) * time.Second),
		OptionOrder:     map[string][]string{},
		Answers:         map[string]string{},
	}
	outQuestions := make([]map[string]any, 0, len(questions))
	qOrder := make([]string, 0, len(questions))
	for _, q := range questions {
		qOrder = append(qOrder, q.PublicID)
		var opts []option
		_ = json.Unmarshal(q.OptionsRaw, &opts)
		keys := make([]string, 0, len(opts))
		byKey := map[string]string{}
		for _, o := range opts {
			keys = append(keys, o.Key)
			byKey[o.Key] = o.Text
		}
		shuffled := shuffleKeys(keys)
		st.OptionOrder[q.PublicID] = shuffled
		shown := make([]map[string]string, 0, len(shuffled))
		for _, k := range shuffled {
			shown = append(shown, map[string]string{"key": k, "text": byKey[k]})
		}
		outQuestions = append(outQuestions, map[string]any{
			"public_id": q.PublicID, "stem": q.Stem, "options": shown,
		})
	}
	st.QuestionOrder = shuffleKeys(qOrder)
	ordered := make([]map[string]any, 0, len(outQuestions))
	byPub := map[string]map[string]any{}
	for _, q := range outQuestions {
		byPub[q["public_id"].(string)] = q
	}
	for _, pub := range st.QuestionOrder {
		ordered = append(ordered, byPub[pub])
	}

	if _, err := db.Exec(r, `insert into exam_sessions (public_id, user_id, package_id, status, started_at, expires_at, idempotency_key, created_at, updated_at)
		values (?, ?, ?, 'IN_PROGRESS', ?, ?, ?, now(), now())`,
		sessionPublicID, user.ID, pkg.ID, st.StartedAt, st.ExpiresAt, security.NewUUIDv7()); err != nil {
		return web.Fail(err)
	}
	if err := saveState(r, st); err != nil {
		return web.Fail(err)
	}
	_ = redis.From(r).Set(r, lockKey(user.ID), sessionPublicID, time.Duration(duration)*time.Second+time.Minute).Err()
	_ = audit.Record(r, &user.ID, "exam_started", "exam_session", sessionPublicID, "package="+pkg.PublicID, r.IP())

	return web.JSON(map[string]any{
		"session_public_id": sessionPublicID,
		"package":           map[string]any{"public_id": pkg.PublicID, "title": pkg.Title},
		"started_at":        st.StartedAt,
		"expires_at":        st.ExpiresAt,
		"questions":         ordered,
	})
}

type answersForm struct {
	Answers map[string]string `json:"answers"`
}

// SaveAnswers auto-saves answers to Redis; rejected after expires_at.
func SaveAnswers(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	publicID := r.PathValue("session")
	st, err := loadState(r, publicID)
	if err != nil || st == nil || st.UserID != user.ID {
		return web.Abort(404)
	}
	if time.Now().UTC().After(st.ExpiresAt) {
		_ = audit.Record(r, &user.ID, "exam_violation", "exam_session", publicID, "late_answer_after_expiry", r.IP())
		return httpx.JSONError(403, "exam_expired")
	}
	form, err := r.Bind[answersForm]()
	if err != nil {
		return web.Fail(err)
	}
	for q, key := range form.Answers {
		if len(key) > 2 {
			continue
		}
		st.Answers[q] = key
	}
	if err := saveState(r, st); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "saved": "Tersimpan aman", "answers": len(st.Answers)})
}

// Submit scores server-side, persists the result and fires ExamSubmitted.
func Submit(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	publicID := r.PathValue("session")
	var row struct {
		ID        int64      `db:"id"`
		UserID    int64      `db:"user_id"`
		PackageID int64      `db:"package_id"`
		Status    string     `db:"status"`
		Score     *int       `db:"score"`
		ExpiresAt time.Time  `db:"expires_at"`
	}
	if err := db.SelectOneInto(r, &row, "select id, user_id, package_id, status, score, expires_at from exam_sessions where public_id = ?", publicID); err != nil {
		return web.Abort(404)
	}
	if row.UserID != user.ID {
		return web.Abort(404)
	}
	if row.Status == "SUBMITTED" && row.Score != nil {
		return web.JSON(map[string]any{"ok": true, "score": *row.Score, "duplicate": true})
	}
	st, _ := loadState(r, publicID)
	answers := map[string]string{}
	if st != nil {
		answers = st.Answers
	}
	var questions []struct {
		ID         int64  `db:"id"`
		PublicID   string `db:"public_id"`
		CorrectKey string `db:"correct_key"`
	}
	if err := db.SelectInto(r, &questions, "select id, public_id, correct_key from questions where package_id = ?", row.PackageID); err != nil {
		return web.Fail(err)
	}
	total := len(questions)
	score := 0
	for _, q := range questions {
		if answers[q.PublicID] == q.CorrectKey {
			score++
		}
		_, _ = db.Exec(r, `insert into exam_answers (session_id, question_id, selected_key, created_at, updated_at)
			values (?, ?, ?, now(), now())
			on conflict (session_id, question_id) do update set selected_key = excluded.selected_key, updated_at = now()`,
			row.ID, q.ID, answers[q.PublicID])
	}
	if _, err := db.Exec(r, "update exam_sessions set status = 'SUBMITTED', score = ?, submitted_at = now(), updated_at = now() where id = ?", score, row.ID); err != nil {
		return web.Fail(err)
	}
	_ = redis.From(r).Del(r, stateKey(publicID)).Err()
	_ = redis.From(r).Del(r, lockKey(user.ID)).Err()
	_ = audit.Record(r, &user.ID, "exam_submitted", "exam_session", publicID,
		fmt.Sprintf("score=%d total=%d", score, total), r.IP())
	_ = event.Dispatch(r, events.ExamSubmitted{
		SessionPublicID: publicID, UserID: user.ID, PackageID: row.PackageID, Score: score, Total: total,
	})
	return web.JSON(map[string]any{"ok": true, "score": score, "total": total})
}

type telemetryForm struct {
	Event string `json:"event"`
}

// Telemetry records anti-cheat signals (tab switch / visibility change).
func Telemetry(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	publicID := r.PathValue("session")
	form, err := r.Bind[telemetryForm]()
	if err != nil {
		return web.Fail(err)
	}
	_ = audit.Record(r, &user.ID, "exam_violation", "exam_session", publicID, "telemetry="+form.Event, r.IP())
	return web.JSON(map[string]any{"ok": true})
}
