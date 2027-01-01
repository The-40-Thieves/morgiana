# Morgiana v1 — UI/UX, Generative UI, Blender 5.3 & HyperFrames Pipeline

> **Companion to:** [DESIGN.md](../DESIGN.md), [ARCHITECTURE.md](./ARCHITECTURE.md), and [SECURITY-GOVERNANCE-PROVENANCE.md](./SECURITY-GOVERNANCE-PROVENANCE.md)
> **Frontend stack:** React (Vite SPA) + `shadcn/ui` (Base UI) + Tailwind v4 (`@theme inline`) + `TanStack Table` + `Lucide` + `uPlot` + lazy `@xterm/xterm`, embedded in Go via `//go:embed` (**0 MB** server RAM, ~110–150 KB gzipped client bundle).

---

## 1. AI Mission-Control UX Architecture

Morgiana synthesizes proven 2025–2026 developer cockpit patterns from **Linear**, **Raycast**, and **Vercel** with emerging **AI agent observability** ergonomics.

### 1.1 Command-First Operating System (`⌘K` / `Ctrl+K`)
- **Global Omnibox:** Search across every machine, container, agent, AI workload, repo, ticket, PR, cost entry, and action via Hub SQLite **FTS5**.
- **Contextual Action Menus:** Selecting any row and pressing `Tab` or `→` morphs the palette directly into scoped actions (`Open Console`, `Restart`, `Fix CI with Agent`, `Pin View`, `Revoke Token`) without reaching for the mouse.
- **Ghosted Keybinding Hints:** Subtle `rounded.xs` keycaps appear directly inside empty states, row hover bars, and modal footers (`⌘K`, `G O`, `G A`, `G J`, `G P`, `G S`, `Esc`) to make power shortcuts effortlessly discoverable.

### 1.2 High-Density Cockpit Layout
- **Collapsible Navigation Rail + 12-Column Fluid Grid:** `56px` icon-only collapsed rail or `240px` labeled rail on desktop (`>= 1024px`), transitioning cleanly to a bottom tab bar on mobile/Android (`<= 768px`).
- **Compact KPI Strip (`48px` Pulse Bar):** Replaces bulky hero stat cards with 4–6 inline `tabular-nums` tiles (`Agents`, `AI / GPUs`, `Jobs`, `Nodes`, `Today $`), each pairing a crisp figure, micro-sparkline or cadence dot, and delta/status indicator.
- **Persisted Density Modes:** Users switch seamlessly between **`Comfortable`** (default desktop), **`Compact`** (power-user log/table density), **`Wall`** (zero-chrome second-monitor ambient view), and **`Mobile Pocket`** (auto-activated on narrow viewports / cellular Android). Preferences persist locally in `localStorage`.

### 1.3 Non-Deterministic Agent Observability UX
Traditional log streams fail for autonomous agents. Morgiana renders agent activity using structured, expandable timelines:
- **Timeline Reasoning Traces:** Separate collapsible steps clearly into **Thought / Plan**, **Tool Call** (tool name, scoped args, duration in `tabular-nums`), and **Output / Cost** (exact tokens + USD bucket).
- **Guardrail & Uncertainty Badges:** Low-confidence flags, policy near-misses, rate-limit pauses, and retries surface with soft amber inline pills (`pill-attention`) that jump directly to the offending step.
- **Deep Progressive Disclosure:** Every card/row defaults to a single scannable headline line. Clicking expands cleanly into tabbed detail views (*Summary · Trace · Raw Payload · Context / Tokens · Lineage Graph*).

### 1.4 Human-in-the-Loop (HITL) Triage Ergonomics
- **Inline `ApprovalCard`s in Stream:** Medium/Tier-2 approvals render directly inside the Console stream and `Needs You` rail—showing **Before/After diff**, **exact `argv` + node + estimated `$`**, optional **inline parameter override**, and **`[Approve]` / `[Deny]`** controls.
- **Full `<dialog>` Only for Tier-3 Destructive Ops:** Reserve blocking confirmation dialogs for irreversible elevated actions (`Kill Host Process`, `Global Lockdown`, `Revoke Node`, `Force Actions`).
- **Immutable Audit Checkpoints:** Once approved or denied, the `ApprovalCard` locks into a read-only checkpoint badge linked to `provenance_log.entry_hash`.

