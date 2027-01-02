# Round 2 engineering evidence

Implementation bae9718be614258b65c877851843f4e9c270b2d6. Compared with ae0929d. Linux amd64, PostgreSQL 17 in rootless Docker, native Go 1.24.5 processes. All data synthetic. Original tests retained in TEST-EVIDENCE.md. New checks below are lab evidence only.

## PERF · CORE

The first batch prototype exposed a global index scan for each application during a fast load ramp. The migration replaces that index with scope and priority indexes. Four internal shards and four separate provider loops share PostgreSQL. Each internal statement locks a bounded slice per app with SKIP LOCKED and applies policy and acceptance atomically. Three priority passes alternate with one oldest-first pass. Admission is serialized per app by transaction-scoped advisory lock. The default pending-job cap is 5,000 per application. No Redis, external push or real devices were involved.

Each run provisioned 71 applications across ten organizations with 1,000 synthetic members and 2,000 credentials. Ten clients issued batches of up to 50. These results supersede exploratory runs and include team and escalation checks. Latency runs from the event transaction timestamp to in-app acceptance. Throughput includes polling to detect drain. Database size includes prior rows and indexes.

| Events | Intake/s | End to end/s | p50 ms | p95 ms | p99 ms | Pending at intake end | DB bytes |
|---:|---:|---:|---:|---:|---:|---:|---:|
|10,000|5,723|5,197|106.23|219.95|275.72|0|24,975,027|
|100,000|5,541|5,475|132.31|527.68|807.23|70|173,799,091|

Baseline p95 was 10,456.87 ms and 110,303.55 ms respectively. The previous implementation used individual SQL operations and database transaction time for acceptance. The current code uses wall-clock time at the update. Results are local observations under different builds, with no production SLA. All IDs unique and accepted, zero missing, zero retries at drain. The 100k run had 1,408–1,409 events per app. CPU-RSS.csv samples native process use every 0.5 s. Sampled maxima were API 30% of one CPU and 15,284 KiB RSS (PID 63780), worker 8% and 13,132 KiB (63781). Host and PostgreSQL peaks were not captured in this round.

Raw summaries follow.

```
run b57c12be31 setup_s 0.15895992100013245 ingress_eps 5723.251108657675 batch_ms_p50_95_99 [75.54610800002592, 124.19246699982978, 138.07893100010915] pending 0
end_to_end_eps 5196.826166261343 total,unique,accepted,delivery_ms_p50_95_99,db_bytes 10000|10000|10000|{106.233,219.94995,275.7186700000002}|24975027
PROVIDER_ACCEPTED|10000|0
run abc2c57aae setup_s 0.16027406700004576 ingress_eps 5541.287200325874 batch_ms_p50_95_99 [80.67960299990773, 140.97798400007377, 169.17073899981006] pending 70
end_to_end_eps 5475.270723149816 total,unique,accepted,delivery_ms_p50_95_99,db_bytes 100000|100000|100000|{132.30700000000002,527.6791999999997,807.2262299999999}|173799091
PROVIDER_ACCEPTED|100000|0
```

## API · AUTH · TENANT · EVENT · QUEUE · DELIVERY · DEVICE · PREF · TEMPLATE · SEC

The final integration run exercised the contract, boundaries and extended cases. The capacity test was also extended to inject a deferred failure at commit. Retry tests advanced due timestamps for speed. All eight attempts and actual state transitions were checked. No external destination was used.

```
PASS scopes, schema rejection, isolation, concurrent idempotency, ack/read, cancellation, revocation, expiry
PASS templates, size, enrollment, target, schedule, history
PASS filters, empty deny, quiet hours, DST
PASS stream reconnect/revocation and rotation/expiry
PASS quota rollback, lease reclaim, eight failure attempts, scoped and expired replay
PASS recurrence, edit pending, action allowlist
PASS team removal, explicit escalation delegation, suppression on acknowledgment
PASS injected storage-full SQL error rolls back admission and retry succeeds once
PASS schema samples, five priorities, 55 unique paged entries and request 601 rejected
integrated
PASS same shard small app serviced with 16 large-app rows accepted before it
PASS interrupted lease, external redelivery after 19.99s, single inbox acceptance
PASS deferred commit failure rolls back outbox and client retry is idempotent
```

