package main

import (
	"strings"
	"testing"
)

func TestOfflineBenchmark(t *testing.T) {
	if strings.Join(benchmarkArgs(4), " ") != "-a sha256d -t 4 --benchmark --time-limit=60 --no-color" {
		t.Fatal("unexpected benchmark arguments")
	}
	raw := "Total: 7.08 MH/s, Temp: 0C\n[2026-12-21 14:27:37] Benchmark: 7099.35 kH/s\n"
	if rate, ok := benchmarkRate(raw); !ok || rate != 7099350 {
		t.Fatalf("unexpected result %v", rate)
	}
	for _, bad := range []string{"", "Total: 12 MH/s", "Benchmark: invalid", "Benchmark: -1 MH/s", "Benchmark: 0 H/s", "Benchmark: 0.000 MH/s", "Benchmark: NaN MH/s", "Benchmark: Inf MH/s"} {
		if _, ok := benchmarkRate(bad); ok {
			t.Fatal("accepted invalid report")
		}
	}
}
