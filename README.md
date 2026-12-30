# Meuk voor Home Assistant ☕

### Yet another appstore.

A small community app store by KoningKoffie, for things that started as weekend projects and gradually acquired operational responsibilities.

## Apps

| App | Package | Upstream | Status |
| --- | --- | --- | --- |
| [SolidPing Agent](solidping-agent/) | 0.80.0.1 | [0.80.0](https://github.com/solidping/solidping/releases/tag/v0.80.0) | Experimental |

The agent connects to an existing SolidPing organization; it is **not** a SolidPing server or Home Assistant integration.

## Installation

In Home Assistant OS, open **Settings → Apps → App Store → Repositories** and add:

```text
https://github.com/cschriel/Meuk-voor-Home-Assistant
```

Select SolidPing Agent, install it, and follow its [configuration guide](solidping-agent/DOCS.md).
The first version builds its image locally from pinned upstream images. Only amd64 and aarch64 are supported.

This is an unofficial community project, not affiliated with SolidPing or Home Assistant. The agent application is distributed by [SolidPing](https://github.com/solidping/solidping/tree/v0.80.0) under AGPLv3; this repository wraps the unmodified upstream binary. The packaging source is also available here under AGPLv3.

## Development

CI runs launcher unit tests, validates the Home Assistant metadata, builds both target architectures, and runs an isolated Docker smoke test. Real hardware enrollment remains an acceptance check for the experimental release.
