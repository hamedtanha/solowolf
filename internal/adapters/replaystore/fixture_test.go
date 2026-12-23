package replaystore

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func TestCountingFixtureAcrossRestart(t *testing.T) {
	var events []telemetry.Event
	add := func(kind telemetry.Kind, session, request, interval string, solved bool) {
		events = append(events, telemetry.Event{
			ID:   telemetry.EventID{Source: "fixture", Boot: "boot", Cursor: fmt.Sprint(len(events))},
			Kind: kind, Submission: telemetry.SubmissionID{Session: session, Request: request},
			Interval: interval, Solved: solved,
		})
	}
	add(telemetry.Submit, "S1", "X", "A", false)
	add(telemetry.Accepted, "S1", "X", "B", false)
	add(telemetry.Submit, "S2", "X", "B", false)
	add(telemetry.Accepted, "S2", "X", "B", true)
	add(telemetry.Submit, "S2", "Y", "B", false)
	add(telemetry.Rejected, "S2", "Y", "B", false)
	add(telemetry.Submit, "S2", "Z", "B", false)
	add(telemetry.Stale, "S2", "Z", "B", false)
	add(telemetry.Height, "", "", "B", false)
	add(telemetry.Height, "", "", "B", false)
	add(telemetry.Accepted, "", "", "B", false)
	add(telemetry.Gap, "", "", "", false)

	path := filepath.Join(t.TempDir(), "history")
	if _, err := Commit(path, "", "first", events[:1]); err != nil {
		t.Fatal(err)
	}
	if _, err := Commit(path, "first", "last", events[1:]); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := Commit(path, "last", "last", events); err != nil {
			t.Fatal(err)
		}
		s, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		want := telemetry.Counts{Accepted: 2, Rejected: 1, Stale: 1, Solved: 1}
		if s.State.Total != want || s.State.Unresolved != 1 || s.State.Gaps != 1 {
			t.Fatalf("replay %d: %+v", i, s.State)
		}
		if s.State.Intervals["A"] != (telemetry.Counts{Accepted: 1}) || s.State.Intervals["B"] != (telemetry.Counts{Accepted: 1, Rejected: 1, Stale: 1, Solved: 1}) {
			t.Fatal("incorrect interval attribution")
		}
		if rate, ok := s.State.Total.Acceptance(); !ok || rate != 0.5 {
			t.Fatalf("acceptance = %v, known = %v", rate, ok)
		}
	}
	if _, ok := (telemetry.Counts{}).Acceptance(); ok {
		t.Fatal("empty evidence must remain unknown")
	}
}
