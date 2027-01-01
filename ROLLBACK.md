# Rollback

Use ./rollback.sh --schema-compatible only after confirming the previous binary reads the current schema. Otherwise stop producers and workers, use ./restore.sh /secure/new.dump restore_review and compare accepted records with the source ledger. Review pending and leased rows before switching traffic. Never replay a whole restored database. No automatic cutover is performed.
