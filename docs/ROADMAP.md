# Morgiana v1 — Implementation Roadmap

> **Goal:** Ship incrementally so every milestone is runnable, testable, and immediately useful—without stalling on 15 integrations before the core loop feels extraordinary.

---

## M0 — Specs & Visual Prototypes *(Current)*
**Deliverables**
- [x] `DESIGN.md` — Google `DESIGN.md` Flight Deck token spec (linted, WCAG AA/AAA clean)
- [x] `docs/ARCHITECTURE.md` — System topology, SQLite/Store schema, cost ledger, 5D location awareness, PWA/Android, Open-Core seams
- [x] `docs/AGENT-AND-PROTOCOLS.md` — Go agent anatomy, YAML schemas, auto-discovery, WS wire protocol, 6 slots, 3-tier plugins, MCP/WebMCP/CLI
- [x] `docs/SECURITY-GOVERNANCE-PROVENANCE.md` — Threat model, Ed25519 identity, `policy.yaml`, kill switch, secret redactor, tamper-evident provenance
- [x] `docs/UI-UX-AND-ASSET-PIPELINE.md` — Flight Deck UX patterns, `A2UI` GenUI catalog, Blender 5.3 zero-WebGL pipeline, HyperFrames launch workflow
- [x] `docs/ROADMAP.md` — Phased milestones & verification gates
- [ ] 2–3 clickable interactive HTML visual prototypes exploring Flight Deck density, Pulse Bar, `Needs You` rail, and slide-over Console drawer (plus optional Stitch/Figma pass)

**Done When:** `design.md lint DESIGN.md` exits `0` with zero errors/warnings and the visual direction is locked.

---

## M1 — Core Go Hub, SQLite Store & Embedded React/`shadcn/ui` PWA Shell
**Deliverables**
- Initialize Go `1.27` module (`cmd/morgiana`, `internal/{core,store,auth,sse,ws,web}`).
- `internal/store/sqlite` with `modernc.org/sqlite` (WAL, FTS5, `workspace_id`, `edges`, `saved_views`, migrations, `Store` interface tests).
- `internal/auth` (`none` localhost-only guard, `header` for Tailscale Serve/CF Access/Authelia, embedded `tsnet` option, SHA-256 `api_tokens`).
- SSE event bus (`/events`) + WebSocket broker (`/ws/node` with Ed25519 handshake).
- Embedded **React (Vite SPA) + `shadcn/ui` (Base UI) + Tailwind v4** UI (`//go:embed`) implementing `DESIGN.md` tokens, Top Pulse Bar, collapsible `56px`/`240px` rail, `Needs You` rail, 5-view navigation, `Comfortable`/`Compact` density toggle, `⌘K` FTS5 palette, Obsidian Dark / Alabaster Light themes, and PWA `manifest.webmanifest` + Service Worker.
- `morgiana init` zero-config generator.

**Verification:** `go test -race ./...`, `CGO_ENABLED=0 go build`, Playwright smoke check (`1440×900` + `390×844`), idle Hub RAM `< 25 MB`.

**Done When:** `./morgiana` runs standalone in one binary, passes auth checks, opens as an installable PWA, and persists/streams live state via SSE with zero console errors.

---

## M2 — Cross-Platform `morgiana agent` & Auto-Discovery (`cave` + `lothlorien` + macOS)
**Deliverables**
- `internal/agent`: `identity.go` (OS Keyring), `transport.go` (WS + backoff + 5 MB `buffer.jsonl`), `collector_sys.go` (`gopsutil`), build-tagged GPU collectors (`nvidia`, `darwin/ioreg`, `rocm`).
- `collector_dev.go`: Docker/Podman/OrbStack event stream, `fsnotify` git repos/worktrees, Claude Code / Codex / Antigravity / Hermes / OpenCode session readers.
- `discovery.go`: built-in `signatures.yaml` catalog, `manifest_hash`, `MachineDiff`, `24h` gone grace period, 1-click `[Track Read-Only] / [Enable Controls] / [Ignore]` adoption cards.
- OS user-session service installers (`systemd --user`, `LaunchAgent`, Windows Logon Task) + `morgiana join`.
- Reference config pack in `examples/windmill-fleet/` for `cave` (Windmill `1.864.1`, `f/fleet_state/`, `/data/fleet/*.json`, Prometheus, LiteLLM/Bifrost, systemd timers, `ntfy`) and `lothlorien` (RTX 3080, `E:\Projects`, ComfyUI, Obsidian).

**Verification:** Live `cave` (`linux/arm64`) + `lothlorien` (`windows/amd64`) connected simultaneously; macOS cross-compile verified (`GOOS=darwin GOARCH=arm64`); simulated laptop sleep → `stale` snapshot retained → reconnect flushes `buffer.jsonl` without duplicates.

**Done When:** Both `cave` and `lothlorien` appear live on Morgiana with zero SSH polling, idle agent RAM `< 18 MB`, and auto-discovery catches newly started containers/repos within seconds.

---

