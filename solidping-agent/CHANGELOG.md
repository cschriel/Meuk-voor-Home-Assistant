# Changelog

## 0.81.0

- Update pinned upstream SolidPing to [0.81.0](https://github.com/solidping/solidping/releases/tag/v0.81.0) for amd64 and aarch64.
- Upstream results identify the private agent that ran a check, and private locations improve routing when agents have different allowed networks.
- Preserve the existing AppArmor profile, isolated state, healthcheck, permissions and launcher.

## 0.80.0.3

- Add an enforced, app-specific AppArmor profile restricting execution, file access and capabilities while preserving network checks.
- Native CI verifies profile enforcement, agent startup, health and a negative file-access test. NET_RAW remains enabled for ICMP.
- Packaging-only change; SolidPing itself remains at 0.80.0.

## 0.80.0.2

- Restore the actual upstream Docker healthcheck so Home Assistant Supervisor receives a healthy or unhealthy transition and the app does not remain on Starting indefinitely.
- Offline agents become unhealthy instead of being stuck in Starting; online agents can become healthy. The upstream image and persistent identity remain unchanged.

## 0.80.0.1

- Show the masked enrollment token on the main configuration form by default, even when empty. Clearing it after successful enrollment remains supported.
- Packaging-only change; SolidPing itself remains at 0.80.0.

## 0.80.0

- Initial experimental Home Assistant OS package of SolidPing Agent 0.80.0.
- Configuration form for HTTPS server, display name, one-time enrollment token and explicit permitted networks.
- Persistent, private identity and fixed agent-only execution as the upstream non-root user.
- No Docker socket, host networking, HA/Supervisor API permissions, discovery or public ports.
- CI tests for metadata, startup and both image architectures; hardware enrollment still requires verification.
