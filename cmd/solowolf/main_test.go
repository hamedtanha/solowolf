package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/replaystore"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func TestOfflineStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history")
	if _, err := replaystore.Commit(path, "", "1", nil); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"replay-status", path}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Acceptance: unknown") {
		t.Fatalf("code=%d output=%q error=%q", code, out.String(), errOut.String())
	}
	key := telemetry.SubmissionID{Session: "S", Request: "X"}
	events := []telemetry.Event{
		{ID: telemetry.EventID{Source: "fixture", Boot: "B", Cursor: "1"}, Kind: telemetry.Submit, Submission: key, Interval: "A"},
		{ID: telemetry.EventID{Source: "fixture", Boot: "B", Cursor: "2"}, Kind: telemetry.Accepted, Submission: key},
	}
	if _, err := replaystore.Commit(path, "1", "2", events); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"replay-status", path}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Acceptance: 100.0%") {
		t.Fatalf("code=%d output=%q", code, out.String())
	}
	if code := run([]string{"replay-status", path + ".missing"}, &out, &errOut); code != 1 {
		t.Fatalf("missing snapshot: code=%d", code)
	}
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("usage: code=%d", code)
	}
}

func TestOfflineStatusRejectsInvalidSnapshot(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{dir, filepath.Join(dir, "missing")} {
		var out, errOut bytes.Buffer
		if code := run([]string{"replay-status", path}, &out, &errOut); code != 1 || out.Len() != 0 || errOut.Len() == 0 {
			t.Fatalf("invalid snapshot: code=%d output=%q error=%q", code, out.String(), errOut.String())
		}
	}
}
