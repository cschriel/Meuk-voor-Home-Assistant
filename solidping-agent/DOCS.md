# SolidPing Agent

This app is experimental. It installs the unmodified SolidPing 0.81.0 image with a small open-source launcher; it does not install a server, database service or dashboard.

## Before starting

Create or select a private location in your SolidPing organization and generate a one-use enrollment token. A private-location subscription may have limits. Owners who can configure checks on that server can cause the agent to make requests to networks you allow.

In **Configuration**, set:

- **SolidPing server URL**: `https://solidping.io` for Cloud, or the HTTPS origin (without a path or query) of your trusted server.
- **Agent name**: a recognizable name, e.g. Home Assistant.
- **Enrollment token**: paste the single-use token starting with `spe_`. The field is visible by default. Leave it empty after the first successful enrollment.
- **Allowed networks**: comma-separated values such as `public,192.168.1.0/24` (replace the example with your own network). The factory setting `public` permits public targets only. Prefer exact local CIDRs; `private` allows all private ranges, and `all` allows every address. Only allow networks you administer.

Save and start. In SolidPing, confirm that the new agent is online in the intended private location. Clear the enrollment token from the app configuration, save and restart. Confirm the same agent reconnects. Never include a token or app data in a support log.

## Checks and limitations

Run HTTP, TCP, DNS, ICMP and other supported checks through your private location. Select the particular agent if multiple agents share a location. This initial package intentionally disables LAN and check discovery, host checks, Docker access, Home Assistant and Supervisor API access, host networking, ingress and published ports. The only explicitly requested additional Linux capability is NET_RAW for ICMP; keep Protection mode enabled. The installed custom AppArmor profile restricts readable and writable paths, executable programs and capabilities. The [Home Assistant rating formula](https://contributors.home-assistant.io/apps/reference/security-rating/) predicts 7/8 after the enforce-mode profile is loaded (base 5, no published host ports +2, AppArmor +1, NET_RAW −1). Do not remove NET_RAW merely to increase the score. If a hardware-specific check fails, keep Protection mode enabled and report sanitized logs; do not bypass AppArmor. The launcher starts as root to prepare the app's own private data directory, then executes SolidPing as UID/GID 65532 and does not pass inherited environment variables (including the Supervisor token).

No credentials or other configuration are needed for Home Assistant itself. Do not rely on an agent running on the HA host alone to detect every failure of that host; keep external checks and existing independent monitoring.

## Upgrades and backups

Use the app store's updates. The image is pinned to the upstream version and in-place agent self-update is disabled so the upstream agent version remains predictable. A fourth version component denotes a packaging-only revision. Check compatibility with your server before updating. For self-hosted servers, use a corresponding version.

Back up the app before upgrading. Its private data and server binding contain identity information; protect backups and never share or run a restored copy and the original simultaneously. Clearing the consumed token does not revoke the identity. If the identity is lost, revoke the old agent in SolidPing, reinstall with fresh app data and enroll once. Changing the server URL with an existing identity is deliberately blocked.

## Support

The app uses SolidPing's loopback healthcheck. A connection to the server is healthy; a disconnected agent becomes unhealthy rather than remaining in Starting. No host port is published. If updating from an earlier package stuck in Starting, use the app Stop/Update commands (or `ha apps stop <slug>` in the Terminal) without deleting its data. The app logs show the agent's connection state; authentication and connectivity are confirmed in the SolidPing dashboard. Before reporting a problem, remove tokens, private URLs, addresses, identity material, and other personal data. For upstream behavior see the [SolidPing private locations guide](https://docs.solidping.io/features/private-locations). For packaging issues use this repository's issue tracker.

Binary source: [SolidPing v0.81.0](https://github.com/solidping/solidping/tree/v0.81.0), including the upstream Dockerfile and source code. The underlying application is not modified.
