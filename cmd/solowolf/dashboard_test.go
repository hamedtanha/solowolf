package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"testing/iotest"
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

func TestWatchFragmentedEscapeSequences(t *testing.T) {
	for _, input := range []string{"\x1b[Arq", "\x1bOHrq", "\x1b[1;5Rrq"} {
		n := 0
		reader := iotest.OneByteReader(strings.NewReader(input))
		if watch(context.Background(), reader, io.Discard, nil, func(io.Writer) { n++ }) != 0 || n != 2 {
			t.Fatalf("%q: %d draws", input, n)
		}
	}
}

func TestDashboardStandaloneEscape(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	done := make(chan struct{})
	defer close(done)
	commands := dashboardCommands(reader, done)
	if _, err := writer.Write([]byte{0x1b}); err != nil {
		t.Fatal(err)
	}
	select {
	case key := <-commands:
		if key != '\x1b' {
			t.Fatalf("unexpected key: %q", key)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("standalone Escape was not dispatched")
	}
}
