package telemetry

import (
	"math"
	"testing"
	"time"
)

func TestFreshnessBoundary(t *testing.T) {
	now := time.Unix(1000, 0)
	e := WorkEvidence{SnapshotAt: now, JobAt: now, RateAt: now, RateHPS: 100}
	for _, tc := range []struct {
		age  time.Duration
		want Freshness
	}{
		{0, Fresh},
		{150 * time.Second, Fresh},
		{151 * time.Second, Expired},
	} {
		if got := AssessWork(now.Add(tc.age), e); got != tc.want {
			t.Fatalf("age %v: got %s, want %s", tc.age, got, tc.want)
		}
	}
	e.JobAt = time.Time{}
	if got := AssessWork(now, e); got != Unknown {
		t.Fatalf("missing job: %s", got)
	}
	e.JobAt = now
	e.RateHPS = 0
	if got := AssessWork(now, e); got != Unknown {
		t.Fatalf("zero rate: %s", got)
	}
	e.RateHPS = 100
	e.SnapshotAt = now.Add(-151 * time.Second)
	if got := AssessWork(now, e); got != Expired {
		t.Fatalf("old snapshot: %s", got)
	}
}

func TestFreshnessRejectsInvalidRates(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, rate := range []float64{-1, 0, math.NaN(), math.Inf(1), math.Inf(-1)} {
		e := WorkEvidence{SnapshotAt: now, JobAt: now, RateAt: now, RateHPS: rate}
		if got := AssessWork(now, e); got != Unknown {
			t.Fatalf("rate %v: got %s, want %s", rate, got, Unknown)
		}
	}
}
