# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack
delegated: Single static Go 1.27 binary (`CGO_ENABLED=0`) embedding a React (Vite SPA) + shadcn/ui (Base UI) + Tailwind v4 PWA via `//go:embed`, paired with a thin Capacitor / Tauri v2 Android wrapper and embedded `modernc.org/sqlite` (WAL + FTS5 + `edges` graph table).

## Users
Primary user: Solo developers, indie builders, and homelab/AI power users who run multiple AI coding agents (Claude Code, Codex, Antigravity, Hermes, OpenCode, Jules, Cursor), local or cloud AI workloads (ComfyUI, Ollama, vLLM, GPU fleets), workflows (Windmill, n8n, timers), and repos across Windows, macOS, Linux, and Android—and want one lightweight place to see state, costs, tickets, and safe approvals across all devices.

Secondary audience: Open-source contributors writing Tier-2 stdio plugins or Tier-3 Go adapters, and small engineering teams adopting an optional future multi-tenant Cloud/Team edition.

## Product Purpose
Morgiana is an open-source, ultra-lightweight, OS-agnostic AI and infrastructure mission control. It unifies what AI agents and workloads are doing, where tickets/projects/PRs stand, how machines and cloud compute behave, accurate token and cloud compute cost accounting, and safe two-way interaction with governance and tamper-evident provenance—accessible from desktop browsers, installable PWA, native Android app, and AI agents via MCP, WebMCP, and CLI.

## Positioning
Unlike heavy multi-container observability stacks (Grafana/Prometheus/Neo4j/Postgres) or closed vendor dashboards tied to one AI tool or OS, Morgiana ships as one ~12–15 MB static Go binary (~15–25 MB RAM idle Hub, ~10–18 MB RAM idle Agent) with zero external database dependencies, outbound-only Ed25519-authenticated machine agents across Linux/macOS/Windows, client-enforced `targets.yaml` allowlists, and accurate 3-bucket cost separation (Out-of-Pocket Metered `$`, Included Credits/Quotas, and API-Equivalent value).

## Operating Context
- Managed machines connect outbound over WSS (`/ws/node`) using Ed25519 challenge-response authentication with zero inbound ports: Linux (`systemd --user`), Windows (Logon Task + ConPTY + GPU), macOS (`LaunchAgent` + PTY + `ioreg`).
- Companion surfaces include installable desktop/mobile PWA, native Android shell with biometric approval signing, browser-side WebMCP (`document.modelContext ?? navigator.modelContext`), official Go MCP SDK (`/mcp` Streamable HTTP and `stdio`), and JSON-capable CLI (`--json`, exit codes `0/1/2/3/4`).
- 5D location awareness adapts routing and display cadence by physical/network context (LAN/mDNS `_morgiana._tcp`, Tailscale tailnet, relay, cloud, Pocket mobile cadence), keeping last-known snapshots tagged `stale` when a laptop sleeps or remote API times out.
- Works offline / tailnet-only without runtime CDN dependencies for fonts, scripts, or icons.

