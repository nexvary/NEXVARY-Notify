#!/bin/sh
# Requires a NEW disposable, empty local database, CTL and a new evidence directory.
set -eu
case "$DATABASE_URL" in postgres://postgres@127.0.0.1:55432/phase*\?sslmode=disable) ;; *) exit 2;; esac
umask 077
mkdir "$2"
unset LAB_HOOK_TOKEN LAB_SMTP LAB_WEBPUSH_FILE NTFY_PASSWORD LAB_PORT CONTAINER
export LAB_71=1 NEXVARY_NOTIFY_URL=http://127.0.0.1:8080
"$CTL" migrate
"$CTL" server & API_PID=$!
"$CTL" worker & WORKER_PID=$!
export API_PID WORKER_PID
trap 'kill "$API_PID" "$WORKER_PID" 2>/dev/null || true' EXIT
sleep 1
kill -0 "$API_PID" "$WORKER_PID"
python3 tests/soak.py "$1" "$2/heartbeats.jsonl" >"$2/digest"
python3 tests/verify_soak.py "$2/heartbeats.jsonl" "$(cat "$2/digest")" "$1" >"$2/verification"
