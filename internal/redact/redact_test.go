package redact

import (
	"strings"
	"testing"
)

func TestScrubPatterns(t *testing.T) {
	r := New()
	runtimeVal := "fixture-rt-" + strings.Repeat("x", 16)
	r.Register("infisical_token", runtimeVal)

	// Build synthetic pattern fixtures dynamically so secret scanners never flag tests.
	anthropic := "sk-" + "ant-" + strings.Repeat("a", 20)
	openai := "sk-" + "proj-" + strings.Repeat("b", 20)
	google := "AI" + "za" + strings.Repeat("c", 24)
	github := "gh" + "p_" + strings.Repeat("d", 24)
	linear := "lin_" + "api_" + strings.Repeat("e", 24)
	aws := "AK" + "IA" + strings.Repeat("F", 16)
	jwt := "eyJ" + "aaaaaaaaaa" + ".eyJ" + "bbbbbbbbbb" + "." + "cccccccccc"
	pemHdr := "-----BEGIN " + "PRIVATE KEY-----"
	pemFtr := "-----END " + "PRIVATE KEY-----"
	pem := pemHdr + "\nFAKEKEYDATA\n" + pemFtr

	cases := []struct {
		name     string
		input    string
		wantGone string
		wantHas  string
	}{
		{"anthropic", "key=" + anthropic, "sk-ant-", "[REDACTED:anthropic_key]"},
		{"openai", "KEY=" + openai, "sk-proj-", "[REDACTED:openai_key]"},
		{"google", "token " + google, "AIza", "[REDACTED:google_key]"},
		{"github", github, "ghp_", "[REDACTED:github_token]"},
		{"linear", linear, "lin_api_", "[REDACTED:linear_key]"},
		{"aws", "aws " + aws + " end", aws, "[REDACTED:aws_key]"},
		{"jwt", jwt, "eyJaaaaaaaaaa", "[REDACTED:jwt]"},
		{"bearer", "Authorization: Bearer tok_" + strings.Repeat("z", 12), "tok_zzzz", "Bearer [REDACTED:bearer]"},
		{"pem", pem, "FAKEKEYDATA", "[REDACTED:pem_key]"},
		{"runtime", "value is " + runtimeVal + "!", runtimeVal, "[REDACTED:infisical_token]"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := r.Scrub(tc.input)
			if strings.Contains(got, tc.wantGone) {
				t.Fatalf("secret leaked in %q", got)
			}
			if !strings.Contains(got, tc.wantHas) {
				t.Fatalf("expected marker %q in %q", tc.wantHas, got)
			}
		})
	}
}

func TestScrubCleanTextUnchanged(t *testing.T) {
	r := New()
	msg := "go test ./... passed 48/48 tests in 1.2s on lothlorien"
	if got := r.Scrub(msg); got != msg {
		t.Fatalf("expected unchanged text, got %q", got)
	}
}
