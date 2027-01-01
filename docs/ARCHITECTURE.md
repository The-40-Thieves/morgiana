# Morgiana v1 — System Architecture

> **Status:** Authoritative v1 Specification (`docs/v1-specs`)
> **Supersedes:** MORGIANA v0 Bun/Hono/HTMX single-file spike (`src/index.ts`)

---

## 1. Vision & Design Principles

**Morgiana** is an open-source, single-binary, OS-agnostic **AI & Infrastructure Mission Control** that unifies:
- **What your AI agents are doing** (Claude Code, Codex, Antigravity, Hermes, OpenCode, Jules, Cursor, etc.)
- **What your AI workloads are doing** (ComfyUI, Ollama/vLLM/llama.cpp, cloud GPU fleets, LLM gateways, batch/render jobs)
- **Where tickets, projects, and PRs stand** (Linear, Jira, GitHub Issues, local worktrees, CI, deploys)
- **How your machines, apps, and cloud compute behave** across **Linux, macOS, and Windows**
- **Accurate token & cloud compute cost accounting** (separating metered `$`, credits/quotas, and API-equivalent value)
- **Safe 2-way interaction, governance, and tamper-evident provenance** for both humans (Web PWA + native Android) and AI agents (MCP, WebMCP, CLI)

### Non-Negotiable Constraints

| Principle | Target |
|---|---|
| **Ultra-lightweight footprint** | **~12–15 MB** static Go binary (`CGO_ENABLED=0`) · **15–25 MB RAM** idle Hub · **10–18 MB RAM** idle Agent |
| **Zero external dependencies** | Embedded `modernc.org/sqlite` (WAL) + embedded React (Vite SPA) + `shadcn/ui` (Base UI) UI (`//go:embed`). Zero Docker, Postgres, Redis, Node, or Python required to run |
| **True cross-platform parity** | 6 prebuilt binaries via GoReleaser: `linux`, `darwin`, `windows` × `amd64`, `arm64` |
| **Plug-and-play agnostic** | 6 swappable provider slots + 3 extension tiers (YAML → stdio plugins → Go providers). Disabled adapters cost 0 RAM / 0 CPU |
| **Single source of truth** | One `state.db` on the Hub serves every desktop browser, PWA, Android device, and AI agent in real time |
| **Open-Core & Cloud ready** | Day-1 `Store` interface + `workspace_id` + pluggable `Auth` `Principal` + client-enforced `targets.yaml` |

---

## 2. System Topology

```mermaid
flowchart TB
    subgraph Binary["Single Go 1.27 Binary (morgiana)"]
        Hub["morgiana hub (or standalone)\nnet/http · SQLite WAL · SSE · WS · MCP"]
        AgentBin["morgiana agent (OS User Daemon)\nLinux · macOS · Windows · PTY/ConPTY · ACP"]
        CLIBin["morgiana cli / mcp (stdio)\n--json · --jsonl · exit codes"]
    end

    subgraph Nodes["Managed Machines (Outbound WS Only)"]
        N1["Linux Host (e.g. cave)\nsystemd --user + linger"]
        N2["Windows PC (e.g. lothlorien)\nLogon Task + ConPTY + GPU"]
        N3["macOS (Apple Silicon / Intel)\nLaunchAgent + PTY + ioreg"]
    end

    subgraph External["Opt-In External & Cloud Sources"]
        E1["Workflows: Windmill · n8n · Timers"]
        E2["VCS & PM: GitHub · Linear · Jira · Plane"]
        E3["Cloud & Gateways: GCP · Modal · OCI · LiteLLM · Bifrost"]
        E4["Push & Scanners: ntfy · Discord · Trivy · OSV"]
    end

    subgraph Clients["Shared UI & Agentic Surfaces"]
        PWA["Web App / Installable PWA\nReact + shadcn/ui + Tailwind v4 (//go:embed)"]
        WMCP["WebMCP (Browser Agents)\ndocument.modelContext + Forms"]
        AND["Native Android App\nCapacitor / Tauri v2 + Biometrics"]
        MCP["MCP Clients (HTTP /mcp & stdio)\nClaude · Codex · Agy · Hermes"]
    end

    N1 & N2 & N3 <-- "WSS /ws/node\n(Ed25519 + targets.yaml)" --> Hub
    E1 & E2 & E3 & E4 -- "Timeout-Bounded Pollers\n& Webhook/OTLP Ingest" --> Hub
    Hub <-- "HTTPS + SSE /events\n+ WS /ws/exec" --> PWA & AND
    PWA --- WMCP
    MCP & CLIBin <-- "Scoped Bearer Token\n(Policy + Provenance)" --> Hub
```

