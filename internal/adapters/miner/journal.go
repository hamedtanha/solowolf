package miner

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hamedtanha/solowolf/internal/service"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

type Observation struct {
	telemetry.WorkEvidence
	Pool       string
	Difficulty float64
	pending    string
	Counts     *telemetry.Counts
	LastReply  time.Time
}

var endpoint = regexp.MustCompile(`^Stratum connect stratum\+(?:tcp|ssl|tcps)://([A-Za-z0-9._-]+):([0-9]{1,5})/?$`)
var diffLine = regexp.MustCompile(`^(?:New Stratum Diff |Diff: Net [^,]+, Stratum )([0-9.eE+-]+),`)

// JournalWork scopes job and local rate evidence to one service invocation.
func JournalWork(unit, invocation string) Observation {
	return journalWork(unit, invocation, false)
}

func UserJournalWork(unit, invocation string) Observation {
	return journalWork(unit, invocation, true)
}

func journalWork(unit, invocation string, user bool) Observation {
	id, err := hex.DecodeString(invocation)
	if !service.ValidUnitID(unit) || err != nil || len(id) != 16 || invocation == "00000000000000000000000000000000" {
		return Observation{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	args := []string{"--quiet", "--no-pager", "-b", "-n", "256", "-o", "json",
		"--output-fields=MESSAGE,_SYSTEMD_UNIT,_SYSTEMD_USER_UNIT,_UID,_SYSTEMD_INVOCATION_ID"}
	uid := ""
	if user {
		uid = strconv.Itoa(os.Geteuid())
		args = append(args, "--user", "_SYSTEMD_USER_UNIT="+unit, "_UID="+uid)
	} else {
		args = append(args, "_SYSTEMD_UNIT="+unit)
	}
	args = append(args, "_SYSTEMD_INVOCATION_ID="+invocation)
	raw, err := exec.CommandContext(ctx, "journalctl", args...).Output()
	if err != nil {
		return Observation{}
	}
	return scopedWork(raw, unit, invocation, uid, time.Now())
}

func latestWork(raw []byte, unit, invocation string, now time.Time) Observation {
	return scopedWork(raw, unit, invocation, "", now)
}

func scopedWork(raw []byte, unit, invocation, uid string, now time.Time) Observation {
	lines := bytes.Split(raw, []byte("\n"))
	var work Observation
	for _, line := range lines {
		var row struct {
			Message  string `json:"MESSAGE"`
			Unit     string `json:"_SYSTEMD_UNIT"`
			UserUnit string `json:"_SYSTEMD_USER_UNIT"`
			UID      string `json:"_UID"`
			Run      string `json:"_SYSTEMD_INVOCATION_ID"`
			Micros   string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal(line, &row) != nil || row.Run != invocation {
			continue
		}
		if uid == "" {
			if row.Unit != unit {
				continue
			}
		} else if row.UserUnit != unit || row.UID != uid {
			continue
		}
		us, err := strconv.ParseInt(row.Micros, 10, 64)
		at := time.UnixMicro(us)
		if err != nil || us <= 0 || at.After(now) {
			continue
		}
		for _, message := range strings.Split(row.Message, "\n") {
			work = applyMessage(work, message, at)
		}
	}
	if work.Counts == nil && work.JobAt.IsZero() && now.Sub(work.RateAt) > telemetry.FreshnessLimit {
		return Observation{}
	}
	work.SnapshotAt = now
	return work
}

var (
	logTime = regexp.MustCompile(`^\[\d{4}-\d\d-\d\d \d\d:\d\d:\d\d\]\s+`)
	jobLine = regexp.MustCompile(`^(New Stratum Diff [^,]+, Block \d+, Tx \d+|New (Work: Block|Block) \d+, Tx \d+, Netdiff [^,]+), Job \S+$`)
	ttfLine = regexp.MustCompile(`^TTF @ ([0-9]+(?:\.[0-9]+)?) ([kMGT]?)h/s: Block \S+, Share \S+$`)
	reset   = regexp.MustCompile(`^(Stratum (connect |connection (reset|failed|timeout|established)|authentication failed)|stratum_recv_line (failed|timed out)|\.\.\.retry after |workio thread dead)`)
)

func applyMessage(w Observation, message string, at time.Time) Observation {
	msg := logTime.ReplaceAllString(strings.TrimSpace(message), "")
	// The miner's cumulative counters span reconnects within this invocation.
	if counts, ok := replyCounts(msg); ok {
		w.Counts, w.LastReply = &counts, at
		return w
	}
	cleared := Observation{Counts: w.Counts, LastReply: w.LastReply}
	switch {
	case strings.HasPrefix(msg, "Stratum connect "):
		m := endpoint.FindStringSubmatch(msg)
		if m != nil && len(m[1]) <= 65 {
			if port, err := strconv.ParseUint(m[2], 10, 16); err == nil && port > 0 {
				cleared.pending = m[1] + ":" + m[2]
			}
		}
		return cleared
	case msg == "Stratum connection established":
		cleared.Pool = w.pending
		return cleared
	case reset.MatchString(msg):
		return cleared
	case jobLine.MatchString(msg):
		w.JobAt = at
		w.Difficulty = 0
	default:
		if m := ttfLine.FindStringSubmatch(msg); m != nil {
			// cpuminer reports a placeholder rate with a zero block estimate at startup.
			if strings.Contains(msg, ": Block 0s, Share ") {
				return w
			}
			// Only the leading local rate, never network rate or estimated times.
			msg = "Total: " + m[1] + " " + m[2] + "H/s"
		}
		if hps, ok := ParseHashrate(msg); ok {
			w.RateAt, w.RateHPS = at, hps
		}
	}
	if m := diffLine.FindStringSubmatch(msg); m != nil && !w.JobAt.IsZero() {
		if diff, err := strconv.ParseFloat(m[1], 64); err == nil && diff > 0 && !math.IsInf(diff, 0) {
			w.Difficulty = diff
		}
	}
	return w
}

var replyLine = regexp.MustCompile(`^\x07?\d+ (Accepted |A)(\d+) (Stale |S)(\d+) (Rejected |R)(\d+) (BLOCK SOLVED |B)(\d+), [0-9]+\.[0-9]+ sec \([0-9]+ms\)$`)

func replyCounts(msg string) (telemetry.Counts, bool) {
	m := replyLine.FindStringSubmatch(msg)
	if m == nil {
		return telemetry.Counts{}, false
	}
	var c telemetry.Counts
	labels := 0
	for i, field := range []*uint64{&c.Accepted, &c.Stale, &c.Rejected, &c.Solved} {
		n, err := strconv.ParseUint(m[2*i+2], 10, 32)
		if err != nil {
			return telemetry.Counts{}, false
		}
		if len(m[2*i+1]) > 1 {
			if n == 0 {
				return telemetry.Counts{}, false
			}
			labels++
		}
		*field = n
	}
	return c, labels == 1 && c.Solved <= c.Accepted
}
