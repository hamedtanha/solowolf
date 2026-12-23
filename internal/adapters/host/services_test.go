package host

import "testing"

func TestParseServiceUnits(t *testing.T) {
	raw := `
ssh.service enabled enabled
cpuminer.service enabled enabled
soloctl.timer disabled enabled
solowolf.service static -
network.target static -
`

	units := ParseServiceUnits(raw)

	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}

	if units[0].Name != "cpuminer.service" ||
		units[0].State != "enabled" {
		t.Fatalf("unexpected unit: %+v", units[0])
	}
}

func TestParseServiceUnitsEmpty(t *testing.T) {
	for _, raw := range []string{
		"",
		"ssh.service enabled enabled",
		"invalid",
	} {
		if units := ParseServiceUnits(raw); len(units) != 0 {
			t.Fatalf("unexpected units: %+v", units)
		}
	}
}