The fairness check placed a small application behind a 1,000-job backlog in the same shard. Sixteen large-app events were processed before the small one. SQL inspection of the next 48 large-app acceptances showed all were priority 5. All 13 supported categories were accepted and all five priorities were observed in paged inboxes.

The lease test killed an isolated worker while a local webhook held its first request. Its replacement retried after lease expiry. The receiver saw two attempts and the inbox one. Delivery remains at least once. Deferred constraint failure at commit produced HTTP 503 and zero residual records, then two submissions with the same key returned the same ID. Storage-full injection used PostgreSQL error 53100 without filling an actual disk. An application quota rejection also rolled back cleanly.

Compose API and worker roles were neither superusers nor database or role creators. PostgreSQL denied worker credential insertion, API app insertion and API event deletion by privilege inspection. Operator provisioning, device enrollment, logout, inventory and delivery succeeded on the restricted build. Application checks still enforce tenant scope. No independent security certification is implied.

Team tests assigned a project, routed to two active members, removed one before delivery, and observed one acceptance and one cancellation. Escalation was denied before configuring the delegate, suppressed after acknowledgment and accepted for an unacknowledged parent. Tests used explicit sender requests. The in-app history recorded all seven states through acknowledgment and read. Named templates rendered Arabic and English in lab inboxes. Activated filters with no entries deny delivery. Quiet hours covered midnight and US spring DST transition.

## PROVIDER · SDK · CLI

SSE reconnected and terminated upon device revocation. Go tests verified the Web Push transport emitted an encrypted aes128gcm body and VAPID authorization into a mock. No real push network. Tests also covered a circuit breaker, identifier handling and the Go SDK retry path. Kotlin 2.1.21 built a JAR. On JVM 21 it subscribed to voicemail.received over loopback HTTPS with an ephemeral local test trust store. The server confirmed that subscription. No Android runtime or Apple delivery test. The .NET 8 SDK built Nexvary.Notify.1.0.0.nupkg and submitted a live synthetic event. Python spool survived an unreachable endpoint and restart, preserved scope and sent once after recovery. The operator CLI exercised automatic selection, safe preview, exclusive creation, refusal to overwrite and undo across Laravel, React and Android. Template validation rejected undeclared fields, unknown names and version 2.

## UI · CX · MAIL · REC · DOCS

Chromium exercised all 20 selector entries, keyboard login, a user filter and exported JSON, plus read-only playground requests. axe-core checks reported zero violations on the tested overview, user list and inbox after fixing duplicate navigation landmarks. The mobile 390px no-overflow check passed. Private overlay compiled from authorized local checkout. Public screenshots use fallback styles. Operator-only workflows are instructions, not full dashboard controls. The standalone React example mounted on a temporary test page with an actual lab device. No screen reader or native mobile qualification.

Mail adapter tests exercised nine event types. Three inputs in one bucket and one in another generated two digest records, with eight remaining event types producing ten total. Anonymous and wrong-user resolver probes were rejected. The actual mailbox, CX Cloud and Recorder Studio hosts remain unchanged. No upstream acceptance is claimed.

## INSTALL · RECOVERY

Native binary smoke tests passed in Debian 12.15 and 13.8 slim containers. These were not booted systemd machines. Compose successfully migrated existing alpha data. Pre-upgrade and post-upgrade dumps verified and restored into separate databases containing four and five accepted jobs. Starting a replacement worker on the latter preserved five accepted jobs with maximum attempt 1. No full host failover or failed-upgrade rehearsal was performed. No downgrade across incompatible schemas was attempted.

The separate 7,200-second local stability probe was initiated. It is not counted as verified without an uninterrupted completion record. The optional 24-hour run was not executed.
