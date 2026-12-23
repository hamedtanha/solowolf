package miner

import (
	"testing"
	"time"
)

func TestUserJournalScope(t *testing.T) {
	raw := []byte(`{"_SYSTEMD_UNIT":"user@1000.service","_SYSTEMD_USER_UNIT":"solowolf-miner.service","_UID":"1000","_SYSTEMD_INVOCATION_ID":"current","__REALTIME_TIMESTAMP":"1000000","MESSAGE":"TTF @ 17.56 Mh/s: Block 1y, Share 28d07h"}`)
	now := time.Unix(2, 0)
	for _, tc := range []struct {
		unit string
		run  string
		uid  string
		want float64
	}{
		{"solowolf-miner.service", "current", "1000", 17560000},
		{"solowolf-miner.service", "current", "1001", 0},
		{"solowolf-miner.service", "other", "1000", 0},
		{"other.service", "current", "1000", 0},
		{"solowolf-miner.service", "current", "", 0},
	} {
		got := scopedWork(raw, tc.unit, tc.run, tc.uid, now)
		if got.RateHPS != tc.want {
			t.Fatalf("%+v got %v", tc, got.RateHPS)
		}
	}
}
