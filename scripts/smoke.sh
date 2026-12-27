#!/usr/bin/env bash
# smoke.sh IMAGE: build the image and run it on an empty validator list, which needs no network.
set -euo pipefail
docker build -q -t "$1" .
dir=$(mktemp -d)
echo '[]' > "$dir/pubkeys.yml"
# Copy files in and out: bind mounts differ between Docker setups.
id=$(docker create --network none --cap-drop ALL -e RUN_MODE=file "$1")
trap 'docker rm -f "$id" >/dev/null; rm -rf "$dir"' EXIT
docker cp "$dir/pubkeys.yml" "$id:/data/pubkeys.yml"
docker start -a "$id"
docker cp "$id:/data/out.csv" "$dir/out.csv"
grep -q '^pubkey,issue_type' "$dir/out.csv"
echo ok
