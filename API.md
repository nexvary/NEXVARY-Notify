# HTTP v1

See openapi.yaml. Event IDs are caller keys scoped by application. Use the returned ids array of server UUIDs for status, cancellation, read and ack. Accepts batches of 1–100, a 64 KiB body, a 600 request fixed window per process, credential and minute. TTL defaults to 3600 seconds from intake. Delay must be shorter than TTL. Template and locale fields are accepted as hints and currently ignored for rendering. Unknown fields fail. The status endpoint returns job records. Request-ID and Correlation-ID support diagnostics.

Device lists are limited to the current device. Device creation is operator-only through the CLI. GET notifications returns 50 items ordered newest first and accepts offset. An empty subscription list currently means all allowed types. Removing the final subscription restores that default. Use mute to suspend all channels. Do not treat subscription filtering as access control.
