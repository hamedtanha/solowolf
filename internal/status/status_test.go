package status

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/hamedtanha/solowolf/internal/connection"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func TestStatus(t *testing.T) {
	now := time.Unix(1000, 0)
	work := telemetry.WorkEvidence{SnapshotAt: now, JobAt: now, RateAt: now, RateHPS: 100}
	direct := connection.Stages{Process: connection.OK, Upstream: connection.OK, Session: connection.OK}
	for _, tc := range []struct {
		name   string
		now    time.Time
		stages connection.Stages
		want   string
	}{
		{"direct no shares", now, direct, "Health: healthy"},
		{"stale snapshot", now.Add(151 * time.Second), direct, "Health: stale"},
		{"process only", now, connection.Stages{Process: connection.OK}, "Health: unknown"},
		{"upstream failed", now, connection.Stages{Process: connection.OK, Upstream: connection.Failed}, "Health: failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Render(&out, tc.now, tc.stages, work, &telemetry.Counts{}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "Acceptance: unknown") {
				t.Fatal(out.String())
			}
		})
	}
}
