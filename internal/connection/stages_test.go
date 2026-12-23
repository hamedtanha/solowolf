package connection

import "testing"

func TestStages(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Stages
		want Result
	}{
		{"process only", Stages{Process: OK}, Result{Unknown, "upstream"}},
		{"proxy healthy pool failed", Stages{Process: OK, Proxy: OK, Upstream: Failed, ProxyRequired: true}, Result{Failed, "upstream"}},
		{"mandatory proxy missing", Stages{Process: OK, Upstream: OK, Session: OK, ProxyRequired: true}, Result{Unknown, "proxy"}},
		{"direct healthy", Stages{Process: OK, Upstream: OK, Session: OK}, Result{OK, "session"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Assess(tc.in); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
