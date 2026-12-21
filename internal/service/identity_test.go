package service

import (
	"strings"
	"testing"
)

func TestOwnershipIdentity(t *testing.T) {
	id := Identity{
		UnitID:       "cpuminer.service",
		FragmentPath: "/etc/systemd/system/cpuminer.service",
		ConfigDigest: strings.Repeat("a", 64),
	}

	record := OwnershipRecord{
		Version:  1,
		Identity: id,
	}

	if !id.Valid() {
		t.Fatal("expected valid identity")
	}

	if record.Resolve(id) != Managed {
		t.Fatal("expected managed ownership")
	}

	tests := []struct {
		name   string
		change func(*Identity)
	}{
		{"unit changed", func(i *Identity) {
			i.UnitID = "other.service"
		}},
		{"path changed", func(i *Identity) {
			i.FragmentPath = "/tmp/cpuminer.service"
		}},
		{"config changed", func(i *Identity) {
			i.ConfigDigest = strings.Repeat("b", 64)
		}},
		{"missing digest", func(i *Identity) {
			i.ConfigDigest = ""
		}},
		{"invalid digest", func(i *Identity) {
			i.ConfigDigest = strings.Repeat("z", 64)
		}},
		{"relative path", func(i *Identity) {
			i.FragmentPath = "cpuminer.service"
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observed := id
			tt.change(&observed)

			if record.Resolve(observed) != OwnershipUnknown {
				t.Fatal("ownership must fail closed")
			}
		})
	}

	record.Version = 99
	if record.Resolve(id) != OwnershipUnknown {
		t.Fatal("unsupported record version")
	}

	if (OwnershipRecord{}).Resolve(id) != OwnershipUnknown {
		t.Fatal("empty record must not grant ownership")
	}
}

func TestValidUnitID(t *testing.T) {
	tests := map[string]bool{
		"cpuminer.service":   true,
		"miner@node.service": true,
		"":                   false,
		".service":           false,
		"miner.timer":        false,
		"-miner.service":     false,
		"../miner.service":   false,
		"*.service":          false,
		"my miner.service":   false,
		"miner\x00.service":  false,
	}

	for unit, want := range tests {
		if got := ValidUnitID(unit); got != want {
			t.Errorf("%q: got %t, want %t", unit, got, want)
		}
	}
}
