#!/bin/sh
set -eu
umask 077
if [ ! -e .env ]; then
 (set -C; printf 'PG_PASSWORD=%s\n' "$(openssl rand -hex 24)" >.env)
fi
go mod verify
go mod vendor
docker compose build api
docker compose up -d --no-build
