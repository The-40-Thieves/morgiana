package store

import (
	"context"
	"crypto/ed25519"

	"github.com/The-40-Thieves/morgiana/internal/core"
)

// Store is the workspace-scoped persistence boundary.
// Self-hosted defaults to SQLite (WAL + FTS5); Postgres/Neon RLS swaps in here.
type Store interface {
	Close() error

	UpsertNode(ctx context.Context, n core.Node) error
	ListNodes(ctx context.Context) ([]core.Node, error)
	MarkNodeStatus(ctx context.Context, nodeID, status string) error

	UpsertAgentRun(ctx context.Context, a core.AgentRun) error
	ListAgentRuns(ctx context.Context) ([]core.AgentRun, error)

	UpsertAIWorkload(ctx context.Context, w core.AIWorkload) error
	ListAIWorkloads(ctx context.Context) ([]core.AIWorkload, error)

	UpsertJob(ctx context.Context, j core.Job) error
	ListJobs(ctx context.Context) ([]core.Job, error)

	UpsertProject(ctx context.Context, p core.Project) error
	ListProjects(ctx context.Context) ([]core.Project, error)

	UpsertTicket(ctx context.Context, t core.Ticket) error
	ListTickets(ctx context.Context) ([]core.Ticket, error)

	UpsertPullRequest(ctx context.Context, pr core.PullRequest) error
	ListPullRequests(ctx context.Context) ([]core.PullRequest, error)

	UpsertCloudResource(ctx context.Context, c core.CloudResource) error
	ListCloudResources(ctx context.Context) ([]core.CloudResource, error)

	RecordCost(ctx context.Context, e core.CostEntry) (inserted bool, err error)
	ListCosts(ctx context.Context, limit int) ([]core.CostEntry, error)
	GetCostSummary(ctx context.Context) (core.CostSummary, error)

	UpsertAttention(ctx context.Context, a core.AttentionItem) error
	ListAttention(ctx context.Context, includeAcked bool) ([]core.AttentionItem, error)
	AckAttention(ctx context.Context, id string, ts int64) error

	CreateApproval(ctx context.Context, a core.Approval) error
	GetApproval(ctx context.Context, id string) (*core.Approval, error)
	ListApprovals(ctx context.Context) ([]core.Approval, error)
	DecideApproval(ctx context.Context, id, status, decidedBy, sig string, decidedAt int64) (*core.Approval, error)

	AppendProvenance(ctx context.Context, ev core.ProvenanceEvent, hubPriv ed25519.PrivateKey) (core.ProvenanceEntry, error)
	ListProvenance(ctx context.Context, limit int) ([]core.ProvenanceEntry, error)
	VerifyProvenanceChain(ctx context.Context, hubPubB64 string) (ok bool, brokenAt int64, count int64, err error)

	AddEdge(ctx context.Context, e core.Edge) error
	TraceLineage(ctx context.Context, kind, id string, maxDepth int) ([]core.Edge, error)

	IndexSearch(ctx context.Context, kind, entityID, title, body string) error
	Search(ctx context.Context, query string, limit int) ([]core.SearchHit, error)

	CreateAPIToken(ctx context.Context, t core.APIToken) error
	LookupAPITokenByHash(ctx context.Context, sha256Hex string) (*core.APIToken, error)
	RevokeAPIToken(ctx context.Context, id string, ts int64) error

	UpsertSavedView(ctx context.Context, v core.SavedView) error
	ListSavedViews(ctx context.Context) ([]core.SavedView, error)

	GetMeta(ctx context.Context, key string) (string, error)
	SetMeta(ctx context.Context, key, value string) error

	GetSnapshot(ctx context.Context, hubPubB64 string, lockdown bool) (core.Snapshot, error)
}
