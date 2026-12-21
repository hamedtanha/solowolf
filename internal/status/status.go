// Package status composes domain evidence for local presentation.
package status

import (
	"fmt"
	"io"
	"time"

	"github.com/hamedtanha/solowolf/internal/connection"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func Render(w io.Writer, now time.Time, stages connection.Stages, work telemetry.WorkEvidence, counts telemetry.Counts) error {
	link := connection.Assess(stages)
	fresh := telemetry.AssessWork(now, work)
	health := "unknown"
	switch {
	case fresh == telemetry.Expired:
		health = "stale"
	case link.Status == connection.Failed:
		health = "failed"
	case link.Status == connection.OK && fresh == telemetry.Fresh:
		health = "healthy"
	}
	acceptance := "unknown"
	if rate, ok := counts.Acceptance(); ok {
		acceptance = fmt.Sprintf("%.1f%%", rate*100)
	}
	_, err := fmt.Fprintf(w, "SoloWolf | status\nHealth: %s\nConnection: %s (%s)\nWork: %s\nResolved: %d | Acceptance: %s\n", health, link.Status, link.Stage, fresh, counts.Resolved(), acceptance)
	return err
}
