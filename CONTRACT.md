# CONTRACT — Grow Learning Center v3.0

> Supersedes the v2.1 contract (Laravel PHP + Go services). This is the
> single-binary `laravel/go` monolith contract.

## Runtime

| Service | Address |
|---|---|
| Go server (`laravel/go` v0.2.0, module `app`) | `http://localhost:8000` (binds `127.0.0.1:8000`) |
| PostgreSQL 16 | `127.0.0.1:5432`, database `grow_learning`, role `grow_app` |
| Redis 7 | `127.0.0.1:6379`, no password, DB 0 (sessions/data), DB 1 (cache) |
| Frontend | Inertia React 19 + TypeScript + Tailwind 4, built with `npm run build` into `public/build/` |

Environment: `APP_ENV=production`, `APP_DEBUG=false`, `SESSION_DRIVER=redis`,
`SESSION_ENCRYPT=true`. Secrets live as 0600 files in the project root
(`.dbpass`, `.demo-password`, `.hmac-secret`, `.payment-secret`) and are
never printed or committed.

## Database schema (PostgreSQL)

- `users` — `id`, `public_id` (UUIDv7, unique), `name`, `email` (unique),
  `password` (Argon2id), `role` (`admin|teacher|student|parent`),
  `parent_id` (nullable FK → users, the linked parent of a student),
  `nik_enc`, `phone_enc`, `address_enc`, `totp_secret_enc` (AES-256-GCM),
  `totp_enabled`, `email_verified_at`, `remember_token`, timestamps.
- `classes` — `public_id`, `name`, `teacher_id`, `capacity`.
- `schedules` — `class_id`, `day_of_week`, `start_time`, `end_time`.
- `modules` — `class_id`, `title`, `content_sanitized`.
- `exam_packages` — `public_id`, `class_id`, `title`, `duration_seconds`.
- `questions` — `package_id`, `stem`, `options` (JSONB `[{key,text}]`),
  `correct_key`, `explanation`, `difficulty`.
- `exam_sessions` — `public_id`, `user_id`, `package_id`, `status`
  (`IN_PROGRESS|SUBMITTED|EXPIRED`), `started_at`, `expires_at`, `score`,
  `submitted_at`, `idempotency_key` (unique).
- `exam_answers` — `session_id`, `question_id`, `selected_key`
  (unique per session+question).
- `invoices` — `public_id`, `user_id`, `amount` (IDR, integer), `status`
  (`UNPAID|PAID`), `due_date`.
- `payments` — `public_id`, `invoice_id`, `amount`, `status`,
  `idempotency_key` (unique), `provider_ref`.
- `attendance` — `public_id`, `user_id`, `class_id`, `checked_in_at`, `method`.
- `audit_logs` — `public_id`, `actor_id`, `action`, `entity`, `entity_id`,
  `detail`, `ip_address`, `created_at`. **Append-only**: a trigger rejects
  UPDATE/DELETE.
- `linking_codes` — `student_id`, `code_hash` (SHA-256), `expires_at`,
  `attempts`, `used`.
- Framework tables: `sessions`, `cache`, `cache_locks`, `jobs`,
  `failed_jobs`, `migrations`.

## Redis keys

| Key | Purpose |
|---|---|
| `grow:cbt:session:<sessionPublicID>` | CBT state JSON (`started_at`, `expires_at`, shuffled question/option order, answers); TTL = duration + 60 s |
| `grow:cbt:lock:<userID>` | Single-device exam lock → active session public id |
| `grow:linking:pending:<parentID>` | Student id awaiting OTP confirmation (10 min) |
| `grow:linking:otp:<parentID>` | Simulated OTP (10 min) |
| `grow:linking:otp_attempts:<parentID>` | Wrong-OTP counter (max 3) |
| `grow:linking:code_id:<parentID>` | Linking-code row being claimed |
| `laravel_session:*` (framework) | Encrypted server-side sessions |

## Events / listeners / jobs

- `events.ExamSubmitted{SessionPublicID, UserID, PackageID, Score, Total}` →
  `listeners.HandleExamSubmitted` → `jobs.CalculateExamScore` (re-score from
  stored answers) + audit `exam_submitted` + `jobs.SendWhatsAppNotification`
  to the parent (simulated, appended to `storage/logs/whatsapp.log`).
- `events.StudentCheckedIn{UserID, ClassID}` →
  `listeners.HandleStudentCheckedIn` → audit + parent WA notification
  (simulated).
- Jobs run synchronously inside listeners in this MVP (no queue worker).

## Inertia pages

`Auth/Login`, `Auth/MFA`, `Auth/MFAEnrol`, `Dashboard`, `CBT/List`,
`CBT/Exam`, `Reports/Show`, `Admin/AuditLog`, `Error`.
Shared props: `auth.user`, `csrfToken`, `name`, `status`.

## HTTP surface (all under the `web` group: session + CSRF, except webhook)

- `GET /` → redirect `/dashboard` (signed in) or `/login`
- `GET /login`, `POST /login`, `POST /logout`
- `GET /mfa`, `POST /mfa/verify`, `GET /mfa/enrol`, `POST /mfa/enrol`,
  `POST /mfa/enrol/verify`
- `GET /dashboard` (MFA-gated for admin/teacher)
- `GET /cbt`, `GET /cbt/{package}`, `POST /cbt/start`,
  `PATCH /cbt/{session}/answers`, `POST /cbt/{session}/submit`,
  `POST /cbt/{session}/telemetry` (students)
- `GET /reports/{student}` (ownership-enforced; 404 on cross-parent access),
  `POST /reports/scores` (teacher/admin, audited)
- `POST /linking/generate` (student), `POST /linking/claim`,
  `POST /linking/verify-otp` (parent)
- `GET /billing/invoices`, `POST /billing/pay` (idempotency key)
- `POST /webhooks/payment` — CSRF-exempt; requires
  `X-Signature: hex(HMAC-SHA256(.payment-secret, raw body))`
- `GET /attendance/token/{class}` (teacher/admin),
  `POST /attendance/checkin` (student, 15 s TOTP, strict window)
- `POST /questions` (teacher/admin, bluemonday-sanitized)
- `GET /admin/audit-logs`, `GET /admin/users` (admin)
- `GET /csrf-token`, `GET /up` (health)

## Security invariants

- Deny by default; every handler re-checks role + ownership.
- Answer keys (`correct_key`) and `explanation` are never serialized while a
  CBT session is `IN_PROGRESS`.
- Answers after `expires_at` → 403 + `exam_violation` audit entry.
- Payments are idempotent on `idempotency_key` (pay endpoint + webhook).
- Security headers on every response: CSP, `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, HSTS.
- TOTP: MFA period 30 s (±1 step tolerance); attendance QR period 15 s
  (strict, current window only).
- PII (NIK, phone, address, TOTP secret) stored AES-256-GCM; key derived
  from `.hmac-secret`. Passwords Argon2id (m=64 MiB, t=3, p=2).
