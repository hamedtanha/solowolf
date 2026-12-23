package service

import (
	"strings"
	"testing"
)

func controlFixture() Observation {
	id := Identity{UnitID: "miner.service", FragmentPath: "/etc/systemd/system/miner.service", ConfigDigest: strings.Repeat("a", 64)}
	record := OwnershipRecord{Version: 1, Identity: id}
	return Observation{
		Identity:   id,
		Evidence:   OwnershipEvidence{Status: RecordPresent, Record: record},
		Runtime:    Running,
		Invocation: "first",
		Revision:   "v1",
	}
}

func TestControlTransitions(t *testing.T) {
	for _, tc := range []struct {
		action Action
		from   Runtime
		to     Runtime
	}{
		{Start, Stopped, Running},
		{Start, Failed, Running},
		{Stop, Running, Stopped},
		{Restart, Running, Running},
	} {
		o := controlFixture()
		o.Runtime = tc.from
		p, err := PlanControl(o, tc.action)
		if err != nil {
			t.Fatal(err)
		}
		if a, old, next := p.Preview(); a != tc.action || old != tc.from || next != tc.to {
			t.Fatal("wrong preview")
		}
		if a, err := p.Confirm(o, true); a != tc.action || err != nil {
			t.Fatal("confirmation failed")
		}
		if p.Verify(o) == nil {
			t.Fatal("accepted unchanged state")
		}
		o.Runtime = tc.to
		o.Invocation = "second"
		if err := p.Verify(o); err != nil {
			t.Fatal(err)
		}
		o.Runtime = Failed
		if p.Verify(o) != ErrRuntimeFailed {
			t.Fatal("missing failure")
		}
	}
}

func TestControlGuards(t *testing.T) {
	o := controlFixture()
	p, err := PlanControl(o, Restart)
	if err != nil {
		t.Fatal(err)
	}
	if a, err := p.Confirm(o, false); a != "" || err != ErrNotConfirmed {
		t.Fatal("cancelled plan authorized")
	}
	if _, err := (ControlPlan{}).Confirm(o, true); err == nil {
		t.Fatal("zero plan authorized")
	}
	for _, change := range []func(*Observation){
		func(v *Observation) { v.ReadOnly = true },
		func(v *Observation) { v.Revision = "v2" },
		func(v *Observation) { v.Invocation = "other" },
		func(v *Observation) { v.Invocation = "" },
		func(v *Observation) { v.Runtime = RuntimeUnknown },
		func(v *Observation) { v.Evidence = OwnershipEvidence{} },
		func(v *Observation) { v.Evidence = OwnershipEvidence{Status: RecordEmpty} },
		func(v *Observation) {
			v.Identity.UnitID = "other.service"
			v.Evidence.Record.Identity = v.Identity
		},
	} {
		current := o
		change(&current)
		if a, err := p.Confirm(current, true); a != "" || err == nil {
			t.Fatal("changed observation authorized")
		}
	}
	for _, a := range []Action{Start, "", "invalid"} {
		if _, err := PlanControl(o, a); err == nil {
			t.Fatal("invalid transition authorized")
		}
	}
}
