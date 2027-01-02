# Decisions

Keep up to 12 idle connections and reuse the two drain plans. Preserve per-destination history order through statement-level PostgreSQL transition tables. Evaluate delivery policy for each locked event. Start at 16 jobs per application and double the next round up to 64 under sustained load. Return to 16 when demand falls. Every fourth pass favors age. One sweeper per process handles expired uncertain dispatches without blindly retrying. Shared quotas remain enabled.
