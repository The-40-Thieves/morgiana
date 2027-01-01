package core

import "encoding/json"

// WireVersion is the current /ws/node protocol version.
const WireVersion = 1

// Wire frame types exchanged over /ws/node.
const (
	FrameAuthChallenge     = "auth.challenge"
	FrameAuthHello         = "auth.hello"
	FrameAuthOK            = "auth.ok"
	FrameTelemetrySnapshot = "telemetry.snapshot"
	FrameDiscoveryDiff     = "discovery.diff"
	FrameCostEvents        = "cost.events"
	FrameExecStart         = "exec.start"
	FrameExecStream        = "exec.stream"
	FrameExecInput         = "exec.input"
	FrameExecResize        = "exec.resize"
	FrameExecCancel        = "exec.cancel"
	FrameExecExit          = "exec.exit"
	FramePing              = "ping"
	FramePong              = "pong"
)

// WireFrame is the envelope for every /ws/node message.
type WireFrame struct {
	V       int             `json:"v"`
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	TS      int64           `json:"ts"`
	Payload json.RawMessage `json:"payload"`
}

// AuthChallenge is sent by the Hub on every new node connection.
type AuthChallenge struct {
	Nonce     string `json:"nonce"`
	HubPubKey string `json:"hub_pubkey"`
}

// AuthHello proves possession of the agent's Ed25519 private key over Nonce.
type AuthHello struct {
	MachineID    string `json:"machine_id"`
	Name         string `json:"name"`
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	Region       string `json:"region,omitempty"`
	Version      string `json:"version"`
	PubKey       string `json:"pubkey"`
	Sig          string `json:"sig"`
	ManifestHash string `json:"manifest_hash,omitempty"`
}

// TelemetrySnapshot carries periodic host, GPU, container, and dev metrics.
type TelemetrySnapshot struct {
	CPUPct       float64     `json:"cpu_pct"`
	RAMUsedMB    int64       `json:"ram_used_mb"`
	RAMTotalMB   int64       `json:"ram_total_mb"`
	GPUs         []GPU       `json:"gpus,omitempty"`
	Disks        []Disk      `json:"disks,omitempty"`
	Containers   []Container `json:"containers,omitempty"`
	Agents       []AgentRun  `json:"agents,omitempty"`
	Workloads    []AIWorkload `json:"workloads,omitempty"`
	SSID         string      `json:"ssid,omitempty"`
	ManifestHash string      `json:"manifest_hash,omitempty"`
}

// DiscoveryDiff reports capability changes since the previous manifest_hash.
type DiscoveryDiff struct {
	PrevHash string   `json:"prev_hash"`
	NewHash  string   `json:"new_hash"`
	Added    []string `json:"added,omitempty"`
	Changed  []string `json:"changed,omitempty"`
	Missing  []string `json:"missing,omitempty"`
}

// CostEvents batches deduplicated cost records flushed by an agent.
type CostEvents struct {
	Entries []CostEntry `json:"entries"`
}

// ExecStart requests execution of an allowlisted target action on a node.
type ExecStart struct {
	ExecID      string   `json:"exec_id"`
	Target      string   `json:"target"`
	Action      string   `json:"action"`
	Args        []string `json:"args,omitempty"`
	Cwd         string   `json:"cwd,omitempty"`
	Protocol    string   `json:"protocol,omitempty"` // argv | pty | acp
	Tier        string   `json:"tier"`
	ApprovalID  string   `json:"approval_id,omitempty"`
	ApprovalSig string   `json:"approval_sig,omitempty"`
	Cols        int      `json:"cols,omitempty"`
	Rows        int      `json:"rows,omitempty"`
	TimeoutS    int      `json:"timeout_s,omitempty"`
}

// ExecStream carries redacted output chunks from an active execution.
type ExecStream struct {
	ExecID string `json:"exec_id"`
	Stream string `json:"stream"` // stdout | stderr | acp
	Seq    int64  `json:"seq"`
	Data   string `json:"data"`
}

// ExecInput sends stdin data to an active execution.
type ExecInput struct {
	ExecID string `json:"exec_id"`
	Data   string `json:"data"`
}

// ExecResize notifies a PTY of terminal dimension updates.
type ExecResize struct {
	ExecID string `json:"exec_id"`
	Cols   int    `json:"cols"`
	Rows   int    `json:"rows"`
}

// ExecCancel requests termination of an execution process tree.
type ExecCancel struct {
	ExecID string `json:"exec_id"`
	Signal string `json:"signal"` // SIGINT | SIGTERM | SIGKILL
}

// ExecExit reports completion of an execution.
type ExecExit struct {
	ExecID     string `json:"exec_id"`
	Code       int    `json:"code"`
	DurationMS int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

// PingPong measures RTT and detects dropped sockets.
type PingPong struct {
	TS int64 `json:"ts"`
}
