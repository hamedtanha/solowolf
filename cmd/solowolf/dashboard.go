package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTSTP)
	defer stop()
	stty := func(args ...string) ([]byte, error) {
		cmd := exec.Command("/usr/bin/stty", args...)
		cmd.Stdin = in
		return cmd.Output()
	}
	state, err := stty("-g")
	if err != nil {
		return currentStatus(args, out, stderr)
	}
	defer func() {
		if _, err := stty(strings.TrimSpace(string(state))); err != nil {
			fmt.Fprintln(stderr, "Terminal restore failed. Run stty sane.")
		}
	}()
	if _, err := stty("-icanon", "-echo", "min", "1", "time", "0"); err != nil {
		return currentStatus(args, out, stderr)
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	return watch(ctx, in, out, ticker.C, func(w io.Writer) {
		showStatus(args, w, w, func(dst io.Writer, s systemd.Snapshot, work miner.Observation) error {
			return renderView(dst, s, work, true)
		})
	})
}

// dashboardCommands separates terminal reads from Escape sequence decoding.
func dashboardCommands(in io.Reader, done <-chan struct{}) <-chan rune {
	raw := make(chan rune)
	commands := make(chan rune)
	go func() {
		defer close(raw)
		reader := bufio.NewReader(in)
		for {
			key, _, err := reader.ReadRune()
			if err != nil {
				return
			}
			select {
			case raw <- key:
			case <-done:
				return
			}
		}
	}()
	go func() {
		defer close(commands)
		const escapeWait = 150 * time.Millisecond
		var timeout <-chan time.Time
		var escape, sequence bool
		var word string
		emit := func(key rune) bool {
			if key >= 0x600 && key <= 0x6ff {
				word += string(key)
				if len(word) > 16 {
					word = ""
				}
				return true
			}
			if key == '\n' || key == '\r' {
				switch word {
				case "خروج":
					key = 'q'
				case "تازه":
					key = 'r'
				}
			}
			word = ""
			select {
			case commands <- key:
				return true
			case <-done:
				return false
			}
		}
		for {
			select {
			case <-done:
				return
			case <-timeout:
				if escape && !emit('\x1b') {
					return
				}
				escape, sequence, timeout = false, false, nil
			case key, ok := <-raw:
				if !ok {
					if escape {
						emit('\x1b')
					}
					return
				}
				if sequence {
					// CSI/SS3 sequences end at the first final byte.
					if key >= 64 && key <= 126 {
						sequence, timeout = false, nil
					} else {
						timeout = time.After(escapeWait)
					}
					continue
				}
				if escape {
					escape, timeout = false, nil
					if key == '[' || key == 'O' {
						sequence, timeout = true, time.After(escapeWait)
						continue
					}
					if !emit('\x1b') {
						return
					}
				}
				if key == '\x1b' {
					escape, timeout = true, time.After(escapeWait)
					continue
				}
				if !emit(key) {
					return
				}
			}
		}
	}()
	return commands
}

func watch(ctx context.Context, in io.Reader, out io.Writer, ticks <-chan time.Time, draw func(io.Writer)) int {
	done := make(chan struct{})
	defer close(done)
	commands := dashboardCommands(in, done)
	help := false
	for {
		var frame bytes.Buffer
		frame.WriteString("\033[H\033[2J")
		if help {
			frame.WriteString("  SoloWolf | Help\n\n  R or Enter   Refresh now\n  H            Toggle help\n  Esc          Back or quit\n  Q            Quit without stopping the miner\n\n  Unknown = no verified data. Stale = old evidence.\n")
		} else {
			draw(&frame)
		}
		frame.WriteString("\n  Read only   Auto 5s   [R] Refresh   [H] Help   [Q] Quit\n")
		if _, err := frame.WriteTo(out); err != nil {
			return 1
		}
	wait:
		for {
			select {
			case <-ctx.Done():
				return 0
			case <-ticks:
				if !help {
					break wait
				}
			case key, ok := <-commands:
				if !ok || key == 'q' || key == 'Q' || key == '\x03' || key == '\x04' {
					return 0
				}
				switch key {
				case 'h', 'H':
					help = !help
				case '\x1b':
					if !help {
						return 0
					}
					help = false
				case 'r', 'R', '\n', '\r':
					help = false
				default:
					continue
				}
				break wait
			}
		}
	}
}
