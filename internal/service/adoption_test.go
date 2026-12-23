package service

import (
	"errors"
	"testing"
)

func TestAdopt(t *testing.T) {
	tests := []struct {
		name      string
		ownership Ownership
		confirmed bool
		want      Ownership
		wantErr   error
	}{
		{"unknown", OwnershipUnknown, true,
			OwnershipUnknown, ErrOwnershipUnknown},
		{"no consent", Unmanaged, false,
			Unmanaged, ErrConsentRequired},
		{"confirmed", Unmanaged, true,
			Managed, nil},
		{"already managed", Managed, false,
			Managed, nil},
		{"invalid", Ownership(255), true,
			Ownership(255), ErrInvalidOwnership},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, runtime := range []Runtime{
				RuntimeUnknown,
				Stopped,
				Running,
				Failed,
			} {
				before := State{
					Ownership: tt.ownership,
					Runtime:   runtime,
				}

				after, err := Adopt(before, tt.confirmed)

				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("unexpected error: %v", err)
				}

				if after.Ownership != tt.want {
					t.Fatal("unexpected ownership")
				}

				if after.Runtime != before.Runtime {
					t.Fatal("adoption changed runtime state")
				}

				if err != nil && after != before {
					t.Fatal("failed adoption changed state")
				}
			}
		})
	}
}
