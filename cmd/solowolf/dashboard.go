package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/service"
)

func terminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func dashboard(args []string, in, out, stderr *os.File) int {
	if len(args) > 1 || (len(args) == 1 && !service.ValidUnitID(args[0])) {
		fmt.Fprintln(stderr, "usage: solowolf dashboard [unit.service]")
		return 2
	}
	if runtime.GOOS != "linux" || !terminal(in) || !terminal(out) || os.Getenv("TERM") == "dumb" || os.Getenv("TERM") == "" {
		return currentStatus(args, out, stderr)
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	return watch(in, out, ticker.C, func(w io.Writer) {
		showStatus(args, w, w, func(dst io.Writer, s systemd.Snapshot, work miner.Observation) error {
			return renderView(dst, s, work, true)
		})
	})
}

func watch(in io.Reader, out io.Writer, ticks <-chan time.Time, draw func(io.Writer)) int {
	commands := make(chan string)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer close(commands)
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			select {
			case commands <- strings.ToLower(strings.TrimSpace(scanner.Text())):
			case <-done:
				return
			}
		}
	}()
	for {
		var frame bytes.Buffer
		frame.WriteString("\033[H\033[2J")
		draw(&frame)
		frame.WriteString("\n  Read only   Auto 5s   [R] Refresh   [Q] Quit   + Enter\n> ")
		if _, err := frame.WriteTo(out); err != nil {
			return 1
		}
	wait:
		for {
			select {
			case <-ticks:
				break wait
			case cmd, ok := <-commands:
				if !ok || cmd == "q" || cmd == "quit" || cmd == "خروج" {
					fmt.Fprintln(out)
					return 0
				}
				if cmd == "r" || cmd == "" || cmd == "تازه" {
					break wait
				}
			}
		}
	}
}
