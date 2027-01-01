# Morgiana v1 — Agent, Config, Wire & Tool Protocols

> **Companion to:** [ARCHITECTURE.md](./ARCHITECTURE.md) and [SECURITY-GOVERNANCE-PROVENANCE.md](./SECURITY-GOVERNANCE-PROVENANCE.md)

---

## 1. `morgiana agent` Internal Architecture

The node daemon is compiled into the **same static Go binary** (`morgiana agent`) using `//go:build` tags for clean, CGo-free OS isolation across Linux, macOS, and Windows.

```text
internal/agent/
├── agent.go               # Main lifecycle: identity load, collectors, reconnect loop, graceful stop
├── identity.go            # Stable machine_id UUID, Ed25519 keypair, OS Keyring credential storage
├── transport.go           # Outbound WSS (coder/websocket), exp. backoff, bounded 5 MB offline buffer
├── collector_sys.go       # gopsutil: CPU, RAM, disks, network/Wi-Fi SSID, watched heavy processes
├── collector_gpu_nvidia.go # //go:build linux || windows — nvidia-smi auto-detected
├── collector_gpu_darwin.go # //go:build darwin — Apple Silicon unified memory & GPU via ioreg/sysctl
├── collector_gpu_rocm.go  # //go:build linux — rocm-smi fallback
├── collector_dev.go       # Docker/Podman/OrbStack event stream, fsnotify repos/worktrees, AI session readers
├── discovery.go           # signatures.yaml fingerprint sweep, manifest_hash, MachineDiff, pure-Go mDNS
├── executor.go            # Local targets.yaml allowlist, argv-only exec, cwd containment, redactor, sig check
├── pty_unix.go            # //go:build linux || darwin — native Unix PTY (creack/pty)
├── pty_windows.go         # //go:build windows — native Windows ConPTY
├── acp_bridge.go          # JSON-RPC stdio bridge for ACP agents (hermes-acp, claude/codex ACP)
├── service_linux.go       # systemd --user unit + linger helper
├── service_darwin.go      # LaunchAgent plist (~/Library/LaunchAgents/io.morgiana.agent.plist)
└── service_windows.go     # Hidden User Logon Scheduled Task (+ optional Session-0 Windows Service)
```

### Runtime Guarantees
- **Zero inbound ports** on managed machines (outbound TLS WebSocket only).
- **Idle budget:** 10–18 MB RAM, `< 0.2%` CPU.
- **Resilience:** Offline events/cost logs spool into `buffer.jsonl` (FIFO ring buffer capped at **5 MB**) and flush idempotently (`dedup_key`) on reconnect.

---

## 2. Cross-Platform User-Session Service Model

Morgiana monitors *user-owned* AI sessions (`~/.claude`, `~/.codex`, `~/.gemini`, `~/.hermes`), desktop apps (ComfyUI, Obsidian, Blender), OS Keychain credentials, and interactive GPUs. Therefore, `morgiana service install` runs in the **user session** by default (not root / Session 0):

| OS | Default Mode | Headless Server Option |
|---|---|---|
| **Linux** | `systemd --user` (`~/.config/systemd/user/morgiana-agent.service`) + `loginctl enable-linger` | System unit (`--system`) |
| **macOS** | `LaunchAgent` (`~/Library/LaunchAgents/io.morgiana.agent.plist`) via `launchctl` | `LaunchDaemon` (`--system`) |
| **Windows** | Hidden **User Logon Scheduled Task** (zero console window, auto-restart on crash) | Windows Service (`--system`, for headless boxes) |

### Two-Command Onboarding
```bash
morgiana join https://morgiana.your-tailnet.ts.net --token <one-time-pairing-token>
morgiana service install
```

Config directory locations:
- Linux / macOS: `~/.config/morgiana/`
- Windows: `%APPDATA%\morgiana\`

Local agent files (only 4): `identity.json` (UUID + Ed25519 public key; private key & node token stored in OS Keyring), `agent.yaml`, `targets.yaml`, and `buffer.jsonl`.

---

## 3. Configuration Schemas (Annotated YAML)

### 3.1 `morgiana.yaml` (Hub)
```yaml
server:
  listen: "127.0.0.1:8132"
  public_url: "https://morgiana.your-tailnet.ts.net"
  db_path: "/data/morgiana/state.db"   # or secret://env/DATABASE_URL for Postgres

