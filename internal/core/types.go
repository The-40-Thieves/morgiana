package core

import "encoding/json"

// DefaultWorkspaceID is used in single-tenant self-hosted deployments.
const DefaultWorkspaceID = "default"

// Billing bucket constants — strictly never mixed into a single dollar figure.
const (
	BucketMetered  = "metered"
	BucketCredit   = "credit"
	BucketAPIEquiv = "api_equiv"
)

// Policy decision effects.
const (
	EffectAllow           = "ALLOW"
	EffectDeny            = "DENY"
	EffectRequireApproval = "REQUIRE_APPROVAL"
)

// Action tiers matching targets.yaml and policy.yaml.
const (
	TierRead     = "read"
	TierOps      = "ops"
	TierElevated = "elevated"
)

// GPU captures point-in-time accelerator telemetry.
type GPU struct {
	Name        string  `json:"name"`
	VRAMUsedMB  int64   `json:"vram_used_mb"`
	VRAMTotalMB int64   `json:"vram_total_mb"`
	UtilPct     float64 `json:"util_pct"`
	TempC       float64 `json:"temp_c"`
}

// Disk captures filesystem capacity telemetry.
type Disk struct {
	Mount   string  `json:"mount"`
	UsedGB  float64 `json:"used_gb"`
	TotalGB float64 `json:"total_gb"`
	Pct     float64 `json:"pct"`
}

// Container represents a Docker / Podman / OrbStack container rollup.
type Container struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	Status string `json:"status"`
}

// Node represents a managed Linux, macOS, or Windows machine.
type Node struct {
	WorkspaceID  string      `json:"workspace_id"`
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	OS           string      `json:"os"`
	Arch         string      `json:"arch"`
	Region       string      `json:"region,omitempty"`
	Transport    string      `json:"transport,omitempty"`
	RTTMs        int64       `json:"rtt_ms"`
	Status       string      `json:"status"` // online | stale | offline
	CPUPct       float64     `json:"cpu_pct"`
	RAMUsedMB    int64       `json:"ram_used_mb"`
	RAMTotalMB   int64       `json:"ram_total_mb"`
	GPUs         []GPU       `json:"gpus,omitempty"`
	Disks        []Disk      `json:"disks,omitempty"`
	Containers   []Container `json:"containers,omitempty"`
	ManifestHash string      `json:"manifest_hash,omitempty"`
	PubKey       string      `json:"pubkey,omitempty"`
	LastSeenAt   int64       `json:"last_seen_at"`
}

// AgentRun tracks an active or recent AI coding agent session.
type AgentRun struct {
	WorkspaceID   string `json:"workspace_id"`
	ID            string `json:"id"`
	Provider      string `json:"provider"`
	NodeID        string `json:"node_id,omitempty"`
	WorkspacePath string `json:"workspace_path,omitempty"`
	ProjectID     string `json:"project_id,omitempty"`
	SessionRef    string `json:"session_ref,omitempty"`
	ParentID      string `json:"parent_id,omitempty"`
	Status        string `json:"status"`
	CurrentStep   string `json:"current_step,omitempty"`
	CurrentTool   string `json:"current_tool,omitempty"`
	CheckpointSHA string `json:"checkpoint_sha,omitempty"`
	StartedAt     int64  `json:"started_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

// AIWorkload tracks inference, generation, gateway, batch, or render workloads.
type AIWorkload struct {
	WorkspaceID string         `json:"workspace_id"`
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Provider    string         `json:"provider"`
	NodeID      string         `json:"node_id,omitempty"`
	Model       string         `json:"model,omitempty"`
	QueueDepth  int            `json:"queue_depth"`
	Status      string         `json:"status"`
	HourlyUSD   float64        `json:"hourly_usd"`
	Meta        map[string]any `json:"meta,omitempty"`
	UpdatedAt   int64          `json:"updated_at"`
}

// Job tracks a workflow, timer, fleet run, exec, or watched process.
type Job struct {
	WorkspaceID string         `json:"workspace_id"`
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Provider    string         `json:"provider"`
	NodeID      string         `json:"node_id,omitempty"`
	Title       string         `json:"title"`
	Status      string         `json:"status"`
	PID         int            `json:"pid,omitempty"`
	CostUSD     float64        `json:"cost_usd"`
	StartedAt   int64          `json:"started_at,omitempty"`
	EndedAt     int64          `json:"ended_at,omitempty"`
	NextRunAt   int64          `json:"next_run_at,omitempty"`
	LogRef      string         `json:"log_ref,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
	UpdatedAt   int64          `json:"updated_at"`
}

