# Decisions

One module and PostgreSQL minimize dependencies. Pull-based inbox reads avoid assuming device receipt. Jobs are channel-specific to isolate failures. An event key remains unique until purge. Live transport is at least once. The private Design overlay keeps upstream files outside public source. External providers are disabled by default. Real mobile delivery, upstream patches and production rollout require separate review.