### Runtime Modes (Same Binary)

| Command | Behavior | Primary Use |
|---|---|---|
| `morgiana` | Standalone: starts **Hub + Local Agent** in one process on `127.0.0.1:8132` | Solo laptop / instant 10-second onboarding |
| `morgiana hub` | Server mode: runs API, pollers, MCP, SSE, WS broker, and embedded UI | Always-on box (`cave`, Mac Mini, Pi, VPS, Cloud) |
| `morgiana agent` | Node daemon: zero inbound ports, outbound WS to Hub, local collectors & executor | Every additional Linux, macOS, or Windows machine |
| `morgiana init` | Auto-scans machine and generates `morgiana.yaml` + `targets.yaml` | First-time config without hand-writing YAML |
| `morgiana join <url>` | Pairs node using one-time token, generates Ed25519 keypair, stores creds in OS Keyring | Adding a new machine in one command |
| `morgiana service install` | Installs user-session daemon (`systemd --user`, `launchd`, Windows Task) | Persistent boot/logon lifecycle |
| `morgiana mcp` | Runs official Go MCP SDK over `stdio`, bridging cleanly to the Hub | Local MCP clients preferring stdio |

---

## 3. Repository Layout & Packaging

```text
morgiana/
├── cmd/morgiana/                 # Entrypoint: hub | agent | init | join | service | token | audit | mcp | cli
├── internal/
│   ├── core/                     # Domain structs (Node, AgentRun, AIWorkload, Job, Project, Ticket, PR, Cost, etc.)
│   ├── store/                    # Store interface + sqlite/ (WAL + FTS5 + migrations) + future postgres/
│   ├── auth/                     # Principal interface: none (localhost) | header | tsnet | token | oidc (future)
│   ├── policy/                   # Embedded policy.yaml evaluator (ALLOW | DENY | REQUIRE_APPROVAL) + circuit breakers
│   ├── provenance/               # Append-only SHA-256 hash chain, Ed25519 signing, secret redactor, Entire reader
│   ├── tools/                    # Canonical Tool Registry -> projects to REST, CLI, MCP, and WebMCP schema
│   ├── ws/                       # WebSocket broker (/ws/node agent multiplexer + /ws/exec browser streaming)
│   ├── sse/                      # Real-time event bus (/events) with per-client filters & Pocket cadence throttling
│   ├── mcp/                      # github.com/modelcontextprotocol/go-sdk (Streamable HTTP /mcp + stdio bridge)
│   ├── agent/                    # Cross-platform daemon: collectors, GPU, fsnotify, discovery, PTY/ConPTY, ACP, service
│   ├── providers/                # Opt-in Tier-3 built-in adapters:
│   │   ├── agents/               #   claude, codex, antigravity, hermes, opencode, jules, acp, hooks
│   │   ├── compute/              #   docker/podman/orbstack, prometheus, beszel, gcp, oci, modal, railway, neon
│   │   ├── workflows/            #   windmill, n8n, systemd_timers, launchd, task_scheduler
│   │   ├── vcs/                  #   git_local, github, linear, jira, plane, local_kanban
│   │   ├── gateways/             #   litellm, bifrost, openrouter, ollama, vllm, comfyui, otlp
│   │   ├── security/             #   trivy, osv, trufflehog, falco, fail2ban, codeql
│   │   ├── notify/               #   ntfy, discord, telegram, slack, gotify, webhook
│   │   └── generic/              #   http_json_poller, promql_poller, event_ingest
│   ├── plugin/                   # Tier-2 language-agnostic JSON-over-stdio external plugin host
│   ├── location/                 # pure-Go mDNS (_morgiana._tcp), network/RTT classifier, smart router, presence engine
│   ├── cost/                     # Token pricing catalog sync (LiteLLM/models.dev), dedup engine, budget guardrails
│   └── web/                      # //go:embed static handler for compiled React/shadcn PWA + /manifest.webmanifest
├── web/                          # React (Vite SPA) + shadcn/ui (Base UI) + Tailwind v4 + A2UI + lazy xterm.js + WebMCP
├── mobile/android/               # Thin Capacitor / Tauri v2 Android wrapper over web/dist
├── examples/
│   ├── macbook-solo/             # Single-machine macOS (OrbStack + Claude/Codex + GitHub)
│   ├── homelab-tailscale/        # Multi-node Linux + Windows + macOS over Tailscale
│   └── windmill-fleet/           # Reference cave + lothlorien config + Windmill f/fleet plugin
├── docs/                         # DESIGN.md + architecture, protocols, security, roadmap
├── .goreleaser.yaml              # 6-platform static builds + cosign + syft SBOM + Homebrew + Scoop + Docker
└── DESIGN.md                     # Google DESIGN.md visual identity & token spec
```

