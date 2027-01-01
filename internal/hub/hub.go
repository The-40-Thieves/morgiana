package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	mcpserver "github.com/The-40-Thieves/morgiana/internal/mcp"
	"github.com/The-40-Thieves/morgiana/internal/policy"
	"github.com/The-40-Thieves/morgiana/internal/provenance"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/sse"
	"github.com/The-40-Thieves/morgiana/internal/store"
	"github.com/The-40-Thieves/morgiana/internal/tools"
	"github.com/The-40-Thieves/morgiana/internal/web"
	"github.com/The-40-Thieves/morgiana/internal/ws"
	"github.com/google/uuid"
)

// Hub coordinates persistence, auth, policy, provenance, SSE, WS, MCP, and embedded UI.
type Hub struct {
	Store    store.Store
	Policy   *policy.Engine
	Prov     *provenance.Service
	Redactor *redact.Redactor
	SSE      *sse.Broker
	WS       *ws.Broker
	Tools    *tools.Registry
	Config   config.HubConfig
	Version  string
	Logger   *slog.Logger
	handler  http.Handler
}

// New constructs and wires all Morgiana Hub subsystems.
func New(ctx context.Context, cfg config.HubConfig, polCfg config.PolicyConfig, st store.Store, version string, logger *slog.Logger) (*Hub, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if err := auth.ValidateStartup(cfg.Server.Listen, cfg.Auth); err != nil {
		return nil, err
	}
	red := redact.New()
	prov, err := provenance.New(ctx, st, red)
	if err != nil {
		return nil, err
	}
	pol := policy.New(polCfg)
	sseBroker := sse.New()
	wsBroker := ws.NewBroker(st, sseBroker, red, prov.PubKey(), logger)
	reg := tools.NewRegistry(st, pol, prov, red)

	h := &Hub{
		Store:    st,
		Policy:   pol,
		Prov:     prov,
		Redactor: red,
		SSE:      sseBroker,
		WS:       wsBroker,
		Tools:    reg,
		Config:   cfg,
		Version:  version,
		Logger:   logger,
	}
	h.handler = h.buildHandler()
	return h, nil
}

// Handler returns the root http.Handler (with auth middleware applied).
func (h *Hub) Handler() http.Handler { return h.handler }

