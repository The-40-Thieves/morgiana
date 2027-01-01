---
version: alpha
name: Morgiana Flight Deck
description: Tactile obsidian mission-control design system for unified AI agent, compute, workflow, and provenance monitoring across desktop, wall, and mobile surfaces.
colors:
  primary: "#38BDF8"
  bg-canvas: "#0B0D11"
  bg-surface: "#12151C"
  bg-elevated: "#191E28"
  border-subtle: "#262C3A"
  border-strong: "#384152"
  text-primary: "#F1F5F9"
  text-secondary: "#9AA5B8"
  text-muted: "#828E9F"
  text-inverse: "#0B0D11"
  signal-running: "#38BDF8"
  signal-running-hover: "#7DD3FC"
  signal-healthy: "#34D399"
  signal-attention: "#FBBF24"
  signal-error: "#F87171"
  pill-running-bg: "#0C293B"
  pill-healthy-bg: "#0B2E24"
  pill-attention-bg: "#332409"
  pill-error-bg: "#381316"
  light-canvas: "#F8FAFC"
  light-surface: "#FFFFFF"
  light-text: "#0F172A"
typography:
  h1:
    fontFamily: Geist
    fontSize: 1.75rem
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.025em"
  h2:
    fontFamily: Geist
    fontSize: 1.25rem
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  h3:
    fontFamily: Geist
    fontSize: 0.9375rem
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "-0.01em"
  body-md:
    fontFamily: Geist
    fontSize: 0.875rem
    fontWeight: 400
    lineHeight: 1.5
  body-sm:
    fontFamily: Geist
    fontSize: 0.8125rem
    fontWeight: 400
    lineHeight: 1.45
  mono-metric:
    fontFamily: JetBrains Mono
    fontSize: 1.125rem
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "-0.01em"
    fontFeature: "tnum"
  mono-label:
    fontFamily: JetBrains Mono
    fontSize: 0.6875rem
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0.06em"
    fontFeature: "tnum"
rounded:
  xs: 4px
  sm: 6px
  md: 10px
  lg: 14px
  pill: 9999px
spacing:
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.text-inverse}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.sm}"
    padding: 10px
    height: 36px
  button-primary-hover:
    backgroundColor: "{colors.signal-running-hover}"
    textColor: "{colors.text-inverse}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.sm}"
    padding: 10px
    height: 36px
  button-secondary:
    backgroundColor: "{colors.bg-elevated}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.sm}"
    padding: 10px
    height: 36px
  button-danger:
    backgroundColor: "{colors.signal-error}"
    textColor: "{colors.text-inverse}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.sm}"
    padding: 10px
    height: 36px
  panel-card:
    backgroundColor: "{colors.bg-surface}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.md}"
    padding: 16px
  drawer-surface:
    backgroundColor: "{colors.bg-elevated}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: 16px
  pill-running:
    backgroundColor: "{colors.pill-running-bg}"
    textColor: "{colors.signal-running}"
    typography: "{typography.mono-label}"
    rounded: "{rounded.pill}"
    padding: 4px
    height: 22px
  pill-healthy:
    backgroundColor: "{colors.pill-healthy-bg}"
    textColor: "{colors.signal-healthy}"
    typography: "{typography.mono-label}"
    rounded: "{rounded.pill}"
    padding: 4px
    height: 22px
  pill-attention:
    backgroundColor: "{colors.pill-attention-bg}"
    textColor: "{colors.signal-attention}"
    typography: "{typography.mono-label}"
    rounded: "{rounded.pill}"
    padding: 4px
    height: 22px
  pill-error:
    backgroundColor: "{colors.pill-error-bg}"
    textColor: "{colors.signal-error}"
    typography: "{typography.mono-label}"
    rounded: "{rounded.pill}"
    padding: 4px
    height: 22px
  cmd-palette:
    backgroundColor: "{colors.bg-elevated}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.lg}"
    padding: 12px
    width: 640px
  input-field:
    backgroundColor: "{colors.bg-canvas}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.sm}"
    padding: 8px
    height: 36px
  light-card:
    backgroundColor: "{colors.light-surface}"
    textColor: "{colors.light-text}"
    typography: "{typography.body-md}"
    rounded: "{rounded.md}"
    padding: 16px
  light-shell:
    backgroundColor: "{colors.light-canvas}"
    textColor: "{colors.light-text}"
    typography: "{typography.body-md}"
    padding: 16px
  label-secondary:
    backgroundColor: "{colors.bg-surface}"
    textColor: "{colors.text-secondary}"
    typography: "{typography.body-sm}"
    padding: 4px
  label-muted:
    backgroundColor: "{colors.bg-canvas}"
    textColor: "{colors.text-muted}"
    typography: "{typography.mono-label}"
    padding: 4px
  divider-subtle:
    backgroundColor: "{colors.border-subtle}"
    height: 1px
  divider-strong:
    backgroundColor: "{colors.border-strong}"
    height: 1px
