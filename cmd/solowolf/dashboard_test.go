package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
)

func TestWatch(t *testing.T) {
	for input, want := range map[string]int{"Q": 1, "سلامq": 1, "خروج\n": 1, "تازه\nq": 2, "\x1b[Arq": 2, "rq": 2, "\nq": 2, "h\x1bq": 2, "\x1b": 1, "": 1} {
		n := 0
		if watch(context.Background(), strings.NewReader(input), io.Discard, nil, func(io.Writer) { n++ }) != 0 || n != want {
			t.Fatalf("%q: %d draws", input, n)
		}
	}
}

func TestDashboardWidth(t *testing.T) {
	var out bytes.Buffer
	s := systemd.Snapshot{LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: 1, ID: strings.Repeat("x", 100) + ".service"}
	w := miner.Observation{Pool: strings.Repeat("a", 65) + ":3335"}
	w.JobAt = time.Now()
	if err := renderView(&out, s, w, true); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if len(line) > 80 {
			t.Fatal(line)
		}
	}
}
