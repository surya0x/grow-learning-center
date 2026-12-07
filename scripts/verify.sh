#!/bin/bash
# Grow Learning Center v3.0 — verification script (no secrets printed).
set -u
cd ~/workspace/grow-learning-center
BASE=http://localhost:8000
DEMO_PASS=$(cat .demo-password)
RUNID=$(date +%s)
PASS=0; FAIL=0
ok()   { if [ "$1" = 0 ]; then echo "PASS: $2"; PASS=$((PASS+1)); else echo "FAIL: $2"; FAIL=$((FAIL+1)); fi; }
check(){ local cond="$1" label="$2"; if eval "$cond"; then ok 0 "$label"; else ok 1 "$label"; fi; }

# --- ids from DB (public ids only) ---
Q() { PGPASSWORD=$(cat .dbpass) psql -h 127.0.0.1 -U grow_app -d grow_learning -t -A -c "$1"; }
PKG=$(Q "select public_id from exam_packages where title='Tryout Matematika Dasar' limit 1")
CLASS=$(Q "select public_id from classes where name='Kelas 7A' limit 1")
M1=$(Q "select public_id from users where email='murid1@grow.local'")
M2=$(Q "select public_id from users where email='murid2@grow.local'")
INV=$(Q "select public_id from invoices where status='UNPAID' limit 1")

login() { # $1=email $2=jar
  local jar="$2"
  curl -s -c "$jar" "$BASE/login" -o /dev/null
  local tok
  tok=$(curl -s -b "$jar" -c "$jar" "$BASE/csrf-token" | python3 -c 'import sys,json;print(json.load(sys.stdin)["csrf_token"])')
  local code
  code=$(curl -s -b "$jar" -c "$jar" -H 'Content-Type: application/json' -H 'Accept: application/json' \
    -H "X-CSRF-TOKEN: $tok" -d "{\"email\":\"$1\",\"password\":\"$DEMO_PASS\"}" "$BASE/login" -o /tmp/login-$1.json -w '%{http_code}')
  # Login rotates the CSRF token: fetch the fresh one for subsequent calls.
  tok=$(curl -s -b "$jar" -c "$jar" "$BASE/csrf-token" | python3 -c 'import sys,json;print(json.load(sys.stdin)["csrf_token"])')
  echo "$tok" > "/tmp/tok-$1"
  echo "$code"
}
csrf() { cat "/tmp/tok-$1"; }

echo "== 1. services up =="
check "[ \"\$(curl -s -o /dev/null -w '%{http_code}' $BASE/up)\" = 200 ]" "GET /up = 200"
check "[ \"\$(redis-cli ping)\" = PONG ]" "redis PONG"
check "[ \"\$(curl -s -o /dev/null -w '%{http_code}' $BASE/login)\" = 200 ]" "login page renders (frontend built)"

echo "== 2. login per role + IDOR =="
S_JAR=/tmp/jar-student.txt; P_JAR=/tmp/jar-parent.txt; A_JAR=/tmp/jar-admin.txt; T_JAR=/tmp/jar-teacher.txt
CODE=$(login murid1@grow.local $S_JAR); check "[ \"$CODE\" = 200 ]" "student login 200 (got $CODE)"
CODE=$(login ortu@grow.local $P_JAR);   check "[ \"$CODE\" = 200 ]" "parent login 200 (got $CODE)"
CODE=$(login guru@grow.local $T_JAR);   check "[ \"$CODE\" = 200 ]" "teacher login 200 (got $CODE)"
CODE=$(login admin@grow.local $A_JAR);  check "[ \"$CODE\" = 200 ]" "admin login 200 (got $CODE)"
DASH=$(curl -s -b $S_JAR -H 'Accept: application/json' $BASE/dashboard -w '\n%{http_code}' | tail -1)
check "[ \"$DASH\" = 200 ]" "student dashboard 200"
# parent A (ortu, linked to murid1) requests murid2's report -> 404
RPT=$(curl -s -b $P_JAR -H 'Accept: application/json' "$BASE/reports/$M2" -o /dev/null -w '%{http_code}')
check "[ \"$RPT\" = 404 ]" "parent GET report of other parent's child -> 404 (got $RPT)"
RPT_OK=$(curl -s -b $P_JAR -H 'Accept: application/json' "$BASE/reports/$M1" -o /dev/null -w '%{http_code}')
check "[ \"$RPT_OK\" = 200 ]" "parent GET own child's report -> 200 (got $RPT_OK)"

