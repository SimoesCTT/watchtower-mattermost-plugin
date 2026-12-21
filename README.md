# Watchtower for Mattermost

Linux server health alerts in Mattermost: disk, memory, load and failed services via a signed webhook.

Server-only plugin (Go). No webapp bundle, no external services, no telemetry.

## Install

1. Download `com.simoesctt.watchtower.tar.gz` from the GitHub release (or build it: `make bundle`).
2. In Mattermost: **System Console → Plugins → Plugin Management → Upload Plugin**
   (plugin uploads must be enabled), then **Enable**.
3. Configure under **System Console → Plugins → Watchtower**.
4. Add the `@watchtower-bot` bot to any channel it should post in.

Requires Mattermost server 9.0+ (linux-amd64 / linux-arm64 bundles included).

## How it works

A tiny agent on each Linux host POSTs a health report:

```
POST /plugins/com.simoesctt.watchtower/webhook
X-Watchtower-Secret: <secret from System Console>
Content-Type: application/json

{"host":"web-1","disk_used_percent":93.2,"memory_used_percent":61.0,
 "load1":3.4,"cpu_count":4,"failed_services":["nginx.service"]}
```

The plugin evaluates thresholds (disk/memory/load/failed services) and posts
an alert to the configured channel only when something breaches. Healthy
reports are stored silently as the last report per host.

A ready agent script is in `examples/watchtower-agent.sh` (POSIX sh, reads
`/proc`, `df`, and `systemctl --failed`). Run it from cron or a systemd timer
every few minutes with `WATCHTOWER_URL` and `WATCHTOWER_SECRET` in the
environment. The secret is never printed by the script.

## Commands

- `/watchtower status` — last report per host with age and current verdict.
- `/watchtower test` — evaluate a synthetic unhealthy report in-channel.
- `/watchtower help` — usage.

## Original service

Watchtower is the managed Linux monitoring service from
[Simoes CTT Systems](https://www.facebook.com/profile.php?id=1563465390172845):
[Watchtower — S$299/month per server](https://buy.stripe.com/cNi3co6aze4p7ZL1rlbbG06),
starting with a fixed-price
[Server Audit — S$499](https://buy.stripe.com/aFa3co0Qf3pL1BnfibbbG05).
This plugin is the free in-chat alerting piece.

## Build from source

```
make test     # go vet + unit tests
make bundle   # dist/com.simoesctt.watchtower.tar.gz
```

## Licence

Source-Available Licence 1.0 (see LICENSE). Individual and organisational use
inside Mattermost is permitted; Linux distributions may not package or
redistribute it without prior written permission.

## Support

Issues: https://github.com/SimoesCTT/watchtower-mattermost-plugin/issues · amexsimoes@gmail.com
