#!/usr/bin/env bash
# Verify that the profile genuinely denies access, even to world-readable and
# world-writable synthetic files. Never mount HA or real secrets in this test.
set -euo pipefail
tmp="$(mktemp -d)"
trap 'sudo rm -rf "$tmp"' EXIT
mkdir "$tmp/data" "$tmp/outside" "$tmp/bin"
chmod 755 "$tmp/data" "$tmp/bin"
chmod 777 "$tmp/outside"
printf 'synthetic-only\n' > "$tmp/outside/sentinel"
sudo chown 0:0 "$tmp/data"
printf '{"enrollment_token":"synthetic-only"}\n' | sudo tee "$tmp/data/options.json" >/dev/null
sudo chmod 644 "$tmp/data/options.json"
sudo install -d -o 65532 -g 65532 -m 700 "$tmp/data/agent"
docker run --rm -v "$PWD/tests:/src:ro" -v "$tmp/bin:/out" -w /src \
  golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 \
  sh -c 'CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/profile-probe /src/profile-probe.go'
docker run --rm --init --network none --user 65532:65532 \
  --security-opt apparmor=solidping_agent --entrypoint /app/ha-agent-launcher \
  -v "$tmp/bin/profile-probe:/app/ha-agent-launcher:ro" \
  -v "$tmp/data:/data" -v "$tmp/outside:/outside" solidping-ha:test
