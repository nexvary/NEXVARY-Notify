#!/bin/sh
set -eu
# Only for releases compatible with the current schema.
test "${1:-}" = --schema-compatible
docker image tag nexvary-notify:previous nexvary-notify:1.0.0-local
docker compose up -d --no-build --force-recreate --no-deps api worker