echo "== 3. MFA admin =="
TOK=$(csrf admin@grow.local)
ENROL=$(curl -s -b $A_JAR -c $A_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TOK" -d '{}' $BASE/mfa/enrol)
SECRET=$(echo "$ENROL" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("secret",""))')
check "[ -n \"$SECRET\" ]" "admin MFA enrol returns secret"
totp() { python3 - "$1" <<'EOF'
import sys, hmac, hashlib, base64, struct, time
secret = sys.argv[1]
key = base64.b32decode(secret)
counter = int(time.time()) // 30
msg = struct.pack(">Q", counter)
digest = hmac.new(key, msg, hashlib.sha1).digest()
o = digest[-1] & 0x0F
code = (struct.unpack(">I", digest[o:o+4])[0] & 0x7FFFFFFF) % 1000000
print(f"{code:06d}")
EOF
}
CODE_TOTP=$(totp "$SECRET")
V=$(curl -s -b $A_JAR -c $A_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TOK" -d "{\"code\":\"$CODE_TOTP\"}" $BASE/mfa/enrol/verify -o /dev/null -w '%{http_code}')
check "[ \"$V\" = 200 ]" "admin enrol verify with correct TOTP -> 200 (got $V)"
# logout + login again -> must require MFA
TOK=$(csrf admin@grow.local)
curl -s -b $A_JAR -c $A_JAR -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TOK" -d '{}' $BASE/logout -o /dev/null
A_JAR2=/tmp/jar-admin2.txt
LOGIN2=$(login admin@grow.local $A_JAR2)
grep -q mfa_required /tmp/login-admin@grow.local.json && MFA_REQ=1 || MFA_REQ=0
check "[ \"$MFA_REQ\" = 1 ]" "admin re-login without TOTP -> mfa_required"
DASH2=$(curl -s -b $A_JAR2 -H 'Accept: application/json' $BASE/dashboard -o /dev/null -w '%{http_code}')
check "[ \"$DASH2\" = 403 ]" "dashboard before MFA verify -> 403 JSON (got $DASH2)"
TOK2=$(csrf admin@grow.local)  # note: csrf() reads /tmp/tok-admin@... which login() overwrote
# /tmp/tok file was overwritten by second login; token belongs to jar2 session
TOK2=$(cat /tmp/tok-admin@grow.local)
BAD=$(curl -s -b $A_JAR2 -c $A_JAR2 -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TOK2" -d '{"code":"000000"}' $BASE/mfa/verify -o /dev/null -w '%{http_code}')
check "[ \"$BAD\" = 422 ]" "MFA verify wrong code -> 422 (got $BAD)"
GOOD=$(totp "$SECRET")
OKV=$(curl -s -b $A_JAR2 -c $A_JAR2 -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TOK2" -d "{\"code\":\"$GOOD\"}" $BASE/mfa/verify -o /dev/null -w '%{http_code}')
check "[ \"$OKV\" = 200 ]" "MFA verify correct code -> 200 (got $OKV)"
DASH3=$(curl -s -b $A_JAR2 -H 'Accept: application/json' $BASE/dashboard -o /dev/null -w '%{http_code}')
check "[ \"$DASH3\" = 200 ]" "dashboard after MFA -> 200 (got $DASH3)"
A_JAR=$A_JAR2

echo "== 4-6. CBT =="
STOK=$(cat /tmp/tok-murid1@grow.local)
START=$(curl -s -b $S_JAR -c $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -d "{\"package_public_id\":\"$PKG\",\"duration_seconds\":5}" $BASE/cbt/start)
echo "$START" > /tmp/cbt-start.json
SESS=$(echo "$START" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("session_public_id",""))')
check "[ -n \"$SESS\" ]" "CBT start returns session"
if echo "$START" | grep -qiE 'correct_key|IsCorrect|explanation'; then ok 1 "CBT start props leak answer key/explanation"; else ok 0 "CBT start props have NO IsCorrect/Explanation"; fi
NQ=$(echo "$START" | python3 -c 'import sys,json;print(len(json.load(sys.stdin).get("questions",[])))')
check "[ \"$NQ\" = 5 ]" "CBT start returns 5 questions (got $NQ)"
# answer all "A" (only Q3 correct -> score 1/5)
ANS=$(echo "$START" | python3 -c 'import sys,json;d=json.load(sys.stdin);print(json.dumps({"answers":{q["public_id"]:"A" for q in d["questions"]}}))')
P1=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -X PATCH -d "$ANS" "$BASE/cbt/$SESS/answers" -o /dev/null -w '%{http_code}')
check "[ \"$P1\" = 200 ]" "PATCH answers before expiry -> 200 (got $P1)"
# telemetry
TEL=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -d '{"event":"tab_switch"}' "$BASE/cbt/$SESS/telemetry" -o /dev/null -w '%{http_code}')
check "[ \"$TEL\" = 200 ]" "telemetry tab_switch accepted (got $TEL)"
echo "-- waiting 6s for session expiry --"
sleep 6
P2=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -X PATCH -d "$ANS" "$BASE/cbt/$SESS/answers" -o /dev/null -w '%{http_code}')
check "[ \"$P2\" = 403 ]" "PATCH answers after expires_at -> 403 (got $P2)"
SUB=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -d '{}' "$BASE/cbt/$SESS/submit")
SCORE=$(echo "$SUB" | python3 -c 'import sys,json;d=json.load(sys.stdin);print(d.get("score"),"/",d.get("total"))')
check "[ \"$SCORE\" = \"1 / 5\" ]" "submit score = 1/5 = 20% (got $SCORE)"

