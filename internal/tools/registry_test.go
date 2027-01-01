package tools

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/policy"
	"github.com/The-40-Thieves/morgiana/internal/provenance"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/store/sqlite"
)

func TestRegistryScopeAndLockdown(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	red := redact.New()
	prov, err := provenance.New(ctx, db, red)
	if err != nil {
		t.Fatal(err)
	}
	pol := policy.New(config.DefaultPolicyConfig())
	reg := NewRegistry(db, pol, prov, red)

	_ = db.UpsertAttention(ctx, core.AttentionItem{ID: "att-1", Severity: "warn", Kind: "disk", Summary: "disk high"})

	// Agent with read-only scope cannot ack_attention.
	roCtx := auth.WithPrincipal(ctx, auth.Principal{UserID: "claude", Kind: "agent", Scopes: []string{"read:*"}})
	if _, err := reg.Invoke(roCtx, "mcp-http", "list_nodes", nil); err != nil {
		t.Fatalf("expected list_nodes allowed, got %v", err)
	}
	if _, err := reg.Invoke(roCtx, "mcp-http", "ack_attention", json.RawMessage(`{"id":"att-1"}`)); !errors.Is(err, core.ErrPolicyDenied) {
		t.Fatalf("expected ErrPolicyDenied for missing scope, got %v", err)
	}

	// Human can ack_attention unless lockdown is active.
	hCtx := auth.WithPrincipal(ctx, auth.Principal{UserID: "owner", Kind: "human", Scopes: []string{"*"}})
	pol.SetLockdown(true)
	if _, err := reg.Invoke(hCtx, "ui", "ack_attention", json.RawMessage(`{"id":"att-1"}`)); !errors.Is(err, core.ErrPolicyDenied) {
		t.Fatalf("expected lockdown deny, got %v", err)
	}
	pol.SetLockdown(false)
	if _, err := reg.Invoke(hCtx, "ui", "ack_attention", json.RawMessage(`{"id":"att-1"}`)); err != nil {
		t.Fatalf("expected human ack allowed, got %v", err)
	}
}