### 1.5 Streaming & Zero-CLS Engineering
- **Deterministic Layout Slots:** Streaming Generative UI zones and async panels allocate explicit CSS grid tracks and `min-height` / `aspect-ratio` bounds before content arrives (`CLS = 0.00`).
- **Geometry-Matched Shimmers:** Initial load placeholders mirror final card/table row heights and column widths exactly.
- **`MessageScroller` Smart Anchoring:** Live agent output auto-follows only when the user is pinned near the bottom. Scrolling up to inspect earlier steps pauses auto-scroll and shows a compact **`↓ New activity below`** pill instead of yanking the viewport.

---

## 2. Declarative Generative UI (`A2UI` + `AG-UI`/SSE + Sandboxed MCP Apps)

Morgiana adopts the **Trusted Component Catalog** architecture (Google's **A2UI** spec transported over **AG-UI** / SSE). Agents and plugins emit compact, streamable JSON descriptors—**never raw HTML/CSS/JS**—which the client renders safely using compiled `shadcn/ui` (Base UI) components mapped 1:1 to [DESIGN.md](../DESIGN.md) tokens.

### 2.1 Trusted Component Catalog (`web/src/lib/a2ui/catalog.ts`)

| Component Type | Backed By | Purpose | Zod Guard / Fallback |
|---|---|---|---|
| `MetricCard` | `Card` + `mono-metric` | Single KPI figure, delta, billing bucket badge (`metered`/`credit`) | Rejects `NaN`/`±Inf`; coerces label length |
| `Sparkline` | Inline SVG / `uPlot` | Compact trend series (CPU, VRAM, burn rate, latency) | Bounded point array (`<= 500`) |
| `QuotaBar` | Segmented Progress | Credit pool or 5-hour rate-limit window with `warn`/`crit` color | Clamps `pct` cleanly to `[0, 100]` |
| `StatusTable` | `TanStack Table` | Sortable, filterable rows with semantic pills & row actions | Column whitelist + max rows pagination |
| `ReasoningTrace` | Accordion Timeline | Collapsible agent Thought → Tool → Output → Cost steps | Secret-scrubbed strings only |
| `DiffViewer` | Monospace Split/Unified | Code/config diff with line badges and copy controls | Size-capped (`<= 256 KB` preview) |
| `ApprovalCard` | Action Card + Checkpoint | Inline HITL review (`argv`, node, `$` est., Approve/Edit/Deny) | Freezes immutably post-decision |
| `LineageGraph` | Inline SVG DAG | Shallow `edges` view (`Ticket → Agent → PR → Cost → Deploy`) | Max depth `5`, max nodes `40` |
| `LogTail` | Virtualized Mono Well | Live or snapshot log tail with severity filter & copy | Secret-scrubbed, ring-buffered |
| `ActionBar` | `Button` Group | Quick ops buttons invoking canonical Tool Registry | Strictly allowlisted tool names + policy check |
| `Form` | Native `<form>` + WebMCP | Parameterized inputs for dispatching jobs/agents/filters | Validated against tool JSON Schema |

> **Fail-safe:** Any unknown component type or Zod schema mismatch renders a compact inline `pill-error` fallback card showing the validation error—never crashing the React tree.

### 2.2 Example A2UI Payload (Tier-2 Plugin or `⌘K` Surface)
```json
{
  "protocol": "a2ui/v1",
  "surface_id": "fleet-overview-01",
  "title": "Compute Fleet & Quotas",
  "layout": { "columns": 12, "gap": "md" },
  "nodes": [
    {
      "id": "m1",
      "type": "MetricCard",
      "span": 4,
      "props": {
        "label": "Active GPUs",
        "value": "2",
        "delta": "1 L4 Spot · 1 RTX 3080",
        "signal": "running"
      }
    },
    {
      "id": "q1",
      "type": "QuotaBar",
      "span": 8,
      "props": {
        "label": "Google Monthly Credit",
        "used": 14.20,
        "limit": 40.00,
        "unit": "USD",
        "bucket": "credit",
        "warnPct": 75,
        "critPct": 90
      }
    },
    {
      "id": "a1",
      "type": "ActionBar",
      "span": 12,
      "props": {
        "actions": [
          { "label": "Submit Fleet Job", "tool": "submit_job", "tier": "ops" },
          { "label": "Refresh Quotas", "tool": "run_target", "args": { "target": "fleet", "action": "quota" }, "tier": "read" }
        ]
      }
    }
  ]
}
```

### 2.3 Three GenUI Entry Points
1. **Ad-Hoc `⌘K` Natural-Language Dashboards:** Query *"Show everything touching `LIN-142`"* → streams an A2UI surface → click **`Pin View`** to persist in SQLite `saved_views`.
2. **Tier-2 Plugin Custom UIs:** Any Python, Bun, Rust, or Go stdio plugin returns optional `"ui": { "protocol": "a2ui/v1", "surface": [...] }` to render rich native Flight Deck cards on **both Web PWA and Android** with zero frontend code.
3. **Console Cards & Optional Sandboxed MCP Apps (`ui://`):** Agents render structured inline cards inside the Console drawer; external MCP servers shipping full **MCP Apps** render strictly inside isolated `<iframe sandbox="allow-scripts">` (no `allow-same-origin`, zero host cookies).

---

## 3. Blender 5.3 Zero-WebGL 3D Asset Pipeline

> **Hard rule:** Zero Three.js / WebGL scenes inside the live dashboard runtime. Idle dashboards must never burn GPU VRAM or battery.

Assets can be authored locally via **Blender 5.3 (`blender-mcp` on RTX 3080)** or remotely via **HeyGen Computer VM**.

### Pipeline A — Isometric Hardware & Node Badges (AVIF / WebP Alpha, `< 15 KB` each)
- **Camera:** Orthographic (`X = 60°`, `Y = 0°`, `Z = 45°`) for razor-consistent isometric alignment across every badge.
- **Geometry & Materials:** Low-poly hard-surface meshes with subtle weighted bevels to catch specular obsidian rim highlights (`#262C3A` / `#38BDF8` accent edge light matching `DESIGN.md`).
- **Render:** `Film > Transparent` checked, Eevee or Cycles at `@2x` (`256×256` RGBA PNG).
- **Compression:** Batch encode via `sharp` / `avifenc` / `cwebp` into **AVIF** primary + **WebP** fallback served with `<picture>` tags.
- **Asset Set (kept `<= 40 KB` total embedded in Go binary):**
  1. Sculptural obsidian **Morgiana Emblem** (also source for PWA / Android adaptive launcher icons)
  2. `node-macos` (Apple Silicon mini/laptop silhouette)
  3. `node-windows` (GPU workstation tower)
  4. `node-linux` (compact rack/ARM node)
  5. `node-cloud-gpu` (cluster module)
  6. `node-android` (handheld pocket device)

### Pipeline B — Technical Wireframe & Schematic Icons (Freestyle SVG, `< 3 KB` each)
- **Workflow:** Orthographic Blender camera → enable **Freestyle** on View Layer (silhouette + crease edges) → export via **Freestyle SVG Exporter** (hidden-line occlusion) → strip metadata and simplify paths with **`svgo`**.
- **Usage:** Inline SVGs inheriting CSS `currentColor` so empty states, topology diagrams, and docs automatically adapt across **Obsidian Dark** and **Alabaster Light**.

### Pipeline C — Multi-Pass 3D Renders for Launch & Docs Video
- Export transparent RGBA PNG sequences or VP9 alpha WebM loops from Blender's Compositor (depth of field, obsidian rim sweeps, exploded hardware/architecture layers) for direct layering inside **HyperFrames** (zero bytes added to the Go binary).

---

## 4. HyperFrames Motion Graphics & Launch Video Pipeline

**HyperFrames** (local `hyperframes.cmd` + `~/.hyperframes-studio` or remote **HeyGen Computer VM**) uses HTML/CSS/GSAP as the deterministic video source of truth—creating a zero-drift bridge between Morgiana's real UI and its open-source launch media.

### 4.1 Hard Rules for Morgiana Compositions
1. **Visual Identity Gate (`DESIGN.md`):** Root [DESIGN.md](../DESIGN.md) is the mandatory single source of truth—exact `#0B0D11` / `#12151C` / `#38BDF8` / `#34D399` / `#FBBF24` / `#F87171` palette, `Geist` + `JetBrains Mono` (`tabular-nums`), and anti-patterns.
2. **Hero Frame First:** Build each scene's static HTML/CSS hero layout inside `.scene-content` (`width: 100%; height: 100%; display: flex`) before adding motion.
3. **Deterministic GSAP Timelines:**
   - Start paused (`gsap.timeline({ paused: true })`) and register synchronously on `window.__timelines["<id>"]`.
   - Zero `repeat: -1` (always compute finite repeats), zero `Math.random()`, zero `Date.now()`, zero `async` timeline setup.
   - Animate `autoAlpha` (never `display`/`visibility`).
4. **Transitions & Audio:** Always transition between scenes (CSS primitives *or* shader transitions—never mix both in one composition). Use separate muted `<video>` + standalone `<audio>` mixed to **`-14 LUFS`**.
5. **Blender Compositing:** Drop Pipeline C transparent WebM/PNG passes beneath crisp HTML/CSS UI captures and kinetic typography callouts.

### 4.2 Mandatory QA Gate Before Delivery
```bash
npx hyperframes lint --strict
npx hyperframes validate            # WCAG contrast check at 5 timestamps
npx hyperframes inspect             # Overflow, off-frame, and occlusion audit
node skills/hyperframes/scripts/animation-map.mjs <dir> --out <dir>/.hyperframes/anim-map
npx hyperframes render --quality high --fps 60 --output final.mp4
ffprobe -v error -show_entries format=duration -of default=nw=1:nk=1 final.mp4
```

### 4.3 Planned Launch Deliverables (0 Bytes Added to Go Binary)
- **30s GitHub README Hero Showcase:** Real Flight Deck UI captures + kinetic typography + Blender obsidian emblem reveal.
- **4 Feature Micro-Loops (`6–10s`, seamless MP4/WebM):** PR Radar `[Fix CI with Agent]`, Cost Ledger (`metered` vs. `credit`), Android Lock-Screen Biometric `[Approve]`, and `morgiana join` Auto-Discovery.
- **60s 3D Architecture Explainer:** Blender exploded hardware/cloud nodes composited with HyperFrames callouts explaining Go Hub + Outbound WS + MCP/WebMCP/CLI + Provenance Hash Chain.

---

## 5. Automated Visual & Accessibility Verification Matrix

| Gate | Tool (Installed on `lothlorien`) | Pass Criteria |
|---|---|---|
| **Design Token Spec** | `design.md lint DESIGN.md` | Exit `0`, **0 errors, 0 warnings** (WCAG contrast verified) |
| **Responsive Layout** | `playwright-cli` (`1440×900`, `1280×800`, `390×844`) | Zero horizontal overflow, zero console/network errors |
| **Accessibility** | `axe` + `pa11y` | Zero WCAG 2.2 AA violations; full keyboard navigation (`Tab`, `Esc`, `⌘K`) |
| **Performance & Best Practices** | `lhci` (Lighthouse CI) | `>= 95` Perf / A11y / Best Practices, `CLS = 0.00` |
| **Visual Regression** | `backstop` | Pixel diffs clean across **Obsidian Dark** and **Alabaster Light** |
| **Video / Motion Assets** | `hyperframes lint/validate/inspect` + `ffprobe` | Zero contrast, overflow, collision, or duration mismatches |