## M3 — Unified Work Graph, Workflows & Accurate Cost Ledger
**Deliverables**
- Opt-in Tier-3 providers: Windmill, n8n, `systemd` timers, Prometheus, GitHub PRs/Actions, Linear, Jira, local Kanban, LiteLLM, Bifrost, Ollama/vLLM, ComfyUI, plus Tier-1 generic HTTP/JSON poller & Tier-2 JSON-over-stdio plugin host.
- Ticket ID auto-matching linking `tickets ↔ projects ↔ agents ↔ pull_requests ↔ jobs` in `edges`.
- PR Radar buckets (`ready`, `failing`, `review`, `conflict`, `draft`) enriched with optional `nightly-pr-review` digests.
- `internal/cost`: exact token breakdown (`in`, `out`, `reasoning`, `cache_read`, `cache_write` TTL), `dedup_key` anti-double-counting, auto-synced pricing catalog, strict `metered` / `credit` / `api_equiv` separation, cloud `$/hr` burn & budget threshold guardrails.
- Inline SVG sparklines, `uPlot` time-series, segmented quota bars, and **Spend & Machines** view.
- **Declarative Generative UI (`A2UI` v1) Renderer:** Strict Zod-validated `shadcn/ui` component catalog (`MetricCard`, `Sparkline`, `QuotaBar`, `StatusTable`, etc.) + `saved_views` pinning so Tier-2 plugins and `⌘K` queries render native Flight Deck surfaces.

**Verification:** Unit tests confirming zero double-counting when identical `request_id` arrives from agent hook + gateway; property tests verifying non-negative cost rollups and `NaN`/`Inf` immunity; live budget alert fires at `warn_pct`.

**Done When:** You can answer *"What are my agents/AIs doing, where are my tickets/PRs, and how much metered `$` vs. credits did `LIN-X` cost?"* in under 3 seconds.

---

## M4 — Safe 2-Way Interaction, Canonical Tool Registry, Governance & Provenance
**Deliverables**
- `executor.go` (client-enforced `targets.yaml`, strict `argv`, `cwd` containment, streaming secret redactor, Ed25519 Tier-3 signature check) + `pty_unix.go` / `pty_windows.go` (ConPTY) + `acp_bridge.go`.
- Slide-over split Console & lazy-loaded `xterm.js` drawer with `[Fix CI with Agent]` from PR Radar.
- `internal/tools` canonical registry projecting to:
  - **MCP** via `github.com/modelcontextprotocol/go-sdk` (Streamable HTTP `/mcp` + `morgiana mcp` stdio)
  - **WebMCP** in React + `shadcn/ui` (`document.modelContext ?? navigator.modelContext` + declarative forms)
  - **Agent CLI** (`--json` / `--jsonl`, `morgiana tools --json`, exit codes `0/1/2/3/4`)
- Inline `A2UI` Console cards (`ReasoningTrace`, `DiffViewer`, immutable `ApprovalCard`) + sandboxed **MCP Apps (`ui://`)** iframe host (`sandbox="allow-scripts"`, zero host cookies).
- `internal/policy` (`policy.yaml`, `ALLOW`/`DENY`/`REQUIRE_APPROVAL`, circuit breakers, 1-tap Global Kill Switch).
- `internal/provenance` (hash-chained `provenance_log`, `morgiana audit verify/export`, Entire checkpoint lineage) + security posture parsers (Trivy, OSV, TruffleHog, Falco).
- Notifiers: `ntfy`, Discord, Telegram, Slack, generic webhook.

**Verification:** Adversarial tests for `../` cwd escape, shell metacharacter injection, forged/expired `approval_sig`, secret-redaction fuzzing, `morgiana audit verify` tamper detection, and MCP/WebMCP/CLI parity tests.

**Done When:** An agent can safely query Morgiana via MCP/WebMCP/CLI, request a Tier-3 action, pause for human approval via `ntfy`/UI, execute after approval, and leave a cryptographically verifiable audit trail.

---

## M5 — Native Android App & 5D Location Awareness
**Deliverables**
- `mobile/android/` thin Capacitor or Tauri v2 wrapper around `web/dist`.
- Android Keystore biometric signing for Tier-3 approvals.
- Lock-screen `[Approve]` / `[Deny]` / `[Stop]` push actions (UnifiedPush / `ntfy` / FCM) + Home Screen widget.
- Pure-Go mDNS (`_morgiana._tcp`) LAN discovery + Tailscale peer detection + RTT-aware smart routing + context-aware deep links (`vscode://`, `obsidian://`).
- Opt-in local-only Presence Profiles (`Home`, `Work`, `Traveling`, `Focus`) via desktop activity, Wi-Fi SSID, or Android geofence + timezone dual-display.

**Verification:** End-to-end phone approval on cellular (Pocket Mode) with biometric signature verified on `lothlorien` and `cave`; zero duplicate pushes while desktop session is active; mDNS pairing on local Wi-Fi.

**Done When:** Morgiana feels native on Android, adapts seamlessly between desk/tailnet/cellular, and pairs new machines on LAN in seconds.

---

## M6 — Open-Source Launch & Cloud Readiness
**Deliverables**
- `.goreleaser.yaml`: 6 signed static binaries (`cosign` + `syft` SBOMs), Homebrew tap, Scoop bucket, multi-arch Docker image.
- Full QA gate: `golangci-lint`, `osv-scanner`, `trufflehog`, Playwright + `axe` + Lighthouse (`>= 95` Perf/A11y/Best Practices) + Backstop visual regression.
- Signature **Blender 5.3** emblem & isometric hardware/node badges (AVIF/WebP alpha + Freestyle SVG, `<= 40 KB` total inside binary) + **HyperFrames** (`DESIGN.md`-gated, local or HeyGen Computer VM) compositing Blender transparent passes for the animated README hero showcase, feature micro-loops, and 3D architecture explainer.
- Public docs site + `examples/macbook-solo/`, `examples/homelab-tailscale/`, `examples/windmill-fleet/`.
- Optional follow-on commercial phase: `internal/store/postgres` (Neon RLS), OIDC/Passkey auth, Stripe entitlements, and Google Play launch.

**Done When:** Any developer on macOS, Linux, or Windows can install Morgiana in one command, connect their machines/agents/workflows via plug-and-play adapters, and run a rock-solid, visually stunning mission control.