### Licensing Strategy (Open-Core Ready)
- **MIT / Apache-2.0:** `internal/agent`, `internal/plugin`, wire/plugin protocol specs, CLI/MCP client helpers (maximizes developer trust and community plugin adoption).
- **AGPL-3.0 (or MIT Core + commercial `ee/`):** Hub control plane (`internal/store/postgres`, SSO/SAML, team RBAC, multi-person approvals, billing/entitlements). Self-hosting remains 100% free.

---

## 4. Storage & Work Graph Schema (`internal/store`)

No external graph DB (e.g., Neo4j) or RDBMS is required. A single **`modernc.org/sqlite`** file in **WAL mode** handles relational queries, shallow graph traversals (`edges` + `WITH RECURSIVE`), full-text search (**FTS5**), and time-series rollups in **<1 ms** per query.

### Store Interface Contract
```go
type Store interface {
    // Every method takes ctx carrying Principal{WorkspaceID}
    UpsertNode(ctx context.Context, n core.Node) error
    UpsertAgentRun(ctx context.Context, a core.AgentRun) error
    RecordCost(ctx context.Context, e core.CostEntry) (inserted bool, err error) // dedup_key idempotency
    AddEdge(ctx context.Context, e core.Edge) error
    TraceLineage(ctx context.Context, kind, id string, maxDepth int) ([]core.Edge, error)
    Search(ctx context.Context, query string, limit int) ([]core.SearchHit, error)
    AppendProvenance(ctx context.Context, ev core.ProvenanceEvent) (core.ProvenanceEntry, error)
    VerifyProvenanceChain(ctx context.Context) (ok bool, brokenAt int64, err error)
    // ... remaining typed CRUD & rollup methods
}
```
> **Multi-tenant ready:** Every core table carries `workspace_id TEXT NOT NULL DEFAULT 'default'`. Self-hosted uses `'default'`; Morgiana Cloud swaps in a Postgres/Neon implementation enforcing Row-Level Security (RLS) on `workspace_id`.

### Recommended SQLite Pragmas
```sql
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;
```

### Core DDL (`state.db`)

