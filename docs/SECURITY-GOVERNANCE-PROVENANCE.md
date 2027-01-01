# Morgiana v1 — Security, Governance & Provenance

> **Companion to:** [ARCHITECTURE.md](./ARCHITECTURE.md) and [AGENT-AND-PROTOCOLS.md](./AGENT-AND-PROTOCOLS.md)
> **Design rule:** Zero extra servers (`crypto/ed25519`, `crypto/sha256`, embedded policy engine, SQLite append-only hash chain).

---

## 1. Threat Model

| Threat | Primary Mitigation |
|---|---|
| **Compromised Hub or Cloud relay** | Each machine's `morgiana agent` enforces its local `targets.yaml` allowlist, strict `argv` execution, and Tier-3 Ed25519 approval signature verification. The Hub cannot inject arbitrary shell commands. |
| **Prompt-injected or runaway AI agent** | Least-privilege scoped tokens (`scopes`, `nodes`, `repos`, `max_usd`), deterministic `policy.yaml` evaluation (`ALLOW`/`DENY`/`REQUIRE_APPROVAL`), velocity circuit breakers, and 1-tap Global Kill Switch. |
| **Stolen bearer or node token** | Tokens stored SHA-256 hashed only, short TTL with rotation, instant revocation, and per-actor audit attribution. |
| **Secret leakage in stdout / SSE / MCP** | Streaming secret redactor scrubs API keys, JWTs, bearer headers, cloud credentials, and PEM blocks *before* persistence, broadcast, or tool response. |
| **Malicious / hijacked WebMCP call** | Browser-side WebMCP tools never bypass backend Auth, `policy.yaml`, or explicit human consent UI for Tier-3 mutations. |
| **Rogue Generative UI / MCP App payload** | `A2UI` payloads validate strictly against Zod-typed catalog schemas (zero raw HTML/CSS/`<script>`); external MCP Apps (`ui://`) run in `sandbox="allow-scripts"` iframes with no `allow-same-origin` and zero host cookies. |
| **Lost or sleeping laptop** | Machine keys reside in OS Keychain / Credential Manager; individual nodes can be revoked from any paired device with immediate socket drop. |
| **v0 regressions eliminated** | No unauthenticated endpoints, no `--dangerously-skip-permissions` spawns, no `StrictHostKeyChecking=no`, no raw HTML interpolation, no hardcoded DB credentials or container IDs, and mandatory `onAbort` process cleanup. |

---

## 2. Cryptographic Identity & Credential Hygiene

### Actor Identities
- **Machines (`morgiana agent`):** Generate a local **Ed25519** keypair during `morgiana join`. On every WebSocket reconnect, the Hub sends a fresh `auth.challenge` nonce signed by the agent's private key. Node session tokens rotate automatically.
- **Humans:** Normalized `auth.Principal` resolved via one of:
  - `none` (binds strictly to `127.0.0.1` only; startup refuses `0.0.0.0` without auth)
  - `header` (trusted reverse proxy such as Tailscale Serve `Tailscale-User-Login`, Cloudflare Access, or Authelia)
  - `tsnet` (embedded Tailscale node using native `WhoIs` identity + Tailscale ACLs)
  - `oidc` / WebAuthn Passkey (optional team/cloud mode)
  - **Android Biometrics:** Native Android Keystore key unlocked via fingerprint/face signs Tier-3 approval payloads directly on device.
- **AI Agents (MCP / REST / CLI):** Capability-scoped Bearer tokens minted explicitly per agent:
  ```bash
  morgiana token create \
    --name "claude-lothlorien" \
    --scopes "read:*,ops:target:tests,ops:jobs" \
    --nodes "cave,lothlorien" \
    --repos "The-40-Thieves/morgiana" \
    --max-usd 5.00 \
    --expires 30d
  ```
  Raw tokens are printed **once** at creation and stored solely as **SHA-256** hashes in `api_tokens`.

### Secret Reference Indirection (Zero Plaintext)
Configuration files, `targets.yaml`, and SQLite rows **never** store plaintext secrets. Every credential uses a pluggable URI scheme resolved strictly in memory at runtime:
- `secret://keyring/<name>` — OS Keychain (macOS), Credential Manager (Windows), Secret Service (Linux)
- `secret://infisical/<path>` — Self-hosted or cloud Infisical
- `secret://1password/<vault>/<item>/<field>` — 1Password CLI / Connect
- `secret://env/<VAR_NAME>` — Process environment variable