---

## Overview

Morgiana uses the **Tactile Flight Deck** visual language: the precision and restraint of **Linear**, the speed and keyboard ergonomics of **Raycast**, and the glanceable calm of **aerospace instrumentation**.

Approximately 90% of every viewport is calm, layered obsidian monochrome. Chromatic color is reserved exclusively for live operational signal—so a single glance across a second monitor or phone screen immediately tells you what is running, what is healthy, what is blocked waiting on you, and what failed. Unlike v0's neon-purple blur prototype, Flight Deck eliminates gratuitous glow, heavy drop shadows, and cyberpunk chrome in favor of razor-sharp 1px hairlines, crisp typography, and `tabular-nums` telemetry.

The entire frontend ships as a compiled **React (Vite SPA) + `shadcn/ui` (Base UI) + Tailwind v4** static bundle embedded inside the single Go binary (`//go:embed`, ~110–150 KB gzipped, **0 MB** extra Go server RAM) and wrapped cleanly as an installable **PWA** and native **Android** app. Direct compatibility with `shadcn/ui` registries (`21st.dev`, AI Elements, Origin UI, Magic UI, Tremor) and declarative **Generative UI (`A2UI`)** gives Morgiana maximum visual craft without runtime bloat.

## Colors

All surface and foreground colors are defined in hex for normative tooling compatibility and mapped at runtime to perceptual `oklch()` custom properties wrapped in CSS `light-dark()` so **Obsidian Dark** (default) and **Alabaster Light** share identical semantic roles:

- **Obsidian Neutral Ladder (`bg-canvas`, `bg-surface`, `bg-elevated`):** Three distinct depth planes separated by luminance steps rather than shadows. `border-subtle` (`#262C3A`) outlines resting panels; `border-strong` (`#384152`) highlights hover, active, and drawer boundaries.
- **Foreground Hierarchy (`text-primary`, `text-secondary`, `text-muted`):** Crisp off-white primary copy (`#F1F5F9`) avoids halation on dark displays while preserving WCAG AAA contrast. Secondary labels (`#9AA5B8`) and muted metadata (`#828E9F`) stay strictly above WCAG AA (`>= 4.5:1`) on `bg-surface` and `bg-canvas`.
- **Semantic Signal Palette (Zero Decoration Rule):**
  - **Electric Cyan (`signal-running`, `#38BDF8`):** Active execution right now—running agents, streaming commands, active GPU jobs, live SSE indicator, and the primary action button.
  - **Emerald (`signal-healthy`, `#34D399`):** Online nodes, passing CI, healthy containers, verified provenance hashes, and PRs ready to merge.
  - **Warm Amber (`signal-attention`, `#FBBF24`):** *Needs You* items—approval gates, stale/sleeping devices, disk usage >80%, budget >75%, and rate-limit waits.
  - **Crimson (`signal-error`, `#F87171`):** Failed jobs, broken CI, unhealthy containers, denied policy actions, security alerts, and destructive confirmations.
- **Alabaster Light Polarity (`light-canvas`, `light-surface`, `light-text`):** High-contrast daylight mode honoring `prefers-color-scheme: light` with an explicit header toggle. Semantic pills automatically invert to light-tinted backgrounds and dark saturated inks (`>= 4.5:1`).

## Typography

Morgiana pairs a crisp geometric sans-serif (**Geist**, falling back to **Inter** and system UI fonts) with an instrument-grade monospace (**JetBrains Mono**, falling back to **Geist Mono** / `ui-monospace`).

