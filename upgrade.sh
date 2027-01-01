#!/bin/sh
set -eu
./backup.sh "${1:?new backup path}"
docker image tag nexvary-notify:1.0.0-local nexvary-notify:previous
./install.sh
