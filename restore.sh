#!/bin/sh
set -eu
file=${1:?trusted dump required}
name=${2:?new isolated database restore_NAME required}
case "$name" in
 restore_?*) ;;
 *) exit 2 ;;
esac
case "$name" in *[!a-z0-9_]*) exit 2 ;; esac
test "${#name}" -le 63
sha256sum -c "$file.sha256"
docker compose exec -T db createdb -U notify "$name"
docker compose exec -T db pg_restore --single-transaction -U notify -d "$name" <"$file"
docker compose exec -T db psql -U notify -d "$name" -v ON_ERROR_STOP=1 -c "begin; update credentials set revoked=true; update jobs set state='UNKNOWN_RESULT',lease=null,reason='restore_review' where channel<>'inapp' and state in ('QUEUED','RETRYING','PROCESSING'); commit;"
docker compose exec -T db psql -U notify -d "$name" -v ON_ERROR_STOP=1 -c "SELECT state,count(*) FROM jobs GROUP BY state"
# Keep restored databases isolated. Do not run the broker reconciler against a restored copy.
docker compose exec -T db psql -U notify -d "$name" -v ON_ERROR_STOP=1 -c "select version,min_server,min_worker from schema_registry; select version,checksum from schema_history order by version"
printf 'services:\n  migrate:\n    environment:\n      DATABASE_URL: "postgres://notify:${PG_PASSWORD:?required}@db/%s?sslmode=disable"\n' "$name" |
 docker compose -f compose.yaml -f - run --rm --no-deps migrate migration verify