## Capabilities and Constraints
- **Live agent & workload tracking:** Active agent runs, reasoning traces, model workloads, containers, background workflows, and project/ticket/PR status (GitHub, Linear, Jira, Plane, local git).
- **Accurate 3-bucket cost ledger:** Strictly separates Out-of-Pocket Metered spend (`$`), Included Credits/Quotas (`%` / remaining), and API-Equivalent value—never merging them into one unlabeled dollar figure. Deduplicated via `dedup_key`.
- **Safe interaction & governance:** Embedded `policy.yaml` evaluator (`ALLOW`, `DENY`, `REQUIRE_APPROVAL`), velocity circuit breakers, 1-tap Global Kill Switch, client-enforced `targets.yaml` allowlist with strict `argv` execution, Ed25519-signed Tier-3 approvals (including Android biometrics), streaming secret redactor, and `secret://` indirection (zero plaintext secrets in DB or configs).
- **Tamper-evident provenance:** Append-only SHA-256 hash-chained `provenance_log` and lineage edges linking machines, agents, PRs, issues, approvals, and cost entries.
- **Plug-and-play agnosticism:** 6 swappable provider slots and 3 extension tiers (YAML → stdio plugins → Go providers). Disabled adapters consume zero RAM/CPU.
- **Declarative Generative UI trust boundary:** `A2UI` payloads validate strictly against a typed 11-component catalog (no raw HTML/scripts/CSS); external MCP Apps (`ui://`) execute inside `sandbox="allow-scripts"` iframes without `allow-same-origin`.
- **Open-core seam:** Every core table carries `workspace_id` behind a Go `Store` interface (`sqlite/` default, future `postgres/` RLS). Self-hosting remains free.
- **Not yet finalized:** Exact production brand mark, final commercial tier pricing, and final visual identity (currently under exploration; do not copy `the40thieves.dev` or `aunysillyme.dev` site palettes).

## Brand Commitments
- Name: **Morgiana**
- Open-source, cross-platform (Windows, macOS, Linux, Android), visually distinctive without resembling generic AI SaaS apps.
- Explicitly **do not** reuse the site color palettes of `the40thieves.dev` or `aunysillyme.dev` (only leverage the curated design/color/QA repos and tools hosted there).

## Evidence on Hand
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — system topology, Go/SQLite/React/PWA/Android architecture, DDL schema, provider slots.
- [docs/AGENT-AND-PROTOCOLS.md](docs/AGENT-AND-PROTOCOLS.md) — daemon specs, YAML schemas, auto-discovery, `/ws/node` wire protocol, MCP/WebMCP/CLI contracts.
- [docs/SECURITY-GOVERNANCE-PROVENANCE.md](docs/SECURITY-GOVERNANCE-PROVENANCE.md) — threat model, Ed25519/SHA-256 crypto, `policy.yaml`, streaming redactor, `provenance_log`.
- [docs/UI-UX-AND-ASSET-PIPELINE.md](docs/UI-UX-AND-ASSET-PIPELINE.md) — UX research, 11-component `A2UI` catalog, zero-WebGL asset pipeline.
- [docs/ROADMAP.md](docs/ROADMAP.md) — M0–M6 milestones.
- Representative fleet context for realistic prototypes: `lothlorien` (Windows 11, RTX 3080), `cave` (Ubuntu ARM, 36 containers), `macbook-m4` (macOS), `pixel-9` (Android). Illustrative metrics/costs in mockups must be labeled synthetic.

## Product Principles
1. **Lightweight before ornamental:** Zero runtime WebGL/Three.js, zero external runtime CDNs, minimal memory/CPU footprint.
2. **Trust through legibility:** Surface stale state, cost buckets, provenance hashes, and approval scope unambiguously—never hide risk behind vague summaries.
3. **Fail closed & human-owned:** Every mutation routes through auth, `policy.yaml`, `targets.yaml`, and audit logging; Tier-3 actions require explicit cryptographic approval.
4. **Agnostic & plug-and-play:** Swappable tool adapters and cross-OS parity; never hardcode one user's infrastructure.
5. **Fast under frequent use:** Instant keyboard-driven navigation, calm scanning density, and touch-friendly controls across desktop and Android.

## Accessibility & Inclusion
- Target **WCAG 2.2 AA** minimum (`>= 4.5:1` body text, `>= 3:1` large text and UI controls/focus indicators) and perceptual **APCA** (`|Lc| >= 75` primary, `>= 60` secondary).
- Never convey operational status by color alone—pair every status color with text label or distinct icon shape.
- Support `prefers-reduced-motion: reduce`, keyboard navigation (`Tab`, `Escape`, arrow keys, `⌘K`/`Ctrl+K`), minimum `44px` touch targets for mobile/Android, and `tabular-nums` for aligned numeric scanning.
