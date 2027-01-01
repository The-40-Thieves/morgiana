package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// HubConfig mirrors morgiana.yaml.
type HubConfig struct {
	Server    ServerConfig   `yaml:"server"`
	Auth      AuthConfig     `yaml:"auth"`
	Discovery DiscoveryCfg   `yaml:"discovery"`
	Cost      CostConfig     `yaml:"cost"`
	Providers map[string]any `yaml:"providers,omitempty"`
}

// ServerConfig holds Hub HTTP and database settings.
type ServerConfig struct {
	Listen    string `yaml:"listen"`
	PublicURL string `yaml:"public_url,omitempty"`
	DBPath    string `yaml:"db_path"`
}

// AuthConfig configures Principal resolution.
type AuthConfig struct {
	Mode         string   `yaml:"mode"` // none | header | token
	HeaderUser   string   `yaml:"header_user,omitempty"`
	AllowedUsers []string `yaml:"allowed_users,omitempty"`
}

// DiscoveryCfg controls LAN/tailnet discovery defaults.
type DiscoveryCfg struct {
	MDNS            bool   `yaml:"mdns"`
	TailscalePeers  bool   `yaml:"tailscale_peers"`
	GoneGracePeriod string `yaml:"gone_grace_period"`
}

// CostConfig holds pricing overrides and budget thresholds.
type CostConfig struct {
	PricingSync bool                     `yaml:"pricing_sync"`
	Overrides   map[string]PriceOverride `yaml:"overrides,omitempty"`
	Budgets     []BudgetRule             `yaml:"budgets,omitempty"`
}

// PriceOverride sets custom per-1M-token rates.
type PriceOverride struct {
	InputPer1M  float64 `yaml:"input_per_1m"`
	OutputPer1M float64 `yaml:"output_per_1m"`
}

// BudgetRule defines spend alerts per billing bucket.
type BudgetRule struct {
	Name        string  `yaml:"name"`
	Bucket      string  `yaml:"bucket"` // metered | credit | api_equiv
	LimitUSD    float64 `yaml:"limit_usd"`
	WarnPct     float64 `yaml:"warn_pct"`
	CriticalPct float64 `yaml:"critical_pct"`
}

// AgentConfig mirrors agent.yaml.
type AgentConfig struct {
	HubURL            string   `yaml:"hub_url"`
	NodeName          string   `yaml:"node_name"`
	Region            string   `yaml:"region"`
	TelemetryInterval string   `yaml:"telemetry_interval"`
	BufferMaxMB       int      `yaml:"buffer_max_mb"`
	WatchDirs         []string `yaml:"watch_dirs,omitempty"`
	WatchedProcesses  []string `yaml:"watched_processes,omitempty"`
}

// TargetsConfig mirrors client-enforced targets.yaml.
type TargetsConfig struct {
	Targets map[string]TargetSpec `yaml:"targets"`
}

// TargetSpec declares a single local allowlisted execution target.
type TargetSpec struct {
	Kind        string              `yaml:"kind"`               // app | agent | shell
	Protocol    string              `yaml:"protocol,omitempty"` // argv | pty | acp
	Tier        string              `yaml:"tier"`               // read | ops | elevated
	Bin         string              `yaml:"bin,omitempty"`
	Actions     map[string][]string `yaml:"actions,omitempty"`
	AllowedCwds []string            `yaml:"allowed_cwds,omitempty"`
	EnvRefs     map[string]string   `yaml:"env_refs,omitempty"`
}

// PolicyConfig mirrors embedded policy.yaml.
type PolicyConfig struct {
	Version         int             `yaml:"version"`
	DefaultAction   string          `yaml:"default_action"` // deny | allow
	CircuitBreakers CircuitBreakers `yaml:"circuit_breakers"`
	Rules           []PolicyRule    `yaml:"rules"`
}

// CircuitBreakers enforces global velocity ceilings.
type CircuitBreakers struct {
	MaxConcurrentAgentRuns int     `yaml:"max_concurrent_agent_runs"`
	MaxAgentUSDPerHour     float64 `yaml:"max_agent_usd_per_hour"`
	IdleGPUWarnMinutes     int     `yaml:"idle_gpu_warn_minutes"`
}

// PolicyRule defines one 5D governance rule.
type PolicyRule struct {
	ID           string     `yaml:"id"`
	Effect       string     `yaml:"effect"` // allow | deny | require_approval
	Who          []string   `yaml:"who"`
	What         []string   `yaml:"what"`
	Where        []string   `yaml:"where,omitempty"`
	CostMaxUSD   *float64   `yaml:"cost_max_usd,omitempty"`
	CostMinUSD   *float64   `yaml:"cost_min_usd,omitempty"`
	CostRangeUSD [2]float64 `yaml:"cost_range_usd,omitempty"`
	HasCostRange bool       `yaml:"-"`
	TTL          string     `yaml:"ttl,omitempty"`
}

