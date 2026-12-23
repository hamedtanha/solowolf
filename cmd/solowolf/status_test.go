package main

import (
	"bytes"
	"errors"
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

func TestSampleStatusRechecksInvocation(t *testing.T) {
	now := time.Unix(1000, 0)
	running := systemd.Snapshot{ID: "test.service", LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 42, InvocationID: "first"}
	restarted := running
	restarted.InvocationID = "second"
	stopped := running
	stopped.ActiveState, stopped.SubState, stopped.MainPID = "inactive", "dead", 0
	missing := running
	missing.LoadState = "not-found"
	oldWork := miner.Observation{WorkEvidence: telemetry.WorkEvidence{SnapshotAt: now, JobAt: now, RateAt: now, RateHPS: 19e6}}
	for _, tc := range []struct {
		name      string
		before    systemd.Snapshot
		after     systemd.Snapshot
		secondErr error
		wantReads int
		wantWork  bool
		wantErr   bool
	}{
		{"stable", running, running, nil, 2, true, false},
		{"restart same PID", running, restarted, nil, 2, false, false},
		{"stop", running, stopped, nil, 2, false, false},
		{"disappeared", running, missing, nil, 2, false, true},
		{"observation failed", running, running, errors.New("unavailable"), 2, false, true},
		{"already stopped", stopped, stopped, nil, 1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads, journals := 0, 0
			inspect := func(unit string) (systemd.Snapshot, error) {
				if unit != running.ID {
					t.Fatal(unit)
				}
				reads++
				if reads == 1 {
					return tc.before, nil
				}
				return tc.after, tc.secondErr
			}
			journal := func(unit, invocation string) miner.Observation {
				journals++
				if unit != running.ID || invocation != running.InvocationID {
					t.Fatal(unit, invocation)
				}
				return oldWork
			}
			snap, work, err := sampleStatus(running.ID, inspect, journal)
			if reads != tc.wantReads || journals != tc.wantReads-1 || (err != nil) != tc.wantErr {
				t.Fatalf("reads=%d journals=%d err=%v", reads, journals, err)
			}
			if !tc.wantErr && snap != tc.after {
				t.Fatalf("snapshot: %+v", snap)
			}
			want := miner.Observation{}
			if tc.wantWork {
				want = oldWork
			}
			if work != want {
				t.Fatalf("work: %+v", work)
			}
		})
	}
}

func TestUserSnapshotRechecksInvocation(t *testing.T) {
	before := systemd.Snapshot{ID: "solowolf-miner.service", LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 42, InvocationID: "first"}
	after := before
	after.InvocationID = "second"
	var out, stderr bytes.Buffer
	reads, journals := 0, 0
	rc := renderSnapshot(&out, &stderr, before, func(unit string) (systemd.Snapshot, error) {
		reads++
		if unit != before.ID {
			t.Fatal(unit)
		}
		return after, nil
	}, func(unit, invocation string) miner.Observation {
		journals++
		if unit != before.ID || invocation != before.InvocationID {
			t.Fatal(unit, invocation)
		}
		return miner.Observation{Counts: &telemetry.Counts{Accepted: 1}}
	}, renderRuntime)
	if rc != 0 || reads != 1 || journals != 1 || !strings.Contains(out.String(), "Resolved: unknown") {
		t.Fatalf("rc=%d reads=%d journals=%d output=%q error=%q", rc, reads, journals, out.String(), stderr.String())
	}
}
