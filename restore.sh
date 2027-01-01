#!/bin/sh
set -eu
file=${1:?trusted dump required}
name=${2:?new isolated database restore_NAME required}
echo "$name" | grep -Eq '^restore_[a-z0-9_]+$'
sha256sum -c "$file.sha256"
docker compose exec -T db createdb -U notify "$name"
docker compose exec -T db pg_restore --single-transaction -U notify -d "$name" <"$file"
docker compose exec -T db psql -U notify -d "$name" -v ON_ERROR_STOP=1 -c "begin; update credentials set revoked=true; update jobs set state='UNKNOWN_RESULT',lease=null,reason='restore_review' where channel<>'inapp' and state in ('QUEUED','RETRYING','PROCESSING'); commit;"
docker compose exec -T db psql -U notify -d "$name" -v ON_ERROR_STOP=1 -c "SELECT state,count(*) FROM jobs GROUP BY state"
