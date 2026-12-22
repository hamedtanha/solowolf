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

func watch(ctx context.Context, in io.Reader, out io.Writer, ticks <-chan time.Time, draw func(io.Writer)) int {
	commands := make(chan rune)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer close(commands)
		reader := bufio.NewReader(in)
		var word string
		for {
			key, _, err := reader.ReadRune()
			if err != nil {
				return
			}
			if key == '\x1b' && reader.Buffered() > 0 {
				if next, _ := reader.Peek(1); next[0] == '[' || next[0] == 'O' {
					reader.ReadByte()
					for reader.Buffered() > 0 {
						b, _ := reader.ReadByte()
						if b >= 64 && b <= 126 {
							break
						}
					}
					continue
				}
			}
			if key >= 0x600 && key <= 0x6ff {
				word += string(key)
				if len(word) > 16 {
					word = ""
				}
				continue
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
			case <-done:
				return
			}
		}
	}()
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
