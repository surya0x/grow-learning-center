package feature_test

import (
	"os"
	"strings"
	"testing"

	"app/tests"
)

func demoPassword(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../.demo-password")
	if err != nil {
		t.Fatalf("read demo password: %v", err)
	}
	return strings.TrimSpace(string(raw))
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	client.PostJSON("/login", map[string]any{
		"email": "murid1@grow.local", "password": "definitely-wrong",
	}).AssertStatus(422)
}

func TestLoginAcceptsDemoStudent(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	client.PostJSON("/login", map[string]any{
		"email": "murid1@grow.local", "password": demoPassword(t),
	}).AssertOK()
}

func TestWebhookRejectsBadSignature(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/webhooks/payment", map[string]any{
		"invoice_public_id": "nope", "idempotency_key": "k1",
	}).AssertStatus(403)
}
