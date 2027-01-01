package redact

import (
	"regexp"
	"strings"
	"sync"
)

type pattern struct {
	kind string
	re   *regexp.Regexp
}

var defaultPatterns = []pattern{
	{kind: "pem_key", re: regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)},
	{kind: "anthropic_key", re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9\-_]{10,}`)},
	{kind: "openai_key", re: regexp.MustCompile(`\bsk-(?:proj-)?[A-Za-z0-9\-_]{16,}`)},
	{kind: "google_key", re: regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{20,}`)},
	{kind: "slack_token", re: regexp.MustCompile(`\bxox[baprs]-[0-9A-Za-z\-]{10,}`)},
	{kind: "github_token", re: regexp.MustCompile(`\b(?:ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})`)},
	{kind: "linear_key", re: regexp.MustCompile(`\blin_api_[A-Za-z0-9]{20,}`)},
	{kind: "aws_key", re: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{kind: "jwt", re: regexp.MustCompile(`\beyJ[A-Za-z0-9_\-]{8,}\.eyJ[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}`)},
	{kind: "bearer", re: regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9\-._~+/]+=*`)},
}

// Redactor scrubs known credential patterns and registered runtime secret values.
type Redactor struct {
	mu      sync.RWMutex
	secrets map[string]string // raw secret -> label
}

// New creates a streaming/inline secret redactor.
func New() *Redactor {
	return &Redactor{secrets: make(map[string]string)}
}

// Register records a resolved runtime secret so exact occurrences are masked.
func (r *Redactor) Register(label, value string) {
	if r == nil || len(value) < 6 {
		return
	}
	if label == "" {
		label = "runtime_secret"
	}
	r.mu.Lock()
	r.secrets[value] = label
	r.mu.Unlock()
}

// Scrub replaces secret tokens, keys, PEM blocks, and registered values inline.
func (r *Redactor) Scrub(input string) string {
	if input == "" {
		return ""
	}
	out := input

	if r != nil {
		r.mu.RLock()
		for secret, label := range r.secrets {
			if strings.Contains(out, secret) {
				out = strings.ReplaceAll(out, secret, "[REDACTED:"+label+"]")
			}
		}
		r.mu.RUnlock()
	}

	for _, p := range defaultPatterns {
		if p.kind == "bearer" {
			out = p.re.ReplaceAllString(out, "${1}[REDACTED:bearer]")
			continue
		}
		out = p.re.ReplaceAllString(out, "[REDACTED:"+p.kind+"]")
	}
	return out
}