```sql
CREATE TABLE nodes (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,          -- stable Ed25519-paired machine_id UUID
  name           TEXT NOT NULL,
  os             TEXT NOT NULL,          -- linux | darwin | windows
  arch           TEXT NOT NULL,          -- arm64 | amd64
  region         TEXT,                   -- local | tailnet | us-east1 | ...
  transport      TEXT,                   -- lan | tailnet | relay | cloud
  rtt_ms         INTEGER,
  status         TEXT NOT NULL,          -- online | stale | offline
  cpu_pct        REAL,
  ram_used_mb    INTEGER,
  ram_total_mb   INTEGER,
  gpu_json       TEXT,                   -- array of {name, vram_used_mb, vram_total_mb, util_pct, temp_c}
  disks_json     TEXT,                   -- array of {mount, used_gb, total_gb, pct}
  containers_json TEXT,                  -- docker / podman / orbstack rollup
  manifest_hash  TEXT,
  last_seen_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE agents (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  provider       TEXT NOT NULL,          -- claude | codex | antigravity | hermes | opencode | jules | ...
  node_id        TEXT,                   -- NULL for cloud-only agents
  workspace_path TEXT,
  project_id     TEXT,
  session_ref    TEXT,
  parent_id      TEXT,                   -- non-null for subagents
  status         TEXT NOT NULL,          -- running | waiting_approval | blocked | idle | done | failed
  current_step   TEXT,
  current_tool   TEXT,
  checkpoint_sha TEXT,                   -- Entire checkpoint link if present
  started_at     INTEGER,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE ai_workloads (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  kind           TEXT NOT NULL,          -- inference | generation | gateway | batch | render
  provider       TEXT NOT NULL,          -- comfyui | ollama | vllm | litellm | bifrost | heygen | ...
  node_id        TEXT,
  model          TEXT,
  queue_depth    INTEGER DEFAULT 0,
  status         TEXT NOT NULL,          -- active | idle | degraded | offline
  hourly_usd     REAL DEFAULT 0,
  meta_json      TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE jobs (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  kind           TEXT NOT NULL,          -- fleet | windmill | n8n | timer | exec | process
  provider       TEXT NOT NULL,
  node_id        TEXT,
  title          TEXT NOT NULL,
  status         TEXT NOT NULL,          -- queued | running | succeeded | failed | cancelled | scheduled
  pid            INTEGER,
  cost_usd       REAL DEFAULT 0,
  started_at     INTEGER,
  ended_at       INTEGER,
  next_run_at    INTEGER,
  log_ref        TEXT,
  meta_json      TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE projects (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,          -- canonical slug (e.g. The-40-Thieves/morgiana)
  name           TEXT NOT NULL,
  stage          TEXT NOT NULL,          -- active | shipping | blocked | paused | archived
  default_branch TEXT,
  worktrees_json TEXT,                   -- per-node checkouts: {node_id, path, branch, dirty, ahead, behind}
  ci_status      TEXT,                   -- passing | failing | pending | unknown
  deploy_json    TEXT,                   -- linked Coolify / Railway / Vercel / Cloud Run status
  profile_tags   TEXT,                   -- JSON array e.g. ["home","oss"] or ["work"]
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE tickets (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,          -- provider:key e.g. linear:LIN-142
  provider       TEXT NOT NULL,          -- linear | jira | github | plane | kanban
  external_key   TEXT NOT NULL,
  project_id     TEXT,
  title          TEXT NOT NULL,
  status         TEXT NOT NULL,          -- backlog | up_next | in_progress | in_review | blocked | done
  priority       INTEGER,
  cycle          TEXT,
  url            TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE pull_requests (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,          -- github:owner/repo#num
  project_id     TEXT NOT NULL,
  number         INTEGER NOT NULL,
  title          TEXT NOT NULL,
  branch         TEXT,
  author         TEXT,
  bucket         TEXT NOT NULL,          -- ready | failing | review | conflict | draft
  ci_status      TEXT,
  review_status  TEXT,
  diff_stats     TEXT,                   -- "+120 -34"
  review_summary TEXT,                   -- optional nightly-pr-review / CodeRabbit digest
  url            TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE cloud_resources (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  provider       TEXT NOT NULL,          -- gcp | oci | modal | beam | kaggle | colab | railway | neon | ...
  region         TEXT,
  kind           TEXT NOT NULL,          -- vm | spot_gpu | serverless | db | bucket | app
  spec           TEXT,                   -- e.g. "1x L4 24GB" or "4 OCPU ARM"
  state          TEXT NOT NULL,          -- running | idle | stopped | terminated
  hourly_usd     REAL DEFAULT 0,
  mtd_usd        REAL DEFAULT 0,
  credit_pool    TEXT,                   -- e.g. "gcp-ultra-40"
  node_id        TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE cost_ledger (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  workspace_id    TEXT NOT NULL DEFAULT 'default',
  ts              INTEGER NOT NULL,
  dedup_key       TEXT NOT NULL,         -- request_id / span_id prevents gateway double-counting
  category        TEXT NOT NULL,         -- token | compute | storage | other
  provider        TEXT NOT NULL,
  model_or_sku    TEXT,
  in_tok          INTEGER DEFAULT 0,
  out_tok         INTEGER DEFAULT 0,
  reasoning_tok   INTEGER DEFAULT 0,
  cache_read_tok  INTEGER DEFAULT 0,
  cache_write_tok INTEGER DEFAULT 0,
  cache_ttl       TEXT,                  -- 5m | 1h | NULL
  billing_bucket  TEXT NOT NULL,         -- metered | credit | api_equiv
  amount_usd      REAL NOT NULL DEFAULT 0,
  quota_units     REAL DEFAULT 0,
  node_id         TEXT,
  project_id      TEXT,
  ticket_id       TEXT,
  agent_run_id    TEXT,
  UNIQUE (workspace_id, dedup_key)
);

CREATE TABLE attention_items (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  severity       TEXT NOT NULL,          -- info | warn | critical
  kind           TEXT NOT NULL,          -- approval | discovery | ci_fail | job_fail | disk | budget | security
  source_kind    TEXT,
  source_id      TEXT,
  summary        TEXT NOT NULL,
  actions_json   TEXT,                   -- quick actions allowed on card & push notif
  created_at     INTEGER NOT NULL,
  acked_at       INTEGER,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE approvals (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  actor_id       TEXT NOT NULL,
  surface        TEXT NOT NULL,          -- ui | mcp-http | mcp-stdio | webmcp | cli
  target_node    TEXT NOT NULL,
  target_name    TEXT NOT NULL,
  action         TEXT NOT NULL,
  argv_json      TEXT NOT NULL,
  cwd            TEXT,
  policy_rule    TEXT,
  estimated_usd  REAL DEFAULT 0,
  status         TEXT NOT NULL,          -- pending | approved | denied | expired
  decided_by     TEXT,
  approval_sig   TEXT,                   -- Ed25519 signature over canonical request payload
  expires_at     INTEGER NOT NULL,
  created_at     INTEGER NOT NULL,
  decided_at     INTEGER,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE provenance_log (
  seq            INTEGER PRIMARY KEY AUTOINCREMENT,
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  ts             INTEGER NOT NULL,
  actor_kind     TEXT NOT NULL,          -- human | agent | system
  actor_id       TEXT NOT NULL,
  surface        TEXT NOT NULL,          -- ui | webmcp | mcp-http | mcp-stdio | cli | agent
  action         TEXT NOT NULL,
  resource_kind  TEXT,
  resource_id    TEXT,
  policy_result  TEXT,                   -- ALLOW | DENY | REQUIRE_APPROVAL
  approval_id    TEXT,
  payload_json   TEXT NOT NULL,          -- secret-scrubbed canonical JSON
  prev_hash      TEXT NOT NULL,
  entry_hash     TEXT NOT NULL,          -- SHA256(prev_hash || payload_json || ts || ...)
  hub_sig        TEXT NOT NULL           -- Hub Ed25519 signature
);

CREATE TABLE edges (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  from_kind      TEXT NOT NULL,          -- ticket | project | agent | workload | job | pr | commit | node | approval
  from_id        TEXT NOT NULL,
  relation       TEXT NOT NULL,          -- implements | spawned | runs_on | fixes | reviewed_by | billed_to | approved_by
  to_kind        TEXT NOT NULL,
  to_id          TEXT NOT NULL,
  created_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, from_kind, from_id, relation, to_kind, to_id)
);
CREATE INDEX idx_edges_reverse ON edges (workspace_id, to_kind, to_id, relation);

CREATE TABLE presence_state (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  user_id        TEXT NOT NULL,
  profile        TEXT NOT NULL,          -- home | work | traveling | focus
  source         TEXT NOT NULL,          -- manual | ssid | desktop | geofence
  timezone       TEXT NOT NULL,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, user_id)
);

CREATE TABLE api_tokens (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  name           TEXT NOT NULL,
  token_sha256   TEXT NOT NULL UNIQUE,
  principal_kind TEXT NOT NULL,          -- human | agent | node
  scopes_json    TEXT NOT NULL,          -- ["read:*","ops:tests"]
  nodes_json     TEXT,                   -- ["cave","lothlorien"] or null for all
  repos_json     TEXT,
  max_usd        REAL,
  expires_at     INTEGER,
  revoked_at     INTEGER,
  created_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE saved_views (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  name           TEXT NOT NULL,
  a2ui_json      TEXT NOT NULL,          -- validated declarative A2UI v1 surface definition
  profile_tags   TEXT,                   -- JSON array e.g. ["home","work"]
  created_at     INTEGER NOT NULL,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE VIRTUAL TABLE search_fts USING fts5(
  workspace_id UNINDEXED,
  kind UNINDEXED,
  entity_id UNINDEXED,
  title,
  body
);
```

