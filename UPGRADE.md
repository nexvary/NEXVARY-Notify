# Upgrade

Review migration compatibility first. Preserve the current checkout, .env and volume. From the next compatible checkout run ./upgrade.sh /secure/new.dump to back up PostgreSQL, tag the current image and rebuild. Check doctor, queue status and a synthetic recipient before accepting traffic. The lab tested a same-version rebuild only.
