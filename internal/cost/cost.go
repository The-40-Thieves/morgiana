package cost

import (
	"math"
	"strings"

	"github.com/The-40-Thieves/morgiana/internal/core"
)

// ModelRate holds per-1M-token USD pricing.
type ModelRate struct {
	InputPer1M      float64
	OutputPer1M     float64
	ReasoningPer1M  float64
	CacheReadPer1M  float64
	CacheWrite5m1M  float64
	CacheWrite1h1M  float64
}

var defaultRates = map[string]ModelRate{
	"claude-sonnet-4": {InputPer1M: 3.00, OutputPer1M: 15.00, ReasoningPer1M: 15.00, CacheReadPer1M: 0.30, CacheWrite5m1M: 3.75, CacheWrite1h1M: 6.00},
	"claude-opus-4":   {InputPer1M: 15.00, OutputPer1M: 75.00, ReasoningPer1M: 75.00, CacheReadPer1M: 1.50, CacheWrite5m1M: 18.75, CacheWrite1h1M: 30.00},
	"gemini-2.5-pro":  {InputPer1M: 1.25, OutputPer1M: 10.00, ReasoningPer1M: 10.00, CacheReadPer1M: 0.31, CacheWrite5m1M: 1.25, CacheWrite1h1M: 1.25},
	"gpt-5-codex":     {InputPer1M: 2.50, OutputPer1M: 10.00, ReasoningPer1M: 10.00, CacheReadPer1M: 0.25, CacheWrite5m1M: 2.50, CacheWrite1h1M: 2.50},
}

// SanitizeFloat rejects NaN, +/-Inf, and negative numbers.
func SanitizeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

// SanitizeTokens clamps negative token counts to zero.
func SanitizeTokens(n int64) int64 {
	if n < 0 {
		return 0
	}
	return n
}

// ComputeTokenUSD calculates exact USD cost using input, output, reasoning,
// cache_read (~90% discount), and cache_write (5m / 1h TTL) multipliers.
func ComputeTokenUSD(model string, e core.CostEntry, overrides map[string]ModelRate) float64 {
	if strings.HasPrefix(model, "ollama/") || strings.HasPrefix(model, "local/") {
		return 0
	}
	rate, ok := lookupRate(model, overrides)
	if !ok {
		return SanitizeFloat(e.AmountUSD)
	}
	in := float64(SanitizeTokens(e.InTok)) / 1e6
	out := float64(SanitizeTokens(e.OutTok)) / 1e6
	reas := float64(SanitizeTokens(e.ReasoningTok)) / 1e6
	cread := float64(SanitizeTokens(e.CacheReadTok)) / 1e6
	cwrite := float64(SanitizeTokens(e.CacheWriteTok)) / 1e6

	cwRate := rate.CacheWrite5m1M
	if e.CacheTTL == "1h" {
		cwRate = rate.CacheWrite1h1M
	}
	total := in*rate.InputPer1M + out*rate.OutputPer1M + reas*rate.ReasoningPer1M + cread*rate.CacheReadPer1M + cwrite*cwRate
	return SanitizeFloat(total)
}

func lookupRate(model string, overrides map[string]ModelRate) (ModelRate, bool) {
	if r, ok := overrides[model]; ok {
		return r, true
	}
	if r, ok := defaultRates[model]; ok {
		return r, true
	}
	return ModelRate{}, false
}

// Summarize aggregates CostEntries strictly into the 3 separate buckets.
func Summarize(entries []core.CostEntry) core.CostSummary {
	var s core.CostSummary
	for _, e := range entries {
		amt := SanitizeFloat(e.AmountUSD)
		units := SanitizeFloat(e.QuotaUnits)
		switch e.BillingBucket {
		case core.BucketMetered:
			s.MeteredUSD += amt
		case core.BucketCredit:
			s.CreditUSD += amt
			s.CreditUnits += units
		case core.BucketAPIEquiv:
			s.APIEquivUSD += amt
		}
		s.TotalEntries++
		s.TotalInTok += SanitizeTokens(e.InTok)
		s.TotalOutTok += SanitizeTokens(e.OutTok)
		s.TotalCacheRead += SanitizeTokens(e.CacheReadTok)
	}
	return s
}
