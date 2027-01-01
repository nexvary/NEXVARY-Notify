# In-app performance

|Events|Ingress/s|Drain/s|P50 ms|P95 ms|P99 ms|
|---|---:|---:|---:|---:|---:|
|100k Round 2|5541|5475|132.31|527.68|807.23|
|10k RC1|1259|1099|721|1757|2167|
|100k RC1|1022|934|1757|9816|16188|

One RC1 100k run, 71 apps, ten orgs, 1000 users, 2000 device credentials. 208 pending at intake end, zero after drain. 100000 unique IDs accepted, no additional job attempts. Per-application p95 ranged from 2255 to 22898 ms despite balanced counts (1408–1409). See fairness.csv. Investigate before promotion. These hosts and concurrent lab workloads differ. No causal estimate for security overhead. These are internal acceptances only.

PERF-004 measurements include API and worker samples during 100k (profile100k.csv), plus synchronized host, PostgreSQL, worker and API samples throughout a separate 1000-event profiling run (host.csv and profile-run.txt). Reproduce with python tests/host_profile.py API_PID WORKER_PID 1000 in a single-cluster Linux lab. The monitor uses CPU tick deltas over monotonic elapsed seconds. 100% process CPU means one core. Host busy uses total tick share across cores. Observed maxima in the smaller run were host 84.1%, 1218356 KiB used, API 21.2%, 15008 KiB RSS, worker 16.0%, 13592 KiB RSS and PostgreSQL 369.1%, 852504 KiB summed RSS. Shared pages may count repeatedly. Process churn affects samples. No leak conclusion.

Recreate the distribution with the run ID in load100k.txt, substituting it for RUN below.

```sql
select org,product,count(*),count(accepted),
percentile_cont(.95) within group(order by extract(epoch from accepted-created)*1000),
max(extract(epoch from accepted-created)*1000)
from events e join apps a on e.app=a.id where a.org like 'RUN-%' group by 1,2;
```
