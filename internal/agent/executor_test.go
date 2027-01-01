package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/The-40-Thieves/morgiana/internal/auth"
	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
	"github.com/The-40-Thieves/morgiana/internal/redact"
)

func echoAction() []string {
	if runtime.GOOS == "windows" {
		return []string{"powershell.exe", "-NoProfile", "-Command", "Write-Output $args[0]"}
	}
	return []string{"echo"}
}

func TestExecutorAllowlistAndTraversalDefense(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pub, priv, err := auth.GenerateKeypair()
	if err != nil {
		t.Fatal(err)
	}
	pubB64 := auth.EncodePublicKey(pub)

	targets := config.TargetsConfig{
		Targets: map[string]config.TargetSpec{
			"safe_echo": {
				Kind:        "app",
				Tier:        core.TierOps,
				Actions:     map[string][]string{"say": echoAction()},
				AllowedCwds: []string{allowed},
			},
			"elevated_echo": {
				Kind:        "shell",
				Tier:        core.TierElevated,
				Actions:     map[string][]string{"say": echoAction()},
				AllowedCwds: []string{allowed},
			},
		},
	}
	ex := NewExecutor(targets, redact.New(), pubB64)

	// 1. Unknown target fails closed.
	if _, err := ex.Execute(context.Background(), core.ExecStart{Target: "rm_rf", Action: "run"}); !errors.Is(err, core.ErrPolicyDenied) {
		t.Fatalf("expected ErrPolicyDenied for unknown target, got %v", err)
	}

	// 2. Path traversal escape fails closed.
	escapePath := filepath.Join(allowed, "..", filepath.Base(outside))
	if _, err := ex.Execute(context.Background(), core.ExecStart{
		Target: "safe_echo", Action: "say", Args: []string{"hi"}, Cwd: escapePath,
	}); !errors.Is(err, core.ErrPolicyDenied) {
		t.Fatalf("expected ErrPolicyDenied for cwd escape, got %v", err)
	}

	// 3. Elevated target without signature fails closed.
	if _, err := ex.Execute(context.Background(), core.ExecStart{
		ExecID: "e1", Target: "elevated_echo", Action: "say", Args: []string{"hi"}, Cwd: allowed,
	}); !errors.Is(err, core.ErrApprovalRequired) {
		t.Fatalf("expected ErrApprovalRequired without sig, got %v", err)
	}

	// 4. Elevated target with valid Ed25519 signature runs and scrubs secrets.
	fakeKey := "sk-" + "ant-" + strings.Repeat("z", 20)
	req := core.ExecStart{
		ExecID: "e2", Target: "elevated_echo", Action: "say", Args: []string{"ok:" + fakeKey}, Cwd: allowed,
	}
	req.ApprovalSig = auth.SignPayload(priv, ApprovalPayload(req))
	res, err := ex.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("expected signed elevated exec to succeed, got %v (stderr=%q)", err, res.Stderr)
	}
	if strings.Contains(res.Stdout, fakeKey) || !strings.Contains(res.Stdout, "[REDACTED:anthropic_key]") {
		t.Fatalf("expected secret redaction in stdout, got %q", res.Stdout)
	}
	_ = os.RemoveAll(outside)
}
