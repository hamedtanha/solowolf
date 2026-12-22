// Package status composes domain evidence for local presentation.
package status

import (
	"fmt"
	"io"
	"time"

	"github.com/hamedtanha/solowolf/internal/connection"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func Assess(now time.Time, stages connection.Stages, work telemetry.WorkEvidence) (string, connection.Result, telemetry.Freshness) {
	link := connection.Assess(stages)
	fresh := telemetry.AssessWork(now, work)
	health := "unknown"
	switch {
	case link.Status == connection.Idle:
		health = "stopped"
	case fresh == telemetry.Expired:
		health = "stale"
	case link.Status == connection.Failed:
		health = "failed"
	case link.Status == connection.OK && fresh == telemetry.Fresh:
		health = "healthy"
	}
	return health, link, fresh
}

func Render(w io.Writer, now time.Time, stages connection.Stages, work telemetry.WorkEvidence, counts *telemetry.Counts) error {
	health, link, fresh := Assess(now, stages, work)
	resolved, acceptance := "unknown", "unknown"
	if counts != nil {
		resolved = fmt.Sprint(counts.Resolved())
		if rate, ok := counts.Acceptance(); ok {
			acceptance = fmt.Sprintf("%.1f%%", rate*100)
		}
	}
	_, err := fmt.Fprintf(w, "SoloWolf | status\nHealth: %s\nConnection: %s (%s)\nWork: %s\nResolved: %s | Acceptance: %s\n", health, link.Status, link.Stage, fresh, resolved, acceptance)
	return err
}