### Example: Recursive Lineage Query (Ticket → Agents → PR → Cost)
```sql
WITH RECURSIVE lineage(kind, id, depth) AS (
  SELECT 'ticket', 'linear:LIN-142', 0
  UNION ALL
  SELECT e.to_kind, e.to_id, l.depth + 1
  FROM edges e
  JOIN lineage l ON e.from_kind = l.kind AND e.from_id = l.id
  WHERE e.workspace_id = 'default' AND l.depth < 5
)
SELECT DISTINCT kind, id, depth FROM lineage ORDER BY depth;
```

### Retention & Steady-State Size
- **Raw 10s node vitals / sparkline buckets:** 24 hours in memory ring buffer + compact SQLite snapshots (pruned hourly).
- **Hourly rollups:** 30 days.
- **Daily `cost_ledger` summaries & `provenance_log`:** Perpetual (exportable to signed JSONL / object storage).
- **Typical DB size:** ~10–50 MB on disk.

---

## 5. Accurate Token & Cloud Compute Cost Ledger

Naive `total_tokens × price` estimates drift by 3×–10×. Morgiana enforces strict accounting:

1. **Full Token Breakdown:** Tracks `in_tok`, `out_tok`, `reasoning_tok`, `cache_read_tok` (~90% discount), `cache_write_tok` (with `5m` vs. `1h` TTL multipliers), and long-context pricing tier jumps (e.g., >200k input tokens).
2. **Three Strictly Separate Buckets:**
   - **`metered`:** Real out-of-pocket pay-as-you-go `$` hitting a card.
   - **`credit`:** Included monthly credits & rolling quota units (e.g., `$40/mo GCP credit`, `$30 Modal`, `45h Freestyle`, `Colab units`, `5-hour subscription window %`).
   - **`api_equiv`:** Optional toggle showing what subscription usage would cost at raw API rates.
