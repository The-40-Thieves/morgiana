package cost

import (
	"math"
	"testing"

	"github.com/The-40-Thieves/morgiana/internal/core"
)

func TestComputeTokenUSDAndSanitize(t *testing.T) {
	usd := ComputeTokenUSD("claude-sonnet-4", core.CostEntry{
		InTok:         100_000,
		OutTok:        10_000,
		CacheReadTok:  500_000,
		CacheWriteTok: 100_000,
		CacheTTL:      "1h",
	}, nil)
	// 0.30 + 0.15 + 0.15 + 0.60 = 1.20
	if math.Abs(usd-1.20) > 1e-6 {
		t.Fatalf("expected 1.20, got %f", usd)
	}

	if got := ComputeTokenUSD("ollama/qwen3", core.CostEntry{InTok: 1_000_000}, nil); got != 0 {
		t.Fatalf("expected local ollama cost 0, got %f", got)
	}

	if got := SanitizeFloat(math.NaN()); got != 0 {
		t.Fatalf("expected NaN -> 0, got %f", got)
	}
	if got := SanitizeFloat(math.Inf(1)); got != 0 {
		t.Fatalf("expected +Inf -> 0, got %f", got)
	}
	if got := SanitizeFloat(-5.0); got != 0 {
		t.Fatalf("expected negative -> 0, got %f", got)
	}
}

func TestSummarizeSeparatesBuckets(t *testing.T) {
	sum := Summarize([]core.CostEntry{
		{BillingBucket: core.BucketMetered, AmountUSD: 2.5, InTok: 1000},
		{BillingBucket: core.BucketCredit, AmountUSD: 10.0, QuotaUnits: 4.0},
		{BillingBucket: core.BucketAPIEquiv, AmountUSD: 18.0},
		{BillingBucket: core.BucketMetered, AmountUSD: math.NaN()},
	})
	if math.Abs(sum.MeteredUSD-2.5) > 1e-6 {
		t.Fatalf("metered mismatch: %f", sum.MeteredUSD)
	}
	if math.Abs(sum.CreditUSD-10.0) > 1e-6 || math.Abs(sum.CreditUnits-4.0) > 1e-6 {
		t.Fatalf("credit mismatch: %+v", sum)
	}
	if math.Abs(sum.APIEquivUSD-18.0) > 1e-6 {
		t.Fatalf("api_equiv mismatch: %f", sum.APIEquivUSD)
	}
}