// Worktree describes a git checkout on a specific node.
type Worktree struct {
	NodeID string `json:"node_id"`
	Path   string `json:"path"`
	Branch string `json:"branch"`
	Dirty  bool   `json:"dirty"`
	Ahead  int    `json:"ahead"`
	Behind int    `json:"behind"`
}

// Project groups repositories, worktrees, CI, and deployment health.
type Project struct {
	WorkspaceID   string         `json:"workspace_id"`
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Stage         string         `json:"stage"`
	DefaultBranch string         `json:"default_branch,omitempty"`
	Worktrees     []Worktree     `json:"worktrees,omitempty"`
	CIStatus      string         `json:"ci_status,omitempty"`
	Deploy        map[string]any `json:"deploy,omitempty"`
	ProfileTags   []string       `json:"profile_tags,omitempty"`
	UpdatedAt     int64          `json:"updated_at"`
}

// Ticket normalizes Linear, Jira, GitHub Issues, Plane, or Kanban items.
type Ticket struct {
	WorkspaceID string `json:"workspace_id"`
	ID          string `json:"id"`
	Provider    string `json:"provider"`
	ExternalKey string `json:"external_key"`
	ProjectID   string `json:"project_id,omitempty"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Priority    int    `json:"priority"`
	Cycle       string `json:"cycle,omitempty"`
	URL         string `json:"url,omitempty"`
	UpdatedAt   int64  `json:"updated_at"`
}

// PullRequest tracks PR Radar buckets and check summaries.
type PullRequest struct {
	WorkspaceID   string `json:"workspace_id"`
	ID            string `json:"id"`
	ProjectID     string `json:"project_id"`
	Number        int    `json:"number"`
	Title         string `json:"title"`
	Branch        string `json:"branch,omitempty"`
	Author        string `json:"author,omitempty"`
	Bucket        string `json:"bucket"` // ready | failing | review | conflict | draft
	CIStatus      string `json:"ci_status,omitempty"`
	ReviewStatus  string `json:"review_status,omitempty"`
	DiffStats     string `json:"diff_stats,omitempty"`
	ReviewSummary string `json:"review_summary,omitempty"`
	URL           string `json:"url,omitempty"`
	UpdatedAt     int64  `json:"updated_at"`
}

// CloudResource tracks cloud VMs, GPUs, serverless endpoints, DBs, or buckets.
type CloudResource struct {
	WorkspaceID string  `json:"workspace_id"`
	ID          string  `json:"id"`
	Provider    string  `json:"provider"`
	Region      string  `json:"region,omitempty"`
	Kind        string  `json:"kind"`
	Spec        string  `json:"spec,omitempty"`
	State       string  `json:"state"`
	HourlyUSD   float64 `json:"hourly_usd"`
	MTDUSD      float64 `json:"mtd_usd"`
	CreditPool  string  `json:"credit_pool,omitempty"`
	NodeID      string  `json:"node_id,omitempty"`
	UpdatedAt   int64   `json:"updated_at"`
}

// CostEntry records a single deduplicated token or compute cost event.
type CostEntry struct {
	ID            int64   `json:"id,omitempty"`
	WorkspaceID   string  `json:"workspace_id"`
	TS            int64   `json:"ts"`
	DedupKey      string  `json:"dedup_key"`
	Category      string  `json:"category"` // token | compute | storage | other
	Provider      string  `json:"provider"`
	ModelOrSKU    string  `json:"model_or_sku,omitempty"`
	InTok         int64   `json:"in_tok"`
	OutTok        int64   `json:"out_tok"`
	ReasoningTok  int64   `json:"reasoning_tok"`
	CacheReadTok  int64   `json:"cache_read_tok"`
	CacheWriteTok int64   `json:"cache_write_tok"`
	CacheTTL      string  `json:"cache_ttl,omitempty"` // 5m | 1h
	BillingBucket string  `json:"billing_bucket"`      // metered | credit | api_equiv
	AmountUSD     float64 `json:"amount_usd"`
	QuotaUnits    float64 `json:"quota_units"`
	NodeID        string  `json:"node_id,omitempty"`
	ProjectID     string  `json:"project_id,omitempty"`
	TicketID      string  `json:"ticket_id,omitempty"`
	AgentRunID    string  `json:"agent_run_id,omitempty"`
}

// CostSummary strictly separates the three billing buckets.
type CostSummary struct {
	MeteredUSD     float64 `json:"metered_usd"`
	CreditUSD      float64 `json:"credit_usd"`
	CreditUnits    float64 `json:"credit_units"`
	APIEquivUSD    float64 `json:"api_equiv_usd"`
	TotalEntries   int64   `json:"total_entries"`
	TotalInTok     int64   `json:"total_in_tok"`
	TotalOutTok    int64   `json:"total_out_tok"`
	TotalCacheRead int64   `json:"total_cache_read_tok"`
}

// AttentionItem represents a card in the Needs You queue.
type AttentionItem struct {
	WorkspaceID string   `json:"workspace_id"`
	ID          string   `json:"id"`
	Severity    string   `json:"severity"` // info | warn | critical
	Kind        string   `json:"kind"`     // approval | discovery | ci_fail | job_fail | disk | budget | security
	SourceKind  string   `json:"source_kind,omitempty"`
	SourceID    string   `json:"source_id,omitempty"`
	Summary     string   `json:"summary"`
	Actions     []string `json:"actions,omitempty"`
	CreatedAt   int64    `json:"created_at"`
	AckedAt     int64    `json:"acked_at,omitempty"`
}

// Approval tracks a Tier-3 human-in-the-loop approval request.
type Approval struct {
	WorkspaceID  string   `json:"workspace_id"`
	ID           string   `json:"id"`
	ActorID      string   `json:"actor_id"`
	Surface      string   `json:"surface"`
	TargetNode   string   `json:"target_node"`
	TargetName   string   `json:"target_name"`
	Action       string   `json:"action"`
	Argv         []string `json:"argv"`
	Cwd          string   `json:"cwd,omitempty"`
	PolicyRule   string   `json:"policy_rule,omitempty"`
	EstimatedUSD float64  `json:"estimated_usd"`
	Status       string   `json:"status"` // pending | approved | denied | expired
	DecidedBy    string   `json:"decided_by,omitempty"`
	ApprovalSig  string   `json:"approval_sig,omitempty"`
	ExpiresAt    int64    `json:"expires_at"`
	CreatedAt    int64    `json:"created_at"`
	DecidedAt    int64    `json:"decided_at,omitempty"`
}

// ProvenanceEvent is the unhashed input to AppendProvenance.
type ProvenanceEvent struct {
	WorkspaceID  string `json:"workspace_id"`
	TS           int64  `json:"ts"`
	ActorKind    string `json:"actor_kind"` // human | agent | system
	ActorID      string `json:"actor_id"`
	Surface      string `json:"surface"` // ui | webmcp | mcp-http | mcp-stdio | cli | agent
	Action       string `json:"action"`
	ResourceKind string `json:"resource_kind,omitempty"`
	ResourceID   string `json:"resource_id,omitempty"`
	PolicyResult string `json:"policy_result,omitempty"`
	ApprovalID   string `json:"approval_id,omitempty"`
	PayloadJSON  string `json:"payload_json"`
}

// ProvenanceEntry is a persisted, hash-chained, Ed25519-signed audit row.
type ProvenanceEntry struct {
	Seq          int64  `json:"seq"`
	WorkspaceID  string `json:"workspace_id"`
	TS           int64  `json:"ts"`
	ActorKind    string `json:"actor_kind"`
	ActorID      string `json:"actor_id"`
	Surface      string `json:"surface"`
	Action       string `json:"action"`
	ResourceKind string `json:"resource_kind,omitempty"`
	ResourceID   string `json:"resource_id,omitempty"`
	PolicyResult string `json:"policy_result,omitempty"`
	ApprovalID   string `json:"approval_id,omitempty"`
	PayloadJSON  string `json:"payload_json"`
	PrevHash     string `json:"prev_hash"`
	EntryHash    string `json:"entry_hash"`
	HubSig       string `json:"hub_sig"`
}

// Edge represents a typed directed relationship in the work graph.
type Edge struct {
	WorkspaceID string `json:"workspace_id"`
	FromKind    string `json:"from_kind"`
	FromID      string `json:"from_id"`
	Relation    string `json:"relation"`
	ToKind      string `json:"to_kind"`
	ToID        string `json:"to_id"`
	Depth       int    `json:"depth,omitempty"`
	CreatedAt   int64  `json:"created_at"`
}

// SearchHit is returned by FTS5 full-text search.
type SearchHit struct {
	Kind     string `json:"kind"`
	EntityID string `json:"entity_id"`
	Title    string `json:"title"`
	Snippet  string `json:"snippet"`
}

// SavedView stores a validated declarative A2UI v1 surface.
type SavedView struct {
	WorkspaceID string          `json:"workspace_id"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	A2UIJSON    json.RawMessage `json:"a2ui_json"`
	ProfileTags []string        `json:"profile_tags,omitempty"`
	CreatedAt   int64           `json:"created_at"`
	UpdatedAt   int64           `json:"updated_at"`
}

