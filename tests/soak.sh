#!/bin/sh
set -eu
exec python3 "$(dirname "$0")/soak.py" "${1:-7200}" "${2:-soak.jsonl}"
