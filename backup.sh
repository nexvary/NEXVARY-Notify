#!/bin/sh
set -eu
umask 077
dest=${1:?supply a new backup path outside repository}
test ! -e "$dest"
tmp=$(mktemp "$dest.XXXXXX")
trap 'rm -f "$tmp"' EXIT
docker compose exec -T db pg_dump -U notify -Fc notify >"$tmp"
docker compose exec -T db pg_restore -l <"$tmp" >/dev/null
ln "$tmp" "$dest"
sha256sum "$dest" >"$dest.sha256"
