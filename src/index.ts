import { Hono } from "hono";
import { streamSSE } from "hono/streaming";
import { Database } from "bun:sqlite";
import os from "os";
import path from "path";

import fs from "fs";

const app = new Hono();

// Paths
let HOME = os.homedir();
if (fs.existsSync("/home/ubuntu")) {
  HOME = "/home/ubuntu";
}
const AGY_HISTORY_PATH = path.join(HOME, ".gemini/antigravity-cli/history.jsonl");
const AGY_ACTIVE_SESSION_PATH = path.join(HOME, ".gemini/antigravity-cli/cache/last_conversations.json");
const AGY_BRAIN_DIR = path.join(HOME, ".gemini/antigravity-cli/brain");
const HERMES_DB_PATH = path.join(HOME, ".hermes/state.db");

// Serve CSS statically or dynamically
app.get("/styles.css", async (c) => {
  const css = await Bun.file(path.join(__dirname, "styles.css")).text();
  return c.text(css, 200, { "Content-Type": "text/css" });
});

// Helper: Format Dates
function formatTimestamp(ms: number): string {
  if (!ms) return "N/A";
  const date = new Date(ms);
  return date.toLocaleString("en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false
  });
}

// Helper: Exec shell command with a hard wall-clock timeout.
// A plain `await Response(proc.stdout).text()` blocks until the child closes
// stdout — which never happens if the child hangs (e.g. Tailscale SSH check-mode
// waiting on browser auth: it connects, so ssh ConnectTimeout does not fire, then
// stalls indefinitely). Killing the child on timeout closes stdout and unblocks us.
async function runCommand(args: string[], timeoutMs = 8000): Promise<string> {
  const proc = Bun.spawn(args, { stdout: "pipe", stderr: "pipe" });
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    try { proc.kill(); } catch {}
  }, timeoutMs);
  try {
    const text = await new Response(proc.stdout).text();
    const err = await new Response(proc.stderr).text();
    if (timedOut) {
      console.error(`Command timed out after ${timeoutMs}ms: ${args.join(" ")}`);
    } else if (err.trim()) {
      console.error(`Command error: ${args.join(" ")} -> ${err}`);
    }
    return text;
  } finally {
    clearTimeout(timer);
  }
}

function escapeHtml(str: string): string {
  return str
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#x27;");
}

// ----------------------------------------------------
// HTML Components for Panels
// ----------------------------------------------------

