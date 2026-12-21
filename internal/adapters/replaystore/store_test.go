package replaystore

import (
	"path/filepath"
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
