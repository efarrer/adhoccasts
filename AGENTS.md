# AGENTS.md — adhoccasts

Self-hosted podcast RSS & media server exposing directories via embedded Tailscale Funnel (`tsnet`).

- **Pi Path:** `/home/pi/adhoccasts` (git `master`, systemd user unit `adhoccasts.service`)
- **Live URL:** `https://adhoccasts.tail0f339.ts.net/` (first-run setup page on `:8099`)
- **Commands:** `make check` (`vet` + `test` + `build`), `make deploy` (build + restart + status/logs), `make logs`