auth:
  mode: "header"                       # none | header | tsnet | token
  header_user: "Tailscale-User-Login"
  allowed_users: ["user@example.com"]
  # tsnet: { hostname: "morgiana", auth_key: "secret://infisical/TS_AUTHKEY" }

discovery:
  mdns: true
  tailscale_peers: true
  gone_grace_period: "24h"

cost:
  pricing_sync: true                   # daily LiteLLM / models.dev catalog sync
  overrides:
    "ollama/*": { input_per_1m: 0, output_per_1m: 0 }
  budgets:
    - name: "monthly-metered"
      bucket: "metered"
      limit_usd: 50.00
      warn_pct: 75
      critical_pct: 90

presence:
  profiles:
    home:
      match_ssids: ["Home-WiFi-6"]
      project_tags: ["home", "oss"]
      suppress_push_when_active_desktop: true
    work:
      match_ssids: ["Corp-Net"]
      project_tags: ["work"]
    focus:
      suppress_severities: ["info", "warn"]

providers:                             # strictly opt-in; omitted = 0 RAM / 0 CPU
  prometheus:
    url: "http://127.0.0.1:9090"
  windmill:
    url: "http://127.0.0.1:8131"
    token: "secret://infisical/WINDMILL_TOKEN"
  litellm:
    url: "http://100.64.0.10:4001"
    key: "secret://infisical/LITELLM_KEY"
  github:
    token: "secret://keyring/github-pat"
    owners: ["The-40-Thieves", "suavecito585"]
  linear:
    token: "secret://infisical/LINEAR_API_KEY"
  ntfy:
    url: "http://127.0.0.1:8095"
    topic: "morgiana-alerts"
```

### 3.2 `agent.yaml` (Node Daemon)
```yaml
hub_url: "wss://morgiana.your-tailnet.ts.net/ws/node"
node_name: "lothlorien"
region: "local-home"
telemetry_interval: "10s"
git_scan_interval: "60s"
discovery_interval: "5m"
buffer_max_mb: 5

watch_dirs:
  - "E:\\Projects"
  - "E:\\wt"

watched_processes:
  - "comfy"
  - "ffmpeg"
  - "blender"
  - "cargo"
  - "bun"
  - "pytest"

mdns:
  advertise: true
```

### 3.3 `targets.yaml` (Client-Enforced Allowlist)
```yaml
# Strictly enforced locally by morgiana agent. Even a compromised Hub cannot bypass this.
targets:
  comfyui:
    kind: app
    tier: ops                          # read | ops | elevated
    actions:
      status: ["curl", "-sf", "http://127.0.0.1:8188/queue"]
      start:  ["E:\\Developer Box\\ComfyUI\\run.bat"]
      stop:   ["taskkill", "/F", "/IM", "comfy-server.exe"]

  claude:
    kind: agent
    protocol: acp                      # acp | pty | argv
    tier: ops
    bin: "C:\\Users\\you\\.local\\bin\\claude.exe"
    allowed_cwds: ["E:\\Projects\\*", "E:\\wt\\*"]

  hermes:
    kind: agent
    protocol: acp
    tier: ops
    bin: "C:\\Users\\you\\.hermes\\bin\\hermes-acp.exe"
    allowed_cwds: ["E:\\Projects\\*", "C:\\Users\\you\\Projects\\*"]

  obsidian:
    kind: app
    tier: read
    actions:
      search: ["curl", "-sf", "-H", "Authorization: Bearer ${OBSIDIAN_KEY}", "http://127.0.0.1:27123/search/simple/"]
    env_refs:
      OBSIDIAN_KEY: "secret://keyring/obsidian-local-rest"

  powershell:
    kind: shell
    protocol: pty
    tier: elevated                     # requires signed Tier-3 human approval
    bin: "powershell.exe"
