package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/service"
)

func configure(in io.Reader, out, errOut io.Writer) int {
	root, err := os.UserConfigDir()
	if runtime.GOOS != "linux" || os.Geteuid() == 0 || err != nil {
		fmt.Fprintln(errOut, "Use your regular Linux login without sudo.")
		return 1
	}
	old, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
	if err != nil {
		fmt.Fprintln(errOut, "Settings unavailable. For first use run solowolf setup.")
		return 1
	}
	s, err := systemd.InspectUserMiner()
	if err != nil || s.LoadState != "loaded" {
		fmt.Fprintln(errOut, "User service unavailable. Check solowolf provision.")
		return 1
	}
	if s.Runtime() != service.Stopped {
		fmt.Fprintln(errOut, "Run solowolf stop before changing settings. No changes made.")
		return 1
	}
	next, save := editSettings(in, out, old)
	if !save {
		fmt.Fprintln(out, "No changes made.")
		return 0
	}
	err = systemd.UpdateSettings(root, old, next, func(c config.Config) ([]byte, error) {
		return renderSettings(c, io.Discard)
	})
	if err != nil {
		fmt.Fprintln(errOut, "Update not verified:", err)
		return 1
	}
	fmt.Fprintln(out, "Settings and service verified. Miner remains stopped. Run solowolf start when ready.")
	return 0
}

func editSettings(in io.Reader, out io.Writer, old config.Config) (config.Config, bool) {
	scan := bufio.NewScanner(in)
	next := old
	endpoint := func(p config.Pool) string {
		return net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	}
	ask := func(prompt string) (string, bool) {
		if _, err := fmt.Fprint(out, prompt); err != nil || !scan.Scan() || scan.Text() == "/cancel" {
			return "", false
		}
		return scan.Text(), true
	}
	for {
		choice, ok := ask(fmt.Sprintf("\nSoloWolf | Edit settings\n1 Pool      %s\n2 Worker    %s\n3 CPU limit %d%%\n4 Address   %s\nSelect 1-4, Enter to review, /cancel to discard: ",
			endpoint(next.Pool), next.Worker, next.CPU.LimitPercent, next.Wallet))
		if !ok {
			return old, false
		}
		c := next
		switch choice {
		case "":
			if next == old {
				return old, false
			}
			reply, ok := ask(fmt.Sprintf("Direct TCP without TLS. Miner stays stopped.\nPool: %s -> %s\nWorker: %s -> %s\nCPU: %d%% -> %d%%\nAddress: %s -> %s\nType save to apply or Enter to cancel: ",
				endpoint(old.Pool), endpoint(next.Pool), old.Worker, next.Worker, old.CPU.LimitPercent, next.CPU.LimitPercent, old.Wallet, next.Wallet))
			if ok && reply == "save" {
				return next, true
			}
			return old, false
		case "1":
			v, ok := ask("1 SoloLuck, 2 Solo CKPool, or enter host:port: ")
			if !ok {
				return old, false
			}
			switch v {
			case "1":
				c.Pool = config.Pool{Host: "stratum.sololuck.io", Port: 3335}
			case "2":
				c.Pool = config.Pool{Host: "stratum.ckpool.org", Port: 3333}
			default:
				host, port, err := net.SplitHostPort(v)
				if err != nil || strings.ContainsAny(host, "%$") {
					fmt.Fprintln(out, "Invalid pool. Use host:port.")
					continue
				}
				n, _ := strconv.Atoi(port)
				c.Pool = config.Pool{Host: host, Port: n}
			}
		case "2", "3", "4":
			v, ok := ask(map[string]string{"2": "Worker: ", "3": "CPU limit (1-100): ", "4": "Bitcoin receiving address only: "}[choice])
			if !ok {
				return old, false
			}
			switch choice {
			case "2":
				c.Worker = v
			case "3":
				c.CPU.LimitPercent, _ = strconv.Atoi(v)
			case "4":
				c.Wallet = v
			}
		default:
			continue
		}
		if err := c.Validate(); err != nil {
			fmt.Fprintln(out, err)
			continue
		}
		next = c
	}
}
