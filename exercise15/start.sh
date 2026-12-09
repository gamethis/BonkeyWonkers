#!/usr/bin/env bash
# Exercise 15 — build and run the harness (background) + watchdog (foreground).
# DO NOT EDIT. Ctrl-C stops the watchdog; the harness is stopped on exit.
#
#   watchdog   127.0.0.1:8181   (what the load balancer polls)
#   harness    127.0.0.1:9180   telephone sidecar + admin routes
#              127.0.0.1:9181   upstream-db (TCP)
#              127.0.0.1:9182   blackhole (connections hang; used by verify)
#
# The live policy is run/policy.json. It starts as a copy of
# testdata/policy.json; verify.sh rewrites it to drive each scenario.
set -euo pipefail
cd "$(dirname "$0")"

mkdir -p bin run
echo "building harness + watchdog..."
go build -o bin/harness ./harness
go build -o bin/bonkeydog ./cmd/bonkeydog

cp testdata/policy.json run/policy.json

echo "starting harness..."
./bin/harness &
HARNESS_PID=$!
trap 'kill "$HARNESS_PID" 2>/dev/null || true' EXIT
sleep 1

export BONKEY_LISTEN_ADDR="127.0.0.1:8181"
export BONKEY_POLICY_PATH="$PWD/run/policy.json"
export BONKEY_POLICY_TTL="1s"

echo "starting watchdog (Ctrl-C to stop)..."
./bin/bonkeydog