3. **Deduplication:** `UNIQUE(workspace_id, dedup_key)` keyed by `request_id` / `span_id` ensures a call flowing through **Claude Code/Hermes → LiteLLM/Bifrost/OpenRouter** is recorded **once**, preferring the gateway's authoritative billable record when both arrive.
4. **Pricing Catalog:** Syncs daily from LiteLLM / `models.dev` pricing JSON (cached locally in SQLite), overridable per model in `morgiana.yaml` (local Ollama/vLLM/ComfyUI default to `$0.00` token cost while tracking electricity/GPU time separately if configured).
5. **Budget Guardrails:** Declarative thresholds (`warn: 75%`, `critical: 90%`) trigger amber/red `Needs You` items, `ntfy`/Android alerts, and optional automated scale-to-zero / idle-GPU stop actions.

---

## 6. 5-Dimensional Location Awareness (Privacy-First & Opt-In)

1. **Compute Topology & Cloud Region:** Every node, container, repo, and cloud job records its host/region and live RTT. Smart routing defaults heavy GPU tasks to a live local GPU (e.g., `lothlorien` RTX 3080) and falls back to `cave` or cloud GPU fleet when asleep.
2. **Device & Network Adaptation:** Auto-detects `localhost` / `LAN` / `tailnet` / `relay` / `cellular`. At-desk viewing suppresses duplicate phone pushes; cellular Android automatically shifts to **Pocket Triage Mode** (lightweight SSE, paused log tails until tapped).
3. **Zero-Config LAN Discovery:** Pure-Go **mDNS / DNS-SD** broadcasts `_morgiana._tcp` so new laptops/phones on any local Wi-Fi immediately discover local Hubs, sibling agents, and local services (Ollama, ComfyUI, dev servers).
4. **Context-Aware Deep Links:** Clicking a repo or note opens `vscode://` or `obsidian://` directly when viewing on the host that owns it, and opens the embedded remote drawer / `xterm.js` otherwise.
5. **Opt-In Presence Profiles (`Home` · `Work` · `Traveling` · `Focus`):** Triggered manually, by desktop activity, by Wi-Fi SSID (no GPS required), or by optional Android geofence. Stored 100% locally in `presence_state`. Controls notification escalation, default project/ticket focus filter, and local vs. server timezone display.

