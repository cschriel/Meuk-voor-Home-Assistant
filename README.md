# Meuk voor Home Assistant ☕

### Yet another appstore. Because the lights were working and apparently that wasn't enough.

I already had an app store for Umbrel. Naturally, the sensible next step was to maintain another one.

This is KoningKoffie's personal, unofficial community app store for Home Assistant OS. It contains things I wanted to run on my own hardware, packaged so that other people can make the same questionable decisions with significantly less effort.

The repository is public; the project is personal. There is no commercial operation behind it, no relationship with Home Assistant or SolidPing, and no board of directors to blame when something breaks.

## The remarkably extensive catalogue

| App | Package | Upstream | Status |
| --- | --- | --- | --- |
| [SolidPing Agent](solidping-agent/) | 0.81.0 | [0.81.0](https://github.com/solidping/solidping/releases/tag/v0.81.0) | Experimental |

Yes. One app. We prefer to call this a carefully curated portfolio. Market saturation is not currently a concern.

### SolidPing Agent

Run SolidPing checks from inside your Home Assistant network, without exposing your internal services to the internet. This is an agent for an existing SolidPing organization or self-hosted server. It is not a SolidPing server, database, dashboard or Home Assistant integration.

Monitor HTTP, TCP, DNS, ICMP and other supported targets from a private location. Choose the specific agent when several agents share that location.

Your home automation server can now report that the rest of the house is not responding. If the home automation server itself fails, however, it may be somewhat unavailable for comment. Keep independent monitoring as well.

## Installation

In Home Assistant OS, go to **Settings → Apps → App Store → Repositories** and add:

```text
https://github.com/cschriel/Meuk-voor-Home-Assistant
```

Select **SolidPing Agent**, install it and open its **Configuration** tab. Supported architectures are amd64 and aarch64. The app builds locally from pinned upstream images.

The onboarding department would like to congratulate you on successfully navigating four menu items. Your certification will not be arriving in the post.

## Configuration

1. Create a private location in your existing SolidPing organization and generate a one-use enrollment token.
2. Enter the SolidPing server URL (for Cloud, `https://solidping.io`), a recognizable agent name and your enrollment token.
3. Set **Allowed networks** to the targets you want to monitor. The default `public` permits public targets only. For LAN checks, explicitly allow the relevant CIDR ranges. Allow only networks you administer.
4. Save, start the app and confirm the agent is online in the intended private location in SolidPing.
5. Clear the consumed enrollment token, save and restart. Confirm the same agent reconnects.

See the [complete configuration guide](solidping-agent/DOCS.md) for private locations, network permissions, troubleshooting and recovery. Keep credentials and enrollment data out of issue reports. It turns out that the word “private” is not just decorative. If you have accidentally published your token, please rotate it rather than submitting a feature request for time travel.

## Security and limitations

The package intentionally does not request host networking, full host access, Docker access, Home Assistant or Supervisor API access, discovery, ingress or published ports. It runs the upstream agent as an unprivileged user under a custom AppArmor profile. The only explicitly requested additional Linux capability is NET_RAW for ICMP checks.

Keep **Protection mode** enabled. Root access is not a troubleshooting technique, despite what the internet may have told you. The expected security rating is 7 out of 8 when AppArmor is enforcing. Dropping ICMP support to obtain a more aesthetically pleasing number is not the objective.

Only enroll with a SolidPing organization that you trust to check the networks you allow. Keep independent monitoring outside your Home Assistant host.

## Updates, tests and backups

The agent image is pinned to an upstream release; in-place self-updates are disabled. Update through Home Assistant's app store, check server compatibility and back up the app before upgrading. An extra version component indicates a packaging-only revision.

App backups contain the agent identity and server binding. Protect them, and do not run the original and a restored copy at the same time. An agent is not meant to have an existential crisis.

CI validates the app metadata, runs launcher unit tests, builds both target architectures and runs isolated Docker smoke tests. Real hardware enrollment remains an acceptance check for experimental releases. A green check mark is encouraging, not a certificate issued by the Ministry of Everything Definitely Works. The testing department consists of the same person as the development department, but sometimes in a different chair. If an update is not needed, I reserve the radical right to leave things alone.

## Warranty, support and other imaginary departments

Warranty: up to the front door. If your front door is controlled by Home Assistant and the automation stops working, please do not interpret this as an extension of the warranty. There is still no warranty.

This is an experimental hobby project provided as-is, without guarantees of compatibility, security, availability, reliability or fitness for your particular purpose. Use it at your own risk, keep backups and don't rely on it as the sole means of monitoring anything critical. If deploying it requires you to call a meeting with the insurance company, this is probably not the app for you.

There is no SLA, no support hotline and no dedicated incident response team. There is one person with a GitHub account, a coffee habit and the occasional realisation that home automation was supposed to make life easier. Estimated support response time: somewhere between the next cup of coffee and the heat death of the universe.

For packaging issues, [open an issue](https://github.com/cschriel/Meuk-voor-Home-Assistant/issues) with your Home Assistant OS version, architecture, app version and sanitized logs. For upstream behavior, refer to the [SolidPing documentation](https://docs.solidping.io/features/private-locations). Never include enrollment tokens, agent identities, private URLs or other secrets.

Useful pull requests are welcome. Feature requests may be carefully assessed, prioritised and eventually forgotten in accordance with our comprehensive governance framework. Meetings to discuss the possibility of scheduling a meeting are not welcome.

## Credit and licence

This is an unofficial community project, not affiliated with SolidPing or Home Assistant. The agent application is distributed by [SolidPing](https://github.com/solidping/solidping/tree/v0.81.0) under AGPLv3; this repository wraps the unmodified upstream binary. The packaging source is also available here under AGPLv3.

SolidPing builds the agent. Home Assistant provides the platform. I provide the packaging, the documentation and a second app store that nobody asked for.

---

Built for personal use. Maintained voluntarily. Still waiting for the automation that makes the coffee. ☕