---

## 3. Defense-in-Depth Execution & Streaming Redactor

### Agent-Side Enforcement Rules
1. **Allowlist only:** `exec.start` must match a declared `(target, action)` in local `targets.yaml`. Unknown targets fail closed (`policy_denied`).
2. **Strict `argv` execution:** Commands execute via `exec.CommandContext(ctx, bin, args...)`—never `sh -c` / `cmd.exe /c` string interpolation.
3. **Filesystem containment:** `cwd` is canonicalized (`filepath.EvalSymlinks` + `filepath.Clean`) and verified against `allowed_cwds` glob patterns, blocking `../` traversal and symlink escapes.
4. **Tier-3 Cryptographic Verification:** When `tier == elevated`, the agent verifies `approval_sig` (Ed25519 signature bound to `exec_id + target + action + argv_hash + cwd + expires_at`) against trusted human/Hub public keys before spawning the process.
5. **Bounded Runtime & Clean Teardown:** Every non-interactive exec carries a hard wall-clock `timeout_s`. Client disconnect or `exec.cancel` terminates the full process group (`SIGINT` → grace → `SIGKILL` / Windows Job Object close).

### Streaming Secret Redactor
Applied inside **both** `morgiana agent` (before emitting `exec.stream`) and `morgiana hub` (before SQLite/SSE/MCP/provenance writes). Default pattern set covers:
- Provider API keys (`sk-*`, `sk-ant-*`, `sk-proj-*`, `AIza*`, `xoxb-*`, `ghp_*`, `github_pat_*`, `lin_api_*`)
- Cloud tokens (`AKIA*`, `ASIA*`, GCP service-account private keys, Bearer headers, JWT `eyJ...`)
- PEM private key blocks (`-----BEGIN .* PRIVATE KEY-----`)
- Any runtime-loaded secret values resolved via `secret://...` (exact substring match)

Matches are replaced inline with `[REDACTED:<kind>]` so logs remain readable and debuggable.

### Generative UI & MCP App Trust Boundary
- **Declarative-Only `A2UI` Catalog:** Agents and Tier-2 plugins can *only* emit typed component descriptors (`MetricCard`, `Sparkline`, `QuotaBar`, `StatusTable`, `ReasoningTrace`, `DiffViewer`, `ApprovalCard`, `LineageGraph`, `LogTail`, `ActionBar`, `Form`) validated via strict TypeScript/Zod schemas before rendering. Raw HTML, inline `<script>`, and arbitrary CSS are rejected. Unknown component types or malformed props render a safe fallback error boundary without crashing the UI tree.
- **Zero Side-Effect Bypass:** Every interactive button or form inside an `A2UI` card or sandboxed MCP App (`<iframe sandbox="allow-scripts">`, **never** `allow-same-origin`, zero cookies) MUST route through the Hub's canonical Tool Registry (`Auth → policy.yaml → targets.yaml → provenance_log`).
- **Immutable Approval Checkpoints:** Once a human approves, edits, or denies an inline `ApprovalCard`, its state freezes as an immutable checkpoint tied to `approvals.id` and `provenance_log.entry_hash` so subsequent agent turns cannot mutate historical consent.

### Security Posture Aggregation
Read-only parsers surface existing scanner results straight into `Needs You` and the Machines/Projects views:
- Container & repo scans: **Trivy** (`trivy-fleet-scan`), **OSV-Scanner**, **TruffleHog**, GitHub **CodeQL** / **Dependabot**
- Runtime host alerts: **Falco** (`falco-modern-bpf`), **Fail2ban**

---

## 4. Embedded Governance Policy Engine (`policy.yaml`)

No external OPA/Rego daemon is required. A fast embedded Go evaluator checks every mutating request across **5 dimensions (`who × what × where × cost × when`)**, returning strictly one of: **`ALLOW`**, **`DENY`**, or **`REQUIRE_APPROVAL`**.

First matching `deny` wins; then `require_approval`; then `allow`; **default is `DENY`** (fail closed).