echo "== 7. webhook + idempotency =="
Q "insert into invoices (public_id, user_id, amount, status, due_date, created_at, updated_at) select 'inv-wh-$RUNID', (select id from users where email='ortu@grow.local'), 500000, 'UNPAID', current_date+30, now(), now();" >/dev/null
INV=inv-wh-$RUNID
# second invoice for pay-idempotency test
Q "insert into invoices (public_id, user_id, amount, status, due_date, created_at, updated_at) select 'inv-test-$RUNID', (select id from users where email='ortu@grow.local'), 250000, 'UNPAID', current_date+30, now(), now() where not exists (select 1 from invoices where public_id='inv-test-$RUNID');" >/dev/null
INV2=inv-test-$RUNID
hmac_sig() { python3 - "$1" <<'EOF'
import sys, hmac, hashlib
secret = open('.payment-secret').read().strip().encode()
body = sys.argv[1].encode()
print(hmac.new(secret, body, hashlib.sha256).hexdigest())
EOF
}
PTOK=$(cat /tmp/tok-ortu@grow.local)
PAY1=$(curl -s -b $P_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $PTOK" -d "{\"invoice_public_id\":\"$INV2\",\"idempotency_key\":\"pay-key-$RUNID\"}" $BASE/billing/pay)
PAY2=$(curl -s -b $P_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $PTOK" -d "{\"invoice_public_id\":\"$INV2\",\"idempotency_key\":\"pay-key-$RUNID\"}" $BASE/billing/pay)
DUP2=$(echo "$PAY2" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("duplicate"))')
check "[ \"$DUP2\" = True ]" "same idempotency key 2x -> duplicate=true"
CNT=$(Q "select count(*) from payments where idempotency_key='pay-key-$RUNID';")
check "[ \"$CNT\" = 1 ]" "only 1 payment row for that key (got $CNT)"
BODY="{\"invoice_public_id\":\"$INV\",\"idempotency_key\":\"wh-key-$RUNID\",\"amount\":500000,\"status\":\"PAID\"}"
BADSIG=$(curl -s -H 'Content-Type: application/json' -H "X-Signature: deadbeef" -d "$BODY" $BASE/webhooks/payment -o /dev/null -w '%{http_code}')
check "[ \"$BADSIG\" = 403 ]" "webhook wrong signature -> 403 (got $BADSIG)"
GOODSIG=$(hmac_sig "$BODY")
W1=$(curl -s -H 'Content-Type: application/json' -H "X-Signature: $GOODSIG" -d "$BODY" $BASE/webhooks/payment -o /dev/null -w '%{http_code}')
check "[ \"$W1\" = 200 ]" "webhook correct signature -> 200 (got $W1)"
W2=$(curl -s -H 'Content-Type: application/json' -H "X-Signature: $GOODSIG" -d "$BODY" $BASE/webhooks/payment)
DUPW=$(echo "$W2" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("duplicate"))')
check "[ \"$DUPW\" = True ]" "webhook replay same key -> duplicate=true"
CNTW=$(Q "select count(*) from payments where idempotency_key='wh-key-$RUNID';")
check "[ \"$CNTW\" = 1 ]" "only 1 payment from webhook replay (got $CNTW)"
INVST=$(Q "select status from invoices where public_id='$INV';")
check "[ \"$INVST\" = PAID ]" "invoice marked PAID by webhook (got $INVST)"

echo "== 8. security headers + generic errors =="
H=$(curl -s -I $BASE/login)
echo "$H" | grep -qi 'content-security-policy:' && ok 0 "CSP header present" || ok 1 "CSP header present"
echo "$H" | grep -qi 'x-frame-options: DENY' && ok 0 "X-Frame-Options DENY" || ok 1 "X-Frame-Options DENY"
echo "$H" | grep -qi 'x-content-type-options: nosniff' && ok 0 "nosniff header" || ok 1 "nosniff header"
echo "$H" | grep -qi 'strict-transport-security:' && ok 0 "HSTS header" || ok 1 "HSTS header"
ERR404=$(curl -s $BASE/route-yang-tidak-ada)
if echo "$ERR404" | grep -qiE 'goroutine|stack trace|panic\('; then ok 1 "404 page leaks stack trace"; else ok 0 "404 page generic, no stack trace"; fi

echo "== 9. audit log =="
# teacher manual score change (triggers manual_score_change)
TTOK=$(cat /tmp/tok-guru@grow.local)
# teacher has no TOTP enrolled, so no MFA gate
MS=$(curl -s -b $T_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $TTOK" -d "{\"session_public_id\":\"$SESS\",\"score\":2}" $BASE/reports/scores -o /dev/null -w '%{http_code}')
check "[ \"$MS\" = 200 ]" "teacher manual score change -> 200 (got $MS)"
AUD=$(curl -s -b $A_JAR -H 'Accept: application/json' $BASE/admin/audit-logs)
for A in login exam_submitted exam_violation manual_score_change; do
  echo "$AUD" | grep -q "\"action\":\"$A\"" && ok 0 "audit log contains $A" || ok 1 "audit log contains $A"
done

echo "== 10. QR attendance expiry =="
Q "delete from attendance where user_id in (select id from users where email like 'murid%');" >/dev/null
QTOK=$(curl -s -b $T_JAR -H 'Accept: application/json' "$BASE/attendance/token/$CLASS" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("token",""))')
check "[ -n \"$QTOK\" ]" "teacher gets QR token"
echo "-- waiting 16s for QR token to expire --"
sleep 16
OLD=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -d "{\"class_public_id\":\"$CLASS\",\"token\":\"$QTOK\"}" $BASE/attendance/checkin -o /dev/null -w '%{http_code}')
check "[ \"$OLD\" = 403 ]" "expired QR token (15s) -> 403 (got $OLD)"
QTOK2=$(curl -s -b $T_JAR -H 'Accept: application/json' "$BASE/attendance/token/$CLASS" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("token",""))')
NEW=$(curl -s -b $S_JAR -H 'Content-Type: application/json' -H 'Accept: application/json' -H "X-CSRF-TOKEN: $STOK" -d "{\"class_public_id\":\"$CLASS\",\"token\":\"$QTOK2\"}" $BASE/attendance/checkin -o /dev/null -w '%{http_code}')
check "[ \"$NEW\" = 200 ]" "fresh QR token check-in -> 200 (got $NEW)"

echo "== 11. go vet / go test =="
export PATH=/usr/local/go/bin:$PATH TMPDIR=/home/hatch/workspace/.tmp-go-build GOCACHE=/home/hatch/workspace/.cache/go-build
go vet ./... >/tmp/vet.log 2>&1 && ok 0 "go vet clean" || { ok 1 "go vet clean"; tail -5 /tmp/vet.log; }
go test ./... >/tmp/test.log 2>&1 && ok 0 "go test ./... pass" || { ok 1 "go test ./... pass"; tail -15 /tmp/test.log; }

echo
echo "RESULT: PASS=$PASS FAIL=$FAIL"
