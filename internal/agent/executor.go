package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/redact"
)

// Executor enforces targets.yaml locally so even a compromised Hub cannot run arbitrary shell commands.
type Executor struct {
	targets    config.TargetsConfig
	redactor   *redact.Redactor
	trustedPub string // base64 Ed25519 public key used to verify Tier-3 elevated approvals
}

// NewExecutor constructs a client-side hardened command executor.
func NewExecutor(targets config.TargetsConfig, red *redact.Redactor, trustedPub string) *Executor {
	if red == nil {
		red = redact.New()
	}
	return &Executor{targets: targets, redactor: red, trustedPub: trustedPub}
}

// ApprovalPayload returns the canonical bytes signed for Tier-3 elevated execution.
func ApprovalPayload(req core.ExecStart) []byte {
	b, _ := json.Marshal(struct {
		ExecID string   `json:"exec_id"`
		Target string   `json:"target"`
		Action string   `json:"action"`
		Args   []string `json:"args"`
		Cwd    string   `json:"cwd"`
	}{
		ExecID: req.ExecID,
		Target: req.Target,
		Action: req.Action,
		Args:   req.Args,
		Cwd:    req.Cwd,
	})
	return b
}

// ExecResult summarizes a completed allowlisted target invocation.
type ExecResult struct {
	Code       int
	Stdout     string
	Stderr     string
	DurationMS int64
}

// Execute validates allowlist, cwd containment, Tier-3 Ed25519 signature, runs argv-only, and redacts output.
func (e *Executor) Execute(ctx context.Context, req core.ExecStart) (ExecResult, error) {
	spec, ok := e.targets.Targets[req.Target]
	if !ok {
		return ExecResult{}, fmt.Errorf("%w: unknown target %q", core.ErrPolicyDenied, req.Target)
	}

	argv, ok := spec.Actions[req.Action]
	if !ok || len(argv) == 0 {
		return ExecResult{}, fmt.Errorf("%w: unknown action %q on target %q", core.ErrPolicyDenied, req.Action, req.Target)
	}

	if strings.EqualFold(spec.Tier, core.TierElevated) || strings.EqualFold(req.Tier, core.TierElevated) {
		if e.trustedPub == "" || req.ApprovalSig == "" {
			return ExecResult{}, fmt.Errorf("%w: elevated target requires Ed25519 approval signature", core.ErrApprovalRequired)
		}
		if !auth.VerifySignature(e.trustedPub, ApprovalPayload(req), req.ApprovalSig) {
			return ExecResult{}, fmt.Errorf("%w: invalid Ed25519 approval signature", core.ErrPolicyDenied)
		}
	}

	cwd := ""
	if req.Cwd != "" {
		resolved, err := validateCwd(req.Cwd, spec.AllowedCwds)
		if err != nil {
			return ExecResult{}, fmt.Errorf("%w: %v", core.ErrPolicyDenied, err)
		}
		cwd = resolved
	}

	timeout := 60 * time.Second
	if req.TimeoutS > 0 && req.TimeoutS <= 3600 {
		timeout = time.Duration(req.TimeoutS) * time.Second
	}
	ectx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Strict argv execution: NEVER sh -c or cmd.exe /c string interpolation.
	fullArgs := append([]string{}, argv[1:]...)
	fullArgs = append(fullArgs, req.Args...)
	cmd := exec.CommandContext(ectx, argv[0], fullArgs...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start).Milliseconds()

	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			return ExecResult{DurationMS: dur}, err
		}
	}
	return ExecResult{
		Code:       code,
		Stdout:     e.redactor.Scrub(stdout.String()),
		Stderr:     e.redactor.Scrub(stderr.String()),
		DurationMS: dur,
	}, nil
}

func validateCwd(requested string, allowedRoots []string) (string, error) {
	if len(allowedRoots) == 0 {
		return "", fmt.Errorf("target declares no allowed_cwds")
	}
	absReq, err := filepath.Abs(requested)
	if err != nil {
		return "", err
	}
	cleanReq, err := filepath.EvalSymlinks(absReq)
	if err != nil {
		return "", fmt.Errorf("resolve cwd: %w", err)
	}
	for _, root := range allowedRoots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		cleanRoot, err := filepath.EvalSymlinks(absRoot)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(cleanRoot, cleanReq)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return cleanReq, nil
		}
	}
	return "", fmt.Errorf("cwd %q escapes allowed_cwds", requested)
}
