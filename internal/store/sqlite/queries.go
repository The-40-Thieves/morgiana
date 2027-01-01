package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/cost"
)

func (d *DB) UpsertAgentRun(ctx context.Context, a core.AgentRun) error {
	a.WorkspaceID = ws(ctx, a.WorkspaceID)
	if a.UpdatedAt == 0 {
		a.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO agents (
			workspace_id, id, provider, node_id, workspace_path, project_id, session_ref,
			parent_id, status, current_step, current_tool, checkpoint_sha, started_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			provider=excluded.provider, node_id=excluded.node_id, workspace_path=excluded.workspace_path,
			project_id=excluded.project_id, session_ref=excluded.session_ref, parent_id=excluded.parent_id,
			status=excluded.status, current_step=excluded.current_step, current_tool=excluded.current_tool,
			checkpoint_sha=excluded.checkpoint_sha, updated_at=excluded.updated_at`,
		a.WorkspaceID, a.ID, a.Provider, a.NodeID, a.WorkspacePath, a.ProjectID, a.SessionRef,
		a.ParentID, a.Status, a.CurrentStep, a.CurrentTool, a.CheckpointSHA, a.StartedAt, a.UpdatedAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "agent", a.ID, a.Provider+" "+a.ID, a.CurrentStep+" "+a.ProjectID+" "+a.Status)
	}
	return err
}

func (d *DB) ListAgentRuns(ctx context.Context) ([]core.AgentRun, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, provider, node_id, workspace_path, project_id, session_ref,
		       parent_id, status, current_step, current_tool, checkpoint_sha, started_at, updated_at
		FROM agents WHERE workspace_id = ? ORDER BY updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.AgentRun, 0)
	for rows.Next() {
		var a core.AgentRun
		var nid, wp, pid, sr, par, step, tool, chk sql.NullString
		if err := rows.Scan(
			&a.WorkspaceID, &a.ID, &a.Provider, &nid, &wp, &pid, &sr,
			&par, &a.Status, &step, &tool, &chk, &a.StartedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		a.NodeID, a.WorkspacePath, a.ProjectID, a.SessionRef = nid.String, wp.String, pid.String, sr.String
		a.ParentID, a.CurrentStep, a.CurrentTool, a.CheckpointSHA = par.String, step.String, tool.String, chk.String
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) UpsertAIWorkload(ctx context.Context, w core.AIWorkload) error {
	w.WorkspaceID = ws(ctx, w.WorkspaceID)
	if w.UpdatedAt == 0 {
		w.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO ai_workloads (
			workspace_id, id, kind, provider, node_id, model, queue_depth, status, hourly_usd, meta_json, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			kind=excluded.kind, provider=excluded.provider, node_id=excluded.node_id, model=excluded.model,
			queue_depth=excluded.queue_depth, status=excluded.status, hourly_usd=excluded.hourly_usd,
			meta_json=excluded.meta_json, updated_at=excluded.updated_at`,
		w.WorkspaceID, w.ID, w.Kind, w.Provider, w.NodeID, w.Model, w.QueueDepth, w.Status,
		cost.SanitizeFloat(w.HourlyUSD), marshalJSON(w.Meta), w.UpdatedAt,
	)
	return err
}

func (d *DB) ListAIWorkloads(ctx context.Context) ([]core.AIWorkload, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, kind, provider, node_id, model, queue_depth, status, hourly_usd, meta_json, updated_at
		FROM ai_workloads WHERE workspace_id = ? ORDER BY updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.AIWorkload, 0)
	for rows.Next() {
		var w core.AIWorkload
		var nid, model, meta sql.NullString
		if err := rows.Scan(&w.WorkspaceID, &w.ID, &w.Kind, &w.Provider, &nid, &model, &w.QueueDepth, &w.Status, &w.HourlyUSD, &meta, &w.UpdatedAt); err != nil {
			return nil, err
		}
		w.NodeID, w.Model = nid.String, model.String
		unmarshalJSON(meta, &w.Meta)
		out = append(out, w)
	}
	return out, rows.Err()
}

