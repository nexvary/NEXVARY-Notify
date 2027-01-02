#!/bin/sh
# Private local build only. Requires a separately authorized Design checkout.
set -eu
repo=${1:?local Design checkout required}
ref=81163b5723dad4f2892de4c66ce2f04d234500af
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
git -C "$repo" show "$ref:packages/tokens/theme.css" >"$d/raw"
sed -n '/^:root/,$p' "$d/raw" >"$d/theme.css"
git -C "$repo" show "$ref:packages/ui/components.css" >"$d/button.css"
test -s "$d/theme.css"
printf '{"Replace":{"%s/dashboard/theme.css":"%s/theme.css","%s/dashboard/button.css":"%s/button.css"}}' "$PWD" "$d" "$PWD" "$d" >"$d/overlay.json"
mkdir -p bin
go build -overlay "$d/overlay.json" -o bin/private-notifyctl .
