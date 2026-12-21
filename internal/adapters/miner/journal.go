package miner

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hamedtanha/solowolf/internal/service"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

// JournalWork scopes job and local rate evidence to one service invocation.
func JournalWork(unit, invocation string) telemetry.WorkEvidence {
	id, err := hex.DecodeString(invocation)
	if !service.ValidUnitID(unit) || err != nil || len(id) != 16 || invocation == "00000000000000000000000000000000" {
		return telemetry.WorkEvidence{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "journalctl", "--quiet", "--no-pager", "-b", "-n", "64", "-o", "json",
		"--output-fields=MESSAGE,_SYSTEMD_UNIT,_SYSTEMD_INVOCATION_ID",
		"_SYSTEMD_UNIT="+unit, "_SYSTEMD_INVOCATION_ID="+invocation).Output()
	if err != nil {
		return telemetry.WorkEvidence{}
	}
	return latestWork(raw, unit, invocation, time.Now())
}

func latestWork(raw []byte, unit, invocation string, now time.Time) telemetry.WorkEvidence {
	lines := bytes.Split(raw, []byte("\n"))
	var work telemetry.WorkEvidence
	for _, line := range lines {
		var row struct {
			Message string `json:"MESSAGE"`
			Unit    string `json:"_SYSTEMD_UNIT"`
			Run     string `json:"_SYSTEMD_INVOCATION_ID"`
			Micros  string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal(line, &row) != nil || row.Unit != unit || row.Run != invocation {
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
	if work.JobAt.IsZero() && now.Sub(work.RateAt) > telemetry.FreshnessLimit {
		return telemetry.WorkEvidence{}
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

func applyMessage(w telemetry.WorkEvidence, message string, at time.Time) telemetry.WorkEvidence {
	msg := logTime.ReplaceAllString(strings.TrimSpace(message), "")
	switch {
	case reset.MatchString(msg):
		return telemetry.WorkEvidence{}
	case jobLine.MatchString(msg):
		w.JobAt = at
	default:
		if m := ttfLine.FindStringSubmatch(msg); m != nil {
			// Only the leading local rate, never network rate or estimated times.
			msg = "Total: " + m[1] + " " + m[2] + "H/s"
		}
		if hps, ok := ParseHashrate(msg); ok {
			w.RateAt, w.RateHPS = at, hps
		}
	}
	return w
}
