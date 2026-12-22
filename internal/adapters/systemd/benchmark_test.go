package systemd

import (
	"slices"
	"testing"
)

func TestBenchmarkUnit(t *testing.T) {
	for budget, quota := range map[float64]string{3.8: "380.00%", 0.475: "47.50%"} {
		args := benchmarkUnit(budget)
		for _, required := range []string{"--user", "--wait", "--collect", "--property=RuntimeMaxSec=90", "--property=CPUQuota=" + quota, "--property=RestrictAddressFamilies=AF_UNIX"} {
			if !slices.Contains(args, required) {
				t.Fatal(required)
			}
		}
	}
}
