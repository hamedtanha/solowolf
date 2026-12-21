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
