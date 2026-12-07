# Grow Learning Center — v3.0 (Laravel for Go)

Security-first EdTech & management platform. Single-binary Go monolith
(`laravel/go` v0.2.0) + TypeScript/Inertia React frontend, PostgreSQL 16,
Redis 7. No Docker; no real payment/WA gateways — all external integrations
are simulated.

## Run

```bash
# PostgreSQL 16 on :5432 (database `grow_learning`, role `grow_app`)
# Redis on :6379 (no password)
redis-cli ping            # PONG; if not: redis-server --daemonize yes

cd ~/workspace/grow-learning-center
npm run build             # build frontend (Vite Plus)
./grow-app                # Go server on http://localhost:8000
# or: go run .            # (rebuilds; needs Go env below)
```

Go commands always need:

```bash
export PATH=/usr/local/go/bin:$PATH
export TMPDIR=/home/hatch/workspace/.tmp-go-build GOCACHE=/home/hatch/workspace/.cache/go-build
```

Other useful commands: `./grow-app migrate --force`, `./grow-app db:seed --force`,
`go vet ./...`, `go test ./...`, `npm run types:check`.

> TrustHosts: in production (`APP_ENV=production`) the app only answers the
> host in `APP_URL` (`http://localhost:8000`). Use `http://localhost:8000`,
> not `http://127.0.0.1:8000`.

## Demo accounts (password for all: see `.demo-password` — not committed)

| Email | Role | Notes |
|---|---|---|
| admin@grow.local | admin | Must enrol TOTP first: login → `/mfa/enrol` → verify code |
| guru@grow.local | teacher | Must enrol TOTP first (same flow) |
| murid1@grow.local | student | Linked to ortu@grow.local |
| murid2@grow.local | student | Not linked to any parent |
| ortu@grow.local | parent | Linked to Murid Satu |

Seeded data: class `Kelas 7A` (teacher Bu Guru), tryout package
**Tryout Matematika Dasar** (5 questions, 60 min), 1 unpaid invoice
Rp 500.000 for the parent. Re-run `./grow-app db:seed --force` to reseed
(idempotent). Demo password source: `.demo-password` (0600) in this folder.

## Features (MVP)

- **Auth + RBAC** (admin/teacher/student/parent), deny by default; ownership
  checks on every report (`parent_id == currentUser.ID`); UUIDv7 public ids.
- **MFA TOTP (RFC 6238)** mandatory for admin & teacher after enrolment;
  sessions in Redis (encrypted), HttpOnly + SameSite=Lax cookies.
- **PII encryption** AES-256-GCM at the model layer (NIK, phone, address);
  key derived from `.hmac-secret`. **Argon2id** password hashing.
- **Append-only audit logs** (`audit_logs`, UPDATE/DELETE blocked by trigger):
  logins, failed logins, role/score changes, payments, exam violations.
- **Security headers**: CSP, `X-Frame-Options: DENY`, nosniff, HSTS;
  CSRF on all web mutations (webhook excluded, HMAC-verified instead);
  `APP_DEBUG=false` — generic error pages, no stack traces.
- **Parent-child linking**: student generates an 8-digit code (10 min,
  max 3 wrong OTP attempts) + simulated WA OTP (shown once, logged to
  `storage/logs/whatsapp.log`).
- **CBT engine** (server-authoritative): Redis session with
  `started_at`/`expires_at`, per-session shuffling of questions and options
  A–E, answer keys/explanations never sent while `IN_PROGRESS`, auto-save to
  Redis, server-side scoring, `ExamSubmitted` event → scoring job + parent
  notification (simulated WA), tab-switch telemetry → audit log,
  single-device exam lock via Redis.
- **Billing (simulated)**: invoices + payments with idempotency keys;
  webhook verifies HMAC-SHA256 (`X-Signature` over raw body) and rejects
  bad signatures.
- **Attendance**: dynamic QR token, TOTP 15-second rotation (strict window).
- **Question bank**: teacher input sanitized with bluemonday (strict allowlist).
- **Frontend**: login, per-role dashboard (admin command palette Ctrl+K),
  distraction-free CBT page ("Tersimpan aman", right-click/copy blocked),
  report cards with green/yellow/red progress bars, admin audit log.
  YC style: white/`#F8FAFC`, `#0F172A` text, cobalt `#2563EB`, 1px `#E5E7EB`
  borders, 8px radius, Inter/system font.
- **Structured JSON logging** with PII redaction (`support/audit`).

## Key routes

- `GET /` — public landing page (guests); signed-in users are redirected to `/dashboard`
- `GET /login`, `POST /login`, `POST /logout`, `GET|POST /mfa/*`
- `GET /dashboard`, `GET /cbt`, `GET /cbt/{package}`, `POST /cbt/start`,
  `PATCH /cbt/{session}/answers`, `POST /cbt/{session}/submit`,
  `POST /cbt/{session}/telemetry`
- `GET /reports/{student}`, `POST /reports/scores`
- `POST /linking/generate|claim|verify-otp`
- `GET /billing/invoices`, `POST /billing/pay`, `POST /webhooks/payment`
- `GET /attendance/token/{class}`, `POST /attendance/checkin`
- `GET /admin/audit-logs`, `GET /admin/users`, `GET /csrf-token`, `GET /up`

## Known gaps / deviations from PRD v3.0

- All external integrations are **simulated**: no real Midtrans/Xendit keys,
  no real WhatsApp gateway (notifications go to `storage/logs/whatsapp.log`),
  no S3/R2 private storage or pre-signed PDF URLs (modules are metadata only).
- Background jobs run **synchronously inside event listeners** (no queue
  worker process required); job types in `jobs/` stay queue-ready.
- Linking-code brute force: the 3-attempt limit is enforced on the OTP step;
  an unknown 8-digit code is rejected without a per-code counter (lookup is
  by code hash).
- `POST /cbt/start` accepts `duration_seconds` only to *shorten* a session
  (test hook, capped at the package duration).
- Session cookie `Secure` flag is set only over HTTPS (framework default);
  run behind TLS in production.
- No load testing (k6), no `govulncheck`/OWASP ZAP scan, no daily DB backup
  yet — Fase 3 items.
- Real-time broadcasting (Reverb) is configured but no live channels are
  used in this MVP; exam timer sync is via the server `expires_at`.
- `go test ./...` passes (unit + feature tests); the scaffold's original
  Welcome-page test was replaced to match the new home redirect.
