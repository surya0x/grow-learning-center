// Package audit writes append-only audit records and redacted structured
// JSON logs, and simulates outbound WhatsApp notifications by appending to
// a local log file (no real gateway in this MVP).
package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/support/security"
)

// redactedKeys are never written to logs in clear text.
var redactedKeys = map[string]bool{
	"password": true, "token": true, "totp": true, "secret": true,
	"phone": true, "wa": true, "nik": true, "otp": true,
	"authorization": true, "cookie": true, "session": true,
}

// Log writes a structured JSON log line with PII-bearing fields redacted.
func Log(ctx context.Context, level slog.Level, msg string, attrs ...any) {
	safe := make([]any, 0, len(attrs))
	for i := 0; i+1 < len(attrs); i += 2 {
		key, ok := attrs[i].(string)
		if !ok {
			safe = append(safe, attrs[i], attrs[i+1])
			continue
		}
		if redactedKeys[strings.ToLower(key)] {
			safe = append(safe, key, "***REDACTED***")
		} else {
			safe = append(safe, key, attrs[i+1])
		}
	}
	slog.Log(ctx, level, msg, safe...)
}

// Record inserts one row into audit_logs. The table is append-only: a
// database trigger rejects UPDATE and DELETE (see the migration).
func Record(ctx context.Context, actorID *int64, action, entity, entityID, detail, ip string) error {
	_, err := db.Exec(ctx,
		`insert into audit_logs (public_id, actor_id, action, entity, entity_id, detail, ip_address, created_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?)`,
		security.NewUUIDv7(), actorID, action, entity, entityID, detail, ip, time.Now().UTC())
	return err
}

// NotifyParent simulates a WhatsApp notification to a parent by appending a
// line to storage/logs/whatsapp.log. The phone number is never written.
func NotifyParent(ctx context.Context, parentID int64, message string) error {
	f, err := os.OpenFile("storage/logs/whatsapp.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	line, _ := json.Marshal(map[string]any{
		"ts": time.Now().UTC().Format(time.RFC3339), "channel": "whatsapp-simulated",
		"parent_id": parentID, "message": message,
	})
	_, err = f.Write(append(line, '\n'))
	return err
}
