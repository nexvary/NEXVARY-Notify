# HTTP v1

See openapi.yaml. Event IDs are caller keys scoped by application. Use the returned ids array of server UUIDs for status, cancellation, read and ack. Accepts batches of 1–100, a 64 KiB body, a 600 request fixed window per process, credential and minute. TTL defaults to 3600 seconds from intake. Delay must be shorter than TTL. The inbox renders named localized templates. Unknown fields fail. The status endpoint returns job records. Request-ID and Correlation-ID support diagnostics.

Device lists are limited to the current device. Operators create members through the CLI. GET notifications returns 50 items ordered newest first and accepts offset. New members start unfiltered. Use mute to suspend all channels. Do not treat subscription filtering as access control.

## Resumed alpha changes

- POST devices accepts user_id for an existing, active member. Only the app admin can enroll. Deliver the returned token privately. DELETE devices/{id} logs out the current device. GET subscriptions returns the filter list. Once a filter is configured, deleting its last entry denies all types. PUT quiet-hours accepts zone (IANA time zone), start and end (0–23 local hours). Equal hours disable the window.
- device_id restricts an event to one active in-app credential. Other devices cannot read or acknowledge it. category, group_key and action are optional. The only action is open. A host callback must check authorization before resolving an opaque resource. Templates are fixed, versioned names. Caller locale overrides member preferences.
- POST schedules takes an event, count (2–100) and every_seconds. The entire series must fit the TTL from initial acceptance. PATCH events/{id} with delay_seconds moves a queued item. GET events/{id}/history returns channel state changes. POST teams/{id}/events uses an operator-managed team instead of recipient. Batches are bounded to 100 members.
- POST events/{id}/escalate queues a generic in-app reminder for the explicit delegate after the operator-defined delay. It requires an accepted unread, unacknowledged original. The worker rechecks delegation and original status before dispatch. This is an explicit request, not an autonomous escalation daemon.
- GET inventory and overview are app-scoped. Limited lists contain at most 100 rows. The read-only playground at /playground.html accepts disposable device credentials on loopback only.
