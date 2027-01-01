#!/bin/sh
set -eu
# Disposable compose lab only. One synthetic event per ten seconds.
end=$(( $(date +%s) + ${1:-86400} ))
while [ "$(date +%s)" -lt "$end" ]; do
 notifyctl doctor
 notifyctl test mail.received alice "probe-$(date +%s)"
 sleep 10
done
