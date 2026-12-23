package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/host"
	"github.com/hamedtanha/solowolf/internal/service"
)

type fakeControl struct {
	plan       service.ControlPlan
	previewErr error
	applyErr   error
	calls      int
}

func (f *fakeControl) Preview(service.Action) (service.ControlPlan, error) {
	return f.plan, f.previewErr
}

func (f *fakeControl) Apply(p service.ControlPlan, confirmed bool) error {
	f.calls++
	if p != f.plan || !confirmed {
		return errors.New("wrong plan")
	}
	return f.applyErr
}

func TestControlCLI(t *testing.T) {
	id := service.Identity{UnitID: "solowolf-miner.service", FragmentPath: "/tmp/fixture.service", ConfigDigest: strings.Repeat("a", 64)}
	o := service.Observation{
		Identity:   id,
		Runtime:    service.Running,
		Invocation: "old",
		Revision:   "v1",
		Evidence: service.OwnershipEvidence{
			Status: service.RecordPresent,
			Record: service.OwnershipRecord{Version: 1, Identity: id},
		},
	}
	for _, a := range []service.Action{service.Start, service.Restart, service.Stop} {
		o.Runtime = service.Running
		if a == service.Start {
			o.Runtime = service.Stopped
		}
		p, err := service.PlanControl(o, a)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			input   string
			preview error
			apply   error
			code    int
			calls   int
		}{
			{"", nil, nil, 0, 0},
			{"\n", nil, nil, 0, 0},
			{"yes\n", nil, nil, 0, 0},
			{string(a) + "\n", os.ErrNotExist, nil, 1, 0},
			{string(a) + "\n", nil, service.ErrPlanChanged, 1, 1},
			{string(a) + "\n", nil, nil, 0, 1},
		} {
			f := &fakeControl{plan: p, previewErr: tc.preview, applyErr: tc.apply}
			var out bytes.Buffer
			code := controlPrompt(f, a, strings.NewReader(tc.input), &out, io.Discard)
			if code != tc.code || f.calls != tc.calls || strings.Contains(out.String(), "Verified service state") != (tc.calls == 1 && tc.code == 0) {
				t.Fatalf("%s input %q: code=%d calls=%d", a, tc.input, code, f.calls)
			}
		}
		if run([]string{string(a), "ssh.service"}, io.Discard, io.Discard) != 2 {
			t.Fatal("accepted explicit target")
		}
	}
}

func TestMutationPlatform(t *testing.T) {
	for _, tc := range []struct {
		os   string
		arch string
		uid  int
		stop bool
		want bool
	}{
		{"linux", "amd64", 1000, false, true},
		{"linux", "arm64", 1000, false, false},
		{"linux", "arm64", 1000, true, true},
		{"linux", "amd64", 0, true, false},
		{"linux", "amd64", 0, false, false},
		{"darwin", "amd64", 1000, true, false},
	} {
		if got := mutationAllowed(host.Platform{OS: tc.os, Arch: tc.arch}, tc.uid, tc.stop); got != tc.want {
			t.Fatalf("%+v: got %v", tc, got)
		}
	}
}
