# Marketplace submission checklist — Watchtower

Mattermost web Marketplace requirements (docs.mattermost.com/developers/integrate/marketplace-submissions):

- [x] **Testable link**: GitHub repo `SimoesCTT/watchtower-mattermost-plugin` with release bundle
      `dist/com.simoesctt.watchtower.tar.gz` attached. Repo live: https://github.com/SimoesCTT/watchtower-mattermost-plugin · Release: https://github.com/SimoesCTT/watchtower-mattermost-plugin/releases/tag/v0.1.0
- [x] **Documentation**: README.md in repo (install, configure, commands, honest scope).
- [ ] **Screenshots**: plugins installed, enabled and smoke-tested on Americo's Mattermost instance 2026-12-22; screenshots not yet captured.
- [x] **Public issue tracker**: GitHub Issues on the repo above (enabled by default).
- [x] **Icon**: `assets/icon.png` 512×512 (<5 MB) + `assets/icon.svg` for in-product marketplace.
- [ ] **Submission form**: fill the Mattermost marketplace form with the fields below.

## Form fields draft

- **Name**: Watchtower
- **Category**: Incident Response/SRE
- **Short description**: Linux server health alerts in Mattermost: disk, memory, load and failed services via a signed webhook.
- **Long description**: Self-hosted Linux fleet health alerts without a SaaS monitoring bill. Server-only Go plugin; slash command
  `/watchtower`; no external services or telemetry. Source-available licence.
- **Repository / download**: https://github.com/SimoesCTT/watchtower-mattermost-plugin 
- **Support**: https://github.com/SimoesCTT/watchtower-mattermost-plugin/issues · amexsimoes@gmail.com
- **Maintainer**: A. Simões (SimoesCTT)

## Security notes for reviewers

- Input caps on every command/webhook body; no shell execution anywhere.
- Webhooks (where present) require a shared secret, compared in constant time;
  disabled until an admin sets one. Secrets are never logged.
- No outbound network calls; no URL fetching (no SSRF surface).
- External binaries (where present) run only from admin-configured absolute
  paths, no shell, hard timeout, capped output.