---

## 7. Shared Web PWA, Native Android App & Generative UI

One **React (Vite SPA) + `shadcn/ui` (Base UI) + Tailwind v4** build (`web/dist`, ~110–150 KB gzipped, **0 MB** server RAM) powers all visual surfaces—pairing `TanStack Table`, `Lucide` icons, inline SVG / `uPlot` sparklines, lazy `@xterm/xterm`, and direct access to `21st.dev` / AI Elements registries:

- **Desktop / Mobile Web App:** Served straight from Go (`//go:embed`) with gzip/brotli + immutable asset hashes.
- **Installable PWA:** Ships `manifest.webmanifest` and a minimal offline-first Service Worker caching the app shell + last-synced snapshot (labeled `Offline · last synced 4m ago`). Works over Let's Encrypt HTTPS via **Tailscale Serve / `tsnet`**, **Cloudflare Tunnel**, or **Caddy**.
- **Native Android App (`mobile/android/` via Capacitor or Tauri v2 Mobile):**
  - Wraps `web/dist` with zero duplicated screens.
  - Adds **Android Keystore biometric signing** for Tier-3 elevated approvals.
  - Supports **UnifiedPush / `ntfy` / FCM** push notifications with native **lock-screen `[Approve]` / `[Deny]` / `[Stop]` actions**.
  - Provides a **Home Screen Widget** (`Active Agents` + `Needs You` count + `Today $`).
  - Supports **multi-Hub QR pairing** (connect to a self-hosted Hub *or* Morgiana Cloud seamlessly).
- **Declarative Generative UI (`A2UI` + `AG-UI`/SSE + Sandboxed MCP Apps):**
  - Exposes Morgiana's compiled `shadcn/ui` primitives as a strict Zod-validated **A2UI Component Catalog** (`MetricCard`, `Sparkline`, `QuotaBar`, `StatusTable`, `ReasoningTrace`, `DiffViewer`, `ApprovalCard`, `LineageGraph`, `LogTail`, `ActionBar`, `Form`) transported over `AG-UI` / SSE.
  - Powers three workflows: (1) ad-hoc `⌘K` natural-language dashboards pinnable into `saved_views`, (2) rich zero-frontend-code UIs emitted by Tier-2 stdio plugins, and (3) interactive inline cards inside the Agent Console drawer.
  - External **MCP Apps** (`ui://`) render inside strictly isolated iframes (`sandbox="allow-scripts"`, no `allow-same-origin`, zero host cookies). See [UI-UX-AND-ASSET-PIPELINE.md](./UI-UX-AND-ASSET-PIPELINE.md).

---

## 8. Open-Core & Commercialization Readiness

No billing or SaaS complexity is built in M1, but **4 clean Day-1 seams** prevent any future rewrite:

1. **`internal/store.Store` + `workspace_id`:** Drop-in swap from SQLite (self-hosted) to Postgres/Neon with RLS (Cloud).
2. **`internal/auth.Principal`:** Unified identity struct `{ UserID, WorkspaceID, Role, Scopes, Plan }` across `localhost`, `header`, `tsnet`, `token`, and future OIDC/Passkey + Stripe entitlements.
3. **Client-Enforced `targets.yaml` + Signed Tier-3 Approvals:** Cloud relay can *never* bypass a user machine's local allowlist.
4. **Tier Boundaries:**
   - **Community (Free, Self-Hosted):** Full Go binary, PWA, Android BYO-Hub pairing, all 3 extension tiers, MCP/WebMCP/CLI, BYO Tailscale/Caddy/`ntfy`.
   - **Morgiana Cloud Solo (`$9–$15/mo`):** Zero-server hosted Hub, instant multi-device encrypted sync, managed push approvals, 1-year cost history, automated backups.
   - **Pro / Team (`$19–$39/seat/mo`):** Multi-user workspaces, RBAC, SSO/OIDC/SAML, multi-person Tier-3 approvals, org-wide cost attribution, compliance exports.
