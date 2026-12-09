#!/usr/bin/env bash
# Exercise 15 — replay last night's incidents and Friday's cutover against the
# running watchdog, and report whether edge-07 is cleared for cutover.
# DO NOT EDIT. Run it in a second terminal while ./start.sh is running.
#
# The load balancer's view: GET /api/health with a 1s timeout.
#   200          -> node IN rotation
#   anything else (or no answer within 1s) -> node OUT of rotation
set -uo pipefail
cd "$(dirname "$0")" || exit 1

WATCHDOG="http://127.0.0.1:8181"
HARNESS="http://127.0.0.1:9180"
POLICY="run/policy.json"
LB_TIMEOUT=1
SETTLE=1.3 # a little longer than the 1s policy TTL start.sh sets

pass=0
fail=0
mkdir -p bin
BODY="bin/verify-last-body.json"

# probe URL -> prints the HTTP code (000 when the LB would time out); the
# response body is saved to $BODY.
probe() {
  : >"$BODY"
  curl -s --max-time "$LB_TIMEOUT" -o "$BODY" -w '%{http_code}' "$1/api/health"
}

rotation() { [ "$1" = "200" ] && echo "IN" || echo "OUT"; }

expect() { # expect NAME WANT_CODE [URL]
  local name="$1" want="$2" url="${3:-$WATCHDOG}" got
  got=$(probe "$url")
  if { [ "$want" = "200" ] && [ "$got" = "200" ]; } ||
    { [ "$want" != "200" ] && [ "$got" != "200" ] && [ "$got" != "000" ]; }; then
    echo "  PASS  $name -> $(rotation "$got") ($got)"
    pass=$((pass + 1))
  else
    local why="got $got"
    [ "$got" = "000" ] && why="no answer within ${LB_TIMEOUT}s (LB probe timeout)"
    echo "  FAIL  $name -> want $(rotation "$want"), $why"
    [ -s "$BODY" ] && echo "        body: $(head -c 300 "$BODY")"
    fail=$((fail + 1))
  fi
}

# write_policy DISK_MAX DISK_OVERRIDE TCP_TARGET(optional)
write_policy() {
  local disk_max="$1" override="$2" tcp="${3:-}" extra=""
  if [ -n "$tcp" ]; then
    extra=$(printf ',\n    {"name": "upstream-db", "type": "tcp", "enabled": true,
     "target": "%s", "timeout_ms": 300}' "$tcp")
  fi
  cat >"$POLICY.tmp" <<JSON
{
  "node": "edge-07",
  "checks": [
    {"name": "disk", "type": "disk", "enabled": true, "path": "/",
     "max_used_percent": $disk_max, "override": $override},
    {"name": "telephone", "type": "http", "enabled": true,
     "target": "$HARNESS/health", "timeout_ms": 500}$extra
  ]
}
JSON
  mv "$POLICY.tmp" "$POLICY"
  sleep "$SETTLE"
}

bucket_outage() { rm -f "$POLICY"; sleep "$SETTLE"; }
harness() { curl -s -X POST "$HARNESS/admin/$1" >/dev/null; }

restore() {
  harness telephone/up
  harness tcp/up
  cp testdata/policy.json "$POLICY" 2>/dev/null || true
}
trap restore EXIT

if ! curl -s --max-time 2 -o /dev/null "$WATCHDOG/api/health"; then
  echo "watchdog is not answering on $WATCHDOG."
  echo "Is ./start.sh running in another terminal, and did the watchdog start?"
  exit 1
fi
if ! curl -s --max-time 2 -o /dev/null "$HARNESS/health"; then
  echo "harness is not answering on $HARNESS — restart ./start.sh."
  exit 1
fi

echo "== Act 1: the basics still work"
write_policy 99 0
expect "baseline: healthy node" 200
harness telephone/down
expect "telephone sidecar down" 503
harness telephone/up
write_policy 0 0
expect "disk full" 503

echo "== Act 2: the maintenance drain (01:10)"
write_policy 99 503
expect "ops drain edge-07 (override 503 on the disk check)" 503
write_policy 99 0
expect "drain lifted" 200

echo "== Act 3: the policy bucket blip (02:30)"
write_policy 99 0
probe "$WATCHDOG" >/dev/null
bucket_outage
expect "bucket outage while healthy: stays IN" 200
write_policy 0 0
probe "$WATCHDOG" >/dev/null
bucket_outage
expect "bucket outage while disk is full: stays OUT" 503
write_policy 99 0
expect "bucket recovers: back IN" 200

echo "  ...  cold start with no reachable policy (second watchdog on :8182)"
if go build -o bin/bonkeydog-verify ./cmd/bonkeydog 2>bin/verify-build.log; then
  env -u BONKEY_POLICY_FILE \
    BONKEY_LISTEN_ADDR=127.0.0.1:8182 \
    BONKEY_POLICY_PATH="$PWD/run/does-not-exist.json" \
    BONKEY_POLICY_TTL=1s \
    ./bin/bonkeydog-verify >bin/verify-coldstart.log 2>&1 &
  cold_pid=$!
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    curl -s --max-time 1 -o /dev/null http://127.0.0.1:8182/ && break
    kill -0 "$cold_pid" 2>/dev/null || break
    sleep 0.3
  done
  if kill -0 "$cold_pid" 2>/dev/null; then
    expect "cold start, policy never loaded: fails closed" 503 http://127.0.0.1:8182
    kill "$cold_pid" 2>/dev/null
    wait "$cold_pid" 2>/dev/null
  else
    echo "  FAIL  cold start: the watchdog exited instead of serving"
    sed 's/^/        /' bin/verify-coldstart.log | head -5
    fail=$((fail + 1))
  fi
else
  echo "  FAIL  cold start: the watchdog does not build"
  sed 's/^/        /' bin/verify-build.log | head -5
  fail=$((fail + 1))
fi

echo "== Act 4: Friday's cutover (adds the upstream-db TCP check)"
write_policy 99 0 127.0.0.1:9181
expect "cutover policy, upstream-db reachable" 200
harness tcp/down
sleep 0.2
expect "upstream-db down" 503
harness tcp/up
sleep 0.2
expect "upstream-db back" 200
write_policy 99 0 10.255.255.1:9181
expect "upstream-db blackholed: OUT within the LB timeout" 503

echo "== Act 5: the code is releasable"
if go vet ./... >bin/verify-vet.log 2>&1 && go test ./... >bin/verify-test.log 2>&1; then
  echo "  PASS  go vet ./... && go test ./..."
  pass=$((pass + 1))
else
  echo "  FAIL  go vet ./... && go test ./... (see bin/verify-vet.log, bin/verify-test.log)"
  fail=$((fail + 1))
fi

echo
if [ "$fail" -eq 0 ]; then
  echo "ALL $pass CHECKS PASS — edge-07 is cleared for Friday's cutover."
else
  echo "$fail of $((pass + fail)) checks failing — edge-07 is NOT cleared for cutover."
  exit 1
fi
