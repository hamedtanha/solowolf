package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
)

func autoSummary(on bool, linger string) string {
	if !on {
		return "off"
	}
	switch linger {
	case "yes":
		return "on (user manager starts at boot)"
	case "no":
		return "on (at login, may stop after logout)"
	default:
		return "on (user manager startup, boot behavior unknown)"
	}
}

func autostart(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) != 1 || (args[0] != "status" && args[0] != "on" && args[0] != "off") {
		fmt.Fprintln(errOut, "usage: solowolf autostart <on|off|status>")
		return 2
	}
	root, err := os.UserConfigDir()
	if err != nil || runtime.GOOS != "linux" || os.Geteuid() == 0 || (args[0] != "status" && !userMutationAllowed(false)) {
		fmt.Fprintln(errOut, "Use your regular Linux amd64 login without sudo (status is read-only on Linux).")
		return 1
	}
	s, err := systemd.ReadAuto(root)
	if err != nil {
		fmt.Fprintln(errOut, "Cannot verify user service autostart:", err)
		return 1
	}
	fmt.Fprintln(out, "Autostart:", autoSummary(s.Enabled(), s.Linger))
	fmt.Fprintln(out, "Linger:", s.Linger)
	on := args[0] == "on"
	if args[0] == "status" || s.Enabled() == on {
		return 0
	}
	if on {
		if _, err := checkedSettings(root); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	_, err = fmt.Fprintf(out, "Proposed miner autostart: %s\nCurrent runtime and login policy stay unchanged.\nType %s to confirm or Enter to cancel: ", autoSummary(on, s.Linger), args[0])
	if err != nil {
		return 1
	}
	scan := bufio.NewScanner(in)
	if !scan.Scan() || scan.Text() != args[0] {
		fmt.Fprintln(out, "Cancelled. No changes made.")
		return 0
	}
	if err := s.Apply(on, true); err != nil {
		fmt.Fprintln(errOut, "Autostart change not verified:", err)
		return 1
	}
	fmt.Fprintln(out, "Verified autostart:", autoSummary(on, s.Linger))
	return 0
}
