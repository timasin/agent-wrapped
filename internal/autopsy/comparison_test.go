package autopsy

import (
	"math"
	"testing"
	"time"
)

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-7 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestHighCacheMix(t *testing.T) {
	s := newScan(time.Now(), 30)
	var u usage
	u.Read = 117240
	u.Write = 2752
	u.Input = 7
	u.Output = 430
	st := &session{}
	for i := 0; i < 10000; i++ {
		u.Input = 7
		u.Write = 2753
		if i < 4000 {
			u.Input = 8
			u.Write = 2752
		}
		if i == 9999 {
			u.Output += 1033
		}
		s.request("claude:x", "app", "claude-sonnet-4-6", u, st)
	}
	r := s.finish()
	near(t, *r.CacheEfficiencyPct, 97.7)
	near(t, r.EstimatedUSD, 519.679995)
	near(t, r.SavingsUSD*45/20, .08991)
	near(t, r.WithoutCacheUSD, 3664.515495)
	near(t, r.CacheSavingsUSD, 3144.8355)
	if len(r.Comparisons) != 5 || r.PricedFreshInput != 74000 {
		t.Fatal(r)
	}
	near(t, r.Comparisons[1].CostUSD, r.EstimatedUSD)
	near(t, r.Comparisons[1].SavingsPct, 0)
	near(t, r.Comparisons[2].CostUSD*2, r.Comparisons[3].CostUSD)
	if r.Comparisons[4].WithoutCacheUSD <= r.Comparisons[4].CostUSD {
		t.Fatal(r.Comparisons)
	}
}

func TestWriteOverheadAndCoverage(t *testing.T) {
	s := newScan(time.Now(), 1)
	var u usage
	u.Write = 100000
	u.Creation.Long = 40000
	s.request("claude:a", "p", "claude-sonnet-4-6", u, &session{})
	s.request("claude:b", "p", "missing", u, &session{})
	r := s.finish()
	near(t, r.WithoutCacheUSD, .3)
	near(t, r.EstimatedUSD, .465)
	near(t, r.CacheSavingsUSD, -.165)
	near(t, r.SavingsUSD, 0)
	near(t, r.Comparisons[0].CostUSD, .25)
	if r.Unpriced != 1 || r.PricedWrites != 100000 {
		t.Fatal(r)
	}
}
func TestTargetLimitsAndPremium(t *testing.T) {
	var u usage
	u.Input = 280000
	u.Read = 20000
	u.Output = 1000
	s := newScan(time.Now(), 1)
	s.request("codex:x", "p", "gpt-5.4-mini", u, &session{})
	r := s.finish()
	near(t, r.Comparisons[0].CostUSD, 1.4325)
	near(t, r.Comparisons[0].WithoutCacheUSD, 1.5225)
	if r.Comparisons[4].OverLimit != 1 || r.Comparisons[0].SavingsPct >= 0 {
		t.Fatal(r.Comparisons)
	}
}
