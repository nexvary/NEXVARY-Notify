# Upgrade

Review migration compatibility first. Preserve the current checkout, .env and volume. From the next compatible checkout run ./upgrade.sh /secure/new.dump to back up PostgreSQL, tag the current image and rebuild. Check doctor, queue status and a synthetic recipient before accepting traffic. The lab tested a same-version rebuild only.

For the upgrade from ae0929d, schedule a maintenance window and stop intake and workers before migration. Back up the owner environment and retain a verified dump. The updated installer provisions distinct runtime roles. The previous worker must never run against new target-restricted records. Run the new migrator before starting workers. Altering tables and building indexes can block writers. Test duration on a copy of the target database first.
