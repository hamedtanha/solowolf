package telemetry

import (
	"math"
	"time"
)

const FreshnessLimit = 150 * time.Second

type Freshness string

const (
	Fresh   Freshness = "fresh"
	Expired Freshness = "stale"
	Unknown Freshness = "unknown"
)

type WorkEvidence struct {
	SnapshotAt time.Time
	JobAt      time.Time
	RateAt     time.Time
	RateHPS    float64
}

func ageStatus(now, observed time.Time) Freshness {
	if observed.IsZero() || observed.After(now) {
		return Unknown
	}
	if now.Sub(observed) > FreshnessLimit {
		return Expired
	}
	return Fresh
}

// AssessWork requires current snapshot, job and positive finite rate evidence.
// Share frequency is deliberately not an input.
func AssessWork(now time.Time, e WorkEvidence) Freshness {
	statuses := []Freshness{ageStatus(now, e.SnapshotAt), ageStatus(now, e.JobAt), ageStatus(now, e.RateAt)}
	for _, status := range statuses {
		if status == Expired {
			return Expired
		}
	}
	for _, status := range statuses {
		if status == Unknown {
			return Unknown
		}
	}
	if !(e.RateHPS > 0) || math.IsInf(e.RateHPS, 0) {
		return Unknown
	}
	return Fresh
}
