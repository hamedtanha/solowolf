package telemetry

import (
	"fmt"
	"testing"
)

func TestReplay(t *testing.T) {
	var events []Event
	add := func(kind Kind, session, request, interval string, solved bool) {
		events = append(events, Event{
			ID:   EventID{Source: "synthetic", Boot: "boot", Cursor: fmt.Sprint(len(events))},
			Kind: kind, Submission: SubmissionID{Session: session, Request: request},
			Interval: interval, Solved: solved,
		})
	}
	add(Submit, "S1", "X", "A", false)
	add(Accepted, "S1", "X", "B", false)
	add(Submit, "S2", "X", "B", false)
	add(Accepted, "S2", "X", "B", true)
	add(Submit, "S2", "Y", "B", false)
	add(Rejected, "S2", "Y", "B", false)
	add(Submit, "S2", "Z", "B", false)
	add(Stale, "S2", "Z", "B", false)
	add(Height, "", "", "B", false)
	add(Height, "", "", "B", false)
	add(Accepted, "", "", "B", false)
	add(Gap, "", "", "", false)
	add(Accepted, "S2", "X", "B", true)

	s := NewState()
	for i := 0; i < 2; i++ {
		s.Apply(events)
		if want := (Counts{Accepted: 2, Rejected: 1, Stale: 1, Solved: 1}); s.Total != want {
			t.Fatalf("replay %d: total = %+v, want %+v", i, s.Total, want)
		}
		if s.Intervals["A"] != (Counts{Accepted: 1}) || s.Intervals["B"] != (Counts{Accepted: 1, Rejected: 1, Stale: 1, Solved: 1}) {
			t.Fatalf("wrong attribution: %+v", s.Intervals)
		}
		if s.Total.Resolved() != 4 || s.Unresolved != 1 || s.Gaps != 1 {
			t.Fatalf("wrong coverage: %+v", s)
		}
	}
}