// Panel 1: Antigravity
async function renderAgyPanel(): Promise<string> {
  let activeSessionHtml = "";
  let promptsHtml = "";

  try {
    // 1. Check for Active Session across all workspaces
    let activeSessions: Record<string, string> = {};
    const activeFile = Bun.file(AGY_ACTIVE_SESSION_PATH);
    if (await activeFile.exists()) {
      activeSessions = await activeFile.json();
    }

    const sessionEntries = [];
    for (const [workspace, convId] of Object.entries(activeSessions)) {
      const transcriptPath = path.join(AGY_BRAIN_DIR, convId, ".system_generated/logs/transcript.jsonl");
      if (fs.existsSync(transcriptPath)) {
        const stats = fs.statSync(transcriptPath);
        const mtimeMs = stats.mtime.getTime();
        const diffMs = Date.now() - mtimeMs;
        const isActuallyActive = diffMs < 3 * 60 * 1000; // active if modified within the last 3 minutes

        let stepDetails = "Idle";
        if (isActuallyActive) {
          try {
            const content = fs.readFileSync(transcriptPath, "utf-8").trim();
            const lines = content.split("\n").filter(Boolean);
            if (lines.length > 0) {
              const lastStep = JSON.parse(lines[lines.length - 1]);
              const stepIndex = lastStep.step_index ?? lines.length - 1;
              const stepType = lastStep.type || "THOUGHT";
              const toolCall = lastStep.tool_calls?.[0]?.name || "";
              stepDetails = `Step ${stepIndex} (${stepType})${toolCall ? `: running ${toolCall}` : ""}`;
            }
          } catch (e) {}
        } else {
          stepDetails = `Last active: ${formatTimestamp(mtimeMs)}`;
        }

        sessionEntries.push({
          workspace,
          convId,
          isActuallyActive,
          stepDetails,
          mtimeMs
        });
      }
    }

    // Sort: active sessions first, then by last modified descending
    sessionEntries.sort((a, b) => {
      if (a.isActuallyActive && !b.isActuallyActive) return -1;
      if (!a.isActuallyActive && b.isActuallyActive) return 1;
      return b.mtimeMs - a.mtimeMs;
    });

    if (sessionEntries.length > 0) {
      activeSessionHtml = sessionEntries
        .map((entry) => {
          const statusClass = entry.isActuallyActive ? "healthy" : "pending";
          const statusText = entry.isActuallyActive ? "Running" : "Idle";
          const pulseHtml = entry.isActuallyActive
            ? `<div class="agent-status-pulse"></div>`
            : `<div style="background-color: var(--text-secondary); width: 8px; height: 8px; border-radius: 50%;"></div>`;

          return `
            <div class="agent-status-card" style="margin-bottom: 0.75rem;">
              <div class="agent-status-left">
                ${pulseHtml}
                <div>
                  <div class="agent-status-title">Workspace: <span class="mono" style="color: var(--accent-cyan)">${escapeHtml(entry.workspace)}</span> <span class="mono" style="font-size: 0.75rem; opacity: 0.7;">(${entry.convId.slice(0, 8)})</span></div>
                  <div class="agent-status-step">${entry.stepDetails}</div>
                </div>
              </div>
              <span class="status-pill ${statusClass}">${statusText}</span>
            </div>
          `;
        })
        .join("");
    }

    // 2. Read history
    const historyFile = Bun.file(AGY_HISTORY_PATH);
    if (await historyFile.exists()) {
      const lines = (await historyFile.text()).trim().split("\n").filter(Boolean);
      const history = lines
        .slice(-10) // User requested last 10 agy prompts
        .map((line) => JSON.parse(line))
        .reverse();

      if (history.length > 0) {
        promptsHtml = `
          <div class="list-group">
            ${history
              .map(
                (item) => `
              <div class="list-item">
                <div class="list-item-header">
                  <span class="list-item-workspace">${escapeHtml(item.workspace || "/")}</span>
                  <span class="list-item-time">${formatTimestamp(item.timestamp)}</span>
                </div>
                <div class="list-item-content">${escapeHtml(item.display || "")}</div>
              </div>
            `
              )
              .join("")}
          </div>
        `;
      } else {
        promptsHtml = `
          <div class="empty-state">
            <div class="empty-state-icon">Ø</div>
            <div>No history found in history.jsonl</div>
          </div>
        `;
      }
    } else {
      promptsHtml = `
        <div class="empty-state">
          <div class="empty-state-icon">⚠</div>
          <div>history.jsonl file does not exist</div>
        </div>
      `;
    }
  } catch (err: any) {
    promptsHtml = `
      <div class="empty-state">
        <div class="empty-state-icon">⚠</div>
        <div>Error loading Antigravity data: ${err.message}</div>
      </div>
    `;
  }

  return `
    <div class="panel-header">
      <div class="panel-title">☄ Antigravity CLI</div>
      <div class="panel-badge">Log Source: history.jsonl</div>
    </div>
    <div class="panel-body">
      ${activeSessionHtml}
      ${promptsHtml}
    </div>
  `;
}

// Last-good cache for the remote outpost. If a poll returns nothing (outpost
// down, SSH re-auth pending, timeout), we surface the previous good snapshot
// labeled "stale" rather than dropping the outpost's containers entirely.
let lastGoodRemote: { containers: any[]; at: number } = { containers: [], at: 0 };

