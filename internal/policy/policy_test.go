package policy

import (
	"testing"

	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
)

func TestEvaluateDefaultRules(t *testing.T) {
	eng := New(config.DefaultPolicyConfig())

	cases := []struct {
		name string
		in   Input
		want string
	}{
		{"agent read", Input{Who: "agent:claude", What: "read:nodes"}, core.EffectAllow},
		{"agent force push deny", Input{Who: "agent:claude", What: "ops:git:force_push"}, core.EffectDeny},
		{"agent over cap deny", Input{Who: "agent:claude", What: "ops:jobs:submit", CostUSD: 15.0}, core.EffectDeny},
		{"agent medium approval", Input{Who: "agent:claude", What: "ops:pr:merge", CostUSD: 4.5}, core.EffectRequireApproval},
		{"elevated human approval", Input{Who: "human:owner", What: "elevated:shell"}, core.EffectRequireApproval},
		{"unknown action default deny", Input{Who: "agent:claude", What: "ops:unknown"}, core.EffectDeny},
		{"agent small job allow", Input{Who: "agent:claude", What: "ops:jobs:submit", CostUSD: 0.50}, core.EffectAllow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := eng.Evaluate(tc.in)
			if got.Effect != tc.want {
				t.Fatalf("got %s (%s), want %s", got.Effect, got.RuleID, tc.want)
			}
		})
	}
}

func TestGlobalKillSwitch(t *testing.T) {
	eng := New(config.DefaultPolicyConfig())
	eng.SetLockdown(true)

	if got := eng.Evaluate(Input{Who: "human:owner", What: "ops:jobs:submit"}); got.Effect != core.EffectDeny {
		t.Fatalf("expected DENY during lockdown, got %s", got.Effect)
	}
	if got := eng.Evaluate(Input{Who: "human:owner", What: "read:nodes"}); got.Effect != core.EffectAllow {
		t.Fatalf("expected read ALLOW during lockdown, got %s", got.Effect)
	}
}
