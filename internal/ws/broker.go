package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/The-40-Thieves/morgiana/internal/sse"
	"github.com/The-40-Thieves/morgiana/internal/store"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
)

type nodeConn struct {
	machineID string
	name      string
	conn      *websocket.Conn
	writeMu   sync.Mutex
}

func (n *nodeConn) send(ctx context.Context, frame core.WireFrame) error {
	n.writeMu.Lock()
	defer n.writeMu.Unlock()
	wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return wsjson.Write(wctx, n.conn, frame)
}

// Broker handles outbound agent WebSocket connections on /ws/node.
type Broker struct {
	store     store.Store
	sse       *sse.Broker
	redactor  *redact.Redactor
	hubPubB64 string
	logger    *slog.Logger

	mu    sync.RWMutex
	conns map[string]*nodeConn
}

// NewBroker constructs the /ws/node WebSocket broker.
func NewBroker(st store.Store, sseBroker *sse.Broker, red *redact.Redactor, hubPubB64 string, logger *slog.Logger) *Broker {
	if logger == nil {
		logger = slog.Default()
	}
	if red == nil {
		red = redact.New()
	}
	return &Broker{
		store:     st,
		sse:       sseBroker,
		redactor:  red,
		hubPubB64: hubPubB64,
		logger:    logger,
		conns:     make(map[string]*nodeConn),
	}
}

// ConnectedCount returns the number of active authenticated agent sockets.
func (b *Broker) ConnectedCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.conns)
}

// DispatchExec sends an allowlisted exec.start frame to a connected node.
func (b *Broker) DispatchExec(ctx context.Context, nodeID string, req core.ExecStart) error {
	b.mu.RLock()
	nc := b.conns[nodeID]
	b.mu.RUnlock()
	if nc == nil {
		return fmt.Errorf("%w: %s", core.ErrNodeOffline, nodeID)
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return err
	}
	return nc.send(ctx, core.WireFrame{
		V:       core.WireVersion,
		Type:    core.FrameExecStart,
		ID:      uuid.NewString(),
		TS:      time.Now().UnixMilli(),
		Payload: payload,
	})
}

// BroadcastCancelAll sends exec.cancel (SIGTERM) to every connected node.
func (b *Broker) BroadcastCancelAll(ctx context.Context) int {
	b.mu.RLock()
	list := make([]*nodeConn, 0, len(b.conns))
	for _, nc := range b.conns {
		list = append(list, nc)
	}
	b.mu.RUnlock()

	payload, _ := json.Marshal(core.ExecCancel{ExecID: "*", Signal: "SIGTERM"})
	sent := 0
	for _, nc := range list {
		if err := nc.send(ctx, core.WireFrame{
			V:       core.WireVersion,
			Type:    core.FrameExecCancel,
			ID:      uuid.NewString(),
			TS:      time.Now().UnixMilli(),
			Payload: payload,
		}); err == nil {
			sent++
		}
	}
	return sent
}

// ServeHTTP upgrades an agent connection and runs its Ed25519 handshake + message loop.
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		b.logger.Warn("ws accept failed", "err", err)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(4 * 1024 * 1024)

	// Per coder/websocket docs: avoid tying long-lived hijacked connection solely to r.Context().
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	nonce, err := auth.RandomNonce()
	if err != nil {
		return
	}
	chBytes, _ := json.Marshal(core.AuthChallenge{Nonce: nonce, HubPubKey: b.hubPubB64})
	wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
	err = wsjson.Write(wctx, conn, core.WireFrame{
		V:       core.WireVersion,
		Type:    core.FrameAuthChallenge,
		ID:      uuid.NewString(),
		TS:      time.Now().UnixMilli(),
		Payload: chBytes,
	})
	wcancel()
	if err != nil {
		return
	}

	var helloFrame core.WireFrame
	rctx, rcancel := context.WithTimeout(ctx, 15*time.Second)
	err = wsjson.Read(rctx, conn, &helloFrame)
	rcancel()
	if err != nil || helloFrame.Type != core.FrameAuthHello {
		_ = conn.Close(websocket.StatusPolicyViolation, "expected auth.hello")
		return
	}
	var hello core.AuthHello
	if err := json.Unmarshal(helloFrame.Payload, &hello); err != nil || hello.MachineID == "" || hello.PubKey == "" {
		_ = conn.Close(websocket.StatusPolicyViolation, "invalid auth.hello")
		return
	}
	if !auth.VerifySignature(hello.PubKey, []byte(nonce), hello.Sig) {
		_ = conn.Close(websocket.StatusPolicyViolation, "invalid ed25519 signature")
		return
	}

	nc := &nodeConn{machineID: hello.MachineID, name: hello.Name, conn: conn}
	b.mu.Lock()
	b.conns[hello.MachineID] = nc
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		if b.conns[hello.MachineID] == nc {
			delete(b.conns, hello.MachineID)
		}
		b.mu.Unlock()
		_ = b.store.MarkNodeStatus(context.Background(), hello.MachineID, "stale")
		b.sse.Publish(core.DefaultWorkspaceID, "node.stale", map[string]string{"id": hello.MachineID, "name": hello.Name})
	}()

	_ = b.store.UpsertNode(ctx, core.Node{
		WorkspaceID:  core.DefaultWorkspaceID,
		ID:           hello.MachineID,
		Name:         hello.Name,
		OS:           hello.OS,
		Arch:         hello.Arch,
		Region:       hello.Region,
		Transport:    "ws",
		Status:       "online",
		ManifestHash: hello.ManifestHash,
		PubKey:       hello.PubKey,
		LastSeenAt:   time.Now().Unix(),
	})

	_ = nc.send(ctx, core.WireFrame{
		V:       core.WireVersion,
		Type:    core.FrameAuthOK,
		ID:      uuid.NewString(),
		TS:      time.Now().UnixMilli(),
		Payload: json.RawMessage(`{"ok":true}`),
	})
	b.sse.Publish(core.DefaultWorkspaceID, "node.online", map[string]string{"id": hello.MachineID, "name": hello.Name})

	for {
		var frame core.WireFrame
		if err := wsjson.Read(ctx, conn, &frame); err != nil {
			return
		}
		b.handleFrame(ctx, nc, hello, frame)
	}
}

