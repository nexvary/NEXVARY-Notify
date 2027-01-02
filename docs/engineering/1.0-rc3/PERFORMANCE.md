# Internal acceptance
Matched Linux lab, PostgreSQL 17, separate databases, same load.py workload, no dedicated warmup. 71 apps, 10 orgs, 1000 users, 2000 device credentials, 10 clients, batches up to 50 and alternating priorities. Four shards, equal budgets of 16 to 64, oldest first every fourth round. RC2 soak ran independently on the same host. Software emulator paused during measured candidate runs. No claim of identical cache or background load.

|Build|Events|Ingress/s|Drain/s|P50 ms|P95 ms|P99 ms|
|---|---:|---:|---:|---:|---:|---:|
|RC1 historical, separate environment|10000|1370|1323|493|1236|1624|
|RC2 median of three|10000|5117|5008|76.47|142.42|170.68|
|RC3 median of three|10000|5393|5294|73.16|124.37|157.92|
|RC2 run 1|100000|5851|5821|75.23|129.78|177.82|
|RC3 run 2|100000|5546|5518|78.79|139.76|188.35|

See Performance.csv. v1 retained, runs 2,11,12. v2 (32 limit plus faster idle polling) and v3 (six API connections) rejected. Median drain improved 5.7% at 10k but the single large run regressed 5.2%. It met intake, drain and percentile targets. No missing or duplicate IDs, retries or pending jobs at drain. This ends at internal acceptance. No external, handset or read latency measured.

Best app70 P95 86.33 ms, median 134.84, worst app26 274.33, ratio 3.18 versus RC2 2.37. Zero apps over 1 or 2 s. Equal-load C also misses the <2 goal. FAIRNESS.csv has A historical pattern and B-H barrier, equal, skew, critical mix, intermittent, worker restart and one-shard cases. B-H share a database with accumulating inactive apps. P95 on five batches is sensitive to startup and transaction timing. Per-app start offsets and maximum HTTP times cannot separate lock waits from server work. Pending columns are end snapshots. E mixes critical and ordinary work without measuring critical isolation independently. No starvation observed within these runs. A general fairness guarantee remains open.

The plan drops a duplicate events primary key lookup from the policy path. Plans differ in picked rows and do not isolate latency gains. PostgreSQL dominates sampled CPU at 250.9% of one core. API 33.5%, worker 3.4%. Peak RSS MiB 14.9 API, 9.8 worker, 3457.4 PostgreSQL summed across processes including repeated shared pages and other databases. Database size 160913075 bytes. See raw profiles. RC2 binary 7e0dddfef214d4b956feecd4bea08f0a0ac7c7ddf1b5c2687eeaa1cd9e2bbe62. RC3 load binary 8c83e8f7304b82f4bb335b03ca2ccc9f0fa7c99387e45f1c26ce38270ebb7cb3. Final rebuild after formatting differs in hash.