// Panel 2: Containers
async function renderContainersPanel(): Promise<string> {
  try {
    const [rawOutputLocal, rawOutputRemote] = await Promise.all([
      runCommand(["docker", "ps", "--format", "{{json .}}"]).catch((e) => {
        console.error("Local docker ps failed:", e);
        return "";
      }),
      runCommand([
        "ssh", "-o", "StrictHostKeyChecking=no", "-o", "BatchMode=yes",
        "-o", "ConnectTimeout=3", "root@100.108.148.18",
        "docker ps --format '{{json .}}'"
      ]).catch((e) => {
        console.error("Remote docker ps failed:", e);
        return "";
      })
    ]);

    const containersLocal = rawOutputLocal.trim().split("\n").filter(Boolean).map((line) => {
      try {
        return { ...JSON.parse(line), server: "cave" };
      } catch (e) {
        return null;
      }
    }).filter(Boolean) as any[];

    const freshRemote = rawOutputRemote.trim().split("\n").filter(Boolean).map((line) => {
      try {
        let cleanLine = line.trim();
        if (cleanLine.startsWith("'") && cleanLine.endsWith("'")) {
          cleanLine = cleanLine.slice(1, -1);
        }
        return { ...JSON.parse(cleanLine), server: "outpost" };
      } catch (e) {
        return null;
      }
    }).filter(Boolean) as any[];

    // Fresh poll succeeded → refresh cache. Failed/timed out → fall back to last good.
    let containersRemote = freshRemote;
    let remoteStale = false;
    if (freshRemote.length > 0) {
      lastGoodRemote = { containers: freshRemote, at: Date.now() };
    } else if (lastGoodRemote.containers.length > 0) {
      containersRemote = lastGoodRemote.containers;
      remoteStale = true;
    }

    const containers = [...containersLocal, ...containersRemote];

    if (containers.length === 0) {
      return `
        <div class="panel-header">
          <div class="panel-title">🐋 Container Health</div>
          <div class="panel-badge">docker ps</div>
        </div>
        <div class="panel-body">
          <div class="empty-state">
            <div class="empty-state-icon">Ø</div>
            <div>No running containers found</div>
          </div>
        </div>
      `;
    }

    const rows = containers
      .map((c) => {
        if (!c) return "";
        const isHealthy = c.Status?.includes("(healthy)") || c.Status?.includes("Up");
        const statusClass = isHealthy ? "healthy" : "unhealthy";
        const statusText = c.Status || c.State || "Unknown";
        const serverLabel = c.server === "cave" 
          ? `<span class="status-pill healthy" style="background-color: rgba(6, 182, 212, 0.15); color: var(--accent-cyan); border-color: var(--accent-cyan);">cave</span>`
          : `<span class="status-pill warning" style="background-color: rgba(245, 158, 11, 0.15); color: #f59e0b; border-color: #f59e0b;">outpost</span>`;

        return `
        <tr>
          <td>${serverLabel}</td>
          <td class="mono" style="color: var(--accent-cyan)">${c.ID}</td>
          <td style="font-weight: 500">${c.Names}</td>
          <td class="mono" style="font-size: 0.75rem; max-width: 150px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">${c.Image}</td>
          <td>
            <span class="status-pill ${statusClass}">${statusText}</span>
          </td>
        </tr>
      `;
      })
      .join("");

    const remoteBadge = remoteStale
      ? `<div class="panel-badge" style="color: #f59e0b; border-color: #f59e0b;" title="Outpost unreachable — showing last-known containers from ${formatTimestamp(lastGoodRemote.at)}">outpost: stale (${formatTimestamp(lastGoodRemote.at)})</div>`
      : "";
    return `
      <div class="panel-header">
        <div class="panel-title">🐋 Container Health</div>
        <div class="panel-badge">docker ps</div>
        ${remoteBadge}
      </div>
      <div class="panel-body">
        <table>
          <thead>
            <tr>
              <th>Node</th>
              <th>ID</th>
              <th>Name</th>
              <th>Image</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            ${rows}
          </tbody>
        </table>
      </div>
    `;
  } catch (err: any) {
    return `
      <div class="panel-header">
        <div class="panel-title">🐋 Container Health</div>
        <div class="panel-badge">docker ps</div>
      </div>
      <div class="panel-body">
        <div class="empty-state">
          <div class="empty-state-icon">⚠</div>
          <div>Error running docker ps: ${err.message}</div>
        </div>
      </div>
    `;
  }
}

