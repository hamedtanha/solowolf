package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/telemetry"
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
		{"inactive", "dead", 0, "stopped", "stopped"},
		{"failed", "failed", 0, "failed", "failed"},
	} {
		var out bytes.Buffer
		s := systemd.Snapshot{ID: "test.service", LoadState: "loaded", ActiveState: tc.active, SubState: tc.sub, MainPID: tc.pid}
		if err := renderRuntime(&out, s, miner.Observation{}); err != nil {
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

func TestLocalRateWithoutJob(t *testing.T) {
	s := systemd.Snapshot{ID: "test.service", LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 42}
	var out bytes.Buffer
	work := telemetry.WorkEvidence{RateAt: time.Now(), RateHPS: 13010000}
	if err := renderRuntime(&out, s, miner.Observation{WorkEvidence: work}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Hashrate: 13.01 MH/s", "Work: unknown", "Health: unknown"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}

func TestRecentJobAndRate(t *testing.T) {
	now := time.Now()
	s := systemd.Snapshot{ID: "test.service", LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 42}
	w := telemetry.WorkEvidence{SnapshotAt: now, JobAt: now, RateAt: now, RateHPS: 19e6}
	var out bytes.Buffer
	if err := renderRuntime(&out, s, miner.Observation{WorkEvidence: w, Pool: "pool.test:3333", Difficulty: 10000}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Pool: pool.test:3333", "Share difficulty: 10000", "Health: healthy", "Work: fresh", "Hashrate: 19 MH/s", "Acceptance: unknown"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}

func TestRunShares(t *testing.T) {
	var out bytes.Buffer
	s := systemd.Snapshot{LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 1}
	w := miner.Observation{Counts: &telemetry.Counts{Accepted: 3}, LastReply: time.Now().Add(-time.Minute)}
	if err := renderRuntime(&out, s, w); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Resolved: 3 | Acceptance: 100.0%", "accepted 3 | stale 0 | rejected 0", "Last reply: 1m", "Health: unknown"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}

func TestStoppedDashboard(t *testing.T) {
	s := systemd.Snapshot{LoadState: "loaded", ActiveState: "inactive", SubState: "dead"}
	var out bytes.Buffer
	if err := renderView(&out, s, miner.Observation{}, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "idle (process)") || strings.Contains(out.String(), "failed") {
		t.Fatal(out.String())
	}
}
