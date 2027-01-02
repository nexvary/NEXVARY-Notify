#!/bin/sh
set -eu
umask 077
if [ ! -e .env ]; then
 (set -C; printf 'PG_PASSWORD=%s\n' "$(openssl rand -hex 24)" >.env)
fi
mkdir -p .runtime
chmod 700 .runtime
for role in notify_api notify_worker; do
 if [ ! -e ".runtime/$role" ]; then (set -C; openssl rand -hex 24 >".runtime/$role"); fi
 chmod 444 ".runtime/$role"
done
go mod verify
go mod vendor
docker compose build api
docker compose run --rm migrate upgrade --dry-run
docker compose up -d --no-build