```yaml
version: 1
default_action: deny

circuit_breakers:
  max_concurrent_agent_runs: 6
  max_agent_usd_per_hour: 10.00
  idle_gpu_warn_minutes: 30
  idle_gpu_auto_stop_minutes: 0        # >0 to auto-stop idle cloud GPUs

rules:
  - id: read-everything-for-scoped
    effect: allow
    who: ["human:*", "agent:*"]
    what: ["read:*"]

  - id: agent-tests-and-small-jobs
    effect: allow
    who: ["agent:claude-*", "agent:codex-*", "agent:hermes-*"]
    what: ["ops:target:tests", "ops:jobs:submit"]
    where: ["node:cave", "node:lothlorien"]
    cost_max_usd: 2.00

  - id: medium-jobs-need-phone-approval
    effect: require_approval
    who: ["agent:*"]
    what: ["ops:jobs:submit", "ops:pr:merge", "ops:target:restart"]
    cost_range_usd: [2.00, 10.00]
    approvers: ["human:*"]
    ttl: "15m"

  - id: hard-cap-spend
    effect: deny
    who: ["agent:*"]
    cost_min_usd: 10.01

  - id: elevated-always-human-signed
    effect: require_approval
    who: ["human:*", "agent:*"]
    what: ["elevated:*"]
    require_biometric_if_available: true
    ttl: "5m"

  - id: no-agent-main-force-push
    effect: deny
    who: ["agent:*"]
    what: ["ops:git:force_push"]
```

### Human-in-the-Loop Approval Flow
1. Action hits `REQUIRE_APPROVAL` → Hub inserts `approvals` row (`status = pending`, `expires_at`).
2. Hub emits `Needs You` SSE event + pushes notification via configured notifier (`ntfy` / Android app / Discord / Telegram).
3. MCP/CLI caller receives structured `{ status: "awaiting_approval", approval_id }` (CLI exit code `3`, or blocks cleanly with `--wait`).
4. Human taps **`[Approve]`** or **`[Deny]`** in Web UI or Android lock-screen (with optional biometric Ed25519 signature).
5. Approval is recorded in `provenance_log`; Hub attaches `approval_sig` and dispatches `exec.start` (or returns denial to the waiting agent). Expired requests auto-deny.

### 1-Tap Global Kill Switch / Read-Only Lockdown
Accessible from the Top Pulse Bar on desktop and Android:
- Flips Hub policy into global read-only mode immediately.
- Broadcasts `exec.cancel` (`SIGTERM`) to all active Morgiana-spawned executions across connected nodes.
- Suspends all non-`read:*` agent tokens until explicitly lifted by a verified human.

---

## 5. Tamper-Evident Provenance Ledger & AI Lineage

### Hash-Chained Append-Only Audit Log (`provenance_log`)
Every mutating operation—human or AI—writes an immutable row linked cryptographically to the previous row:

```text
canonical = canonical_json({seq, workspace_id, ts, actor_kind, actor_id, surface, action, resource_kind, resource_id, policy_result, approval_id, payload_json})
entry_hash = SHA256(prev_hash || "\n" || canonical)
hub_sig    = Ed25519_Sign(hub_private_key, entry_hash)
```

- **Genesis row:** `prev_hash = "0000...0000"` (64 zeroes).
- **Surface attribution:** Always distinguishes `"ui"`, `"webmcp"`, `"mcp-http"`, `"mcp-stdio"`, `"cli"`, and `"agent"`.
- **Verification CLI:** `morgiana audit verify` replays the entire chain and verifies every `entry_hash` and `hub_sig`, exiting non-zero if any row was modified, reordered, or deleted.
- **Compliance Export:** `morgiana audit export --from <date> --to <date> --format jsonl` outputs a self-contained signed bundle.

### End-to-End AI Lineage Graph
Using the Hub's `edges` table, Morgiana connects planning, execution, governance, cost, and shipping into a single queryable trail:

```text
Ticket (linear:LIN-142)
  └─[implements]→ AgentRun (claude-lothlorien · checkpoint:entire/sha256:...)
      ├─[billed_to]→ cost_ledger ($1.48 metered · 42k out / 310k cache_read)
      ├─[approved_by]→ Approval (policy:elevated-always-human-signed · biometric sig)
      └─[fixes]→ PR (The-40-Thieves/morgiana#18)
          ├─[verified_by]→ CI + Trivy/OSV Scan (pass)
          └─[deployed_as]→ Container / Release Digest (cosign verified)
```

### Native Entire Checkpoint Integration
On machines using **Entire** (`.entire/` git refs and `entire-brain-watch`), Morgiana reads checkpoint metadata read-only to attach exact session context, model ID, and checkpoint SHA to commits and PRs—linking every AI-authored change back to verifiable execution provenance.
