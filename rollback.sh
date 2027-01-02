#!/bin/sh
set -eu
# Only for releases compatible with the current schema.
test "${1:-}" = --schema-compatible
docker compose run --rm --no-deps migrate rollback --dry-run "${2:?target generation required}"
# Confirm the actual target understands this registry before replacing the active tag.
target=$(docker image inspect --format '{{.Id}}' nexvary-notify:previous)
printf 'services:\n  migrate:\n    image: "%s"\n    pull_policy: never\n' "$target" |
 docker compose -f compose.yaml -f - run --rm --no-deps migrate migration verify
docker image tag "$target" nexvary-notify:1.0.0-local
docker compose up -d --no-build --force-recreate --no-deps api worker
