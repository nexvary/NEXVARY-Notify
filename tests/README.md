# Disposable synthetic lab

Use Python 3.12 with requests, PyYAML, jsonschema and Playwright. For UI audit point AXE_JS at the installed axe-core/axe.min.js. Set NEXVARY_NOTIFY_URL to a loopback endpoint, ADMIN_TOKEN and USER_TOKEN to disposable credentials and CTL to an absolute binary path. Use a shell with restricted history and protected secret storage. Test output belongs outside the source checkout.

Use a local PostgreSQL 17 container named pg with an isolated database named phase followed by digits. Point LAB_DB and DATABASE_URL at this same database, run migrations and start native server and worker. Do not enable external providers for these tests.

- Run tests/load.py 10000 and 100000 separately and tests/profile.py API_PID WORKER_PID during measurements. The profile is for Linux processes. Do not use the default postgres database if it contains other data.
- Run tests/contract.py, tests/advanced.py, tests/boundaries.py, tests/cli_checks.py and tests/fault.py. The advanced and fault scripts intentionally change the synthetic database. The latter injects the disk-full SQLSTATE into one app. It never fills a filesystem.
- tests/fairness.py requires a fresh database with the API running and the worker initially stopped. The script starts its own worker. Run tests/accessibility.py and tests/ui.py on an app with an alice device and sample mail.received event. For tests/react_smoke.py bundle examples/React.tsx using esbuild with React, automatic JSX, IIFE and global name NotifyReact. Supply the result as REACT_BUNDLE.
- For stability set a disposable sender credential in NEXVARY_NOTIFY_TOKEN. Register alice and allow mail.received. Run python tests/stability.py 7200 for two hours or use 86400 for one day. Only a COMPLETE line with zero errors constitutes a clean completed probe run. Each probe verifies provider acceptance after a one-second delay. This does not measure phone delivery.

## RC1 additions

Use two API processes on 8080 and LAB_PORT=8082 for boundaries.py and start within one fixed UTC minute. For advanced.py, LAB_DIRECT=1 uses psycopg 3 against the same disposable phase database on loopback with sslmode=disable. Run device_acl.py with bcrypt, ntfy 2.14.0 and notifyctl on PATH, ports 8091 and 8082 free and no other workers. The older ntfy.py fixture now takes DIRECTORY APP_ID DEVICE_UUID.

For the supplemental Linux probe set CTL, API_PID, WORKER_PID and the local URL and sender as above. From a clean checkout run
`nohup sh tests/soak.sh 7200 /tmp/rc1.jsonl > /tmp/rc1.digest 2>/tmp/rc1.err &`.
Keep the digest separately. Verify with
`python tests/verify_soak.py /tmp/rc1.jsonl "$(cat /tmp/rc1.digest)" 7200`.
Durations are 300, 1800, 7200 and 86400 seconds. This single-sender probe does not replace multi-app load, failure injection or device qualification. The digest detects modification only when the independent copy is trusted.
