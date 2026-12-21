package systemd

import (
	"strings"
	"testing"
)

const fixture = `Id=cpuminer.service
LoadState=loaded
ActiveState=active
SubState=running
MainPID=1234
UnitFileState=enabled
FragmentPath=/etc/systemd/system/cpuminer.service
DropInPaths=
NeedDaemonReload=no
`

func TestParseSnapshot(t *testing.T) {
	got, err := ParseSnapshot(fixture)
	if err != nil {
		t.Fatal(err)
	}

	want := Snapshot{
		ID:               "cpuminer.service",
		LoadState:        "loaded",
		ActiveState:      "active",
		SubState:         "running",
		MainPID:          1234,
		UnitFileState:    "enabled",
		FragmentPath:     "/etc/systemd/system/cpuminer.service",
		NeedDaemonReload: "no",
	}

	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseStoppedService(t *testing.T) {
	raw := strings.NewReplacer(
		"ActiveState=active", "ActiveState=inactive",
		"SubState=running", "SubState=dead",
		"MainPID=1234", "MainPID=0",
	).Replace(fixture)

	got, err := ParseSnapshot(raw)
	if err != nil {
		t.Fatal(err)
	}

	if got.MainPID != 0 || got.ActiveState != "inactive" {
		t.Fatalf("unexpected stopped state: %+v", got)
	}
}

func TestParseInvalidSnapshot(t *testing.T) {
	tests := map[string]string{
		"empty": "",
		"invalid PID": strings.Replace(
			fixture, "MainPID=1234", "MainPID=invalid", 1,
		),
		"missing PID": strings.Replace(
			fixture, "MainPID=1234\n", "", 1,
		),
		"duplicate": fixture + "MainPID=5678\n",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseSnapshot(raw); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}

func TestRejectInvalidUnit(t *testing.T) {
	for _, unit := range []string{
		"",
		"--test.service",
		"../test.service",
		"*.service",
		"test.timer",
	} {
		if _, err := Inspect(unit); err == nil {
			t.Errorf("expected rejection for %q", unit)
		}
	}
}
