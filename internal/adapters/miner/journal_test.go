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
		w := latestWork([]byte(raw), "lab.service", "run", at.Add(age))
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

func TestStratumWork(t *testing.T) {
	const job = "New Work: Block 981075, Tx 12, Netdiff 1.3468e+14, Job abc"
	const rate = "                      TTF @ 19.00 Mh/s: Block 965508757y360d, Share 26d04h"
	at := time.Unix(1000, 0)
	w := latestWork(nil, "", "", at)
	for _, msg := range []string{
		"New Stratum Diff 10000, Block 981075, Tx 11, Job abc",
		"New Block 981075, Tx 11, Netdiff 1.3468e+14, Job abc",
		"[2026-12-21 14:49:49] " + job,
	} {
		got := applyMessage(w, msg, at)
		if !got.JobAt.Equal(at) {
			t.Fatal(msg)
		}
	}
	w = applyMessage(w, job, at)
	w = applyMessage(w, rate, at)
	if w.RateHPS != 19000000 || !w.RateAt.Equal(at) {
		t.Fatal(w)
	}
	for _, msg := range []string{"stratum_recv_line failed", "...retry after 15 seconds", "Stratum connection established"} {
		got := applyMessage(w, msg, at)
		if !got.JobAt.IsZero() || !got.RateAt.IsZero() {
			t.Fatal(msg)
		}
	}
}

func TestObservedPoolAndDifficulty(t *testing.T) {
	at := time.Now()
	var w Observation
	add := func(msg string) { w = applyMessage(w, msg, at) }
	add("Stratum connect stratum+tcp://stratum.ckpool.org:3333")
	if w.Pool != "" {
		t.Fatal("attempt shown as connected")
	}
	add("Stratum connection established")
	add("New Stratum Diff 10000, Block 981075, Tx 11, Job abc")
	add("Stratum keepalive requesting lower difficulty")
	if w.Pool != "stratum.ckpool.org:3333" || w.Difficulty != 10000 {
		t.Fatal(w)
	}
	add("Stratum connection reset")
	add("Stratum connection established")
	add("New Work: Block 981075, Tx 12, Netdiff 1.3468e+14, Job def")
	if w.Pool != "" || w.Difficulty != 0 {
		t.Fatal("reused old session evidence")
	}
	add("Diff: Net 1.3468e+14, Stratum 10000, Target 5000")
	if w.Difficulty != 10000 {
		t.Fatal(w)
	}
	add("Stratum connect stratum+tcp://user:pass@pool.test:3333")
	add("Stratum connection established")
	if w.Pool != "" || w.Difficulty != 0 {
		t.Fatal("unsafe endpoint or stale difficulty")
	}
}
