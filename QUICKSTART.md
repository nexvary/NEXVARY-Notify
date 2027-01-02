# Integrate NEXVARY Notify in 5 Minutes

The title is a target. Measured timings cover cached startup and an automated Python path only. Use Bash on a clean local host with Go 1.24.5, Docker Compose v2, openssl, curl and Python with requests. Start at the repository root.

```bash
./install.sh
ctl() { docker compose run --rm -T --no-deps migrate "$@"; }
ctl doctor
read -r app sender_id sender < <(ctl app create sandbox nexvary.demo testing mail.received)
read -r _ device user < <(ctl device "$app" alice)
read -r _ admin_id admin < <(ctl admin "$app")
export NEXVARY_NOTIFY_ENABLED=true NEXVARY_NOTIFY_URL=http://127.0.0.1:8084
export NEXVARY_NOTIFY_TOKEN="$sender"
PYTHONPATH=sdk/python python examples/send.py
unset NEXVARY_NOTIFY_TOKEN
sleep 1
curl -fsS -H "Authorization: Bearer $user" "$NEXVARY_NOTIFY_URL/api/v1/notifications"
```

Open http://127.0.0.1:8084 on the lab host. Select User and paste the value of the user variable via a private terminal. Use admin in the Admin view only. Click Refresh to reload. Never paste the sender credential into a browser. To revoke the device run the following.

```bash
ctl device revoke "$device"
ctl queue status
ctl doctor
unset user sender admin
```

A duplicate key returns the original event UUID. To try another event use a new stable identifier. A second app registration with identical organization, product and environment fails. Use app list and rotate the existing credential instead.

## Routing exercises

Use an additional disposable project and active team members. Operator changes are scoped by the numeric app ID. Verify permissions before allowing escalation.

```bash
ctl project "$app" messaging
ctl team "$app" oncall alice
ctl escalation "$app" mail.received alice 300
ctl unroute "$app" mail.received
ctl leave "$app" oncall alice
```

See API.md for the sender calls. Use /playground.html with a disposable user token to inspect the inbox. With a private descriptor file containing {"version":1,"template":"balance_low","locale":"ar"}, run notifyctl template validate FILE on the host. Operators can issue a new credential with ctl token rotate CREDENTIAL_UUID. Record the returned replacement privately.