func (d *DB) UpsertJob(ctx context.Context, j core.Job) error {
	j.WorkspaceID = ws(ctx, j.WorkspaceID)
	if j.UpdatedAt == 0 {
		j.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO jobs (
			workspace_id, id, kind, provider, node_id, title, status, pid, cost_usd,
			started_at, ended_at, next_run_at, log_ref, meta_json, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			kind=excluded.kind, provider=excluded.provider, node_id=excluded.node_id, title=excluded.title,
			status=excluded.status, pid=excluded.pid, cost_usd=excluded.cost_usd, started_at=excluded.started_at,
			ended_at=excluded.ended_at, next_run_at=excluded.next_run_at, log_ref=excluded.log_ref,
			meta_json=excluded.meta_json, updated_at=excluded.updated_at`,
		j.WorkspaceID, j.ID, j.Kind, j.Provider, j.NodeID, j.Title, j.Status, j.PID, cost.SanitizeFloat(j.CostUSD),
		j.StartedAt, j.EndedAt, j.NextRunAt, j.LogRef, marshalJSON(j.Meta), j.UpdatedAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "job", j.ID, j.Title, j.Provider+" "+j.Status)
	}
	return err
}

func (d *DB) ListJobs(ctx context.Context) ([]core.Job, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, kind, provider, node_id, title, status, pid, cost_usd,
		       started_at, ended_at, next_run_at, log_ref, meta_json, updated_at
		FROM jobs WHERE workspace_id = ? ORDER BY updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Job, 0)
	for rows.Next() {
		var j core.Job
		var nid, logRef, meta sql.NullString
		if err := rows.Scan(&j.WorkspaceID, &j.ID, &j.Kind, &j.Provider, &nid, &j.Title, &j.Status, &j.PID, &j.CostUSD,
			&j.StartedAt, &j.EndedAt, &j.NextRunAt, &logRef, &meta, &j.UpdatedAt); err != nil {
			return nil, err
		}
		j.NodeID, j.LogRef = nid.String, logRef.String
		unmarshalJSON(meta, &j.Meta)
		out = append(out, j)
	}
	return out, rows.Err()
}

func (d *DB) UpsertProject(ctx context.Context, p core.Project) error {
	p.WorkspaceID = ws(ctx, p.WorkspaceID)
	if p.UpdatedAt == 0 {
		p.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO projects (
			workspace_id, id, name, stage, default_branch, worktrees_json, ci_status, deploy_json, profile_tags, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			name=excluded.name, stage=excluded.stage, default_branch=excluded.default_branch,
			worktrees_json=excluded.worktrees_json, ci_status=excluded.ci_status, deploy_json=excluded.deploy_json,
			profile_tags=excluded.profile_tags, updated_at=excluded.updated_at`,
		p.WorkspaceID, p.ID, p.Name, p.Stage, p.DefaultBranch, marshalJSON(p.Worktrees), p.CIStatus,
		marshalJSON(p.Deploy), marshalJSON(p.ProfileTags), p.UpdatedAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "project", p.ID, p.Name, p.Stage+" "+p.CIStatus)
	}
	return err
}

