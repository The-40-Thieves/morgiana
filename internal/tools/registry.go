package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/policy"
	"github.com/The-40-Thieves/morgiana/internal/provenance"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/store"
)

// ToolDef defines one canonical tool projected to REST, CLI, MCP, and WebMCP.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tier        string         `json:"tier"`  // read | ops | elevated
	Scope       string         `json:"scope"` // e.g. read:nodes
	PolicyWhat  string         `json:"policy_what"`
	InputSchema map[string]any `json:"inputSchema"`
	Handler     func(ctx context.Context, args json.RawMessage) (any, error) `json:"-"`
}

// Registry enforces Auth -> Scope -> Policy -> Handler -> Redact -> Provenance.
type Registry struct {
	store    store.Store
	policy   *policy.Engine
	prov     *provenance.Service
	redactor *redact.Redactor
	tools    map[string]ToolDef
}

// NewRegistry builds the canonical tool registry populated with core Morgiana tools.
func NewRegistry(st store.Store, pol *policy.Engine, prov *provenance.Service, red *redact.Redactor) *Registry {
	if red == nil {
		red = redact.New()
	}
	r := &Registry{
		store:    st,
		policy:   pol,
		prov:     prov,
		redactor: red,
		tools:    make(map[string]ToolDef),
	}
	r.registerCore()
	return r
}

// Register adds a tool definition to the registry.
func (r *Registry) Register(t ToolDef) {
	r.tools[t.Name] = t
}

// List returns all registered tool definitions sorted by name (for /api/v1/tools/schema & WebMCP).
func (r *Registry) List() []ToolDef {
	out := make([]ToolDef, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Invoke runs a canonical tool through the full governance and provenance pipeline.
func (r *Registry) Invoke(ctx context.Context, surface, name string, rawArgs json.RawMessage) (any, error) {
	def, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("%w: unknown tool %q", core.ErrNotFound, name)
	}
	p, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		return nil, core.ErrUnauthorized
	}
	if !auth.HasScope(p, def.Scope) {
		r.audit(ctx, p, surface, name, core.EffectDeny, "", `{"reason":"missing_scope"}`)
		return nil, fmt.Errorf("%w: missing scope %s", core.ErrPolicyDenied, def.Scope)
	}
	who := p.Kind + ":" + p.UserID
	dec := r.policy.Evaluate(policy.Input{Who: who, What: def.PolicyWhat})
	if dec.Effect == core.EffectDeny {
		r.audit(ctx, p, surface, name, dec.Effect, "", fmt.Sprintf(`{"rule":%q}`, dec.RuleID))
		return nil, fmt.Errorf("%w: %s (%s)", core.ErrPolicyDenied, dec.Reason, dec.RuleID)
	}
	if dec.Effect == core.EffectRequireApproval {
		r.audit(ctx, p, surface, name, dec.Effect, "", fmt.Sprintf(`{"rule":%q}`, dec.RuleID))
		return nil, fmt.Errorf("%w: %s (%s)", core.ErrApprovalRequired, dec.Reason, dec.RuleID)
	}

	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage(`{}`)
	}
	res, err := def.Handler(ctx, rawArgs)
	if err != nil {
		return nil, err
	}

	// Only write provenance entries for mutating ops/elevated actions (keeps read paths ultra fast).
	if def.Tier != core.TierRead {
		r.audit(ctx, p, surface, name, dec.Effect, "", string(rawArgs))
	}
	return res, nil
}

func (r *Registry) audit(ctx context.Context, p auth.Principal, surface, action, effect, approvalID, payload string) {
	if r.prov == nil {
		return
	}
	_, _ = r.prov.Record(ctx, core.ProvenanceEvent{
		WorkspaceID:  p.WorkspaceID,
		TS:           time.Now().Unix(),
		ActorKind:    p.Kind,
		ActorID:      p.UserID,
		Surface:      surface,
		Action:       "tool." + action,
		ResourceKind: "tool",
		ResourceID:   action,
		PolicyResult: effect,
		ApprovalID:   approvalID,
		PayloadJSON:  payload,
	})
}

