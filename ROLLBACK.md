# Rollback

Use ./rollback.sh --schema-compatible only after confirming the previous binary reads the current schema. Otherwise stop producers and workers, use ./restore.sh /secure/new.dump restore_review and compare accepted records with the source ledger. Review pending and leased rows before switching traffic. Never replay a whole restored database. No automatic cutover is performed.

Do not use the image-only rollback across the transition from ae0929d. The earlier API does not enforce new target and route restrictions. Restore its matching pre-upgrade dump into an isolated database, start the matching previous checkout in isolation with ingress disabled, and reconcile accepted writes and leases before any cutover. There is no automated cross-schema rollback.
