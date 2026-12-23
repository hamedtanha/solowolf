package replaystore

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func TestRestartAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history")
	key := telemetry.SubmissionID{Session: "S1", Request: "X"}
	submit := telemetry.Event{ID: telemetry.EventID{Source: "fixture", Boot: "B", Cursor: "1"}, Kind: telemetry.Submit, Submission: key, Interval: "A"}
	reply := telemetry.Event{ID: telemetry.EventID{Source: "fixture", Boot: "B", Cursor: "2"}, Kind: telemetry.Accepted, Submission: key, Interval: "B", Solved: true}
	if _, err := Commit(path, "", "1", []telemetry.Event{submit}); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil || s.Checkpoint != "1" || s.State.Pending[key] != "A" {
		t.Fatalf("restart: %+v, %v", s, err)
	}
	if _, err := Commit(path, "1", "2", []telemetry.Event{reply}); err != nil {
		t.Fatal(err)
	}
	if _, err := Commit(path, "1", "3", nil); err == nil {
		t.Fatal("stale checkpoint accepted")
	}
	s, err = Commit(path, "2", "2", []telemetry.Event{submit, reply})
	if err != nil {
		t.Fatal(err)
	}
	want := telemetry.Counts{Accepted: 1, Solved: 1}
	if s.State.Total != want || s.State.Intervals["A"] != want || s.State.Intervals["B"] != (telemetry.Counts{}) {
		t.Fatalf("incorrect replay: %+v", s.State)
	}
	s, err = Load(path)
	if err != nil || s.Checkpoint != "2" || s.State.Total != want {
		t.Fatalf("durable state: %+v, %v", s, err)
	}
}

func TestLoadExistingRequiresRegularSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history")
	if _, err := LoadExisting(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing snapshot: %v", err)
	}
	if s, err := Load(path); err != nil || s.State == nil || s.Checkpoint != "" {
		t.Fatalf("initial state: %+v, %v", s, err)
	}
	if _, err := Commit(path, "", "empty", nil); err != nil {
		t.Fatal(err)
	}
	if s, err := LoadExisting(path); err != nil || s.Checkpoint != "empty" || s.State.Total.Resolved() != 0 {
		t.Fatalf("existing empty snapshot: %+v, %v", s, err)
	}

	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{dir, link, fifo} {
		if _, err := LoadExisting(invalid); err == nil {
			t.Fatalf("accepted non-regular snapshot: %s", invalid)
		}
		if _, err := Load(invalid); err == nil {
			t.Fatalf("treated invalid snapshot as initial state: %s", invalid)
		}
	}
}
