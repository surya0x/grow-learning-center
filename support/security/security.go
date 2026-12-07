// Package security holds the cryptographic primitives for Grow Learning
// Center: Argon2id password hashing, AES-256-GCM field encryption for PII,
// RFC 6238 TOTP for MFA and dynamic QR attendance, and strict HTML
// sanitization for teacher-authored content.
package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/crypto/argon2"
)

var (
	piiKeyOnce sync.Once
	piiKey     []byte
	piiKeyErr  error
)

// PIIKey derives the 32-byte AES key from the HMAC secret file that already
// exists in the project root (0600). The file content itself is never logged.
func PIIKey() ([]byte, error) {
	piiKeyOnce.Do(func() {
		var candidates []string
		if p := os.Getenv("GROW_HMAC_SECRET_FILE"); p != "" {
			candidates = append(candidates, p)
		}
		candidates = append(candidates, ".hmac-secret", "../../.hmac-secret")
		var raw []byte
		var err error
		for _, path := range candidates {
			raw, err = os.ReadFile(path)
			if err == nil {
				break
			}
		}
		if err != nil {
			// Fall back to APP_KEY (Laravel's own 32-byte key) when the file
			// is absent, e.g. in tests.
			if appKey := os.Getenv("APP_KEY"); appKey != "" {
				k := strings.TrimPrefix(appKey, "base64:")
				if decoded, derr := base64.StdEncoding.DecodeString(k); derr == nil && len(decoded) == 32 {
					piiKey = decoded
					return
				}
				sum := sha256.Sum256([]byte(appKey))
				piiKey = sum[:]
				return
			}
			piiKeyErr = fmt.Errorf("pii key unavailable: %w", err)
			return
		}
		sum := sha256.Sum256([]byte(strings.TrimSpace(string(raw))))
		piiKey = sum[:]
	})
	return piiKey, piiKeyErr
}

// Encrypt encrypts plaintext with AES-256-GCM and returns base64(nonce|ciphertext).
func Encrypt(plaintext string) (string, error) {
	key, err := PIIKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt reverses Encrypt. An empty stored value decrypts to "".
func Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	key, err := PIIKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// MustEncrypt is Encrypt for seed/demo paths where failure must be loud.
func MustEncrypt(plaintext string) string {
	out, err := Encrypt(plaintext)
	if err != nil {
		panic(err)
	}
	return out
}

// HashPassword hashes with Argon2id using OWASP-recommended parameters.
// Format: $argon2id$v=19$m=65536,t=3,p=2$<salt b64>$<hash b64>
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s",
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

// VerifyPassword checks a password against a hash produced by HashPassword.
// Unknown formats (e.g. legacy bcrypt) return false.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, uint32(len(want)))
	return hmac.Equal(got, want)
}

// NewUUIDv7 returns a time-ordered UUIDv7 string for public route identifiers.
func NewUUIDv7() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

// --- TOTP (RFC 6238, SHA-1, 6 digits) ---

// NewTOTPSecret generates a random base32 secret (no padding) for enrolment.
func NewTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// TOTPCode computes the 6-digit code for a secret at a given Unix time and period.
func TOTPCode(secret string, unixTime, period int64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", err
	}
	counter := uint64(unixTime / period)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff) % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTPStrict accepts only the code for the current step (no clock
// skew tolerance). Used for the 15-second attendance QR token, which must
// expire sharply.
func VerifyTOTPStrict(secret, code string, unixTime, period int64) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	want, err := TOTPCode(secret, unixTime, period)
	return err == nil && hmac.Equal([]byte(want), []byte(code))
}

// VerifyTOTP accepts the code for the current step plus one step either side.
func VerifyTOTP(secret, code string, unixTime, period int64) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	for _, step := range []int64{-1, 0, 1} {
		want, err := TOTPCode(secret, unixTime+step*period, period)
		if err == nil && hmac.Equal([]byte(want), []byte(code)) {
			return true
		}
	}
	return false
}

// TOTPProvisioningURI builds the otpauth:// URI shown to the user at enrolment.
func TOTPProvisioningURI(secret, account, issuer string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		issuer, account, secret, issuer)
}

// RandomDigits returns a cryptographically random numeric string of length n.
func RandomDigits(n int) (string, error) {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		sb.WriteString(d.String())
	}
	return sb.String(), nil
}

// SanitizeHTML strips all but a strict allowlist of formatting tags from
// teacher-authored rich text / LaTeX-adjacent HTML before storage.
func SanitizeHTML(input string) string {
	return bluemonday.UGCPolicy().Sanitize(input)
}