func (h *Hub) buildHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"version":         h.Version,
			"connected_nodes": h.WS.ConnectedCount(),
			"lockdown":        h.Policy.IsLockdown(),
		})
	})

	mux.HandleFunc("GET /api/v1/snapshot", func(w http.ResponseWriter, r *http.Request) {
		snap, err := h.Store.GetSnapshot(r.Context(), h.Prov.PubKey(), h.Policy.IsLockdown())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("GET /api/v1/nodes", func(w http.ResponseWriter, r *http.Request) {
		nodes, err := h.Store.ListNodes(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, nodes)
	})

	mux.HandleFunc("GET /api/v1/agents", func(w http.ResponseWriter, r *http.Request) {
		agents, err := h.Store.ListAgentRuns(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, agents)
	})

	mux.HandleFunc("GET /api/v1/costs", func(w http.ResponseWriter, r *http.Request) {
		sum, err := h.Store.GetCostSummary(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		entries, err := h.Store.ListCosts(r.Context(), 100)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"summary": sum, "entries": entries})
	})

	mux.HandleFunc("GET /api/v1/approvals", func(w http.ResponseWriter, r *http.Request) {
		apps, err := h.Store.ListApprovals(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, apps)
	})

	mux.HandleFunc("POST /api/v1/approvals/{id}/decide", h.handleDecideApproval)
	mux.HandleFunc("POST /api/v1/lockdown", h.handleLockdown)

	mux.HandleFunc("GET /api/v1/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		hits, err := h.Store.Search(r.Context(), q, 25)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, hits)
	})

	mux.HandleFunc("GET /api/v1/provenance", func(w http.ResponseWriter, r *http.Request) {
		lim, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		entries, err := h.Store.ListProvenance(r.Context(), lim)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, entries)
	})

	mux.HandleFunc("GET /api/v1/provenance/verify", func(w http.ResponseWriter, r *http.Request) {
		ok, brokenAt, count, err := h.Prov.Verify(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "broken_at": brokenAt, "count": count})
	})

	mux.HandleFunc("GET /api/v1/saved-views", func(w http.ResponseWriter, r *http.Request) {
		views, err := h.Store.ListSavedViews(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, views)
	})

	mux.HandleFunc("POST /api/v1/saved-views", func(w http.ResponseWriter, r *http.Request) {
		var v core.SavedView
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&v); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if v.ID == "" {
			v.ID = uuid.NewString()
		}
		if err := h.Store.UpsertSavedView(r.Context(), v); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusCreated, v)
	})

	// Canonical Tool Registry endpoints (power WebMCP + Agent CLI).
	mux.HandleFunc("GET /api/v1/tools/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, h.Tools.List())
	})
	mux.HandleFunc("POST /api/v1/tools/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		surface := r.Header.Get("X-Morgiana-Surface")
		if surface == "" {
			surface = "ui"
		}
		var body struct {
			Arguments json.RawMessage `json:"arguments"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body)
		out, err := h.Tools.Invoke(r.Context(), surface, name, body.Arguments)
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, core.ErrNotFound):
				status = http.StatusNotFound
			case errors.Is(err, core.ErrUnauthorized):
				status = http.StatusUnauthorized
			case errors.Is(err, core.ErrPolicyDenied):
				status = http.StatusForbidden
			case errors.Is(err, core.ErrApprovalRequired):
				status = http.StatusAccepted
			case errors.Is(err, core.ErrInvalidInput):
				status = http.StatusBadRequest
			}
			writeErr(w, status, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})

	// Tier-1 generic ingest endpoint.
	mux.HandleFunc("POST /api/v1/ingest/event", h.handleIngestEvent)

	// Streaming surfaces & official MCP HTTP endpoint.
	mux.Handle("GET /events", h.SSE)
	mux.Handle("GET /ws/node", h.WS)
	mux.Handle("/mcp", mcpserver.NewHTTPHandler(h.Tools, h.Version))

	// Embedded React PWA.
	mux.Handle("/", web.Handler())

	return auth.Middleware(h.Config.Auth, h.Store.LookupAPITokenByHash, mux)
}

func (h *Hub) handleDecideApproval(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok || p.Kind != "human" {
		writeErr(w, http.StatusForbidden, errors.New("only verified human principals may resolve approvals"))
		return
	}
	id := r.PathValue("id")
	var req struct {
		Decision string `json:"decision"` // approved | denied
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	dec := strings.ToLower(strings.TrimSpace(req.Decision))
	if dec != "approved" && dec != "denied" {
		writeErr(w, http.StatusBadRequest, errors.New("decision must be 'approved' or 'denied'"))
		return
	}
	existing, err := h.Store.GetApproval(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	sig := ""
	if dec == "approved" {
		sigPayload := fmt.Sprintf("%s|%s|%s|%s|%s", existing.ID, existing.TargetNode, existing.TargetName, existing.Action, existing.Cwd)
		sig = h.Prov.Sign([]byte(sigPayload))
	}
	updated, err := h.Store.DecideApproval(r.Context(), id, dec, p.UserID, sig, time.Now().Unix())
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_, _ = h.Prov.Record(r.Context(), core.ProvenanceEvent{
		WorkspaceID:  p.WorkspaceID,
		ActorKind:    "human",
		ActorID:      p.UserID,
		Surface:      "ui",
		Action:       "approval." + dec,
		ResourceKind: "approval",
		ResourceID:   id,
		PolicyResult: core.EffectAllow,
		ApprovalID:   id,
		PayloadJSON:  fmt.Sprintf(`{"decision":%q,"target_node":%q}`, dec, updated.TargetNode),
	})
	h.SSE.Publish(p.WorkspaceID, "approval.updated", updated)
	writeJSON(w, http.StatusOK, updated)
}

func (h *Hub) handleLockdown(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok || p.Kind != "human" {
		writeErr(w, http.StatusForbidden, errors.New("only verified human principals may toggle lockdown"))
		return
	}
	var req struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	h.Policy.SetLockdown(req.Active)
	cancelled := 0
	if req.Active {
		cancelled = h.WS.BroadcastCancelAll(r.Context())
	}
	_, _ = h.Prov.Record(r.Context(), core.ProvenanceEvent{
		WorkspaceID: p.WorkspaceID,
		ActorKind:   "human",
		ActorID:     p.UserID,
		Surface:     "ui",
		Action:      "lockdown.toggle",
		PayloadJSON: fmt.Sprintf(`{"active":%t,"cancelled_nodes":%d}`, req.Active, cancelled),
	})
	h.SSE.Publish(p.WorkspaceID, "lockdown.changed", map[string]any{"active": req.Active, "cancelled_nodes": cancelled})
	writeJSON(w, http.StatusOK, map[string]any{"active": req.Active, "cancelled_nodes": cancelled})
}

func (h *Hub) handleIngestEvent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind string          `json:"kind"` // cost | job | attention
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	switch body.Kind {
	case "cost":
		var e core.CostEntry
		if err := json.Unmarshal(body.Data, &e); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		ins, err := h.Store.RecordCost(r.Context(), e)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		h.SSE.Publish(auth.WorkspaceID(r.Context()), "cost.updated", map[string]any{"inserted": ins})
		writeJSON(w, http.StatusOK, map[string]any{"inserted": ins})
	case "job":
		var j core.Job
		if err := json.Unmarshal(body.Data, &j); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := h.Store.UpsertJob(r.Context(), j); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		h.SSE.Publish(auth.WorkspaceID(r.Context()), "job.updated", j)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case "attention":
		var a core.AttentionItem
		if err := json.Unmarshal(body.Data, &a); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := h.Store.UpsertAttention(r.Context(), a); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		h.SSE.Publish(auth.WorkspaceID(r.Context()), "attention.updated", a)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeErr(w, http.StatusBadRequest, errors.New("kind must be cost, job, or attention"))
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
