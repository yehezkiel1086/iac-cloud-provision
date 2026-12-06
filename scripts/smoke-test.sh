#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://10.10.10.10}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@jobboard.local}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-change-me-admin-password}"

pass() { echo "[PASS] $1"; }
fail() { echo "[FAIL] $1" >&2; exit 1; }

check_status() {
    local name="$1"
    local expected="$2"
    local url="$3"
    local code
    code="$(curl -sS -o /dev/null -w "%{http_code}" "$url" || echo "000")"
    if [ "$code" != "$expected" ]; then
        fail "$name: expected HTTP $expected from $url, got $code"
    fi
    pass "$name (HTTP $code)"
}

extract_json_field() {
    local json="$1"
    local field="$2"
    python3 -c 'import json,sys; d=json.loads(sys.argv[1]); print(d.get(sys.argv[2], ""))' "$json" "$field"
}

echo "Running smoke tests against ${BASE_URL}..."

check_status "nginx /healthz" "200" "${BASE_URL}/healthz"
check_status "frontend /" "200" "${BASE_URL}/"

health_body="$(curl -fsS "${BASE_URL}/api/v1/health")" || fail "GET /api/v1/health failed"
echo "$health_body" | grep -q '"status":"ok"' || fail "/api/v1/health not ok: $health_body"
pass "backend /api/v1/health (status=ok)"

# User register -> login -> list jobs
smoke_email="smoke-$(date +%s)@example.com"
reg_code="$(curl -sS -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"Smoke User\",\"email\":\"${smoke_email}\",\"password\":\"password123\"}")"
[ "$reg_code" = "201" ] || fail "register user failed with HTTP $reg_code"
pass "register user (${smoke_email})"

login_body="$(curl -fsS -X POST "${BASE_URL}/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"${smoke_email}\",\"password\":\"password123\"}")" || fail "user login failed"
user_token="$(extract_json_field "$login_body" "access_token")"
[ -n "$user_token" ] || fail "missing user access_token"
pass "user login"

jobs_body="$(curl -fsS "${BASE_URL}/api/v1/jobs")" || fail "GET /api/v1/jobs failed"
echo "$jobs_body" | grep -q '"items"' || fail "unexpected /api/v1/jobs response: $jobs_body"
pass "list published jobs"

# Seeded admin login -> create job
admin_login="$(curl -fsS -X POST "${BASE_URL}/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"${ADMIN_EMAIL}\",\"password\":\"${ADMIN_PASSWORD}\"}")" || fail "admin login failed"
admin_token="$(extract_json_field "$admin_login" "access_token")"
[ -n "$admin_token" ] || fail "missing admin access_token"
pass "admin login"

create_code="$(curl -sS -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/v1/admin/jobs" \
    -H "Authorization: Bearer ${admin_token}" \
    -H "Content-Type: application/json" \
    -d '{"title":"Smoke Test Engineer","company":"JobBoard","location":"Remote","description":"Automated smoke check","employment_type":"full-time","is_published":true}')"
[ "$create_code" = "201" ] || fail "admin create job failed with HTTP $create_code"
pass "admin create job"

echo "All smoke tests passed."
