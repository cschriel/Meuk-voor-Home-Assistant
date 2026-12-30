#!/usr/bin/env bash
# Disposable CI container, fake token and no network. Do not enroll live agents.
set -euo pipefail
state="$(mktemp -d)"
name="solidping-ha-test-$BASHPID"
profile=solidping_agent
sudo grep -Fxq "$profile (enforce)" /sys/kernel/security/apparmor/profiles
cleanup() {
  local rc=$?
  if [[ "$rc" != 0 ]]; then
    cat "$RUNNER_TEMP/solidping-not-enrolled.log" 2>/dev/null || true
    docker logs "$name" 2>&1 || true
    sudo dmesg --color=never | grep 'apparmor="DENIED".*profile="solidping_agent"' | tail -30 || true
  fi
  docker rm -f "$name" >/dev/null 2>&1 || true
  sudo rm -rf "$state"
}
trap cleanup EXIT
sudo chown 0:0 "$state"
sudo chmod 700 "$state"
write_options() {
  sudo tee "$state/options.json" >/dev/null
}
# One-shot failure closes safely without starting a server.
write_options <<'JSON'
{"server_url":"https://solidping.invalid","agent_name":"HA test","allowed_networks":"public"}
JSON
if docker run --rm --init --security-opt "apparmor=$profile" --network none -v "$state:/data" solidping-ha:test >"$RUNNER_TEMP/solidping-not-enrolled.log" 2>&1; then
  echo 'Expected missing token to fail' >&2
  exit 1
fi
grep -F 'set the one-time enrollment token' "$RUNNER_TEMP/solidping-not-enrolled.log"
# Unreachable server so neither real credentials nor live production are involved.
write_options <<'JSON'
{"server_url":"https://solidping.invalid","agent_name":"HA test","allowed_networks":"public,192.0.2.0/24","enrollment_token":"spe_dummy"}
JSON
docker run -d --name "$name" --init --security-opt "apparmor=$profile" --network none --cap-add NET_RAW \
  --sysctl 'net.ipv4.ping_group_range=1 0' \
  -e SUPERVISOR_TOKEN=dummy-supervisor-token -e SP_NODE_ROLE=all \
  -v "$state:/data" solidping-ha:test
for _ in $(seq 1 30); do
  if docker logs "$name" 2>&1 | grep -q 'Starting deported agent'; then break; fi
  sleep 1
done
logs="$(docker logs "$name" 2>&1)"
grep -Fq 'Starting SolidPing in agent-only mode' <<<"$logs"
grep -Fq 'Starting deported agent' <<<"$logs"
! grep -Fq 'dummy-supervisor-token' <<<"$logs"
! grep -Fq 'spe_dummy' <<<"$logs"
! grep -Fq 'ICMP checks cannot run' <<<"$logs"
docker top "$name" -eo uid,pid,args | grep -E '^65532[[:space:]].*/app/solidping serve'
test "$(sudo stat -c '%u:%a' "$state/agent")" = '65532:700'
test "$(sudo stat -c '%a' "$state/agent-server")" = '600'
test "$(docker inspect -f '{{len .HostConfig.PortBindings}}' "$name")" = 0
test "$(docker inspect -f '{{.AppArmorProfile}}' "$name")" = "$profile"
# A disabled healthcheck yields no state transition; the Supervisor then
# stays at Starting. In this isolated, intentionally disconnected test the
# real upstream probe must observe the agent's 503 and reach unhealthy.
for _ in $(seq 1 60); do
  health="$(docker inspect -f '{{.State.Health.Status}}' "$name")"
  if [[ "$health" == unhealthy ]]; then break; fi
  sleep 1
done
test "$health" = unhealthy
docker inspect -f '{{range .State.Health.Log}}{{.Output}}{{end}}' "$name" | grep -q '503'
echo 'Agent-only startup, nonroot execution, private state and real Docker health transition passed'
