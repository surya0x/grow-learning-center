// Package jobs holds background jobs. In this MVP listeners run them
// synchronously in-process (no queue worker is required); the job types
// stay queue-ready for a worker-based deployment.
package jobs

import (
	"context"

	"go.laravel.com/db"

	"app/support/audit"
)

// CalculateExamScore recomputes a session score from stored answers and
// persists it, so scoring never trusts a client-computed value.
type CalculateExamScore struct {
	SessionPublicID string
}

func (j CalculateExamScore) Handle(ctx context.Context) error {
	_, _, err := ScoreSession(ctx, j.SessionPublicID)
	return err
}

// ScoreSession recomputes and stores the score for one exam session.
func ScoreSession(ctx context.Context, sessionPublicID string) (score, total int, err error) {
	var row struct {
		ID        int64 `db:"id"`
		PackageID int64 `db:"package_id"`
	}
	if err := db.SelectOneInto(ctx, &row, "select id, package_id from exam_sessions where public_id = ?", sessionPublicID); err != nil {
		return 0, 0, err
	}
	var questions []struct {
		ID         int64  `db:"id"`
		CorrectKey string `db:"correct_key"`
	}
	if err := db.SelectInto(ctx, &questions, "select id, correct_key from questions where package_id = ?", row.PackageID); err != nil {
		return 0, 0, err
	}
	var answers []struct {
		QuestionID  int64  `db:"question_id"`
		SelectedKey string `db:"selected_key"`
	}
	if err := db.SelectInto(ctx, &answers, "select question_id, selected_key from exam_answers where session_id = ?", row.ID); err != nil {
		return 0, 0, err
	}
	byQ := map[int64]string{}
	for _, a := range answers {
		byQ[a.QuestionID] = a.SelectedKey
	}
	total = len(questions)
	for _, q := range questions {
		if byQ[q.ID] == q.CorrectKey {
			score++
		}
	}
	if _, err := db.Exec(ctx, "update exam_sessions set score = ?, updated_at = now() where id = ?", score, row.ID); err != nil {
		return 0, 0, err
	}
	return score, total, nil
}

// SendWhatsAppNotification simulates a WhatsApp message to a parent.
type SendWhatsAppNotification struct {
	ParentID int64
	Message  string
}

func (j SendWhatsAppNotification) Handle(ctx context.Context) error {
	return audit.NotifyParent(ctx, j.ParentID, j.Message)
}

var All = []any{
	CalculateExamScore{},
	SendWhatsAppNotification{},
}
