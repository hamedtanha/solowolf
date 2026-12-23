package systemd

import (
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func TestRuntime(t *testing.T) {
	tests := []struct {
		name   string
		load   string
		active string
		sub    string
		pid    uint64
		want   service.Runtime
	}{
		{"running", "loaded", "active", "running", 1234, service.Running},
		{"stopped", "loaded", "inactive", "dead", 0, service.Stopped},
		{"failed", "loaded", "failed", "failed", 0, service.Failed},
		{"starting", "loaded", "activating", "start", 1234, service.RuntimeUnknown},
		{"stopping", "loaded", "deactivating", "stop", 1234, service.RuntimeUnknown},
		{"exited", "loaded", "active", "exited", 0, service.RuntimeUnknown},
		{"missing PID", "loaded", "active", "running", 0, service.RuntimeUnknown},
		{"unexpected PID", "loaded", "inactive", "dead", 1234, service.RuntimeUnknown},
		{"not found", "not-found", "inactive", "dead", 0, service.RuntimeUnknown},
		{"unknown", "", "", "", 0, service.RuntimeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Snapshot{
				LoadState:   tt.load,
				ActiveState: tt.active,
				SubState:    tt.sub,
				MainPID:     tt.pid,
			}

			if got := s.Runtime(); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
