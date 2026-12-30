# Changelog

## 0.80.0.1

- Show the masked enrollment token on the main configuration form by default, even when empty. Clearing it after successful enrollment remains supported.
- Packaging-only change; SolidPing itself remains at 0.80.0.

## 0.80.0

- Initial experimental Home Assistant OS package of SolidPing Agent 0.80.0.
- Configuration form for HTTPS server, display name, one-time enrollment token and explicit permitted networks.
- Persistent, private identity and fixed agent-only execution as the upstream non-root user.
- No Docker socket, host networking, HA/Supervisor API permissions, discovery or public ports.
- CI tests for metadata, startup and both image architectures; hardware enrollment still requires verification.