func (d *DB) ListProjects(ctx context.Context) ([]core.Project, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, name, stage, default_branch, worktrees_json, ci_status, deploy_json, profile_tags, updated_at
		FROM projects WHERE workspace_id = ? ORDER BY name ASC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Project, 0)
	for rows.Next() {
		var p core.Project
		var db, wt, ci, dep, tags sql.NullString
		if err := rows.Scan(&p.WorkspaceID, &p.ID, &p.Name, &p.Stage, &db, &wt, &ci, &dep, &tags, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.DefaultBranch, p.CIStatus = db.String, ci.String
		unmarshalJSON(wt, &p.Worktrees)
		unmarshalJSON(dep, &p.Deploy)
		unmarshalJSON(tags, &p.ProfileTags)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (d *DB) UpsertTicket(ctx context.Context, t core.Ticket) error {
	t.WorkspaceID = ws(ctx, t.WorkspaceID)
	if t.UpdatedAt == 0 {
		t.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO tickets (
			workspace_id, id, provider, external_key, project_id, title, status, priority, cycle, url, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			provider=excluded.provider, external_key=excluded.external_key, project_id=excluded.project_id,
			title=excluded.title, status=excluded.status, priority=excluded.priority, cycle=excluded.cycle,
			url=excluded.url, updated_at=excluded.updated_at`,
		t.WorkspaceID, t.ID, t.Provider, t.ExternalKey, t.ProjectID, t.Title, t.Status, t.Priority, t.Cycle, t.URL, t.UpdatedAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "ticket", t.ID, t.ExternalKey+" "+t.Title, t.Provider+" "+t.Status)
	}
	return err
}

func (d *DB) ListTickets(ctx context.Context) ([]core.Ticket, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, provider, external_key, project_id, title, status, priority, cycle, url, updated_at
		FROM tickets WHERE workspace_id = ? ORDER BY priority DESC, updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Ticket, 0)
	for rows.Next() {
		var t core.Ticket
		var pid, cyc, url sql.NullString
		if err := rows.Scan(&t.WorkspaceID, &t.ID, &t.Provider, &t.ExternalKey, &pid, &t.Title, &t.Status, &t.Priority, &cyc, &url, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.ProjectID, t.Cycle, t.URL = pid.String, cyc.String, url.String
		out = append(out, t)
	}
	return out, rows.Err()
}

func (d *DB) UpsertPullRequest(ctx context.Context, pr core.PullRequest) error {
	pr.WorkspaceID = ws(ctx, pr.WorkspaceID)
	if pr.UpdatedAt == 0 {
		pr.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO pull_requests (
			workspace_id, id, project_id, number, title, branch, author, bucket,
			ci_status, review_status, diff_stats, review_summary, url, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			title=excluded.title, branch=excluded.branch, author=excluded.author, bucket=excluded.bucket,
			ci_status=excluded.ci_status, review_status=excluded.review_status, diff_stats=excluded.diff_stats,
			review_summary=excluded.review_summary, url=excluded.url, updated_at=excluded.updated_at`,
		pr.WorkspaceID, pr.ID, pr.ProjectID, pr.Number, pr.Title, pr.Branch, pr.Author, pr.Bucket,
		pr.CIStatus, pr.ReviewStatus, pr.DiffStats, pr.ReviewSummary, pr.URL, pr.UpdatedAt,
	)
	if err == nil {
		_ = d.IndexSearch(ctx, "pr", pr.ID, fmt.Sprintf("#%d %s", pr.Number, pr.Title), pr.ProjectID+" "+pr.Branch+" "+pr.Bucket)
	}
	return err
}

func (d *DB) ListPullRequests(ctx context.Context) ([]core.PullRequest, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, project_id, number, title, branch, author, bucket,
		       ci_status, review_status, diff_stats, review_summary, url, updated_at
		FROM pull_requests WHERE workspace_id = ? ORDER BY updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.PullRequest, 0)
	for rows.Next() {
		var pr core.PullRequest
		var br, au, ci, rs, ds, rsum, url sql.NullString
		if err := rows.Scan(&pr.WorkspaceID, &pr.ID, &pr.ProjectID, &pr.Number, &pr.Title, &br, &au, &pr.Bucket,
			&ci, &rs, &ds, &rsum, &url, &pr.UpdatedAt); err != nil {
			return nil, err
		}
		pr.Branch, pr.Author, pr.CIStatus, pr.ReviewStatus = br.String, au.String, ci.String, rs.String
		pr.DiffStats, pr.ReviewSummary, pr.URL = ds.String, rsum.String, url.String
		out = append(out, pr)
	}
	return out, rows.Err()
}

func (d *DB) UpsertCloudResource(ctx context.Context, c core.CloudResource) error {
	c.WorkspaceID = ws(ctx, c.WorkspaceID)
	if c.UpdatedAt == 0 {
		c.UpdatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO cloud_resources (
			workspace_id, id, provider, region, kind, spec, state, hourly_usd, mtd_usd, credit_pool, node_id, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			provider=excluded.provider, region=excluded.region, kind=excluded.kind, spec=excluded.spec,
			state=excluded.state, hourly_usd=excluded.hourly_usd, mtd_usd=excluded.mtd_usd,
			credit_pool=excluded.credit_pool, node_id=excluded.node_id, updated_at=excluded.updated_at`,
		c.WorkspaceID, c.ID, c.Provider, c.Region, c.Kind, c.Spec, c.State,
		cost.SanitizeFloat(c.HourlyUSD), cost.SanitizeFloat(c.MTDUSD), c.CreditPool, c.NodeID, c.UpdatedAt,
	)
	return err
}

func (d *DB) ListCloudResources(ctx context.Context) ([]core.CloudResource, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, provider, region, kind, spec, state, hourly_usd, mtd_usd, credit_pool, node_id, updated_at
		FROM cloud_resources WHERE workspace_id = ? ORDER BY provider ASC, id ASC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.CloudResource, 0)
	for rows.Next() {
		var c core.CloudResource
		var reg, spec, pool, nid sql.NullString
		if err := rows.Scan(&c.WorkspaceID, &c.ID, &c.Provider, &reg, &c.Kind, &spec, &c.State, &c.HourlyUSD, &c.MTDUSD, &pool, &nid, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Region, c.Spec, c.CreditPool, c.NodeID = reg.String, spec.String, pool.String, nid.String
		out = append(out, c)
	}
	return out, rows.Err()
}

// RecordCost inserts idempotently using UNIQUE(workspace_id, dedup_key).
func (d *DB) RecordCost(ctx context.Context, e core.CostEntry) (bool, error) {
	e.WorkspaceID = ws(ctx, e.WorkspaceID)
	if e.DedupKey == "" {
		return false, fmt.Errorf("%w: dedup_key required", core.ErrInvalidInput)
	}
	if e.TS == 0 {
		e.TS = time.Now().Unix()
	}
	res, err := d.sql.ExecContext(ctx, `
		INSERT OR IGNORE INTO cost_ledger (
			workspace_id, ts, dedup_key, category, provider, model_or_sku,
			in_tok, out_tok, reasoning_tok, cache_read_tok, cache_write_tok, cache_ttl,
			billing_bucket, amount_usd, quota_units, node_id, project_id, ticket_id, agent_run_id
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		e.WorkspaceID, e.TS, e.DedupKey, e.Category, e.Provider, e.ModelOrSKU,
		cost.SanitizeTokens(e.InTok), cost.SanitizeTokens(e.OutTok), cost.SanitizeTokens(e.ReasoningTok),
		cost.SanitizeTokens(e.CacheReadTok), cost.SanitizeTokens(e.CacheWriteTok), e.CacheTTL,
		e.BillingBucket, cost.SanitizeFloat(e.AmountUSD), cost.SanitizeFloat(e.QuotaUnits),
		e.NodeID, e.ProjectID, e.TicketID, e.AgentRunID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (d *DB) ListCosts(ctx context.Context, limit int) ([]core.CostEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.sql.QueryContext(ctx, `
		SELECT id, workspace_id, ts, dedup_key, category, provider, model_or_sku,
		       in_tok, out_tok, reasoning_tok, cache_read_tok, cache_write_tok, cache_ttl,
		       billing_bucket, amount_usd, quota_units, node_id, project_id, ticket_id, agent_run_id
		FROM cost_ledger WHERE workspace_id = ? ORDER BY ts DESC LIMIT ?`,
		auth.WorkspaceID(ctx), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.CostEntry, 0)
	for rows.Next() {
		var e core.CostEntry
		var sku, ttl, nid, pid, tid, aid sql.NullString
		if err := rows.Scan(&e.ID, &e.WorkspaceID, &e.TS, &e.DedupKey, &e.Category, &e.Provider, &sku,
			&e.InTok, &e.OutTok, &e.ReasoningTok, &e.CacheReadTok, &e.CacheWriteTok, &ttl,
			&e.BillingBucket, &e.AmountUSD, &e.QuotaUnits, &nid, &pid, &tid, &aid); err != nil {
			return nil, err
		}
		e.ModelOrSKU, e.CacheTTL, e.NodeID, e.ProjectID, e.TicketID, e.AgentRunID =
			sku.String, ttl.String, nid.String, pid.String, tid.String, aid.String
		out = append(out, e)
	}
	return out, rows.Err()
}

func (d *DB) GetCostSummary(ctx context.Context) (core.CostSummary, error) {
	entries, err := d.ListCosts(ctx, 500)
	if err != nil {
		return core.CostSummary{}, err
	}
	return cost.Summarize(entries), nil
}

func (d *DB) UpsertAttention(ctx context.Context, a core.AttentionItem) error {
	a.WorkspaceID = ws(ctx, a.WorkspaceID)
	if a.CreatedAt == 0 {
		a.CreatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO attention_items (
			workspace_id, id, severity, kind, source_kind, source_id, summary, actions_json, created_at, acked_at
		) VALUES (?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			severity=excluded.severity, summary=excluded.summary, actions_json=excluded.actions_json`,
		a.WorkspaceID, a.ID, a.Severity, a.Kind, a.SourceKind, a.SourceID, a.Summary, marshalJSON(a.Actions), a.CreatedAt, a.AckedAt,
	)
	return err
}

func (d *DB) ListAttention(ctx context.Context, includeAcked bool) ([]core.AttentionItem, error) {
	q := `SELECT workspace_id, id, severity, kind, source_kind, source_id, summary, actions_json, created_at, acked_at
	      FROM attention_items WHERE workspace_id = ?`
	if !includeAcked {
		q += ` AND acked_at = 0`
	}
	q += ` ORDER BY created_at DESC`
	rows, err := d.sql.QueryContext(ctx, q, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.AttentionItem, 0)
	for rows.Next() {
		var a core.AttentionItem
		var sk, sid, acts sql.NullString
		if err := rows.Scan(&a.WorkspaceID, &a.ID, &a.Severity, &a.Kind, &sk, &sid, &a.Summary, &acts, &a.CreatedAt, &a.AckedAt); err != nil {
			return nil, err
		}
		a.SourceKind, a.SourceID = sk.String, sid.String
		unmarshalJSON(acts, &a.Actions)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) AckAttention(ctx context.Context, id string, ts int64) error {
	res, err := d.sql.ExecContext(ctx,
		`UPDATE attention_items SET acked_at = ? WHERE workspace_id = ? AND id = ?`,
		ts, auth.WorkspaceID(ctx), id,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return core.ErrNotFound
	}
	return nil
}

func (d *DB) CreateApproval(ctx context.Context, a core.Approval) error {
	a.WorkspaceID = ws(ctx, a.WorkspaceID)
	if a.CreatedAt == 0 {
		a.CreatedAt = time.Now().Unix()
	}
	if a.Status == "" {
		a.Status = "pending"
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO approvals (
			workspace_id, id, actor_id, surface, target_node, target_name, action,
			argv_json, cwd, policy_rule, estimated_usd, status, expires_at, created_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.WorkspaceID, a.ID, a.ActorID, a.Surface, a.TargetNode, a.TargetName, a.Action,
		marshalJSON(a.Argv), a.Cwd, a.PolicyRule, cost.SanitizeFloat(a.EstimatedUSD), a.Status, a.ExpiresAt, a.CreatedAt,
	)
	return err
}

func (d *DB) GetApproval(ctx context.Context, id string) (*core.Approval, error) {
	var a core.Approval
	var argv, cwd, rule, decBy, sig sql.NullString
	err := d.sql.QueryRowContext(ctx, `
		SELECT workspace_id, id, actor_id, surface, target_node, target_name, action,
		       argv_json, cwd, policy_rule, estimated_usd, status, decided_by, approval_sig,
		       expires_at, created_at, decided_at
		FROM approvals WHERE workspace_id = ? AND id = ?`,
		auth.WorkspaceID(ctx), id,
	).Scan(&a.WorkspaceID, &a.ID, &a.ActorID, &a.Surface, &a.TargetNode, &a.TargetName, &a.Action,
		&argv, &cwd, &rule, &a.EstimatedUSD, &a.Status, &decBy, &sig, &a.ExpiresAt, &a.CreatedAt, &a.DecidedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	unmarshalJSON(argv, &a.Argv)
	a.Cwd, a.PolicyRule, a.DecidedBy, a.ApprovalSig = cwd.String, rule.String, decBy.String, sig.String
	return &a, nil
}

func (d *DB) ListApprovals(ctx context.Context) ([]core.Approval, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, actor_id, surface, target_node, target_name, action,
		       argv_json, cwd, policy_rule, estimated_usd, status, decided_by, approval_sig,
		       expires_at, created_at, decided_at
		FROM approvals WHERE workspace_id = ? ORDER BY created_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Approval, 0)
	for rows.Next() {
		var a core.Approval
		var argv, cwd, rule, decBy, sig sql.NullString
		if err := rows.Scan(&a.WorkspaceID, &a.ID, &a.ActorID, &a.Surface, &a.TargetNode, &a.TargetName, &a.Action,
			&argv, &cwd, &rule, &a.EstimatedUSD, &a.Status, &decBy, &sig, &a.ExpiresAt, &a.CreatedAt, &a.DecidedAt); err != nil {
			return nil, err
		}
		unmarshalJSON(argv, &a.Argv)
		a.Cwd, a.PolicyRule, a.DecidedBy, a.ApprovalSig = cwd.String, rule.String, decBy.String, sig.String
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) DecideApproval(ctx context.Context, id, status, decidedBy, sig string, decidedAt int64) (*core.Approval, error) {
	res, err := d.sql.ExecContext(ctx, `
		UPDATE approvals
		SET status = ?, decided_by = ?, approval_sig = ?, decided_at = ?
		WHERE workspace_id = ? AND id = ? AND status = 'pending'`,
		status, decidedBy, sig, decidedAt, auth.WorkspaceID(ctx), id,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, core.ErrNotFound
	}
	return d.GetApproval(ctx, id)
}

func (d *DB) AddEdge(ctx context.Context, e core.Edge) error {
	e.WorkspaceID = ws(ctx, e.WorkspaceID)
	if e.CreatedAt == 0 {
		e.CreatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT OR IGNORE INTO edges (workspace_id, from_kind, from_id, relation, to_kind, to_id, created_at)
		VALUES (?,?,?,?,?,?,?)`,
		e.WorkspaceID, e.FromKind, e.FromID, e.Relation, e.ToKind, e.ToID, e.CreatedAt,
	)
	return err
}

func (d *DB) TraceLineage(ctx context.Context, kind, id string, maxDepth int) ([]core.Edge, error) {
	if maxDepth <= 0 || maxDepth > 8 {
		maxDepth = 5
	}
	rows, err := d.sql.QueryContext(ctx, `
		WITH RECURSIVE walk(from_kind, from_id, relation, to_kind, to_id, depth, created_at) AS (
			SELECT from_kind, from_id, relation, to_kind, to_id, 1, created_at
			FROM edges
			WHERE workspace_id = ? AND from_kind = ? AND from_id = ?
			UNION ALL
			SELECT e.from_kind, e.from_id, e.relation, e.to_kind, e.to_id, w.depth + 1, e.created_at
			FROM edges e
			JOIN walk w ON e.from_kind = w.to_kind AND e.from_id = w.to_id
			WHERE e.workspace_id = ? AND w.depth < ?
		)
		SELECT DISTINCT from_kind, from_id, relation, to_kind, to_id, depth, created_at
		FROM walk ORDER BY depth ASC`,
		auth.WorkspaceID(ctx), kind, id, auth.WorkspaceID(ctx), maxDepth,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.Edge, 0)
	for rows.Next() {
		var e core.Edge
		e.WorkspaceID = auth.WorkspaceID(ctx)
		if err := rows.Scan(&e.FromKind, &e.FromID, &e.Relation, &e.ToKind, &e.ToID, &e.Depth, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (d *DB) IndexSearch(ctx context.Context, kind, entityID, title, body string) error {
	w := auth.WorkspaceID(ctx)
	_, _ = d.sql.ExecContext(ctx, `DELETE FROM search_fts WHERE workspace_id = ? AND kind = ? AND entity_id = ?`, w, kind, entityID)
	_, err := d.sql.ExecContext(ctx, `INSERT INTO search_fts (workspace_id, kind, entity_id, title, body) VALUES (?,?,?,?,?)`,
		w, kind, entityID, title, body)
	return err
}

func (d *DB) Search(ctx context.Context, query string, limit int) ([]core.SearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []core.SearchHit{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	// Quote user terms cleanly so FTS5 syntax errors never break searches.
	safe := `"` + strings.ReplaceAll(q, `"`, `""`) + `"*`
	rows, err := d.sql.QueryContext(ctx, `
		SELECT kind, entity_id, title, body
		FROM search_fts
		WHERE workspace_id = ? AND search_fts MATCH ?
		LIMIT ?`, auth.WorkspaceID(ctx), safe, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.SearchHit, 0)
	for rows.Next() {
		var h core.SearchHit
		if err := rows.Scan(&h.Kind, &h.EntityID, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (d *DB) CreateAPIToken(ctx context.Context, t core.APIToken) error {
	t.WorkspaceID = ws(ctx, t.WorkspaceID)
	if t.CreatedAt == 0 {
		t.CreatedAt = time.Now().Unix()
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO api_tokens (
			workspace_id, id, name, token_sha256, principal_kind, scopes_json,
			nodes_json, repos_json, max_usd, expires_at, revoked_at, created_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.WorkspaceID, t.ID, t.Name, t.TokenSHA256, t.PrincipalKind, marshalJSON(t.Scopes),
		marshalJSON(t.Nodes), marshalJSON(t.Repos), cost.SanitizeFloat(t.MaxUSD), t.ExpiresAt, t.RevokedAt, t.CreatedAt,
	)
	return err
}

func (d *DB) LookupAPITokenByHash(ctx context.Context, sha256Hex string) (*core.APIToken, error) {
	var t core.APIToken
	var scopes, nodes, repos sql.NullString
	err := d.sql.QueryRowContext(ctx, `
		SELECT workspace_id, id, name, token_sha256, principal_kind, scopes_json,
		       nodes_json, repos_json, max_usd, expires_at, revoked_at, created_at
		FROM api_tokens WHERE token_sha256 = ?`, sha256Hex,
	).Scan(&t.WorkspaceID, &t.ID, &t.Name, &t.TokenSHA256, &t.PrincipalKind, &scopes,
		&nodes, &repos, &t.MaxUSD, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	unmarshalJSON(scopes, &t.Scopes)
	unmarshalJSON(nodes, &t.Nodes)
	unmarshalJSON(repos, &t.Repos)
	return &t, nil
}

func (d *DB) RevokeAPIToken(ctx context.Context, id string, ts int64) error {
	_, err := d.sql.ExecContext(ctx, `UPDATE api_tokens SET revoked_at = ? WHERE workspace_id = ? AND id = ?`, ts, auth.WorkspaceID(ctx), id)
	return err
}

func (d *DB) UpsertSavedView(ctx context.Context, v core.SavedView) error {
	v.WorkspaceID = ws(ctx, v.WorkspaceID)
	now := time.Now().Unix()
	if v.CreatedAt == 0 {
		v.CreatedAt = now
	}
	v.UpdatedAt = now
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO saved_views (workspace_id, id, name, a2ui_json, profile_tags, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?)
		ON CONFLICT(workspace_id, id) DO UPDATE SET
			name=excluded.name, a2ui_json=excluded.a2ui_json, profile_tags=excluded.profile_tags, updated_at=excluded.updated_at`,
		v.WorkspaceID, v.ID, v.Name, string(v.A2UIJSON), marshalJSON(v.ProfileTags), v.CreatedAt, v.UpdatedAt,
	)
	return err
}

func (d *DB) ListSavedViews(ctx context.Context) ([]core.SavedView, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT workspace_id, id, name, a2ui_json, profile_tags, created_at, updated_at
		FROM saved_views WHERE workspace_id = ? ORDER BY updated_at DESC`, auth.WorkspaceID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]core.SavedView, 0)
	for rows.Next() {
		var v core.SavedView
		var a2ui string
		var tags sql.NullString
		if err := rows.Scan(&v.WorkspaceID, &v.ID, &v.Name, &a2ui, &tags, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		v.A2UIJSON = []byte(a2ui)
		unmarshalJSON(tags, &v.ProfileTags)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (d *DB) GetSnapshot(ctx context.Context, hubPubB64 string, lockdown bool) (core.Snapshot, error) {
	nodes, err := d.ListNodes(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	agents, err := d.ListAgentRuns(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	workloads, err := d.ListAIWorkloads(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	jobs, err := d.ListJobs(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	projects, err := d.ListProjects(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	tickets, err := d.ListTickets(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	prs, err := d.ListPullRequests(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	cloud, err := d.ListCloudResources(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	att, err := d.ListAttention(ctx, false)
	if err != nil {
		return core.Snapshot{}, err
	}
	apps, err := d.ListApprovals(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	costs, err := d.GetCostSummary(ctx)
	if err != nil {
		return core.Snapshot{}, err
	}
	ok, _, count, err := d.VerifyProvenanceChain(ctx, hubPubB64)
	if err != nil {
		return core.Snapshot{}, err
	}
	return core.Snapshot{
		WorkspaceID:    auth.WorkspaceID(ctx),
		GeneratedAt:    time.Now().Unix(),
		LockdownActive: lockdown,
		HubPubKey:      hubPubB64,
		Nodes:          nodes,
		Agents:         agents,
		Workloads:      workloads,
		Jobs:           jobs,
		Projects:       projects,
		Tickets:        tickets,
		PullRequests:   prs,
		CloudResources: cloud,
		Attention:      att,
		Approvals:      apps,
		CostSummary:    costs,
		ProvenanceOK:   ok,
		ProvenanceRows: count,
	}, nil
}