// Panel 3: Hermes
async function renderHermesPanel(): Promise<string> {
  try {
    const file = Bun.file(HERMES_DB_PATH);
    if (!(await file.exists())) {
      return `
        <div class="panel-header">
          <div class="panel-title">🧠 Hermes Status</div>
          <div class="panel-badge">state.db</div>
        </div>
        <div class="panel-body">
          <div class="empty-state">
            <div class="empty-state-icon">⚠</div>
            <div>Hermes state.db not found at expected path</div>
          </div>
        </div>
      `;
    }

    const db = new Database(HERMES_DB_PATH, { readonly: true });
    const query = db.query(`
      SELECT id, model, started_at, ended_at, end_reason 
      FROM sessions 
      ORDER BY started_at DESC 
      LIMIT 5
    `);
    const sessions = query.all() as any[];
    db.close();

    if (sessions.length === 0) {
      return `
        <div class="panel-header">
          <div class="panel-title">🧠 Hermes Status</div>
          <div class="panel-badge">state.db</div>
        </div>
        <div class="panel-body">
          <div class="empty-state">
            <div class="empty-state-icon">Ø</div>
            <div>No Hermes sessions recorded</div>
          </div>
        </div>
      `;
    }

    const rows = sessions
      .map((s) => {
        const startedTime = s.started_at ? formatTimestamp(s.started_at * 1000) : "Unknown";
        const isActive = !s.ended_at;
        const statusClass = isActive ? "healthy" : "pending";
        const statusText = isActive ? "Active" : s.end_reason || "Ended";

        return `
        <tr>
          <td class="mono" style="color: var(--accent-purple)">${s.id?.slice(-8) || "N/A"}</td>
          <td style="font-weight: 500">${s.model || "Unknown"}</td>
          <td>${startedTime}</td>
          <td>
            <span class="status-pill ${statusClass}">${statusText}</span>
          </td>
        </tr>
      `;
      })
      .join("");

    return `
      <div class="panel-header">
        <div class="panel-title">🧠 Hermes Status</div>
        <div class="panel-badge">state.db</div>
      </div>
      <div class="panel-body">
        <table>
          <thead>
            <tr>
              <th>Session ID</th>
              <th>Model</th>
              <th>Started At</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            ${rows}
          </tbody>
        </table>
      </div>
    `;
  } catch (err: any) {
    return `
      <div class="panel-header">
        <div class="panel-title">🧠 Hermes Status</div>
        <div class="panel-badge">state.db</div>
      </div>
      <div class="panel-body">
        <div class="empty-state">
          <div class="empty-state-icon">⚠</div>
          <div>Error querying state.db: ${err.message}</div>
        </div>
      </div>
    `;
  }
}

// Panel 4: n8n
async function renderN8nPanel(): Promise<string> {
  let workflows: { name: string; active: boolean }[] = [];
  let source = "n8n API";

  try {
    // 1. Try to fetch from HTTP API
    const controller = new AbortController();
    const id = setTimeout(() => controller.abort(), 2000); // 2s timeout
    try {
      const n8nUrl = process.env.N8N_URL || "http://localhost:80";
      const headers: Record<string, string> = {};
      if (n8nUrl.includes("localhost") || n8nUrl.includes("127.0.0.1") || n8nUrl.includes("host.docker.internal")) {
        headers["Host"] = "flows.the40thieves.io";
      }
      if (process.env.N8N_API_KEY) {
        headers["X-N8N-API-KEY"] = process.env.N8N_API_KEY;
      }
      
      const res = await fetch(`${n8nUrl}/api/v1/workflows`, {
        headers,
        signal: controller.signal
      });
      clearTimeout(id);

      if (res.ok) {
        const data = await res.json() as any;
        if (data && Array.isArray(data.data)) {
          workflows = data.data.map((w: any) => ({
            name: w.name,
            active: !!w.active
          }));
        }
      } else {
        throw new Error(`n8n API returned status: ${res.status}`);
      }
    } catch (httpErr) {
      // 2. Fall back to Postgres direct query if HTTP fails or is unauthorized
      source = "Postgres DB";
      const dbQuery = `SELECT coalesce(json_agg(t), '[]'::json) FROM (SELECT name, active FROM workflow_entity) t;`;
      const pgOutput = await runCommand([
        "docker", "exec", "postgresql-tg33pj5jtjtgwxaixdph6pv9", 
        "psql", "-U", "jTKgJzI7OAXLrmq7", "-d", "n8n", "-t", "-A", "-c", dbQuery
      ]);
      
      const parsed = JSON.parse(pgOutput.trim());
      if (Array.isArray(parsed)) {
        workflows = parsed.map((w: any) => ({
          name: w.name,
          active: !!w.active
        }));
      }
    }

    if (workflows.length === 0) {
      return `
        <div class="panel-header">
          <div class="panel-title">⚡ n8n Workflows</div>
          <div class="panel-badge">Source: ${source}</div>
        </div>
        <div class="panel-body">
          <div class="empty-state">
            <div class="empty-state-icon">Ø</div>
            <div>No workflows found</div>
          </div>
        </div>
      `;
    }

    const rows = workflows
      .map((w) => {
        const statusClass = w.active ? "healthy" : "unhealthy";
        const statusText = w.active ? "Active" : "Inactive";

        return `
        <tr>
          <td style="font-weight: 500">${w.name}</td>
          <td>
            <span class="status-pill ${statusClass}">${statusText}</span>
          </td>
        </tr>
      `;
      })
      .join("");

    return `
      <div class="panel-header">
        <div class="panel-title">⚡ n8n Workflows</div>
        <div class="panel-badge">Source: ${source}</div>
      </div>
      <div class="panel-body">
        <table>
          <thead>
            <tr>
              <th>Workflow Name</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            ${rows}
          </tbody>
        </table>
      </div>
    `;
  } catch (err: any) {
    return `
      <div class="panel-header">
        <div class="panel-title">⚡ n8n Workflows</div>
        <div class="panel-badge">n8n API/DB</div>
      </div>
      <div class="panel-body">
        <div class="empty-state">
          <div class="empty-state-icon">⚠</div>
          <div>Error loading workflows: ${err.message}</div>
        </div>
      </div>
    `;
  }
}

