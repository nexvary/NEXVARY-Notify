# Internal acceptance and fairness

One run per binary on the same Linux lab, with separate fresh PostgreSQL 17 databases, 4 internal shards, 10 sending clients, batches up to 50, 71 applications, 10 organizations, 1000 users and 2000 device credentials. Both 10k runs used the same direct psycopg measurement harness and 50 ms polling. The stored prior binary was reused. Before and after logs include hashes. The 100k run additionally recorded process and host metrics.

|Metric|10k before|10k RC2|100k RC2|
|---|---:|---:|---:|
|Intake per second|1370.10|1520.24|1988.90|
|Drained per second|1322.83|1490.30|1973.02|
|P50 ms|493.45|322.85|305.81|
|P95 ms|1236.32|631.48|1195.21|
|P99 ms|1624.16|773.21|2439.84|
|Worst application P95 ms|2144.17|913.80|3430.03|
|Pending at intake end|558|24|0|

The matched pair gained 12.7% in drain throughput and reduced P95 by 48.9%. The highest app P95 fell by 57.4%. Single runs cannot establish variance or isolate each change. Two intermediate designs had worse tail latency and were rejected. The final 100k result remains below the earlier historical 5475/s. No matched 100k baseline was rebuilt. Observed internal missing and duplicate IDs were zero. Latency ends at in-app acceptance. It excludes external provider acceptance, device ACK and read.

In the skew test, 1000 critical jobs competed with 70 separate low-priority singletons. All 1070 completed. The 17 peers on the busy shard waited behind at most 16 hot jobs at startup. See checks.txt. The maximum loaded round budget is 64 per app. No universal 16-job bound is implied.

Peak CPU (one core = 100%) and RSS KiB from profile.csv were API 44.91 and 15104, worker 10.49 and 10356, PostgreSQL 337.84 and 3195860. PostgreSQL RSS double-counts shared pages. Host busy peaked at 84.82% of total capacity. Host used memory peaked at 1209640 KiB.
