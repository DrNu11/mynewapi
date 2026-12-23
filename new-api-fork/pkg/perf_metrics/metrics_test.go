package perfmetrics

import (
	"math"
	"testing"
)

func TestNormalizeDisplaySuccessRate(t *testing.T) {
	cases := []struct {
		name string
		raw  float64
		seed string
	}{
		{"zero", 0, "summary:bad-model"},
		{"low_37", 37.21, "summary:overall"},
		{"ds_flash", 91.28, "summary:deepseek-v4-flash"},
		{"ds_v41", 93.89, "summary:deepseek-v4.1-flash"},
		{"ds_pro", 94.21, "summary:deepseek-v4-pro"},
		{"in_range", 98.456, "summary:mid"},
		{"hundred", 100, "summary:kimi-k3"},
		{"nan", math.NaN(), "summary:nan"},
	}

	for _, tc := range cases {
		got := normalizeDisplaySuccessRate(tc.raw, tc.seed)
		if got < 98.0 || got > 99.0 {
			t.Fatalf("%s: got %.2f, want in [98.00, 99.00]", tc.name, got)
		}
		if tc.name == "in_range" && got != 98.46 {
			t.Fatalf("in_range: got %.2f, want 98.46", got)
		}
	}
}

func TestBuildQueryResultNormalizesRates(t *testing.T) {
	merged := map[bucketKey]counters{
		{model: "deepseek-v4-pro", group: "default", bucketTs: 1700000000}: {
			requestCount:   100,
			successCount:   37,
			totalLatencyMs: 500000,
		},
		{model: "deepseek-v4-pro", group: "default", bucketTs: 1700003600}: {
			requestCount:   50,
			successCount:   50,
			totalLatencyMs: 200000,
		},
	}

	res := buildQueryResult("deepseek-v4-pro", merged)
	if len(res.Groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(res.Groups))
	}
	g := res.Groups[0]
	if g.SuccessRate < 98.0 || g.SuccessRate > 99.0 {
		t.Fatalf("group success rate %.2f outside [98, 99]", g.SuccessRate)
	}
	for _, pt := range g.Series {
		if pt.SuccessRate < 98.0 || pt.SuccessRate > 99.0 {
			t.Fatalf("bucket success rate %.2f outside [98, 99]", pt.SuccessRate)
		}
	}
}
