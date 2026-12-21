package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
)

func TestRuntimeStatus(t *testing.T) {
	for _, tc := range []struct {
		active, sub string
		pid         uint64
		state       string
		health      string
	}{
		{"active", "running", 42, "running", "unknown"},
		{"active", "running", 0, "unknown", "unknown"},
		{"inactive", "dead", 0, "stopped", "failed"},
		{"failed", "failed", 0, "failed", "failed"},
	} {
		var out bytes.Buffer
		s := systemd.Snapshot{ID: "test.service", LoadState: "loaded", ActiveState: tc.active, SubState: tc.sub, MainPID: tc.pid}
		if err := renderRuntime(&out, s); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Service: " + tc.state, "Health: " + tc.health, "Resolved: unknown", "Hashrate: unknown"} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q in %q", want, out.String())
			}
		}
		for _, line := range strings.Split(out.String(), "\n") {
			if len(line) > 80 || strings.Contains(line, "\x1b") {
				t.Fatalf("unexpected line: %q", line)
			}
		}
	}
}

func TestStatusUsage(t *testing.T) {
	for _, args := range [][]string{{"status", "../bad.service"}, {"status", "a.service", "b.service"}, {"status", "خروج"}} {
		var out, stderr bytes.Buffer
		if run(args, &out, &stderr) != 2 || out.Len() != 0 {
			t.Fatal(args)
		}
	}
}
