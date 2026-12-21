package service

import (
	"errors"
	"testing"
)

func TestPlanSetup(t *testing.T) {
	tests := []struct {
		name     string
		presence Presence
		want     State
		wantErr  error
	}{
		{
			"fresh",
			Absent,
			State{Ownership: Managed, Runtime: Stopped},
			nil,
		},
		{
			"existing",
			Present,
			State{},
			ErrServiceExists,
		},
		{
			"unknown",
			PresenceUnknown,
			State{},
			ErrPresenceUnknown,
		},
		{
			"invalid",
			Presence(255),
			State{},
			ErrInvalidPresence,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PlanSetup(tt.presence)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