func (b *Broker) handleFrame(ctx context.Context, nc *nodeConn, hello core.AuthHello, frame core.WireFrame) {
	switch frame.Type {
	case core.FrameTelemetrySnapshot:
		var snap core.TelemetrySnapshot
		if err := json.Unmarshal(frame.Payload, &snap); err != nil {
			return
		}
		_ = b.store.UpsertNode(ctx, core.Node{
			WorkspaceID:  core.DefaultWorkspaceID,
			ID:           hello.MachineID,
			Name:         hello.Name,
			OS:           hello.OS,
			Arch:         hello.Arch,
			Region:       hello.Region,
			Transport:    "ws",
			Status:       "online",
			CPUPct:       snap.CPUPct,
			RAMUsedMB:    snap.RAMUsedMB,
			RAMTotalMB:   snap.RAMTotalMB,
			GPUs:         snap.GPUs,
			Disks:        snap.Disks,
			Containers:   snap.Containers,
			ManifestHash: snap.ManifestHash,
			PubKey:       hello.PubKey,
			LastSeenAt:   time.Now().Unix(),
		})
		for _, a := range snap.Agents {
			a.NodeID = hello.MachineID
			_ = b.store.UpsertAgentRun(ctx, a)
		}
		for _, w := range snap.Workloads {
			w.NodeID = hello.MachineID
			_ = b.store.UpsertAIWorkload(ctx, w)
		}
		b.sse.Publish(core.DefaultWorkspaceID, "telemetry.updated", map[string]any{
			"node_id": hello.MachineID,
			"name":    hello.Name,
			"cpu_pct": snap.CPUPct,
		})
	case core.FrameCostEvents:
		var ce core.CostEvents
		if err := json.Unmarshal(frame.Payload, &ce); err != nil {
			return
		}
		for _, entry := range ce.Entries {
			entry.NodeID = hello.MachineID
			_, _ = b.store.RecordCost(ctx, entry)
		}
		b.sse.Publish(core.DefaultWorkspaceID, "cost.updated", map[string]string{"node_id": hello.MachineID})
	case core.FrameDiscoveryDiff:
		var diff core.DiscoveryDiff
		if err := json.Unmarshal(frame.Payload, &diff); err != nil {
			return
		}
		if len(diff.Added) > 0 {
			_ = b.store.UpsertAttention(ctx, core.AttentionItem{
				ID:         "disc-" + uuid.NewString()[:8],
				Severity:   "info",
				Kind:       "discovery",
				SourceKind: "node",
				SourceID:   hello.MachineID,
				Summary:    fmt.Sprintf("Discovered %d new item(s) on %s: %v", len(diff.Added), hello.Name, diff.Added),
				Actions:    []string{"track_readonly", "enable_controls", "ignore"},
			})
			b.sse.Publish(core.DefaultWorkspaceID, "attention.updated", diff)
		}
	case core.FrameExecStream:
		var st core.ExecStream
		if err := json.Unmarshal(frame.Payload, &st); err != nil {
			return
		}
		st.Data = b.redactor.Scrub(st.Data)
		b.sse.Publish(core.DefaultWorkspaceID, "exec.stream", st)
	case core.FrameExecExit:
		var ex core.ExecExit
		if err := json.Unmarshal(frame.Payload, &ex); err != nil {
			return
		}
		ex.Error = b.redactor.Scrub(ex.Error)
		b.sse.Publish(core.DefaultWorkspaceID, "exec.exit", ex)
	case core.FramePing:
		_ = nc.send(ctx, core.WireFrame{
			V:       core.WireVersion,
			Type:    core.FramePong,
			ID:      frame.ID,
			TS:      time.Now().UnixMilli(),
			Payload: frame.Payload,
		})
	}
}