```

### 3.4 `signatures.yaml` (Built-In + User-Extensible Auto-Discovery Catalog)
```yaml
signatures:
  - id: windmill
    label: "Windmill"
    slot: workflows
    match:
      docker_image_contains: ["windmill-labs/windmill"]
      ports: [8000, 8131]
    suggested_tier: ops
  - id: ollama
    label: "Ollama"
    slot: gateways
    match:
      process_names: ["ollama"]
      ports: [11434]
    suggested_tier: read
  - id: comfyui
    label: "ComfyUI"
    slot: gateways
    match:
      process_names: ["comfy", "comfy-server"]
      ports: [8188]
    suggested_tier: ops
  - id: claude-code
    label: "Claude Code"
    slot: agents
    match:
      binaries: ["claude", "claude.exe"]
      config_dirs: ["~/.claude"]
    suggested_tier: ops
  - id: codex
    label: "Codex CLI"
    slot: agents
    match:
      binaries: ["codex", "codex.exe"]
      config_dirs: ["~/.codex"]
    suggested_tier: ops
  - id: hermes
    label: "Hermes"
    slot: agents
    match:
      binaries: ["hermes", "hermes-acp", "hermes.exe"]
      config_dirs: ["~/.hermes"]
    suggested_tier: ops
```

---

## 4. Auto-Discovery & Drift Management

1. **Three Lightweight Triggers:**
   - **Container Event Stream** (Docker / Podman / OrbStack API) — instant detection of stack adds, image upgrades, restarts, and removals.
   - **OS File Watcher (`fsnotify`)** — instant detection of new/removed git repos & worktrees in `watch_dirs` and new AI agent folders (`~/.claude`, `~/.codex`, `~/.gemini`, `~/.hermes`).
   - **Signature Sweep (`5m`–`10m`, ~20 ms)** — matches listening ports, processes, `PATH` binaries, `systemd`/`launchd`/scheduled jobs, and GPU changes against `signatures.yaml`.
2. **`manifest_hash` & `MachineDiff`:**
   - When the capability hash changes, the agent emits `discovery.diff` containing `+added`, `~changed`, and `-missing` entries.
   - Disappeared items transition to `gone` immediately (no permanent screaming red alerts) and auto-archive after `gone_grace_period` (`24h`).
3. **Auto-Observe vs. 1-Click Adopt (Security Rule):**
   - Read-only telemetry updates automatically.
   - Newly discovered controllable services pop a `Needs You` card: **`[Track Read-Only]` · `[Enable Controls]` · `[Ignore]`**. Only `[Enable Controls]` writes to that machine's local `targets.yaml`.
4. **New Machine Discovery:**
   - **LAN:** mDNS `_morgiana._tcp` surfaces unpaired boxes with a 6-digit / QR pairing prompt.
   - **Tailscale:** Optional `tailscale status --json` watcher surfaces peers lacking `morgiana agent` with a copyable `morgiana join` command.

---

## 5. WebSocket Wire Protocol (`/ws/node`)

Every message is a compact JSON frame (binary compression optional):

```json
{
  "v": 1,
  "type": "telemetry.snapshot",
  "id": "01J...",
  "ts": 1798674000000,
  "payload": {}
}
```

| Direction | `type` | Payload Summary |
|---|---|---|
| Hub → Agent | `auth.challenge` | `{ nonce, hub_pubkey }` (fresh per connection) |
| Agent → Hub | `auth.hello` | `{ machine_id, name, os, arch, version, pubkey, sig, manifest_hash }` |
| Agent → Hub | `telemetry.snapshot` | `{ cpu_pct, ram, gpus[], disks[], containers[], agents[], workloads[], procs[], git[], net, ssid }` |
| Agent → Hub | `discovery.diff` | `{ prev_hash, new_hash, added[], changed[], missing[] }` |
| Agent → Hub | `cost.events` | `{ entries[] }` (batched token/compute entries with `dedup_key`, flushed from ring buffer if reconnecting) |
| Hub → Agent | `exec.start` | `{ exec_id, target, action, args[], cwd, protocol, tier, approval_id?, approval_sig?, cols?, rows?, timeout_s }` |
| Agent → Hub | `exec.stream` | `{ exec_id, stream: "stdout"\|"stderr"\|"acp", seq, data }` *(secret-scrubbed before emit)* |
| Hub → Agent | `exec.input` | `{ exec_id, data }` (PTY stdin or ACP JSON-RPC reply) |
| Hub → Agent | `exec.resize` | `{ exec_id, cols, rows }` |
| Hub → Agent | `exec.cancel` | `{ exec_id, signal: "SIGINT"\|"SIGTERM"\|"SIGKILL" }` |
| Agent → Hub | `exec.exit` | `{ exec_id, code, duration_ms, error? }` |
| Either | `ping` / `pong` | `{ ts }` (RTT measurement + dead-socket detection; 3 missed pongs → `stale`) |

---

## 6. Six Agnostic Provider Slots & 3-Tier Extensibility

| Slot | Universal Protocol Built-In | Opt-In Built-In Adapters | Swappable Alternatives |
|---|---|---|---|
| **`agents`** | ACP · HTTP Hooks · OTLP | Claude Code, Codex, Antigravity, Hermes, OpenCode, Jules | Aider, Cursor, Goose, Cline, Roo, Copilot CLI |
| **`compute`** | `morgiana agent` WS · PromQL | Docker, Podman, OrbStack, Prometheus, Beszel, GCP, OCI, Modal | Kubernetes, Proxmox, Fly.io, RunPod, Coolify, Dokploy |
| **`workflows`** | Webhook · HTTP JSON Poller | Windmill, n8n, `systemd` timers, `launchd`, Task Scheduler | Temporal, Prefect, Dagster, GitHub Actions, Cronicle |
| **`vcs_pm`** | Local Git · Generic Webhook | GitHub, Linear, Jira, Plane, local SQLite/MD kanban | GitLab, Gitea/Forgejo, Bitbucket |
| **`gateways`** | OTLP · Cost JSON Ingest | LiteLLM, Bifrost, OpenRouter, Ollama, vLLM, ComfyUI | Portkey, Helicone, Langfuse, provider billing APIs |
| **`notify` & `auth`** | Webhook · Proxy Header | **Notify:** ntfy, Discord, Telegram, Slack, Gotify · **Auth:** none, header, tsnet, token | Pushover, Email, OIDC, CF Access, Authelia, Authentik |

### Three-Tier Extension Ladder
- **Tier 1 — Zero-Code YAML:** `targets.yaml`, generic HTTP/JSON poller (path expressions → domain entities), generic PromQL, `POST /api/v1/ingest/event`, OTLP (`4317`/`4318`), and Claude/Codex HTTP hooks (`POST /api/v1/hooks/{provider}`).
- **Tier 2 — Language-Agnostic Stdio Plugins (`~/.config/morgiana/plugins/<name>`):** Any executable in Python, Bun, Rust, Go, or Bash speaking newline-delimited JSON on stdin/stdout:
  - Request: `{ "op": "manifest" | "poll" | "action", "config": {...}, "action": {...} }`
  - Response: `{ "ok": true, "entities": { "jobs": [...], "cloud_resources": [...], "cost_entries": [...] }, "attention": [...], "ui": { "protocol": "a2ui/v1", "surface": [...] } }`
  - Optional `"ui"` field lets any Python/Bun/Rust/Go plugin emit native Flight Deck `A2UI` surfaces (quota bars, status tables, queue cards, action forms) validated against Morgiana's trusted `shadcn/ui` catalog—**zero frontend code required**. See [UI-UX-AND-ASSET-PIPELINE.md](./UI-UX-AND-ASSET-PIPELINE.md).
  - Enforced per-call timeout (`default: 15s`), stdout size cap (`4 MB`), stderr logged & secret-scrubbed, non-zero exit reported cleanly without crashing the Hub.
  - Reference example: `examples/windmill-fleet/` wrapping Windmill `f/fleet_state/` and `/data/fleet/*.json`.
- **Tier 3 — Native Compiled Go Providers (`internal/providers/`):** High-frequency, first-party integrations compiled directly into the binary.

---

## 7. Canonical Tool Registry → 4 Agentic Surfaces

One Go definition (`internal/tools/registry.go`) stores each tool's **name, description, input struct (auto-reflected to JSON Schema), policy tier, required scopes, and handler**. All four surfaces project automatically from this single registry and flow through **Auth → Policy → Redactor → Provenance**:

1. **MCP Streamable HTTP (`POST/GET /mcp`):** Official `github.com/modelcontextprotocol/go-sdk` (`mcp.NewStreamableHTTPHandler`) authenticated with scoped Bearer tokens.
2. **MCP Stdio (`morgiana mcp`):** Local subprocess bridge using `mcp.StdioTransport`, authenticating to the Hub via OS Keyring / Infisical / env token.
3. **WebMCP (In-Browser AI Agents):** The React + `shadcn/ui` UI reads `/api/v1/tools/schema` and registers imperative tools via the transition-safe guard:
   ```ts
   const mc = (document as any).modelContext ?? (navigator as any).modelContext;
   if (mc?.registerTool) {
     for (const tool of tools) {
       await mc.registerTool({
         name: tool.name,
         description: tool.description,
         inputSchema: tool.inputSchema,
         execute: (args: unknown) => invokeViaHub(tool.name, args, "webmcp"),
       });
     }
   }
   ```
   Declarative `<form>` tools also expose semantic HTML attributes for visible pre-fill + human submit, and structured `A2UI` tool responses render inline inside the Console drawer. Backend policy & Tier-3 consent are *always* enforced server-side.
4. **Agent-First CLI (`morgiana ...`):** Universal `--json` / `--jsonl` output, dynamic schema discovery (`morgiana tools --json`), and deterministic exit codes:
   - `0` — Success
   - `1` — Runtime / validation error
   - `2` — Policy **DENY**
   - `3` — **REQUIRE_APPROVAL** (prints `approval_id`, optionally `--wait`)
   - `4` — Target node offline / unreachable

### Core Canonical Tool Set

| Tool | Tier | Scope | Purpose |
|---|---|---|---|
| `list_nodes` | read | `read:nodes` | Hardware, GPU, disk, network, RTT, presence, online/stale status |
| `list_agents` | read | `read:agents` | Active/recent AI agent sessions, subagent trees, current step/tool |
| `list_ai_workloads` | read | `read:workloads` | ComfyUI queues, Ollama/vLLM models, LLM gateways, batch jobs |
| `list_jobs` | read | `read:jobs` | Cloud fleet, Windmill/n8n, timers, dispatched execs, heavy procs |
| `list_projects` | read | `read:projects` | Repos, cross-machine worktrees, CI, deploy health |
| `list_tickets` | read | `read:tickets` | Linear / Jira / GitHub Issues / Kanban linked to branches/PRs |
| `list_prs` | read | `read:prs` | PR Radar buckets, checks, review summaries |
| `get_costs` | read | `read:costs` | Token & cloud compute spend (`metered`/`credit`/`api_equiv`), breakdowns |
| `get_provenance` | read | `read:audit` | Hash-chained audit log + recursive lineage trace |
| `search` | read | `read:*` | FTS5 search across all normalized entities |
| `ack_attention` | ops | `ops:attention` | Acknowledge/dismiss an item in `Needs You` |
| `run_target` | ops/elevated | `ops:target:<id>` | Invoke an allowlisted `targets.yaml` app/service action |
| `dispatch_agent` | ops | `ops:agent` | Start or follow up an ACP/PTY agent session on a target node & repo |
| `submit_job` / `cancel_job` | ops | `ops:jobs` | Trigger/cancel a Windmill flow, fleet job, or watched process |
| `approve_request` | elevated | `admin:approve` | Sign and resolve a pending Tier-3 approval (human/biometric only) |
