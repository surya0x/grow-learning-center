package security

import (
	"strings"
	"testing"
	"time"
)

func TestArgon2idRoundTrip(t *testing.T) {
	hash, err := HashPassword("demo-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("demo-password-123", hash) {
		t.Fatal("correct password did not verify")
	}
	if VerifyPassword("wrong-password", hash) {
		t.Fatal("wrong password verified")
	}
	if VerifyPassword("demo-password-123", "not-a-hash") {
		t.Fatal("garbage hash verified")
	}
}

func TestAESGCMRoundTrip(t *testing.T) {
	// Tests run with cwd = this package dir; point at the project secret.
	t.Setenv("GROW_HMAC_SECRET_FILE", "../../.hmac-secret")
	enc, err := Encrypt("3171010000000001")
	if err != nil {
		t.Fatal(err)
	}
	if enc == "3171010000000001" {
		t.Fatal("ciphertext equals plaintext")
	}
	dec, err := Decrypt(enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != "3171010000000001" {
		t.Fatalf("decrypted %q", dec)
	}
}

func TestTOTPRoundTrip(t *testing.T) {
	secret, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	code, err := TOTPCode(secret, now, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyTOTP(secret, code, now, 30) {
		t.Fatal("fresh TOTP code did not verify")
	}
	if VerifyTOTP(secret, "000000", now, 30) && code != "000000" {
		t.Fatal("wrong TOTP code verified")
	}
	uri := TOTPProvisioningURI(secret, "admin@grow.local", "GrowLearningCenter")
	if !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("bad provisioning uri %q", uri)
	}
}

func TestSanitizeHTMLStripsScripts(t *testing.T) {
	out := SanitizeHTML(`<p>Hi</p><script>alert(1)</script><a href="javascript:alert(1)">x</a>`)
	if strings.Contains(out, "<script") || strings.Contains(out, "javascript:") {
		t.Fatalf("dangerous markup survived: %q", out)
	}
	if !strings.Contains(out, "Hi") {
		t.Fatalf("safe content lost: %q", out)
	}
}

func TestUUIDv7Unique(t *testing.T) {
	a, b := NewUUIDv7(), NewUUIDv7()
	if a == b || len(a) != 36 {
		t.Fatalf("bad uuids %q %q", a, b)
	}
}
