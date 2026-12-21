package miner

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os/exec"
	"strconv"
	"time"

	"github.com/hamedtanha/solowolf/internal/service"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

// JournalRate reads local samples only. No sample establishes job or pool health.
func JournalRate(unit, invocation string) telemetry.WorkEvidence {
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
	return latestRate(raw, unit, invocation, time.Now())
}

func latestRate(raw []byte, unit, invocation string, now time.Time) telemetry.WorkEvidence {
	lines := bytes.Split(raw, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var row struct {
			Message string `json:"MESSAGE"`
			Unit    string `json:"_SYSTEMD_UNIT"`
			Run     string `json:"_SYSTEMD_INVOCATION_ID"`
			Micros  string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal(lines[i], &row) != nil || row.Unit != unit || row.Run != invocation {
			continue
		}
		hps, ok := ParseHashrate(row.Message)
		if !ok {
			continue
		}
		us, err := strconv.ParseInt(row.Micros, 10, 64)
		at := time.UnixMicro(us)
		if err != nil || us <= 0 || at.After(now) || now.Sub(at) > telemetry.FreshnessLimit {
			break
		}
		return telemetry.WorkEvidence{RateAt: at, RateHPS: hps}
	}
	return telemetry.WorkEvidence{}
}
