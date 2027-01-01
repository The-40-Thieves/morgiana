package agent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/redact"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
)

// Agent connects outbound to a Morgiana Hub over /ws/node with Ed25519 authentication.
type Agent struct {
	cfg      config.AgentConfig
	identity *Identity
	targets  config.TargetsConfig
	redactor *redact.Redactor
	logger   *slog.Logger
	version  string
}

// New constructs a node daemon instance.
func New(cfg config.AgentConfig, id *Identity, targets config.TargetsConfig, version string, logger *slog.Logger) *Agent {
	if cfg.NodeName == "" {
		if h, err := os.Hostname(); err == nil {
			cfg.NodeName = h
		} else {
			cfg.NodeName = "node"
		}
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Agent{
		cfg:      cfg,
		identity: id,
		targets:  targets,
		redactor: redact.New(),
		logger:   logger,
		version:  version,
	}
}

// Run maintains a reconnecting outbound WebSocket session until ctx is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	backoff := 500 * time.Millisecond
	interval := 10 * time.Second
	if d, err := time.ParseDuration(a.cfg.TelemetryInterval); err == nil && d >= time.Second {
		interval = d
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := a.connectOnce(ctx, interval)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			a.logger.Debug("agent disconnected; retrying", "hub", a.cfg.HubURL, "backoff", backoff, "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
	}
}

func (a *Agent) connectOnce(ctx context.Context, interval time.Duration) error {
	dctx, dcancel := context.WithTimeout(ctx, 10*time.Second)
	conn, _, err := websocket.Dial(dctx, a.cfg.HubURL, nil)
	dcancel()
	if err != nil {
		return err
	}
	defer conn.CloseNow()

	// Step 1: read auth.challenge
	var chFrame core.WireFrame
	rctx, rcancel := context.WithTimeout(ctx, 10*time.Second)
	err = wsjson.Read(rctx, conn, &chFrame)
	rcancel()
	if err != nil {
		return err
	}
	var ch core.AuthChallenge
	if err := json.Unmarshal(chFrame.Payload, &ch); err != nil {
		return err
	}

	// Step 2: respond with Ed25519-signed auth.hello
	snap := CollectSystem()
	helloBytes, _ := json.Marshal(core.AuthHello{
		MachineID:    a.identity.MachineID,
		Name:         a.cfg.NodeName,
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		Region:       a.cfg.Region,
		Version:      a.version,
		PubKey:       a.identity.PubKeyB64,
		Sig:          auth.SignPayload(a.identity.PrivKey, []byte(ch.Nonce)),
		ManifestHash: snap.ManifestHash,
	})
	if err := wsjson.Write(ctx, conn, core.WireFrame{
		V:       core.WireVersion,
		Type:    core.FrameAuthHello,
		ID:      uuid.NewString(),
		TS:      time.Now().UnixMilli(),
		Payload: helloBytes,
	}); err != nil {
		return err
	}

	// Step 3: confirm auth.ok
	var okFrame core.WireFrame
	if err := wsjson.Read(ctx, conn, &okFrame); err != nil {
		return err
	}
	if okFrame.Type != core.FrameAuthOK {
		return errors.New("hub rejected auth.hello")
	}

	executor := NewExecutor(a.targets, a.redactor, ch.HubPubKey)

	// Immediately push an initial telemetry snapshot so node appears live within <100ms.
	_ = a.sendSnapshot(ctx, conn, snap)

	errCh := make(chan error, 1)
	go func() {
		for {
			var frame core.WireFrame
			if err := wsjson.Read(ctx, conn, &frame); err != nil {
				errCh <- err
				return
			}
			if frame.Type == core.FrameExecStart {
				var req core.ExecStart
				if err := json.Unmarshal(frame.Payload, &req); err != nil {
					continue
				}
				go func(r core.ExecStart) {
					res, execErr := executor.Execute(ctx, r)
					if res.Stdout != "" {
						p, _ := json.Marshal(core.ExecStream{ExecID: r.ExecID, Stream: "stdout", Seq: 1, Data: res.Stdout})
						_ = wsjson.Write(ctx, conn, core.WireFrame{V: core.WireVersion, Type: core.FrameExecStream, ID: uuid.NewString(), TS: time.Now().UnixMilli(), Payload: p})
					}
					ex := core.ExecExit{ExecID: r.ExecID, Code: res.Code, DurationMS: res.DurationMS}
					if execErr != nil {
						ex.Error = execErr.Error()
					}
					ep, _ := json.Marshal(ex)
					_ = wsjson.Write(ctx, conn, core.WireFrame{V: core.WireVersion, Type: core.FrameExecExit, ID: uuid.NewString(), TS: time.Now().UnixMilli(), Payload: ep})
				}(req)
			}
		}
	}()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "shutdown")
			return ctx.Err()
		case err := <-errCh:
			return err
		case <-ticker.C:
			if err := a.sendSnapshot(ctx, conn, CollectSystem()); err != nil {
				return err
			}
		}
	}
}

func (a *Agent) sendSnapshot(ctx context.Context, conn *websocket.Conn, snap core.TelemetrySnapshot) error {
	payload, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return wsjson.Write(wctx, conn, core.WireFrame{
		V:       core.WireVersion,
		Type:    core.FrameTelemetrySnapshot,
		ID:      uuid.NewString(),
		TS:      time.Now().UnixMilli(),
		Payload: payload,
	})
}
