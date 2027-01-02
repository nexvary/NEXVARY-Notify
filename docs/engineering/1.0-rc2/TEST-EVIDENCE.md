# Executions

Tested server SHA-256 7e0dddfef214d4b956feecd4bea08f0a0ac7c7ddf1b5c2687eeaa1cd9e2bbe62 from the RC2 working tree before the implementation commit. Go tests and vet passed. See PERFORMANCE.md and INTEGRATIONS.md. The Chromium UI script captured the RC2 stress database on desktop and mobile. The existing UI remains partial.

SEC-004 used two API processes on one database. The scope-specific checks seeded counters one below each threshold. Then 2400 real alternating requests over 76.77 seconds yielded 1200 successes and 1200 rate limits across two minute windows. An independent application remained available. Payload rejection and queue rollback are included in the advanced suite.

INSTALL-003 used a clone of the populated 10k baseline. A deliberately conflicting function caused migration failure after the original trigger drop. Transaction rollback restored it with all 50000 history rows. Two successful migrations and RC2, prior, RC2 worker runs produced exactly five ordered states per new job. Final totals were 10003 accepted and 50015 history rows. This is a binary rollback on a compatible schema. Debian service-manager coverage remains open.

The first retry test read the previous RETRYING state before a new claim. It now advances only a matching attempt and failure count atomically and checks all eight failures. The advanced, contract and interrupted webhook checks passed. See checks.txt.

The first two-hour attempt stopped after 310 seconds when the lab stopped. A separate fresh run was started with tests/run71.sh. No duration was carried over, no completed two-hour evidence is included here, and no 24-hour run was claimed.
