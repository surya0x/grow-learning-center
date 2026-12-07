// Package billing handles SPP invoices, simulated payments with idempotency
// keys, and the HMAC-SHA256-verified payment webhook (simulated gateway).
package billing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
	"app/support/httpx"
	"app/support/security"
)

var (
	paySecretOnce sync.Once
	paySecret     []byte
)

func paymentSecret() []byte {
	paySecretOnce.Do(func() {
		for _, p := range []string{".payment-secret", "../../.payment-secret"} {
			if raw, err := os.ReadFile(p); err == nil {
				paySecret = []byte(strings.TrimSpace(string(raw)))
				return
			}
		}
		paySecret = []byte("dev-payment-secret")
	})
	return paySecret
}

type invoiceRow struct {
	PublicID string `json:"public_id" db:"public_id"`
	Amount   int    `json:"amount" db:"amount"`
	Status   string `json:"status" db:"status"`
	DueDate  string `json:"due_date" db:"due_date"`
}

// List shows invoices: parents see their own (and their children's), admins all.
func List(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	var rows []invoiceRow
	var err error
	switch {
	case user.Is(models.RoleAdmin):
		err = db.SelectInto(r, &rows, "select public_id, amount, status, coalesce(to_char(due_date,'YYYY-MM-DD'),'') as due_date from invoices order by id desc")
	case user.Is(models.RoleParent):
		err = db.SelectInto(r, &rows, `select public_id, amount, status, coalesce(to_char(due_date,'YYYY-MM-DD'),'') as due_date from invoices
			where user_id = ? or user_id in (select id from users where parent_id = ?) order by id desc`, user.ID, user.ID)
	default:
		err = db.SelectInto(r, &rows, "select public_id, amount, status, coalesce(to_char(due_date,'YYYY-MM-DD'),'') as due_date from invoices where user_id = ? order by id desc", user.ID)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"invoices": rows})
}

type payForm struct {
	InvoicePublicID string `json:"invoice_public_id"`
	IdempotencyKey  string `json:"idempotency_key"`
}

// Pay simulates a payment. Replaying the same idempotency key returns the
// original payment instead of charging twice.
func Pay(r *web.Request) *web.Response {
	user, res := httpx.User(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[payForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.IdempotencyKey == "" {
		form.IdempotencyKey = security.NewUUIDv7()
	}
	var existing struct {
		PublicID string `db:"public_id"`
		Amount   int    `db:"amount"`
		Status   string `db:"status"`
	}
	if err := db.SelectOneInto(r, &existing, "select public_id, amount, status from payments where idempotency_key = ?", form.IdempotencyKey); err == nil {
		return web.JSON(map[string]any{"ok": true, "duplicate": true, "payment": existing})
	}
	var inv struct {
		ID     int64  `db:"id"`
		UserID int64  `db:"user_id"`
		Amount int    `db:"amount"`
		Status string `db:"status"`
	}
	if err := db.SelectOneInto(r, &inv, "select id, user_id, amount, status from invoices where public_id = ?", form.InvoicePublicID); err != nil {
		return web.Abort(404)
	}
	if !user.Is(models.RoleAdmin) && inv.UserID != user.ID {
		var isChild int
		_ = db.SelectOneInto(r, &isChild, "select count(*) from users where id = ? and parent_id = ?", inv.UserID, user.ID)
		if isChild == 0 {
			return web.Abort(404)
		}
	}
	paymentPublicID := security.NewUUIDv7()
	if _, err := db.Exec(r, `insert into payments (public_id, invoice_id, amount, status, idempotency_key, provider_ref, created_at, updated_at)
		values (?, ?, ?, 'PAID', ?, ?, now(), now())`,
		paymentPublicID, inv.ID, inv.Amount, form.IdempotencyKey, "sim-"+paymentPublicID[:8]); err != nil {
		// Lost race with an identical key: return the winner instead of double-charging.
		if err := db.SelectOneInto(r, &existing, "select public_id, amount, status from payments where idempotency_key = ?", form.IdempotencyKey); err == nil {
			return web.JSON(map[string]any{"ok": true, "duplicate": true, "payment": existing})
		}
		return web.Fail(err)
	}
	_, _ = db.Exec(r, "update invoices set status = 'PAID', updated_at = now() where id = ?", inv.ID)
	_ = audit.Record(r, &user.ID, "payment_status", "invoice", form.InvoicePublicID, "PAID amount="+itoa(inv.Amount), r.IP())
	return web.JSON(map[string]any{"ok": true, "duplicate": false, "payment": map[string]any{
		"public_id": paymentPublicID, "amount": inv.Amount, "status": "PAID",
	}})
}

type webhookPayload struct {
	InvoicePublicID string `json:"invoice_public_id"`
	IdempotencyKey  string `json:"idempotency_key"`
	Amount          int    `json:"amount"`
	Status          string `json:"status"`
}

// Webhook verifies the HMAC-SHA256 signature over the raw body, then applies
// the payment idempotently. A bad signature is rejected and audited.
func Webhook(r *web.Request) *web.Response {
	raw, err := r.PeekBody(1 << 20)
	if err != nil {
		return web.Abort(400)
	}
	sig := r.Header.Get("X-Signature")
	mac := hmac.New(sha256.New, paymentSecret())
	mac.Write(raw)
	want := hex.EncodeToString(mac.Sum(nil))
	if sig == "" || !hmac.Equal([]byte(strings.ToLower(sig)), []byte(want)) {
		_ = audit.Record(r, nil, "webhook_rejected", "payment", "", "bad signature", r.IP())
		return httpx.JSONError(403, "invalid_signature")
	}
	var payload webhookPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return web.Abort(400)
	}
	if payload.IdempotencyKey == "" || payload.InvoicePublicID == "" {
		return web.Abort(400)
	}
	var count int
	_ = db.SelectOneInto(r, &count, "select count(*) from payments where idempotency_key = ?", payload.IdempotencyKey)
	if count > 0 {
		return web.JSON(map[string]any{"ok": true, "duplicate": true})
	}
	var inv struct {
		ID     int64 `db:"id"`
		Amount int   `db:"amount"`
	}
	if err := db.SelectOneInto(r, &inv, "select id, amount from invoices where public_id = ?", payload.InvoicePublicID); err != nil {
		return web.Abort(404)
	}
	amount := payload.Amount
	if amount <= 0 {
		amount = inv.Amount
	}
	paymentPublicID := security.NewUUIDv7()
	if _, err := db.Exec(r, `insert into payments (public_id, invoice_id, amount, status, idempotency_key, provider_ref, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, now(), now())`,
		paymentPublicID, inv.ID, amount, "PAID", payload.IdempotencyKey, "webhook-sim"); err != nil {
		return web.Fail(err)
	}
	if payload.Status == "PAID" || payload.Status == "" {
		_, _ = db.Exec(r, "update invoices set status = 'PAID', updated_at = now() where id = ?", inv.ID)
	}
	_ = audit.Record(r, nil, "payment_status", "invoice", payload.InvoicePublicID, "PAID via webhook", r.IP())
	return web.JSON(map[string]any{"ok": true, "duplicate": false})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
