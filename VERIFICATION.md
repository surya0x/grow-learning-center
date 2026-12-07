# VERIFICATION — Grow Learning Center v3.0 MVP

Run: **2026-12-07 ~10:26 WIB**, against the live server on
`http://localhost:8000` (binary `./grow-app`, Postgres 16 + Redis 7 up).
Reproducible via `scripts/verify.sh` (46 curl/DB assertions; needs the
server running and demo data seeded).

Final result: **46/46 PASS, 0 FAIL**.

## 1. Postgres + Redis + Go server hidup; frontend ter-build, halaman bisa dibuka — LOLOS

- `GET /up` → 200; `redis-cli ping` → PONG; `GET /login` → 200 (Inertia page renders).
- `npm run build` sukses (13 asset, `app-*.js` 358 kB); `npm run types:check` (`tsc --noEmit`) bersih.

## 2. Login tiap role berhasil; parent A GET rapor anak parent B → 403/404 — LOLOS

- Login `murid1`, `ortu`, `guru`, `admin` (demo password) → 200 + dashboard 200.
- Parent `ortu@grow.local` (linked to Murid Satu) `GET /reports/<murid2>` → **404**;
  `GET /reports/<murid1>` → **200**.

## 3. Login admin tanpa TOTP setelah enrol → ditolak; dengan TOTP benar → lolos — LOLOS

- `POST /mfa/enrol` → secret + otpauth URI; verify kode TOTP benar → 200 (MFA aktif).
- Logout + login ulang → respons `{"mfa_required": true}`; `GET /dashboard` → **403**.
- `POST /mfa/verify` kode salah → **422**; kode benar → **200**; dashboard → 200.
- Catatan: setelah verifikasi, TOTP admin di-reset (`totp_enabled=false`) agar
  akun demo bisa enrol ulang dari awal (secret enrol saat verifikasi tidak disimpan).

## 4. CBT start → props/soal TANPA IsCorrect/Explanation — LOLOS

- `POST /cbt/start` mengembalikan 5 soal dengan opsi A–E; respons tidak
  mengandung `correct_key`, `IsCorrect`, atau `explanation` (dicek via grep
  pada body JSON).

## 5. PATCH jawaban setelah expires_at (sesi 5 detik) → 403 — LOLOS

- Sesi dibuat dengan `duration_seconds: 5`; PATCH sebelum expiry → 200
  ("Tersimpan aman"); setelah sleep 6 detik, PATCH yang sama → **403** +
  entri audit `exam_violation`.

## 6. Submit → skor benar (1 dari 5 benar = 20) — LOLOS

- Semua jawaban "A" (hanya soal 3 yang kunci jawabannya A) → submit
  mengembalikan `{"score": 1, "total": 5}`. Skor dihitung server-side dari
  `questions.correct_key`; event `ExamSubmitted` → re-scoring job + notifikasi
  WA simulasi ke orang tua (`storage/logs/whatsapp.log`).

## 7. Webhook signature salah → ditolak; idempotency key sama 2x → hanya 1 pembayaran — LOLOS

- `POST /webhooks/payment` dengan `X-Signature: deadbeef` → **403**;
  dengan HMAC-SHA256 benar (kunci `.payment-secret`) → **200**; replay
  dengan key yang sama → `{"duplicate": true}` dan hanya **1** baris payment.
- `POST /billing/pay` dengan idempotency key yang sama 2x → `duplicate: true`,
  1 baris payment; invoice berubah `UNPAID` → `PAID`.

## 8. Security headers muncul; error tidak bocorkan stack trace — LOLOS

`curl -I /login`:

- `Content-Security-Policy: default-src 'self'; … frame-ancestors 'none'`
- `X-Frame-Options: DENY`
- `X-Content-Type-Options: nosniff`
- `Strict-Transport-Security: max-age=31536000; includeSubDomains`
- `GET /route-yang-tidak-ada` → halaman 404 generik, tidak mengandung
  `goroutine` / `stack trace` / `panic(` (`APP_DEBUG=false`).

## 9. Audit log berisi entri login, perubahan nilai, pelanggaran ujian — LOLOS

`GET /admin/audit-logs` (admin) mengandung action: `login`,
`exam_submitted`, `exam_violation` (telemetry tab-switch + jawaban telat),
`manual_score_change` (guru mengubah skor via `POST /reports/scores` → 200).
Tabel `audit_logs` append-only (trigger menolak UPDATE/DELETE).

## 10. Token QR attendance kadaluarsa (15 detik) → ditolak — LOLOS

- `GET /attendance/token/<kelas>` (guru) → token; setelah sleep 16 detik,
  `POST /attendance/checkin` dengan token lama → **403** (verifikasi TOTP
  strict, hanya window berjalan).
- Token baru → check-in **200** + notifikasi WA simulasi ke orang tua.

## 11. `go vet ./...` bersih; `go test ./...` untuk test yang ditulis — LOLOS

- `go vet ./...` — bersih, tanpa error.
- `go test ./...` — semua paket lolos: unit test `support/security`
  (Argon2id round-trip, AES-256-GCM round-trip, TOTP round-trip, sanitasi
  bluemonday, UUIDv7) + feature test `tests/feature` (redirect home→login,
  halaman login render, dashboard butuh login, login password salah → 422,
  login demo → 200, webhook signature salah → 403).