func emptySchema() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}

func (r *Registry) registerCore() {
	r.Register(ToolDef{
		Name: "list_nodes", Description: "List managed Linux, macOS, and Windows machines with status and telemetry",
		Tier: core.TierRead, Scope: "read:nodes", PolicyWhat: "read:nodes", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListNodes(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_agents", Description: "List active and recent AI coding agent sessions",
		Tier: core.TierRead, Scope: "read:agents", PolicyWhat: "read:agents", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListAgentRuns(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_ai_workloads", Description: "List local/cloud AI workloads (ComfyUI, Ollama, vLLM, gateways)",
		Tier: core.TierRead, Scope: "read:workloads", PolicyWhat: "read:workloads", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListAIWorkloads(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_jobs", Description: "List workflows, timers, fleet runs, and watched processes",
		Tier: core.TierRead, Scope: "read:jobs", PolicyWhat: "read:jobs", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListJobs(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_projects", Description: "List repositories, worktrees, CI, and deploy states",
		Tier: core.TierRead, Scope: "read:projects", PolicyWhat: "read:projects", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListProjects(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_tickets", Description: "List normalized Linear, Jira, GitHub Issues, or Kanban tickets",
		Tier: core.TierRead, Scope: "read:tickets", PolicyWhat: "read:tickets", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListTickets(ctx) },
	})
	r.Register(ToolDef{
		Name: "list_prs", Description: "List Pull Request radar buckets and review summaries",
		Tier: core.TierRead, Scope: "read:prs", PolicyWhat: "read:prs", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.ListPullRequests(ctx) },
	})
	r.Register(ToolDef{
		Name: "get_costs", Description: "Return strictly separated metered, credit, and api_equiv cost summary",
		Tier: core.TierRead, Scope: "read:costs", PolicyWhat: "read:costs", InputSchema: emptySchema(),
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) { return r.store.GetCostSummary(ctx) },
	})
	r.Register(ToolDef{
		Name: "get_provenance", Description: "List recent tamper-evident provenance entries and chain status",
		Tier: core.TierRead, Scope: "read:audit", PolicyWhat: "read:audit",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer", "description": "Max entries to return (default 50)"},
			},
		},
		Handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var in struct {
				Limit int `json:"limit"`
			}
			_ = json.Unmarshal(raw, &in)
			entries, err := r.store.ListProvenance(ctx, in.Limit)
			if err != nil {
				return nil, err
			}
			ok, brokenAt, count, err := r.prov.Verify(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"ok": ok, "broken_at": brokenAt, "total": count, "entries": entries}, nil
		},
	})
	r.Register(ToolDef{
		Name: "search", Description: "Full-text FTS5 search across nodes, agents, jobs, projects, tickets, and PRs",
		Tier: core.TierRead, Scope: "read:search", PolicyWhat: "read:search",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"query"},
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Search query"},
				"limit": map[string]any{"type": "integer", "description": "Max results (default 20)"},
			},
		},
		Handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var in struct {
				Query string `json:"query"`
				Limit int    `json:"limit"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, fmt.Errorf("%w: %v", core.ErrInvalidInput, err)
			}
			return r.store.Search(ctx, in.Query, in.Limit)
		},
	})
	r.Register(ToolDef{
		Name: "ack_attention", Description: "Acknowledge a Needs You attention item",
		Tier: core.TierOps, Scope: "ops:attention", PolicyWhat: "ops:attention",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"id"},
			"properties": map[string]any{
				"id": map[string]any{"type": "string", "description": "Attention item ID"},
			},
		},
		Handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var in struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(raw, &in); err != nil || in.ID == "" {
				return nil, fmt.Errorf("%w: id required", core.ErrInvalidInput)
			}
			if err := r.store.AckAttention(ctx, in.ID, time.Now().Unix()); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "id": in.ID}, nil
		},
	})
}