- **Tabular Numerals Everywhere:** `font-variant-numeric: tabular-nums` (`fontFeature: "tnum"`) is mandatory on `mono-metric`, `mono-label`, clocks, elapsed durations, CPU/RAM/VRAM percentages, token counts, and USD spend figures so ticking SSE updates never jitter horizontally.
- **Optical Balancing:** Headings use `text-wrap: balance`; descriptions, attention summaries, and empty states use `text-wrap: pretty`.
- **Embedded Font Budget:** Subset `Geist` (weights 400/500/600) and `JetBrains Mono` (weights 400/500) using `pyftsubset` into Latin WOFF2 files totaling **<= 35 KB** inside the Go binary. Zero external CDN font requests at runtime—works completely offline and on air-gapped tailnets.
- **Fluid Type Scale:** Use CSS `clamp()` for header KPI figures across `390px` mobile and `1440px+` desktop viewports while holding body copy legible at `14px` (`0.875rem`) minimum for descriptions and `11px` (`0.6875rem`) minimum for uppercase monospaced status badges.

## Layout

Built on a strict **4px / 8px spatial rhythm** (`spacing.xs` through `spacing.xl`), a collapsible **`56px` / `240px` left navigation rail** paired with a **12-column CSS Grid**, and Container Queries (`@container`) so every panel adapts smoothly inside bento columns, split drawers, and mobile viewports with **zero horizontal overflow** across `390×844` and `1440×900`.

### Persistent Shell & 5 Focused Views

1. **Top Pulse Bar (`48px` sticky):** Brand beacon, live SSE connection pill, compact 4–6 tile `tabular-nums` KPI strip (`Agents`, `AI / GPUs`, `Jobs`, `Nodes`, `Today $` split metered vs. credits), Density switcher (`Comfortable` / `Compact`), Presence badge (`Home` / `Work` / `Traveling` / `Focus`), Global Read-Only / Kill-Switch toggle, and `⌘K` trigger.
2. **Collapsible `Needs You` Rail:** Pinned directly below the Pulse Bar *only when non-empty*—surfaces approval requests (with inline `[Approve]` / `[Deny]`), failed jobs/CI, newly discovered services (`[Track]` / `[Enable Controls]` / `[Ignore]`), disk/budget thresholds, and security findings.
3. **Five Primary Views** (`56px` collapsed / `240px` expanded rail on desktop, thumb-friendly bottom tab bar on mobile/Android):
   - **Overview:** High-signal executive bento grid—Active Agents, Running AI/Fleet Jobs, Actionable PRs & Tickets, Node/GPU/Cost health.
   - **Agents & AIs:** Live session cards grouped by machine/repo, timeline reasoning traces, subagent trees, local/cloud AI inference queues (ComfyUI, Ollama/vLLM, gateways), and Entire checkpoint links.
   - **Jobs & Processes:** Unified table of Cloud Fleet jobs, Windmill/n8n workflows, `systemd`/`launchd`/scheduled timers, dispatched commands, and watched heavy OS processes.
   - **Projects, Tickets & PRs:** Cross-machine repo/worktree matrix linked to Linear/Jira/GitHub Issues + PR Radar buckets (`Ready to Merge`, `Checks Failing`, `Needs Review`, `Conflict`, `Draft`) with 1-click `[Fix CI with Agent]`.
   - **Spend & Machines:** Token/compute cost ledger (metered vs. credits vs. API-equivalent, per project/ticket/model), cloud resource inventory, node vitals, Docker/OrbStack containers, `targets.yaml` app controls, and provenance/audit log viewer.
4. **Slide-Over Split Console & Terminal Drawer:** Opens from the right (docked side-by-side on `>= 1280px` viewports, full-height sheet on mobile) with structured ACP turns, formatted diffs, policy badges, inline `A2UI` agent cards, and a lazy-loaded themed `xterm.js` PTY/ConPTY terminal.

### Adaptive Display & Density Modes

- **Command Desk (`Comfortable` / `Compact`):** Collapsible rail + 12-column bento grid + live split drawer + `⌘K` palette with `Tab` / `→` contextual action menus and ghosted shortcut hints. Density preference persists locally across sessions.
- **Wall / Second-Monitor Mode:** Zero-chrome high-density ambient view with enlarged `mono-metric` readouts, live SVG sparklines, and pinned `Needs You` strip.
- **Mobile Pocket / Android Mode:** Auto-activated on narrow viewports or cellular Android—bottom tabs, thumb-sized approve/stop targets (`>= 44px` hit areas), lighter SSE cadence, and paused log tails until tapped.