// ----------------------------------------------------
// Routes
// ----------------------------------------------------

// API routes that swap via HTMX

app.get("/client.js", async (c) => {
  const js = await Bun.file(path.join(__dirname, "client.js")).text();
  return c.text(js, 200, { "Content-Type": "application/javascript" });
});
app.get("/api/agy", async (c) => {
  return c.html(await renderAgyPanel());
});

app.get("/api/containers", async (c) => {
  return c.html(await renderContainersPanel());
});

app.get("/api/hermes", async (c) => {
  return c.html(await renderHermesPanel());
});

app.get("/api/n8n", async (c) => {
  return c.html(await renderN8nPanel());
});

// Agent Console Chat Endpoints
app.post("/api/chat/agy", async (c) => {
  let body;
  try {
    body = await c.req.json();
  } catch (e) {
    return c.json({ error: "Invalid JSON body" }, 400);
  }
  const message = body?.message;
  if (!message) {
    return c.json({ error: "Message is required" }, 400);
  }

  const args = [
    "/home/ubuntu/.local/bin/agy",
    "--dangerously-skip-permissions",
    "--print",
    message
  ];

  const proc = Bun.spawn(args);

  return streamSSE(c, async (stream) => {
    const reader = proc.stdout.getReader();
    const decoder = new TextDecoder("utf-8");
    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        let chunk = decoder.decode(value);
        chunk = chunk.replace(/\x1B\[[0-9;]*[mGKHF]/g, "");
        if (chunk) {
          await stream.writeSSE({ data: chunk });
        }
      }
    } catch (err) {
      console.error("agy stream reading error:", err);
    } finally {
      try {
        proc.kill();
      } catch (e) {}
    }
    await stream.writeSSE({ data: "[DONE]" });
  });
});

app.post("/api/chat/hermes", async (c) => {
  let body;
  try {
    body = await c.req.json();
  } catch (e) {
    return c.json({ error: "Invalid JSON body" }, 400);
  }
  const message = body?.message;
  if (!message) {
    return c.json({ error: "Message is required" }, 400);
  }

  const proc = Bun.spawn([
    "/home/ubuntu/.local/bin/hermes",
    "-z",
    message
  ]);

  return streamSSE(c, async (stream) => {
    const reader = proc.stdout.getReader();
    const decoder = new TextDecoder("utf-8");
    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        let chunk = decoder.decode(value);
        chunk = chunk.replace(/\x1B\[[0-9;]*[mGKHF]/g, "");
        if (chunk) {
          await stream.writeSSE({ data: chunk });
        }
      }
    } catch (err) {
      console.error("hermes stream error:", err);
    } finally {
      try {
        proc.kill();
      } catch (e) {}
    }
    await stream.writeSSE({ data: "[DONE]" });
  });
});

