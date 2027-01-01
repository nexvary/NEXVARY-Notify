# Diagnostics

Run docker compose ps and docker compose exec -T api /notifyctl doctor. A 503 on readiness indicates database failure. A 401 warrants checking credential lifetime and revocation. For a missing notification check the app environment, allowlist, member, subscriptions, mute, active devices and expiry. Inspect delivery inspect UUID for per-channel attempts. A failed provider does not block in-app acceptance. Use request IDs when collecting evidence and exclude tokens and payloads.

For HTTP 429 distinguish the 600 requests per credential per minute from the app's pending channel cap. Inspect queued counts with the operator CLI. A muted job may be checked repeatedly without spending its external retry budget. A 409 on schedule changes means an invalid delay or an event no longer fully queued.