// DefaultHubConfig returns safe localhost-only defaults.
func DefaultHubConfig() HubConfig {
	return HubConfig{
		Server: ServerConfig{
			Listen: "127.0.0.1:8132",
			DBPath: "state.db",
		},
		Auth: AuthConfig{
			Mode:       "none",
			HeaderUser: "Tailscale-User-Login",
		},
		Discovery: DiscoveryCfg{
			MDNS:            true,
			TailscalePeers:  true,
			GoneGracePeriod: "24h",
		},
		Cost: CostConfig{
			PricingSync: false,
			Overrides: map[string]PriceOverride{
				"ollama/*": {InputPer1M: 0, OutputPer1M: 0},
			},
			Budgets: []BudgetRule{
				{Name: "monthly-metered", Bucket: "metered", LimitUSD: 50, WarnPct: 75, CriticalPct: 90},
			},
		},
	}
}

// DefaultAgentConfig returns a safe starter agent configuration.
func DefaultAgentConfig(hubURL, nodeName string) AgentConfig {
	if hubURL == "" {
		hubURL = "ws://127.0.0.1:8132/ws/node"
	}
	if nodeName == "" {
		if h, err := os.Hostname(); err == nil {
			nodeName = h
		} else {
			nodeName = "local-node"
		}
	}
	return AgentConfig{
		HubURL:            hubURL,
		NodeName:          nodeName,
		Region:            "local",
		TelemetryInterval: "10s",
		BufferMaxMB:       5,
		WatchedProcesses:  []string{"comfy", "ffmpeg", "blender", "cargo", "bun", "pytest"},
	}
}

// DefaultTargetsConfig returns an empty-by-default fail-closed allowlist.
func DefaultTargetsConfig() TargetsConfig {
	return TargetsConfig{
		Targets: map[string]TargetSpec{},
	}
}

// DefaultPolicyConfig returns the baseline fail-closed governance rules.
func DefaultPolicyConfig() PolicyConfig {
	two := 2.0
	ten := 10.01
	return PolicyConfig{
		Version:       1,
		DefaultAction: "deny",
		CircuitBreakers: CircuitBreakers{
			MaxConcurrentAgentRuns: 6,
			MaxAgentUSDPerHour:     10.0,
			IdleGPUWarnMinutes:     30,
		},
		Rules: []PolicyRule{
			{
				ID:     "no-agent-main-force-push",
				Effect: "deny",
				Who:    []string{"agent:*"},
				What:   []string{"ops:git:force_push"},
			},
			{
				ID:         "hard-cap-spend",
				Effect:     "deny",
				Who:        []string{"agent:*"},
				What:       []string{"*"},
				CostMinUSD: &ten,
			},
			{
				ID:     "elevated-always-human-signed",
				Effect: "require_approval",
				Who:    []string{"human:*", "agent:*"},
				What:   []string{"elevated:*"},
				TTL:    "5m",
			},
			{
				ID:           "medium-jobs-need-approval",
				Effect:       "require_approval",
				Who:          []string{"agent:*"},
				What:         []string{"ops:jobs:submit", "ops:pr:merge", "ops:target:restart"},
				CostRangeUSD: [2]float64{2.0, 10.0},
				HasCostRange: true,
				TTL:          "15m",
			},
			{
				ID:     "read-everything-for-scoped",
				Effect: "allow",
				Who:    []string{"human:*", "agent:*"},
				What:   []string{"read:*"},
			},
			{
				ID:     "human-ops-allow",
				Effect: "allow",
				Who:    []string{"human:*"},
				What:   []string{"ops:*", "admin:*"},
			},
			{
				ID:         "agent-tests-and-small-jobs",
				Effect:     "allow",
				Who:        []string{"agent:*"},
				What:       []string{"ops:target:tests", "ops:jobs:submit", "ops:attention"},
				CostMaxUSD: &two,
			},
		},
	}
}

// ResolveSecret resolves secret:// references without storing plaintext credentials.
// Supported now: secret://env/<VAR>. Keyring/Infisical/1Password plug in at this seam.
func ResolveSecret(ref string) (string, error) {
	if !strings.HasPrefix(ref, "secret://") {
		return "", fmt.Errorf("plain secrets are disallowed; expected secret:// URI")
	}
	trimmed := strings.TrimPrefix(ref, "secret://")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", fmt.Errorf("invalid secret URI: %q", ref)
	}
	scheme, key := parts[0], parts[1]
	switch scheme {
	case "env":
		val, ok := os.LookupEnv(key)
		if !ok || val == "" {
			return "", fmt.Errorf("environment secret %q is not set", key)
		}
		return val, nil
	default:
		return "", fmt.Errorf("secret backend %q requires provider configuration", scheme)
	}
}

// LoadYAML reads and decodes a YAML config file.
func LoadYAML[T any](path string, out *T) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

// SaveYAML encodes and writes a YAML config file with restrictive permissions.
func SaveYAML(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	data, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", path, err)
	}
	return os.WriteFile(path, data, 0o600)
}

// GenerateDefaultConfigs writes starter configuration files into dir if missing.
func GenerateDefaultConfigs(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}
	files := []struct {
		name string
		val  any
	}{
		{"morgiana.yaml", DefaultHubConfig()},
		{"agent.yaml", DefaultAgentConfig("", "")},
		{"targets.yaml", DefaultTargetsConfig()},
		{"policy.yaml", DefaultPolicyConfig()},
	}
	var written []string
	for _, f := range files {
		p := filepath.Join(dir, f.name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := SaveYAML(p, f.val); err != nil {
			return written, err
		}
		written = append(written, p)
	}
	return written, nil
}
