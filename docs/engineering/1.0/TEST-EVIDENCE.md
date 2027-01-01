# Synthetic lab evidence

The results span staged builds. The implementation commit records the resulting source. Load ran on the in-app path before adding optional channels, circuit wrapping and the dashboard. No claim of a final release benchmark. Clocks are local lab clocks.

## CORE · API · AUTH · TENANT · EVENT · QUEUE · DELIVERY · DEVICE · PREF · SEC

Go 1.24.5, Debian 13 host, PostgreSQL 17 Alpine in rootless Docker. go test ./... passed breaker and opaque identifier cases. Go SDK retry test passed separately. tests/contract.py passed against a native server and worker with a separate disposable database. Rejected bad credentials, wrong roles, unknown fields and forbidden types. Ten concurrent submissions returned one UUID and one inbox record. Cross-organization and production/test probes could not read status or mutate the other inbox. Independent ack/read, shared device state, cancellation and last-device revocation passed. Initial expiry test also revoked the user before policy evaluation and correctly produced CANCELLED. Revised test confirmed muted work was deferred before revoking, then observed EXPIRED. Delivery decisions use expiry first. The negative device send route returns 404. These checks do not cover malicious database operators or every concurrency race.

## PROVIDER · DELIVERY · QUEUE

The official archive hash matched. Anonymous publish to a restricted local topic returned 403. Publisher and reader ACLs were separate. A live JSON subscriber received “New notification” with priority 3. During a controlled local ntfy outage the event produced these job states before and after service restart. SMTP used aiosmtpd and the loopback HTTP sink verified the bearer token.

```
{"channel":"inapp","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"webhook","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"smtp","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"ntfy","state":"RETRYING","attempt":1,"reason":"provider_unavailable"}
{"channel":"inapp","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"webhook","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"smtp","state":"PROVIDER_ACCEPTED","attempt":1,"reason":""}
{"channel":"ntfy","state":"PROVIDER_ACCEPTED","attempt":2,"reason":""}
```

## PERF

Each successful run generated 71 application scopes, 10 organizations, 1,000 members, 2,000 virtual device credentials, 10 concurrent HTTP producers, batches of at most 50 and eight worker loops. Every application belongs to one organization. No mobile clients. An earlier generator mixed partitions and returned 403. Corrected membership mapping before running the reported datasets. The database retained previous test rows. Values below use per-run filters except database size. In-app latency measures transaction timestamp to acceptance timestamp. Drain throughput includes a two-second sampling interval. No observed missing, duplicate or retried in-app jobs at completion.

```
run 75958ebd42 setup_s 0.2060724369999889 ingress_eps 1537.3162893851634 batch_ms_p50_95_99 [290.270884999984, 353.18373100000144, 407.656578000001] pending 6834
end_to_end_eps 558.0697500940158 total,unique,accepted,delivery_ms_p50_95_99,db_bytes 10000|10000|10000|{6754.8,10456.86875,10760.18676}|15169203
PROVIDER_ACCEPTED|10000|0
run 5ef6e53bf6 setup_s 0.15334605999998985 ingress_eps 1349.8526184348032 batch_ms_p50_95_99 [342.3666510000203, 406.6507379999962, 455.2592029999687] pending 67657
end_to_end_eps 538.4684736782572 total,unique,accepted,delivery_ms_p50_95_99,db_bytes 100000|100000|100000|{67948.53,110303.55285,113173.6715}|64984755
PROVIDER_ACCEPTED|100000|0
```

Spot observations during stress, not peak metrics. ps reported cumulative process CPU 9.4% API and 12.8% worker, RSS 15012 and 13800 KiB respectively. Docker stats sampled PostgreSQL at 329.97% CPU across cores with 947 MiB memory. No continuous profiling or soak was performed. Backlog and tail latency preclude a low-latency service claim.

## SDK · CLI · CX · MAIL · REC · DOCS

PHP 8.3, Node and Python requests submitted independent events. Go httptest returned 503 then 202 with the same key. Kotlin and .NET source uncompiled. CLI doctor, registration, test, revoke, status and inspect exercised. Temporary project detected artisan, previewed Android, created a React sample, rejected overwrite and removed an unchanged sample. No host repository mutations.

tests/adapters.php submitted two low transitions, one restore, one voicemail, one each of fax received, sent and failed. Three mailbox inputs produced two distinct events. tests/recorder.mjs produced one each of started, upload.completed and stopped while suppressing a duplicate, an unauthorized transition and a segment. Local adapters only. The host builds and private source were excluded.

## UI

tests/ui.py used headless Chromium. Admin progress, Arabic dark, English light, user inbox and a 390px no-overflow assertion passed. Screenshots in the private package show the public fallback. Private overlay binary built separately and contained the Design theme. Full component coverage and accessibility review are pending.

## INSTALL · RECOVERY

A clean Compose project with cached images and a separate port reached doctor readiness in 4,934 ms. An earlier attempt hit an occupied port. With services running and requests installed, automated app and device registration, copying a Python consumer to a new directory, sending and checking one unread item took 1,353 ms including a half-second wait. No end-user five-minute claim.

A custom-format dump verified and restored one accepted job into an isolated database. Same-version upgrade, rollback, down without volume removal and up retained one accepted job. Worker stopped, a second job queued, API restarted and database stopped. Readiness returned 503. After starting database and worker the check at 4,671 ms showed readiness and two accepted jobs. This is a sampled recovery bound in this lab, not a production objective.
