package listeners

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/events"
	"app/jobs"
	"app/support/audit"
)

// HandleExamSubmitted re-scores the session server-side, audits the result
// and notifies the student's parent (simulated WhatsApp).
func HandleExamSubmitted(ctx context.Context, e events.ExamSubmitted) error {
	score, total, err := jobs.ScoreSession(ctx, e.SessionPublicID)
	if err != nil {
		return err
	}
	var prow struct {
		ParentID *int64 `db:"parent_id"`
	}
	_ = db.SelectOneInto(ctx, &prow, "select parent_id from users where id = ?", e.UserID)
	parentID := prow.ParentID
	actor := e.UserID
	_ = audit.Record(ctx, &actor, "exam_submitted", "exam_session", e.SessionPublicID,
		fmt.Sprintf("score=%d total=%d", score, total), "")
	if parentID != nil {
		_ = jobs.SendWhatsAppNotification{
			ParentID: *parentID,
			Message:  fmt.Sprintf("Anak Anda menyelesaikan tryout dengan skor %d dari %d soal.", score, total),
		}.Handle(ctx)
	}
	return nil
}

// HandleStudentCheckedIn audits the check-in and notifies the parent.
func HandleStudentCheckedIn(ctx context.Context, e events.StudentCheckedIn) error {
	var prow struct {
		ParentID *int64 `db:"parent_id"`
	}
	_ = db.SelectOneInto(ctx, &prow, "select parent_id from users where id = ?", e.UserID)
	parentID := prow.ParentID
	actor := e.UserID
	_ = audit.Record(ctx, &actor, "student_checked_in", "class", fmt.Sprintf("%d", e.ClassID), "", "")
	if parentID != nil {
		_ = jobs.SendWhatsAppNotification{
			ParentID: *parentID,
			Message:  "Anak Anda sudah check-in di kelas Grow Learning Center.",
		}.Handle(ctx)
	}
	return nil
}

var All = []laravel.Listener{
	laravel.Listen(HandleExamSubmitted),
	laravel.Listen(HandleStudentCheckedIn),
}
