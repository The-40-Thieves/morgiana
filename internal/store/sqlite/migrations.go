package sqlite

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS nodes (
  workspace_id    TEXT NOT NULL DEFAULT 'default',
  id              TEXT NOT NULL,
  name            TEXT NOT NULL,
  os              TEXT NOT NULL,
  arch            TEXT NOT NULL,
  region          TEXT,
  transport       TEXT,
  rtt_ms          INTEGER DEFAULT 0,
  status          TEXT NOT NULL,
  cpu_pct         REAL DEFAULT 0,
  ram_used_mb     INTEGER DEFAULT 0,
  ram_total_mb    INTEGER DEFAULT 0,
  gpu_json        TEXT,
  disks_json      TEXT,
  containers_json TEXT,
  manifest_hash   TEXT,
  pubkey          TEXT,
  last_seen_at    INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS agents (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  provider       TEXT NOT NULL,
  node_id        TEXT,
  workspace_path TEXT,
  project_id     TEXT,
  session_ref    TEXT,
  parent_id      TEXT,
  status         TEXT NOT NULL,
  current_step   TEXT,
  current_tool   TEXT,
  checkpoint_sha TEXT,
  started_at     INTEGER DEFAULT 0,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS ai_workloads (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  kind         TEXT NOT NULL,
  provider     TEXT NOT NULL,
  node_id      TEXT,
  model        TEXT,
  queue_depth  INTEGER DEFAULT 0,
  status       TEXT NOT NULL,
  hourly_usd   REAL DEFAULT 0,
  meta_json    TEXT,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS jobs (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  kind         TEXT NOT NULL,
  provider     TEXT NOT NULL,
  node_id      TEXT,
  title        TEXT NOT NULL,
  status       TEXT NOT NULL,
  pid          INTEGER DEFAULT 0,
  cost_usd     REAL DEFAULT 0,
  started_at   INTEGER DEFAULT 0,
  ended_at     INTEGER DEFAULT 0,
  next_run_at  INTEGER DEFAULT 0,
  log_ref      TEXT,
  meta_json    TEXT,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS projects (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  name           TEXT NOT NULL,
  stage          TEXT NOT NULL,
  default_branch TEXT,
  worktrees_json TEXT,
  ci_status      TEXT,
  deploy_json    TEXT,
  profile_tags   TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS tickets (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  provider     TEXT NOT NULL,
  external_key TEXT NOT NULL,
  project_id   TEXT,
  title        TEXT NOT NULL,
  status       TEXT NOT NULL,
  priority     INTEGER DEFAULT 0,
  cycle        TEXT,
  url          TEXT,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS pull_requests (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  project_id     TEXT NOT NULL,
  number         INTEGER NOT NULL,
  title          TEXT NOT NULL,
  branch         TEXT,
  author         TEXT,
  bucket         TEXT NOT NULL,
  ci_status      TEXT,
  review_status  TEXT,
  diff_stats     TEXT,
  review_summary TEXT,
  url            TEXT,
  updated_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS cloud_resources (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  provider     TEXT NOT NULL,
  region       TEXT,
  kind         TEXT NOT NULL,
  spec         TEXT,
  state        TEXT NOT NULL,
  hourly_usd   REAL DEFAULT 0,
  mtd_usd      REAL DEFAULT 0,
  credit_pool  TEXT,
  node_id      TEXT,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS cost_ledger (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  workspace_id    TEXT NOT NULL DEFAULT 'default',
  ts              INTEGER NOT NULL,
  dedup_key       TEXT NOT NULL,
  category        TEXT NOT NULL,
  provider        TEXT NOT NULL,
  model_or_sku    TEXT,
  in_tok          INTEGER DEFAULT 0,
  out_tok         INTEGER DEFAULT 0,
  reasoning_tok   INTEGER DEFAULT 0,
  cache_read_tok  INTEGER DEFAULT 0,
  cache_write_tok INTEGER DEFAULT 0,
  cache_ttl       TEXT,
  billing_bucket  TEXT NOT NULL,
  amount_usd      REAL NOT NULL DEFAULT 0,
  quota_units     REAL DEFAULT 0,
  node_id         TEXT,
  project_id      TEXT,
  ticket_id       TEXT,
  agent_run_id    TEXT,
  UNIQUE (workspace_id, dedup_key)
);

CREATE TABLE IF NOT EXISTS attention_items (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  severity     TEXT NOT NULL,
  kind         TEXT NOT NULL,
  source_kind  TEXT,
  source_id    TEXT,
  summary      TEXT NOT NULL,
  actions_json TEXT,
  created_at   INTEGER NOT NULL,
  acked_at     INTEGER DEFAULT 0,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS approvals (
  workspace_id  TEXT NOT NULL DEFAULT 'default',
  id            TEXT NOT NULL,
  actor_id      TEXT NOT NULL,
  surface       TEXT NOT NULL,
  target_node   TEXT NOT NULL,
  target_name   TEXT NOT NULL,
  action        TEXT NOT NULL,
  argv_json     TEXT NOT NULL,
  cwd           TEXT,
  policy_rule   TEXT,
  estimated_usd REAL DEFAULT 0,
  status        TEXT NOT NULL,
  decided_by    TEXT,
  approval_sig  TEXT,
  expires_at    INTEGER NOT NULL,
  created_at    INTEGER NOT NULL,
  decided_at    INTEGER DEFAULT 0,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS provenance_log (
  seq           INTEGER PRIMARY KEY AUTOINCREMENT,
  workspace_id  TEXT NOT NULL DEFAULT 'default',
  ts            INTEGER NOT NULL,
  actor_kind    TEXT NOT NULL,
  actor_id      TEXT NOT NULL,
  surface       TEXT NOT NULL,
  action        TEXT NOT NULL,
  resource_kind TEXT,
  resource_id   TEXT,
  policy_result TEXT,
  approval_id   TEXT,
  payload_json  TEXT NOT NULL,
  prev_hash     TEXT NOT NULL,
  entry_hash    TEXT NOT NULL,
  hub_sig       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS edges (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  from_kind    TEXT NOT NULL,
  from_id      TEXT NOT NULL,
  relation     TEXT NOT NULL,
  to_kind      TEXT NOT NULL,
  to_id        TEXT NOT NULL,
  created_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, from_kind, from_id, relation, to_kind, to_id)
);
CREATE INDEX IF NOT EXISTS idx_edges_reverse ON edges (workspace_id, to_kind, to_id, relation);

CREATE TABLE IF NOT EXISTS presence_state (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  user_id      TEXT NOT NULL,
  profile      TEXT NOT NULL,
  source       TEXT NOT NULL,
  timezone     TEXT NOT NULL,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, user_id)
);

CREATE TABLE IF NOT EXISTS api_tokens (
  workspace_id   TEXT NOT NULL DEFAULT 'default',
  id             TEXT NOT NULL,
  name           TEXT NOT NULL,
  token_sha256   TEXT NOT NULL UNIQUE,
  principal_kind TEXT NOT NULL,
  scopes_json    TEXT NOT NULL,
  nodes_json     TEXT,
  repos_json     TEXT,
  max_usd        REAL DEFAULT 0,
  expires_at     INTEGER DEFAULT 0,
  revoked_at     INTEGER DEFAULT 0,
  created_at     INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE TABLE IF NOT EXISTS saved_views (
  workspace_id TEXT NOT NULL DEFAULT 'default',
  id           TEXT NOT NULL,
  name         TEXT NOT NULL,
  a2ui_json    TEXT NOT NULL,
  profile_tags TEXT,
  created_at   INTEGER NOT NULL,
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (workspace_id, id)
);

CREATE VIRTUAL TABLE IF NOT EXISTS search_fts USING fts5(
  workspace_id UNINDEXED,
  kind UNINDEXED,
  entity_id UNINDEXED,
  title,
  body
);
`
