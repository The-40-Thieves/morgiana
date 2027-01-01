package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestCostDedupAndSummary(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)

	ins1, err := db.RecordCost(ctx, core.CostEntry{
		DedupKey:      "req-001",
		Category:      "token",
		Provider:      "litellm",
		BillingBucket: core.BucketMetered,
		AmountUSD:     1.25,
		InTok:         1000,
	})
	if err != nil || !ins1 {
		t.Fatalf("first insert failed: ins=%v err=%v", ins1, err)
	}
	ins2, err := db.RecordCost(ctx, core.CostEntry{
		DedupKey:      "req-001",
		Category:      "token",
		Provider:      "claude-hook",
		BillingBucket: core.BucketMetered,
		AmountUSD:     1.25,
		InTok:         1000,
	})
	if err != nil || ins2 {
		t.Fatalf("duplicate insert should be ignored: ins=%v err=%v", ins2, err)
	}

	_, err = db.RecordCost(ctx, core.CostEntry{
		DedupKey:      "req-002",
		Category:      "token",
		Provider:      "gemini",
		BillingBucket: core.BucketAPIEquiv,
		AmountUSD:     9.50,
	})
	if err != nil {
		t.Fatal(err)
	}

	sum, err := db.GetCostSummary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalEntries != 2 || sum.MeteredUSD != 1.25 || sum.APIEquivUSD != 9.50 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

func TestLineageAndFTS5(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)

	_ = db.AddEdge(ctx, core.Edge{FromKind: "ticket", FromID: "LIN-142", Relation: "implements", ToKind: "agent", ToID: "claude-1"})
	_ = db.AddEdge(ctx, core.Edge{FromKind: "agent", FromID: "claude-1", Relation: "fixes", ToKind: "pr", ToID: "pr-42"})
	_ = db.AddEdge(ctx, core.Edge{FromKind: "pr", FromID: "pr-42", Relation: "approved_by", ToKind: "approval", ToID: "app-4"})

	edges, err := db.TraceLineage(ctx, "ticket", "LIN-142", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 3 {
		t.Fatalf("expected 3 lineage hops, got %d", len(edges))
	}

	if err := db.UpsertNode(ctx, core.Node{ID: "n1", Name: "lothlorien", OS: "windows", Arch: "amd64", Status: "online"}); err != nil {
		t.Fatal(err)
	}
	hits, err := db.Search(ctx, "loth", 10)
	if err != nil || len(hits) != 1 || hits[0].EntityID != "n1" {
		t.Fatalf("unexpected search hits: %+v err=%v", hits, err)
	}
}

func TestProvenanceChainAndTamperDetection(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	pub, priv, err := auth.GenerateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	pubB64 := auth.EncodePublicKey(pub)

	for _, act := range []string{"agent.start", "approval.sign", "pr.merge"} {
		if _, err := db.AppendProvenance(ctx, core.ProvenanceEvent{
			ActorKind:   "human",
			ActorID:     "owner",
			Surface:     "ui",
			Action:      act,
			PayloadJSON: `{"ok":true}`,
		}, priv); err != nil {
			t.Fatal(err)
		}
	}

	ok, brokenAt, count, err := db.VerifyProvenanceChain(ctx, pubB64)
	if err != nil || !ok || count != 3 || brokenAt != 0 {
		t.Fatalf("expected valid chain of 3, got ok=%v brokenAt=%d count=%d err=%v", ok, brokenAt, count, err)
	}

	// Tamper with middle row directly in SQLite.
	if _, err := db.Raw().Exec(`UPDATE provenance_log SET action = 'tampered.action' WHERE seq = 2`); err != nil {
		t.Fatal(err)
	}
	ok, brokenAt, _, err = db.VerifyProvenanceChain(ctx, pubB64)
	if err != nil || ok || brokenAt != 2 {
		t.Fatalf("expected tamper detected at seq 2, got ok=%v brokenAt=%d err=%v", ok, brokenAt, err)
	}
}
