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

func TestInvocationReplies(t *testing.T) {
	var w Observation
	at := time.Unix(1000, 0)
	for _, msg := range []string{
		"1 Accepted 1 S0 R0 B0, 151.183 sec (401ms)",
		"Stratum connection reset",
		"Stratum connection established",
		"Accepted 0 1 100.0%",
	} {
		w = applyMessage(w, msg, at)
	}
	if w.Counts == nil || w.Counts.Accepted != 1 {
		t.Fatal(w)
	}
	for _, msg := range []string{
		"2 Accepted 2 S0 R0 B0, 331.084 sec (183ms)",
		"[2026-12-22 11:10:12] 3 Accepted 3 S0 R0 B0, 86.480 sec (204ms)",
		"3 Accepted 3 S0 R0 B0, 86.480 sec (204ms)",
		"4 A3 Stale 1 R0 B0, 1.000 sec (12ms)",
		"5 A3 S1 Rejected 1 B0, 1.000 sec (13ms)",
	} {
		w = applyMessage(w, msg, at)
	}
	w = applyMessage(w, "Accepted 3 3 100.0%", at.Add(time.Minute))
	if w.Counts.Accepted != 3 || w.Counts.Stale != 1 || w.Counts.Rejected != 1 || !w.LastReply.Equal(at) {
		t.Fatal(w)
	}
	if _, ok := replyCounts("6 A3 S1 R1 BLOCK SOLVED 4, 1.000 sec (12ms)"); ok {
		t.Fatal("invalid solved count")
	}
}

func TestStartupEstimate(t *testing.T) {
	now := time.Now()
	w := applyMessage(Observation{}, "New Stratum Diff 10000, Block 981210, Tx 10, Job abc", now)
	w = applyMessage(w, "TTF @ 80.00 h/s: Block 0s, Share 17024y023d", now)
	if !w.RateAt.IsZero() || w.JobAt.IsZero() || w.Difficulty != 10000 {
		t.Fatal("startup estimate must not supply a rate or discard job evidence")
	}
	w = applyMessage(w, "TTF @ 17.56 Mh/s: Block 1044633431y002d, Share 28d07h", now)
	if w.RateHPS != 17560000 {
		t.Fatal("missing measured rate")
	}
	w = applyMessage(Observation{}, "Total: 80.00 H/s", now)
	if w.RateHPS != 80 {
		t.Fatal("genuine low rates remain valid")
	}
}
