package miner

import (
	"strings"
	"testing"
	"time"
)

func TestLatestRate(t *testing.T) {
	const line = `{"MESSAGE":"[2026-12-21 14:37:34] Total: 13.01 MH/s, Temp: 0C","_SYSTEMD_UNIT":"lab.service","_SYSTEMD_INVOCATION_ID":"run","__REALTIME_TIMESTAMP":"1797863854868963"}`
	at := time.UnixMicro(1797863854868963)
	read := func(raw string, age time.Duration, want float64) {
		t.Helper()
		w := latestRate([]byte(raw), "lab.service", "run", at.Add(age))
		if want < 0 {
			if !w.RateAt.IsZero() {
				t.Fatal(w)
			}
		} else if !w.RateAt.Equal(at) || w.RateHPS != want || !w.JobAt.IsZero() {
			t.Fatal(w)
		}
	}
	read(line, 150*time.Second, 13010000)
	read(line, 151*time.Second, -1)
	read(line, -time.Second, -1)
	read(strings.Replace(line, "run", "old", 1), 0, -1)
	read(strings.Replace(line, "lab.service", "other.service", 1), 0, -1)
	read(line+"\n"+strings.Replace(line, "13.01", "0", 1)+"\nbad json", 0, 0)
	read(strings.Replace(line, "Total:", "Benchmark:", 1), 0, -1)
	read("", 0, -1)
}
