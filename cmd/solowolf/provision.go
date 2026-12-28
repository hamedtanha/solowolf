package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/config"
)

func unitData(binary string, p miner.Plan) []byte {
	return []byte(fmt.Sprintf("[Unit]\nDescription=SoloWolf CPU miner\n\n[Service]\nType=exec\nExecStart=%s %s\nCPUQuota=%.2f%%\nCPUWeight=10\nNice=19\nNoNewPrivileges=yes\nRestart=no\n",
		binary, strings.Join(p.Args(), " "), p.Budget*100))
}

func renderMiner(root string, out io.Writer) ([]byte, error) {
	c, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
	if err != nil {
		return nil, errors.New("cannot verify settings, check solowolf setup")
	}
	if c.Autostart {
		return nil, errors.New("provision requires autostart off; check recovery guidance")
	}
	return renderSettings(c, out)
}

func renderSettings(c config.Config, out io.Writer) ([]byte, error) {
	r := host.ProbeCurrentCPU()
	if _, ok := r.EffectiveCPUs(); !ok {
		return nil, errors.New("unknown CPU capacity")
	}
	p, err := miner.BuildPlan(c, r.Capacity)
	if err != nil {
		return nil, err
	}
	binary := "/usr/lib/solowolf/cpuminer"
	if info, err := os.Stat(binary); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return nil, errors.New("miner executable unavailable")
	}
	if strings.ContainsAny(p.Endpoint, "%$") {
		return nil, errors.New("unsupported pool address")
	}
	_, err = fmt.Fprintf(out, "Create solowolf-miner.service for this user\nMiner: %s\nPool: %s (direct TCP, no TLS)\nWorker: %s\nThreads: %d | CPUQuota: %.2f%%\nReceiving address will be visible in unit and process arguments.\nNo start or autostart. Type create to confirm: ",
		binary, p.Endpoint, c.Worker, p.Threads, p.Budget*100)
	return unitData(binary, p), err
}

func provision(in io.Reader, out, errOut io.Writer) int {
	root, err := os.UserConfigDir()
	if err != nil || !userMutationAllowed(false) {
		fmt.Fprintln(errOut, "Use your regular Linux amd64 login without sudo.")
		return 1
	}
	data, err := renderMiner(root, out)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	scan := bufio.NewScanner(in)
	if !scan.Scan() || scan.Text() != "create" {
		fmt.Fprintln(out, "Cancelled. No changes made.")
		return 0
	}
	err = systemd.Provision(root, data, func() ([]byte, error) {
		return renderMiner(root, io.Discard)
	})
	if err != nil {
		fmt.Fprintln(errOut, "Service creation not verified:", err)
		fmt.Fprintln(errOut, "Check systemctl --user is-system-running from your regular login. Do not retry until the service state is understood.")
		return 1
	}
	fmt.Fprintln(out, "User service verified and stopped. Run solowolf start when ready.")
	return 0
}

func checkedSettings(root string) (config.Config, error) {
	c, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
	if err != nil {
		return config.Config{}, errors.New("cannot verify user settings")
	}
	want, err := renderSettings(c, io.Discard)
	if err != nil {
		return config.Config{}, err
	}
	if err := systemd.VerifyInstalledUnit(root, want, c.Autostart); err != nil {
		return config.Config{}, err
	}
	return c, nil
}
