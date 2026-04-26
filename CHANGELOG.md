# Changelog

## v2026.4.13 — 2026-04-13

### Added

- **Diagnostics delivery for issue [#14](https://github.com/prime399/clawdashboard/issues/14)** — implemented the diagnostics and log visibility work requested by [@agrr971](https://github.com/agrr971), including the API surface and release hardening needed to ship it safely.

### Fixed

- **Release hardening pass** — closed the remaining pre-release correctness, lifecycle, and packaging issues identified during final audit and validation.
- **Linux service backend compile fix** — fixed the `systemd` service path so Linux builds and status log collection use the backend lifecycle context correctly.
- **Shutdown and refresh lifecycle cleanup** — refresh-side subprocesses and refresh orchestration now follow cancellation more consistently.
- **Gateway probe timeout enforcement** — runtime gateway endpoint probes now consistently honor configured timeouts.
- **CORS and local development compatibility** — reflected CORS responses now emit `Vary: Origin`, and IPv6 loopback origins are accepted for local browser testing.
- **Sub-agent accounting consistency** — zero-cost subagent runs are still counted, and token usage aggregation keeps display-name normalization consistent.
- **Log feed correctness** — merged log selection now preserves the globally newest entries across skewed sources and uses a bounded merge strategy.

### Changed

- **Structured logging cleanup** — production logging paths in config, refresh, system, and startup flows were aligned further toward `slog`.
- **Logs config precedence tightened** — canonical `logs.*` fields now win, while legacy compatibility fields only backfill when canonical values are unset.
- **System probe transport reuse** — system runtime/version HTTP calls now reuse a shared client instead of creating short-lived clients repeatedly.
- **Main process lifecycle simplified** — the CLI now uses one signal-driven lifecycle path for startup and graceful shutdown.

### Documentation

- **Release docs refreshed** — README, TECHNICAL.md, CONTRIBUTING.md, and installer messaging now match the current refresh model, command surface, and published endpoints.

### Merged pull requests

- [#19](https://github.com/prime399/clawdashboard/pull/19) by [@SweetSophia](https://github.com/prime399) — consolidate escaping helpers for consistent HTML escaping
- [#20](https://github.com/prime399/clawdashboard/pull/20) by [@SweetSophia](https://github.com/prime399) — use `structuredClone` for state snapshots with safe fallback
- [#21](https://github.com/prime399/clawdashboard/pull/21) by [@SweetSophia](https://github.com/prime399) — reduce lock churn in latest-version cache refresh
- [#22](https://github.com/prime399/clawdashboard/pull/22) by [@SweetSophia](https://github.com/prime399) — preserve refresh shutdown semantics safely

### Thanks

- Thanks [@SweetSophia](https://github.com/prime399) for the merged improvements in [#19](https://github.com/prime399/clawdashboard/pull/19), [#20](https://github.com/prime399/clawdashboard/pull/20), [#21](https://github.com/prime399/clawdashboard/pull/21), and [#22](https://github.com/prime399/clawdashboard/pull/22).
- Thanks [@agrr971](https://github.com/agrr971) for opening [#14](https://github.com/prime399/clawdashboard/issues/14) and documenting the diagnostics use case clearly enough to drive implementation.

---

## v2026.4.8 — 2026-04-08

### Added

- **Built-in service management** — `openclaw-dashboard` now ships six service lifecycle subcommands: `install`, `uninstall`, `start`, `stop`, `restart`, and `status`. All commands are available directly and via the `service` alias (`openclaw-dashboard service install`, etc.).
  - **macOS**: manages a LaunchAgent plist at `~/Library/LaunchAgents/com.openclaw.dashboard.plist` via `launchctl`
  - **Linux**: manages a systemd user service at `~/.config/systemd/user/openclaw-dashboard.service` via `systemctl --user`
  - `install` bakes `--bind` and `--port` (from flags, env vars, or `config.json`) into the generated service file
  - `status` shows version, running state, PID, uptime, port, auto-start, and last 20 log lines
  - Uninstall preserves all config and data — only the service registration is removed
  - New package: `internal/appservice/` with `Backend` interface, launchd/systemd/unsupported implementations, shared HTTP liveness probe

### Fixed

- **Homebrew upgrade version drift** — Homebrew runtime seeding now refreshes `~/.openclaw/dashboard/VERSION` on startup so `openclaw-dashboard --version` stays aligned with the installed package after upgrades. Existing user-owned runtime files such as `config.json` remain untouched.

### Documentation

- **Release/install docs refreshed** — README, TECHNICAL.md, configuration docs, and Nix package metadata now reflect the 2026.4.8 release and the current Homebrew/download/install behavior.

---

## v2026.4.4 — 2026-04-04

### Fixed

- **Release packaging broken** — GoReleaser v2 renamed `archives.format` (string) to `archives.formats` (array); the old key was silently ignored, causing GoReleaser to publish raw binaries instead of `.tar.gz` archives. Package installation and the README tarball install command both 404'd as a result. Fixed by updating `.goreleaser.yml` to use `formats: [tar.gz]`.

---

## v2026.4.3 — 2026-04-03

### Fixed

- **M1: Exact path match for `/api/refresh`** — `strings.HasPrefix` replaced with `==`; previously any path beginning with `/api/refresh` (e.g. `/api/refreshXXX`) would incorrectly match the refresh handler
- **M2: `serverCtx` renamed to `shutdownCtx`** in `SystemService` — clarifies that this context is the server lifecycle context and must not be used for per-request operations
- **M3: Linux CPU dual-sample sleep is context-aware** — `time.Sleep(200ms)` replaced with `select { case <-time.After: case <-ctx.Done(): }` so graceful shutdown is not blocked by the inter-sample gap
- **M4: 404 responses include CORS headers** — all `http.NotFound` call sites in `ServeHTTP` and `HandleStaticFile` now go through a new `notFound` helper that sets CORS headers first; browser clients no longer receive a misleading CORS error instead of a clean 404
- **L3: npm registry response cap tightened** — `io.LimitReader` in `FetchLatestNpmVersion` reduced from 1 MiB to 64 KiB; sufficient for any npm metadata response

---

