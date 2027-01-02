# Isolated installation

Run ./install.sh from the checkout. It verifies modules, generates vendor locally, builds a static image and starts the stack. Reuse the generated .env for docker compose up -d. Choose an unused host port by editing the loopback mapping. The private database uses a persistent volume. Compose is for a trusted local operator. Only the database and operator migration job receive the owner password. API and worker read distinct random secrets from Compose file mounts. Run operator commands with docker compose run --rm -T --no-deps migrate followed by the command and arguments. Keep .runtime and .env private. Docker operators remain trusted.

On Debian 12 or 13, use Docker Engine and Compose v2 with a supported Go toolchain. Native alternative for an isolated host with PostgreSQL 17 and a dedicated database owner follows. Debian-specific validation is incomplete.

```sh
go build -o notifyctl .
export DATABASE_URL='postgres:///notify?host=/var/run/postgresql&sslmode=disable'
./notifyctl migrate
./notifyctl worker &
./notifyctl server
```

For systemd install the binary at /usr/local/bin/notifyctl, create a dedicated notify user, put DATABASE_URL in a protected /etc/notify/runtime and install deploy/systemd/notify@.service under /etc/systemd/system. After migration start notify@server and notify@worker. Native HTTP binds to loopback port 8080. Do not expose it directly. A TLS proxy and deployment review are required before remote use.
