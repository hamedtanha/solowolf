package main

import (
	"bytes"
	"strings"
	"testing"

	adapter "github.com/hamedtanha/solowolf/internal/adapters/host"
	domain "github.com/hamedtanha/solowolf/internal/host"
)

func TestInspect(t *testing.T) {
	r := adapter.CPUReport{
		Platform: domain.Platform{OS: "linux", Arch: "amd64"},
		Capacity: domain.Capacity{
			LogicalCPUs:  4,
			AffinityCPUs: 4,
			QuotaCPUs:    1,
		},
		AffinityKnown:   true,
		RawAffinityCPUs: 128,
		QuotaKnown:      true,
		FeaturesKnown:   true,
		Features:        map[string]bool{"avx2": true},
	}

	var out bytes.Buffer

	if code := inspect(&out, r); code != 0 {
		t.Fatalf("exit code=%d", code)
	}

	for _, want := range []string{
		"Effective CPUs : 1.00",
		"CPU Budget     : 0.95",
		"CPU Quota      : 1.00",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in %q", want, out.String())
		}
	}

	r.QuotaKnown = false
	out.Reset()

	if code := inspect(&out, r); code != 1 {
		t.Fatalf("unknown quota: exit code=%d", code)
	}

	if !strings.Contains(out.String(), "Effective CPUs : unknown") {
		t.Fatal(out.String())
	}

	r.Platform.OS = "darwin"
	out.Reset()

	if code := inspect(&out, r); code != 1 {
		t.Fatalf("unsupported platform: exit code=%d", code)
	}
}

func TestRenderServices(t *testing.T) {
	tests := []struct {
		name   string
		report adapter.ServiceReport
		want   string
	}{
		{
			"unknown",
			adapter.ServiceReport{},
			"Service Units  : unknown",
		},
		{
			"empty",
			adapter.ServiceReport{Known: true},
			"Service Units  : no matching units",
		},
		{
			"detected",
			adapter.ServiceReport{
				Known: true,
				Units: []adapter.ServiceUnit{
					{Name: "cpuminer.service", State: "enabled"},
				},
			},
			"cpuminer.service",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			renderServices(&out, tt.report)
			if !strings.Contains(out.String(), tt.want) {
				t.Fatalf("unexpected output: %s", out.String())
			}
		})
	}
}
