package miner

import (
	"math"
	"testing"
)

func TestParseHashrate(t *testing.T) {
	tests := []struct {
		name string
		line string
		want float64
		ok   bool
	}{
		{
			"real megahash",
			"[2026-12-21 14:26:39] Total: 11.71 MH/s, Temp: 0C, Freq: 0.000/0.000 GHz",
			11710000, true,
		},
		{
			"real kilohash",
			"[2026-12-21 14:27:37] Total: 7072.97 kH/s, Temp: 0C, Freq: 0.000/0.000 GHz",
			7072970, true,
		},
		{"hash", "Total: 125 H/s", 125, true},
		{"gigahash", "Total: 1.25 GH/s", 1.25e9, true},
		{"terahash", "Total: 2 TH/s", 2e12, true},
		{"zero", "Total: 0 H/s", 0, true},
		{"negative", "Total: -2 MH/s", 0, false},
		{"invalid", "Total: NaN MH/s", 0, false},
		{"unknown unit", "Total: 5 XH/s", 0, false},
		{"benchmark", "Benchmark: 7099.35 kH/s", 0, false},
		{"unrelated", "CPU features: AVX2 AES", 0, false},
		{"empty", "", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseHashrate(tt.line)

			if ok != tt.ok || math.Abs(got-tt.want) > 0.001 {
				t.Fatalf(
					"got (%v,%v), want (%v,%v)",
					got, ok, tt.want, tt.ok,
				)
			}
		})
	}
}
