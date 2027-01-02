# Integrate NEXVARY Notify in 5 Minutes

The target assumes a migrated local database, notifyctl on PATH, a running loopback API and worker, and a Python environment with requests. Start from the repository root with DATABASE_URL pointing at the isolated database. In Bash, disable command tracing.

```bash
set +x
read -r app sender_id NEXVARY_NOTIFY_TOKEN < <(notifyctl app create sandbox demo testing mail.received)
read -r _ device user < <(notifyctl device "$app" alice)
export NEXVARY_NOTIFY_TOKEN NEXVARY_NOTIFY_ENABLED=true NEXVARY_NOTIFY_URL=http://127.0.0.1:8080
PYTHONPATH=sdk/python python examples/send.py
unset NEXVARY_NOTIFY_TOKEN user
```

Use a separate application per organization, product and environment. Map each member to an opaque local ID and each installation to a device credential. Keep sender keys on the server. Use HTTPS outside loopback. Allowlist dotted event names. Send POST /api/v1/events after commit with a stable event_id, type, recipient.user_id and resource_id. Retry the same payload and ID only. A 202 returns ids and a duplicate flag. Keep the returned ID. The outbox owns retry timing. Honor Retry-After on 429. Retry transient failures with bounded backoff. Correct 400, 401 and 403 before retrying. Keep v1 fields compatible, tolerate additive fields and coordinate breaking changes in a new version.

Review queued, processing, retrying, failed, cancelled, expired, unknown and provider-accepted states separately. Device clients POST notifications/{id}/ack and notifications/{id}/read under /api/v1 independently. Resolve resources only after fresh host authorization. Never embed secrets or private content. See COMPATIBILITY.md.


## RC3 operation
Back up and stop writers. Run notifyctl upgrade --dry-run, migrate, migration verify and migration status as the dedicated migrator. Expect schema 5 and generation 3. Start server and worker using separate restricted accounts. Restore only into a disconnected database. Reconcile credentials and uncertain jobs before cutover.

Keep sender credentials on the server. Reuse a stable event ID across interrupted requests. Give Android only a scoped device credential. Authorize resource navigation in the host and distinguish ACK from read. Revoke on logout and confirm broker denial.

Use local deny-all ntfy and supply NTFY_CONFIG_FILE to the broker operator only. Run notifyctl broker enroll DEVICE once and transfer the returned subscription credentials privately. Run notifyctl broker watch continuously. Treat outages as outstanding until verified. Confirm non-delivery in the reconciliation screen only with independent evidence. See SECURITY-REVIEW.md.