// PresenceState stores local-only 5D location profile state.
type PresenceState struct {
	WorkspaceID string `json:"workspace_id"`
	UserID      string `json:"user_id"`
	Profile     string `json:"profile"`
	Source      string `json:"source"`
	Timezone    string `json:"timezone"`
	UpdatedAt   int64  `json:"updated_at"`
}

// APIToken stores a hashed scoped Bearer token (raw secret is never persisted).
type APIToken struct {
	WorkspaceID   string   `json:"workspace_id"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	TokenSHA256   string   `json:"-"`
	PrincipalKind string   `json:"principal_kind"` // human | agent | node
	Scopes        []string `json:"scopes"`
	Nodes         []string `json:"nodes,omitempty"`
	Repos         []string `json:"repos,omitempty"`
	MaxUSD        float64  `json:"max_usd,omitempty"`
	ExpiresAt     int64    `json:"expires_at,omitempty"`
	RevokedAt     int64    `json:"revoked_at,omitempty"`
	CreatedAt     int64    `json:"created_at"`
}

// Snapshot is the unified read model served to the PWA and Android clients.
type Snapshot struct {
	WorkspaceID    string          `json:"workspace_id"`
	GeneratedAt    int64           `json:"generated_at"`
	LockdownActive bool            `json:"lockdown_active"`
	HubPubKey      string          `json:"hub_pubkey,omitempty"`
	Nodes          []Node          `json:"nodes"`
	Agents         []AgentRun      `json:"agents"`
	Workloads      []AIWorkload    `json:"workloads"`
	Jobs           []Job           `json:"jobs"`
	Projects       []Project       `json:"projects"`
	Tickets        []Ticket        `json:"tickets"`
	PullRequests   []PullRequest   `json:"pull_requests"`
	CloudResources []CloudResource `json:"cloud_resources"`
	Attention      []AttentionItem `json:"attention"`
	Approvals      []Approval      `json:"approvals"`
	CostSummary    CostSummary     `json:"cost_summary"`
	ProvenanceOK   bool            `json:"provenance_ok"`
	ProvenanceRows int64           `json:"provenance_rows"`
}