## Elevation & Depth

Depth is communicated strictly through **surface luminance stepping and crisp `1px` borders**—never diffuse drop shadows:

- **Level 0 (`bg-canvas`, `#0B0D11`):** App background, code/log wells, and inset `input-field` surfaces.
- **Level 1 (`bg-surface`, `#12151C`):** Primary cards and tables framed with `1px solid border-subtle` plus an ultra-subtle `inset 0 1px 0 rgba(255,255,255,0.03)` top-edge specular hairline.
- **Level 2 (`bg-elevated`, `#191E28`):** Slide-over drawers, dropdown popovers (native Popover API), `<dialog>` modals, and the `⌘K` Command Palette framed with `border-strong`.
- **Active Edge Signal:** Actively running agent/job cards substitute a subtle animated `1px` cyan shimmer along their top border—never a pulsing full-card halo.
- **Motion Discipline:** Use native View Transitions (`document.startViewTransition`) for tab/filter swaps and short `150ms–200ms cubic-bezier(0.2, 0, 0, 1)` transform/opacity transitions. Respect `@media (prefers-reduced-motion: reduce)` by disabling shimmers, pulses, and view transitions.

## Shapes

Architectural, taut corners distinguish Flight Deck from bubbly consumer apps:

- **`rounded.xs` (`4px`):** Inline code chips, diff line badges, progress bar tracks, keyboard shortcut caps (`⌘K`).
- **`rounded.sm` (`6px`):** Buttons, form inputs, table action controls, terminal toolbar pills.
- **`rounded.md` (`10px`):** Primary dashboard panels, agent session cards, ticket/PR rows.
- **`rounded.lg` (`14px`):** Slide-over Console drawer, `<dialog>` confirmation modals, `⌘K` Command Palette.
- **`rounded.pill` (`9999px`):** Status pills, SSE connection dot badge, presence switcher, and mobile bottom-bar active indicator.
- **Micro-Visualizations (Zero Heavy Charting Libraries):** Inline crisp **SVG sparklines** (`stroke-width: 1.5`, rounded caps, subtle 8% vertical area fade) for CPU/RAM/VRAM/burn trends; **segmented horizontal quota bars** for cloud credit pools and 5-hour rate windows; **6px cadence dots** for container and timer heartbeats.

## Components

Every interactive component and data panel MUST implement **all 6 operational states**—never leaving blank space or raw JSON errors:

1. **`default`:** Live SSE-updated data with crisp hierarchy and `tabular-nums`.
2. **`loading`:** Geometry-matched skeleton shimmer placeholders mirroring final card heights to prevent CLS (`0.00`).
3. **`empty`:** Calm single-line explanation with an inline monochrome icon and one clear primary CTA (e.g., *"No agents running — Dispatch via `⌘K`"*).
4. **`error`:** Human-readable inline banner tinted with `pill-error-bg`, concise failure reason, and direct `[Retry]` / `[View Logs]` action.
5. **`stale / offline`:** Dimmed opacity (`0.65`) retaining the **last-known good snapshot** with an amber badge (`stale · 4m ago` or `offline · sleeping`), never wiping the panel.
6. **`focus-visible / disabled`:** Crisp `2px solid signal-running` offset focus ring (`outline-offset: 2px`) for full keyboard navigation (`Tab`, `Escape`, arrow keys, `⌘K`), plus clear disabled cursor/opacity.

### Key Component Specifications