// Full Dashboard Page
app.get("/", async (c) => {
  const agyContent = await renderAgyPanel();
  const containersContent = await renderContainersPanel();
  const hermesContent = await renderHermesPanel();
  const n8nContent = await renderN8nPanel();
  const lastUpdated = formatTimestamp(Date.now());

  const fullHtml = `
    <!DOCTYPE html>
    <html lang="en">
    <head>
      <meta charset="UTF-8">
      <meta name="viewport" content="width=device-width, initial-scale=1.0">
      <title>MORGIANA // Cave Status</title>
      <link rel="stylesheet" href="/styles.css?v=20260524">
      <script src="https://unpkg.com/htmx.org@1.9.12"></script>
    </head>
    <body>
      <div class="container">
        <header>
          <div class="title-section">
            <div class="pulse-beacon"></div>
            <div>
              <h1>MORGIANA</h1>
              <div class="subtitle">cave status dashboard</div>
            </div>
          </div>
          <div class="last-updated" id="last-updated-time">
            Last Updated: ${lastUpdated}
          </div>
        </header>

        <div class="grid">
          <!-- Panel 1: Antigravity -->
          <div class="panel" id="panel-agy" 
               hx-get="/api/agy" 
               hx-trigger="every 30s" 
               hx-swap="innerHTML">
            ${agyContent}
          </div>

          <!-- Panel 2: Containers -->
          <div class="panel" id="panel-containers" 
               hx-get="/api/containers" 
               hx-trigger="every 30s" 
               hx-swap="innerHTML">
            ${containersContent}
          </div>

          <!-- Panel 3: Hermes -->
          <div class="panel" id="panel-hermes" 
               hx-get="/api/hermes" 
               hx-trigger="every 30s" 
               hx-swap="innerHTML">
            ${hermesContent}
          </div>

          <!-- Panel 4: n8n -->
          <div class="panel" id="panel-n8n" 
               hx-get="/api/n8n" 
               hx-trigger="every 30s" 
               hx-swap="innerHTML">
            ${n8nContent}
          </div>
        </div>

        <!-- Panel 5: Agent Console -->
        <div class="panel panel-full" id="panel-agent-console">
          <div class="panel-header">
            <div class="console-tabs">
              <button class="tab-btn active" data-tab="agy">Antigravity</button>
              <button class="tab-btn" data-tab="hermes">Hermes</button>
            </div>
            <div class="panel-badge">Agent Console</div>
          </div>
          <div class="panel-body console-panel-body">
            <!-- Tab 1: Antigravity -->
            <div id="tab-content-agy" class="tab-content active" style="display: flex;">
              <div class="response-area" id="response-agy"></div>
              <div class="thinking-indicator" id="thinking-agy" style="display: none;">
                <div class="thinking-dot"></div>
                <div class="thinking-dot"></div>
                <div class="thinking-dot"></div>
                <span>thinking...</span>
              </div>
              <div class="input-row">
                <input type="text" class="console-input" id="input-agy" placeholder="Send a message to Antigravity...">
                <button class="send-btn" id="btn-agy">Send</button>
              </div>
            </div>

            <!-- Tab 2: Hermes -->
            <div id="tab-content-hermes" class="tab-content" style="display: none;">
              <div class="response-area" id="response-hermes"></div>
              <div class="thinking-indicator" id="thinking-hermes" style="display: none;">
                <div class="thinking-dot"></div>
                <div class="thinking-dot"></div>
                <div class="thinking-dot"></div>
                <span>thinking...</span>
              </div>
              <div class="input-row">
                <input type="text" class="console-input" id="input-hermes" placeholder="Send a message to Hermes...">
                <button class="send-btn" id="btn-hermes">Send</button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <script src="/client.js"></script>
    </body>
    </html>
  `;

  return c.html(fullHtml);
});

// Start Server
console.log("Starting MORGIANA v0 on port 3000...");
export default {
  port: 3000,
  fetch: app.fetch,
  idleTimeout: 120,
};
