import { useCallback, useEffect, useState } from "react";
import {
  decideApproval,
  fetchSnapshot,
  fetchTools,
  registerWebMCP,
  searchEntities,
  setLockdown,
  subscribeEvents,
  type SearchHit,
  type Snapshot,
  type ToolSchema,
} from "./lib/api";

type Tab = "nodes" | "agents" | "jobs" | "prs" | "approvals" | "tools";

export function App() {
  const [snap, setSnap] = useState<Snapshot | null>(null);
  const [tools, setTools] = useState<ToolSchema[]>([]);
  const [live, setLive] = useState(false);
  const [webMcpReady, setWebMcpReady] = useState(false);
  const [tab, setTab] = useState<Tab>("nodes");
  const [query, setQuery] = useState("");
  const [hits, setHits] = useState<SearchHit[]>([]);
  const [err, setErr] = useState<string | null>(null);

  const reload = useCallback(async () => {
    try {
      const data = await fetchSnapshot();
      setSnap(data);
      setErr(null);
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Failed to load snapshot");
    }
  }, []);

  useEffect(() => {
    void reload();
    void fetchTools()
      .then((list) => {
        setTools(list);
        return registerWebMCP(list);
      })
      .then((ok) => setWebMcpReady(ok))
      .catch(() => {});

    return subscribeEvents(
      () => {
        void reload();
      },
      (status) => setLive(status)
    );
  }, [reload]);

  useEffect(() => {
    const id = window.setTimeout(() => {
      if (!query.trim()) {
        setHits([]);
        return;
      }
      void searchEntities(query).then(setHits).catch(() => setHits([]));
    }, 150);
    return () => window.clearTimeout(id);
  }, [query]);

  const handleLockdown = async () => {
    if (!snap) return;
    try {
      await setLockdown(!snap.lockdown_active);
      await reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Lockdown toggle failed");
    }
  };

  const handleApproval = async (id: string, decision: "approved" | "denied") => {
    try {
      await decideApproval(id, decision);
      await reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Approval decision failed");
    }
  };

  const cs = snap?.cost_summary;

  return (
    <div style={{ minHeight: "100vh", display: "flex", flexDirection: "column" }}>
      <header
        style={{
          display: "flex",
          flexWrap: "wrap",
          gap: "12px",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "12px 20px",
          background: "var(--mg-surface)",
          borderBottom: "1px solid var(--mg-border)",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "12px" }}>
          <h1 style={{ margin: 0, fontSize: "16px", fontWeight: 700 }}>Morgiana</h1>
          <span style={{ fontSize: "12px", color: live ? "var(--mg-ok)" : "var(--mg-muted)" }}>
            {live ? "SSE Live" : "Connecting"}
          </span>
          <span style={{ fontSize: "12px", color: "var(--mg-muted)" }}>
            Provenance:{" "}
            {snap ? (snap.provenance_ok ? `OK (${snap.provenance_rows})` : "BROKEN") : "—"}
          </span>
          <span style={{ fontSize: "12px", color: "var(--mg-muted)" }}>
            WebMCP: {webMcpReady ? "Active" : "Unavailable"}
          </span>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search entities (FTS5)…"
            aria-label="Search entities"
            style={{
              padding: "6px 10px",
              border: "1px solid var(--mg-border)",
              borderRadius: "6px",
              background: "var(--mg-bg)",
              color: "var(--mg-text)",
              fontSize: "13px",
            }}
          />
          <button
            type="button"
            onClick={() => void handleLockdown()}
            style={{
              padding: "6px 12px",
              borderRadius: "6px",
              border: `1px solid ${snap?.lockdown_active ? "var(--mg-danger)" : "var(--mg-border)"}`,
              background: snap?.lockdown_active ? "var(--mg-danger)" : "var(--mg-surface)",
              color: snap?.lockdown_active ? "#fff" : "var(--mg-text)",
              fontSize: "12px",
              fontWeight: 600,
              cursor: "pointer",
            }}
          >
            {snap?.lockdown_active ? "Lockdown ON (Lift)" : "Lockdown"}
          </button>
        </div>
      </header>

      <main style={{ maxWidth: "1200px", width: "100%", margin: "0 auto", padding: "20px", display: "flex", flexDirection: "column", gap: "16px" }}>
        {err && (
          <div role="alert" style={{ padding: "10px 12px", border: "1px solid var(--mg-danger)", borderRadius: "6px", color: "var(--mg-danger)", fontSize: "13px" }}>
            {err}
          </div>
        )}

        {hits.length > 0 && (
          <section aria-label="Search results" style={{ padding: "12px 16px", background: "var(--mg-surface)", border: "1px solid var(--mg-border)", borderRadius: "8px" }}>
            <strong style={{ fontSize: "12px", color: "var(--mg-muted)" }}>Search results ({hits.length})</strong>
            <ul style={{ margin: "8px 0 0", paddingLeft: "18px", fontSize: "13px" }}>
              {hits.map((h) => (
                <li key={`${h.kind}:${h.entity_id}`}>
                  [{h.kind}] {h.title} — <span style={{ color: "var(--mg-muted)" }}>{h.snippet}</span>
                </li>
              ))}
            </ul>
          </section>
        )}

        <section
          aria-label="3-bucket cost summary"
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
            gap: "12px",
          }}
        >
          {[
            { label: "Metered ($)", value: cs ? `$${cs.metered_usd.toFixed(2)}` : "—" },
            { label: "Credits ($ / units)", value: cs ? `$${cs.credit_usd.toFixed(2)} / ${cs.credit_units.toFixed(1)}` : "—" },
            { label: "API-Equivalent ($)", value: cs ? `$${cs.api_equiv_usd.toFixed(2)}` : "—" },
            { label: "Connected Nodes", value: snap ? String(snap.nodes.filter((n) => n.status === "online").length) : "—" },
          ].map((m) => (
            <div
              key={m.label}
              style={{
                padding: "12px 16px",
                background: "var(--mg-surface)",
                border: "1px solid var(--mg-border)",
                borderRadius: "8px",
              }}
            >
              <div style={{ fontSize: "12px", color: "var(--mg-muted)" }}>{m.label}</div>
              <div className="tabular-nums" style={{ fontSize: "20px", fontWeight: 600, marginTop: "2px" }}>
                {m.value}
              </div>
            </div>
          ))}
        </section>

        <nav aria-label="Views" style={{ display: "flex", gap: "6px", flexWrap: "wrap" }}>
          {(["nodes", "agents", "jobs", "prs", "approvals", "tools"] as Tab[]).map((t) => (
            <button
              key={t}
              type="button"
              onClick={() => setTab(t)}
              aria-current={tab === t ? "page" : undefined}
              style={{
                padding: "6px 12px",
                borderRadius: "6px",
                border: "1px solid var(--mg-border)",
                background: tab === t ? "var(--mg-accent)" : "var(--mg-surface)",
                color: tab === t ? "#fff" : "var(--mg-text)",
                fontSize: "13px",
                fontWeight: 500,
                cursor: "pointer",
                textTransform: "capitalize",
              }}
            >
              {t}
            </button>
          ))}
        </nav>

        <section style={{ background: "var(--mg-surface)", border: "1px solid var(--mg-border)", borderRadius: "8px", padding: "16px", overflowX: "auto" }}>
          {!snap ? (
            <p style={{ margin: 0, color: "var(--mg-muted)", fontSize: "13px" }}>Loading Hub state…</p>
          ) : tab === "nodes" ? (
            snap.nodes.length === 0 ? (
              <p style={{ margin: 0, color: "var(--mg-muted)", fontSize: "13px" }}>No nodes connected yet. Run <code>morgiana agent</code> to connect a machine.</p>
            ) : (
              <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "13px" }}>
                <thead>
                  <tr style={{ textAlign: "left", borderBottom: "1px solid var(--mg-border)", color: "var(--mg-muted)" }}>
                    <th style={{ padding: "8px" }}>Name</th>
                    <th style={{ padding: "8px" }}>OS / Arch</th>
                    <th style={{ padding: "8px" }}>Status</th>
                    <th style={{ padding: "8px" }}>Mem (MB)</th>
                    <th style={{ padding: "8px" }}>Transport</th>
                  </tr>
                </thead>
                <tbody>
                  {snap.nodes.map((n) => (
                    <tr key={n.id} style={{ borderBottom: "1px solid var(--mg-border)" }}>
                      <td style={{ padding: "8px", fontWeight: 600 }}>{n.name}</td>
                      <td style={{ padding: "8px" }}>{n.os}/{n.arch}</td>
                      <td style={{ padding: "8px" }}>{n.status}</td>
                      <td className="tabular-nums" style={{ padding: "8px" }}>{n.ram_used_mb} / {n.ram_total_mb}</td>
                      <td style={{ padding: "8px" }}>{n.transport ?? "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )
          ) : tab === "agents" ? (
            <p style={{ margin: 0, fontSize: "13px", color: "var(--mg-muted)" }}>
              {snap.agents.length === 0 ? "No agent sessions reported yet." : `${snap.agents.length} agent run(s) tracked.`}
            </p>
          ) : tab === "jobs" ? (
            <p style={{ margin: 0, fontSize: "13px", color: "var(--mg-muted)" }}>
              {snap.jobs.length === 0 ? "No jobs ingested yet." : `${snap.jobs.length} job(s) tracked.`}
            </p>
          ) : tab === "prs" ? (
            <p style={{ margin: 0, fontSize: "13px", color: "var(--mg-muted)" }}>
              {snap.pull_requests.length === 0 ? "No pull requests tracked yet." : `${snap.pull_requests.length} pull request(s) tracked.`}
            </p>
          ) : tab === "approvals" ? (
            snap.approvals.length === 0 ? (
              <p style={{ margin: 0, fontSize: "13px", color: "var(--mg-muted)" }}>No approval requests pending.</p>
            ) : (
              <ul style={{ listStyle: "none", margin: 0, padding: 0, display: "flex", flexDirection: "column", gap: "8px" }}>
                {snap.approvals.map((a) => (
                  <li key={a.id} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: "12px", padding: "10px", border: "1px solid var(--mg-border)", borderRadius: "6px" }}>
                    <div style={{ fontSize: "13px" }}>
                      <strong>{a.target_name}.{a.action}</strong> on {a.target_node} ({a.status})
                    </div>
                    {a.status === "pending" && (
                      <div style={{ display: "flex", gap: "6px" }}>
                        <button type="button" onClick={() => void handleApproval(a.id, "approved")}>Approve</button>
                        <button type="button" onClick={() => void handleApproval(a.id, "denied")}>Deny</button>
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            )
          ) : (
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "13px" }}>
              <thead>
                <tr style={{ textAlign: "left", borderBottom: "1px solid var(--mg-border)", color: "var(--mg-muted)" }}>
                  <th style={{ padding: "8px" }}>Tool</th>
                  <th style={{ padding: "8px" }}>Tier</th>
                  <th style={{ padding: "8px" }}>Scope</th>
                  <th style={{ padding: "8px" }}>Description</th>
                </tr>
              </thead>
              <tbody>
                {tools.map((t) => (
                  <tr key={t.name} style={{ borderBottom: "1px solid var(--mg-border)" }}>
                    <td style={{ padding: "8px", fontFamily: "monospace" }}>{t.name}</td>
                    <td style={{ padding: "8px" }}>{t.tier}</td>
                    <td style={{ padding: "8px", fontFamily: "monospace" }}>{t.scope}</td>
                    <td style={{ padding: "8px", color: "var(--mg-muted)" }}>{t.description}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </main>
    </div>
  );
}