- **`panel-card`:** Header (`h3` title, subtle source/node tag, right-aligned count or filter pill), scrollable or bounded body, optional footer quick-actions.
- **`button-primary` / `button-primary-hover`:** Reserved for the single highest-emphasis action in a view (`Dispatch`, `Approve`, `Save`, `Join`). Secondary actions use `button-secondary` with `border-subtle`. Destructive/Tier-3 actions (`Kill`, `Deny`, `Revoke`, `Lockdown`) use `button-danger` behind a native `<dialog closedby>` confirmation sheet.
- **`pill-running` / `pill-healthy` / `pill-attention` / `pill-error`:** Compact status badges (`22px` height, uppercase `mono-label` text, matching low-luminance tinted background and high-contrast foreground). Always pair color with explicit text or icon for color-blind accessibility.
- **`cmd-palette` (`⌘K` / `Ctrl+K`):** Centered `640px` modal powered by Hub SQLite **FTS5** search; groups results into *Jump to View*, *Machines & Apps*, *Active Agents*, *Projects / Tickets / PRs*, and *Run Action* with keyboard hints and policy tier badges.
- **`input-field` & WebMCP Declarative Forms:** Action forms (Dispatch Agent, Submit Fleet Job, Filter PRs/Tickets, Create Token) use native HTML `<form>` semantics, `field-sizing: content` on prompt inputs, explicit `<label>` associations, and W3C **WebMCP** declarative tool attributes so in-browser AI agents populate fields visibly before human confirmation.
- **Declarative Generative UI (`A2UI` Trusted Component Catalog):** All dynamic/plugin/agent-emitted UI surfaces map strictly to typed, compiled `shadcn/ui` Flight Deck primitives (`MetricCard`, `Sparkline`, `QuotaBar`, `StatusTable`, `ReasoningTrace`, `DiffViewer`, `ApprovalCard`, `LineageGraph`, `LogTail`, `ActionBar`, `Form`) validated with Zod—zero raw HTML/CSS injection. Streaming zones reserve deterministic min-heights/aspect-ratios with geometry-matched shimmers (`CLS = 0.00`), Console streams use smart `MessageScroller` anchoring (*"New activity below"* chip instead of yanking scroll position), and decided `ApprovalCard` instances lock into immutable checkpoint records. See [docs/UI-UX-AND-ASSET-PIPELINE.md](./docs/UI-UX-AND-ASSET-PIPELINE.md).
- **Asset & Brand Craft Budget (Blender 5.3 / HyperFrames Pipeline):**
  - **Inside the Go binary (`<= 40 KB` total):** Minimal geometric Morgiana emblem SVG (`< 3 KB`), PWA/Android adaptive icons, isometric hardware/node badges rendered in **Blender 5.3** (AVIF + WebP alpha, `< 15 KB` each), and Freestyle SVG wireframe icons (`svgo`-optimized, `< 3 KB` each). Zero runtime WebGL or video backgrounds.
  - **Outside the binary (Docs / GitHub Launch):** High-impact README hero reels, 3D isometric architecture explainers, and release launch videos produced with **HyperFrames** (local or HeyGen Computer VM) compositing Blender transparent passes and real Flight Deck HTML/CSS captures. Full workflow in [docs/UI-UX-AND-ASSET-PIPELINE.md](./docs/UI-UX-AND-ASSET-PIPELINE.md).

## Do's and Don'ts

- **Do** preserve calm monochrome restraint so cyan, amber, emerald, and crimson immediately convey real operational state.
- **Do** apply `tabular-nums` to every numeric metric, timer, token counter, and dollar amount.
- **Do** pair every status color with a word or distinct icon (never color alone) and keep every text/background pair at `>= 4.5:1` contrast (WCAG 2.2 AA).
- **Do** retain last-known snapshots tagged `stale` when a laptop sleeps or a remote API times out.
- **Do** use native web platform primitives (`<dialog>`, Popover API, CSS Container Queries, View Transitions, `light-dark()`) instead of heavy JS UI dependencies.
- **Do** keep every Tier-3 action (`elevated`) visually unmistakable with amber/crimson tier badges and an explicit confirmation step displaying exact target, `argv`, and actor provenance.
- **Don't** add multi-stop neon gradients, heavy backdrop blur stacks, bouncing halos, or WebGL/Three.js scenes inside the live dashboard runtime.
- **Don't** mix Out-of-Pocket Metered spend (`$`), Included Credits/Quotas, and API-Equivalent value into a single unlabeled dollar figure.
- **Don't** load fonts, scripts, icons, or CSS from external CDNs at runtime—everything required for the dashboard must be embedded in the binary and work offline/tailnet-only.
- **Don't** nest or duplicate headers, hide critical errors in console-only logs, or rely on hover-only controls that break on Android touchscreens.
