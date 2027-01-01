export interface NodeInfo {
  id: string;
  name: string;
  os: string;
  arch: string;
  region?: string;
  transport?: string;
  rtt_ms: number;
  status: string;
  cpu_pct: number;
  ram_used_mb: number;
  ram_total_mb: number;
  last_seen_at: number;
}

export interface AgentRun {
  id: string;
  provider: string;
  node_id?: string;
  project_id?: string;
  status: string;
  current_step?: string;
  updated_at: number;
}

export interface JobInfo {
  id: string;
  kind: string;
  provider: string;
  title: string;
  status: string;
  cost_usd: number;
}

export interface PullRequestInfo {
  id: string;
  project_id: string;
  number: number;
  title: string;
  bucket: string;
  ci_status?: string;
}

export interface ApprovalInfo {
  id: string;
  actor_id: string;
  surface: string;
  target_node: string;
  target_name: string;
  action: string;
  status: string;
  estimated_usd: number;
}

export interface CostSummary {
  metered_usd: number;
  credit_usd: number;
  credit_units: number;
  api_equiv_usd: number;
  total_entries: number;
  total_in_tok: number;
  total_out_tok: number;
  total_cache_read_tok: number;
}

export interface Snapshot {
  workspace_id: string;
  generated_at: number;
  lockdown_active: boolean;
  hub_pubkey?: string;
  nodes: NodeInfo[];
  agents: AgentRun[];
  jobs: JobInfo[];
  pull_requests: PullRequestInfo[];
  approvals: ApprovalInfo[];
  cost_summary: CostSummary;
  provenance_ok: boolean;
  provenance_rows: number;
}

export interface ToolSchema {
  name: string;
  description: string;
  tier: string;
  scope: string;
  inputSchema: Record<string, unknown>;
}

export interface SearchHit {
  kind: string;
  entity_id: string;
  title: string;
  snippet: string;
}

export async function fetchSnapshot(): Promise<Snapshot> {
  const res = await fetch("/api/v1/snapshot");
  if (!res.ok) throw new Error(`snapshot failed: ${res.status}`);
  return res.json() as Promise<Snapshot>;
}

export async function fetchTools(): Promise<ToolSchema[]> {
  const res = await fetch("/api/v1/tools/schema");
  if (!res.ok) throw new Error(`tools failed: ${res.status}`);
  return res.json() as Promise<ToolSchema[]>;
}

export async function searchEntities(query: string): Promise<SearchHit[]> {
  if (!query.trim()) return [];
  const res = await fetch(`/api/v1/search?q=${encodeURIComponent(query)}`);
  if (!res.ok) throw new Error(`search failed: ${res.status}`);
  return res.json() as Promise<SearchHit[]>;
}

export async function setLockdown(active: boolean): Promise<void> {
  const res = await fetch("/api/v1/lockdown", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ active }),
  });
  if (!res.ok) throw new Error(`lockdown failed: ${res.status}`);
}

export async function decideApproval(id: string, decision: "approved" | "denied"): Promise<void> {
  const res = await fetch(`/api/v1/approvals/${encodeURIComponent(id)}/decide`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ decision }),
  });
  if (!res.ok) throw new Error(`approval decision failed: ${res.status}`);
}

export async function invokeTool(name: string, args: unknown, surface = "webmcp"): Promise<unknown> {
  const res = await fetch(`/api/v1/tools/${encodeURIComponent(name)}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Morgiana-Surface": surface,
    },
    body: JSON.stringify({ arguments: args ?? {} }),
  });
  if (!res.ok) throw new Error(`tool ${name} failed: ${res.status}`);
  return res.json();
}

/**
 * Registers canonical Hub tools with browser WebMCP when supported.
 */
export async function registerWebMCP(tools: ToolSchema[]): Promise<boolean> {
  const doc = document as unknown as { modelContext?: { registerTool?: (t: unknown) => Promise<void> } };
  const nav = navigator as unknown as { modelContext?: { registerTool?: (t: unknown) => Promise<void> } };
  const mc = doc.modelContext ?? nav.modelContext;
  if (!mc?.registerTool) return false;
  for (const t of tools) {
    await mc.registerTool({
      name: t.name,
      description: t.description,
      inputSchema: t.inputSchema,
      execute: (args: unknown) => invokeTool(t.name, args, "webmcp"),
    });
  }
  return true;
}

export function subscribeEvents(onEvent: (type: string) => void, onStatus: (live: boolean) => void): () => void {
  const es = new EventSource("/events");
  es.onopen = () => onStatus(true);
  es.onerror = () => onStatus(false);
  const types = ["node.online", "node.stale", "telemetry.updated", "cost.updated", "approval.updated", "lockdown.changed", "attention.updated", "job.updated"];
  for (const type of types) {
    es.addEventListener(type, () => onEvent(type));
  }
  return () => es.close();
}
