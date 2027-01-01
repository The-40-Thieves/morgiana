package policy

import (
	"strings"
	"sync/atomic"

	"github.com/The-40-Thieves/morgiana/internal/config"
	"github.com/The-40-Thieves/morgiana/internal/core"
)

// Input carries the 5 dimensions evaluated by policy.yaml.
type Input struct {
	Who     string // e.g. "agent:claude-lothlorien" or "human:local-owner"
	What    string // e.g. "read:nodes", "ops:pr:merge", "elevated:shell"
	Where   string // e.g. "node:cave"
	CostUSD float64
}

// Decision is returned by Engine.Evaluate.
type Decision struct {
	Effect string `json:"effect"` // ALLOW | DENY | REQUIRE_APPROVAL
	RuleID string `json:"rule_id"`
	Reason string `json:"reason,omitempty"`
}

// Engine evaluates embedded policy.yaml rules with fail-closed semantics.
type Engine struct {
	cfg      config.PolicyConfig
	lockdown atomic.Bool
}

// New builds a policy engine. Empty config falls back to DefaultPolicyConfig().
func New(cfg config.PolicyConfig) *Engine {
	if len(cfg.Rules) == 0 && cfg.DefaultAction == "" {
		cfg = config.DefaultPolicyConfig()
	}
	return &Engine{cfg: cfg}
}

// SetLockdown toggles the Global Kill Switch (read-only mode).
func (e *Engine) SetLockdown(active bool) {
	e.lockdown.Store(active)
}

// IsLockdown reports whether the Global Kill Switch is engaged.
func (e *Engine) IsLockdown() bool {
	return e.lockdown.Load()
}

// Evaluate applies: lockdown -> first deny -> first require_approval -> first allow -> default deny.
func (e *Engine) Evaluate(in Input) Decision {
	if e.lockdown.Load() && !strings.HasPrefix(in.What, "read:") {
		return Decision{
			Effect: core.EffectDeny,
			RuleID: "global-kill-switch",
			Reason: "global lockdown is active; only read operations are permitted",
		}
	}

	var approvalMatch *config.PolicyRule
	var allowMatch *config.PolicyRule

	for i := range e.cfg.Rules {
		r := &e.cfg.Rules[i]
		if !matchRule(r, in) {
			continue
		}
		switch strings.ToLower(r.Effect) {
		case "deny":
			return Decision{Effect: core.EffectDeny, RuleID: r.ID, Reason: "explicit deny rule matched"}
		case "require_approval":
			if approvalMatch == nil {
				approvalMatch = r
			}
		case "allow":
			if allowMatch == nil {
				allowMatch = r
			}
		}
	}

	if approvalMatch != nil {
		return Decision{Effect: core.EffectRequireApproval, RuleID: approvalMatch.ID, Reason: "human approval required"}
	}
	if allowMatch != nil {
		return Decision{Effect: core.EffectAllow, RuleID: allowMatch.ID}
	}
	return Decision{Effect: core.EffectDeny, RuleID: "default-deny", Reason: "no matching allow rule (fail closed)"}
}

func matchRule(r *config.PolicyRule, in Input) bool {
	if !matchAny(r.Who, in.Who) || !matchAny(r.What, in.What) {
		return false
	}
	if len(r.Where) > 0 && !matchAny(r.Where, in.Where) {
		return false
	}
	if r.CostMinUSD != nil && in.CostUSD < *r.CostMinUSD {
		return false
	}
	if r.CostMaxUSD != nil && in.CostUSD > *r.CostMaxUSD {
		return false
	}
	if r.HasCostRange && (in.CostUSD < r.CostRangeUSD[0] || in.CostUSD > r.CostRangeUSD[1]) {
		return false
	}
	return true
}

func matchAny(patterns []string, value string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if p == "*" || p == value {
			return true
		}
		if strings.HasSuffix(p, "*") && strings.HasPrefix(value, strings.TrimSuffix(p, "*")) {
			return true
		}
	}
	return false
}
