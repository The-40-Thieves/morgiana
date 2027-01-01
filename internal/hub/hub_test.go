package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/agent"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/store/sqlite"
)

func TestHubEndToEndAgentAndMCP(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dir := t.TempDir()
	db, err := sqlite.Open(filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cfg := config.DefaultHubConfig()
	h, err := New(ctx, cfg, config.DefaultPolicyConfig(), db, "v1.0.0-test", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h.Handler())
	defer srv.Close()

	// Connect a real Ed25519 agent over /ws/node.
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/node"
	id, err := agent.LoadOrCreateIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := agent.New(config.DefaultAgentConfig(wsURL, "test-box"), id, config.DefaultTargetsConfig(), "v1.0.0-test", nil)
	go func() { _ = a.Run(ctx) }()

	// Wait for agent to complete Ed25519 handshake + initial snapshot.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		nodes, _ := db.ListNodes(ctx)
		if len(nodes) == 1 && nodes[0].Status == "online" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Verify /api/v1/snapshot returns live node.
	resp, err := http.Get(srv.URL + "/api/v1/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var snap core.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Nodes) != 1 || snap.Nodes[0].Name != "test-box" || !snap.ProvenanceOK {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	// Verify canonical tool endpoint.
	toolResp, err := http.Post(srv.URL+"/api/v1/tools/list_nodes", "application/json", bytes.NewBufferString(`{"arguments":{}}`))
	if err != nil || toolResp.StatusCode != http.StatusOK {
		t.Fatalf("tool call failed: err=%v status=%v", err, toolResp)
	}
	_ = toolResp.Body.Close()

	// Verify MCP Streamable HTTP initialize (per MCP 2025-11-25 spec, Accept lists JSON + SSE).
	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`
	mcpReq, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(initBody))
	if err != nil {
		t.Fatal(err)
	}
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("Accept", "application/json, text/event-stream")
	mcpResp, err := http.DefaultClient.Do(mcpReq)
	if err != nil {
		t.Fatal(err)
	}
	defer mcpResp.Body.Close()
	if mcpResp.StatusCode != http.StatusOK {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(mcpResp.Body)
		t.Fatalf("expected MCP initialize 200, got %d: %s", mcpResp.StatusCode, buf.String())
	}

	// Toggle Global Kill Switch and confirm provenance chain stays valid.
	lockResp, err := http.Post(srv.URL+"/api/v1/lockdown", "application/json", strings.NewReader(`{"active":true}`))
	if err != nil || lockResp.StatusCode != http.StatusOK {
		t.Fatalf("lockdown failed: err=%v", err)
	}
	_ = lockResp.Body.Close()

	ok, brokenAt, count, err := h.Prov.Verify(ctx)
	if err != nil || !ok || count == 0 || brokenAt != 0 {
		t.Fatalf("provenance verification failed: ok=%v broken=%d count=%d err=%v", ok, brokenAt, count, err)
	}
}
