# Resume from the reviewed branch

Use git log -1 and git ls-remote origin refs/heads/feature/notify-1.0-central-platform to compare heads. Start from the documentation commit containing this file. The preceding implementation SHA is in STATE.md. Do not merge or release automatically.

1. Use a disposable PostgreSQL database and set DATABASE_URL. Run go mod verify, go test ./..., go build -o bin/notifyctl . and add bin to PATH. Run notifyctl migrate, then notifyctl server and notifyctl worker in separate terminals. Use Python with requests to run python tests/contract.py. Never target a shared database.
2. For load measurements use a fresh local PostgreSQL 17 Docker container named pg, accessible to the server as the postgres lab role. Use a fresh server with optional providers disabled. Run python tests/load.py 10000 and then python tests/load.py 100000. The script writes synthetic rows directly via docker exec. It does not erase existing rows.
3. For a separate Compose lab follow QUICKSTART.md. For UI supply ADMIN_TOKEN and USER_TOKEN via a private environment and run tests/ui.py with Python Playwright and Chromium. Capture outside checkout.
4. Address REMAINING.csv starting with privileged database separation, device ACL cleanup, bounded queues and latency. Add failure injection during leases, test different upgrade versions and complete security review before any field pilot. Run sh tests/soak.sh 7200 only on a stable disposable candidate with CLI and sender configured. Use 86400 for the optional day run.
