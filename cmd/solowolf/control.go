package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/service"
)

type runtimeController interface {
	Preview(service.Action) (service.ControlPlan, error)
	Apply(service.ControlPlan, bool) error
}

func controlCurrent(command string, in io.Reader, out, errOut io.Writer) int {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		fmt.Fprintln(errOut, "Use your regular Linux login without sudo.")
		return 1
	}
	root, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(root) {
		fmt.Fprintln(errOut, "User configuration directory unavailable.")
		return 1
	}
	dir := filepath.Join(root, "solowolf")
	ctrl := systemd.UserControl{
		RecordPath: filepath.Join(dir, "user-service.json"),
		Revision: func() (string, error) {
			// Stopping depends on verified unit identity, even if settings were lost.
			if command == "stop" {
				return "stop-unit-only", nil
			}
			if err := checkInstalled(root); err != nil {
				return "", err
			}
			c, err := configstore.Load(filepath.Join(dir, "config.json"))
			if err != nil {
				return "", errors.New("cannot verify user settings")
			}
			data, err := json.Marshal(c)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%x", sha256.Sum256(data)), nil
		},
	}
	return controlPrompt(ctrl, service.Action(command), in, out, errOut)
}

func controlPrompt(ctrl runtimeController, action service.Action, in io.Reader, out, errOut io.Writer) int {
	p, err := ctrl.Preview(action)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(errOut, "Managed user service files missing. Run solowolf provision after setup. No service changes made.")
		return 1
	}
	if err != nil {
		fmt.Fprintln(errOut, "Cannot preview service change:", err)
		return 1
	}
	a, before, after := p.Preview()
	names := map[service.Runtime]string{service.Running: "running", service.Stopped: "stopped", service.Failed: "failed"}
	if a != action || names[before] == "" || names[after] == "" {
		fmt.Fprintln(errOut, "Invalid service preview.")
		return 1
	}
	if _, err := fmt.Fprintf(out, "User service: solowolf-miner.service\nAction: %s (%s -> %s)\nType %s to confirm, or Enter to cancel: ", a, names[before], names[after], a); err != nil {
		return 1
	}
	scan := bufio.NewScanner(in)
	if !scan.Scan() || scan.Text() != string(a) {
		fmt.Fprintln(out, "Cancelled. No changes made.")
		if scan.Err() != nil {
			return 1
		}
		return 0
	}
	if err := ctrl.Apply(p, true); err != nil {
		fmt.Fprintln(errOut, "Service change not verified:", err)
		return 1
	}
	fmt.Fprintf(out, "Verified service state: %s\n", names[after])
	return 0
}
