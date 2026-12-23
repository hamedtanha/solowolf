package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/host"
)

func setupCurrent(in io.Reader, out, errOut io.Writer, root string) int {
	return setupForPlatform(in, out, errOut, root, host.CurrentPlatform(), os.Geteuid())
}

// setupForPlatform rejects unsupported deployments before prompting or writing.
func setupForPlatform(in io.Reader, out, errOut io.Writer, root string, platform host.Platform, uid int) int {
	if ok, reason := platform.Compatibility(); !ok {
		fmt.Fprintln(errOut, reason)
		return 1
	}
	if uid == 0 {
		fmt.Fprintln(errOut, "Run setup from your regular login without sudo.")
		return 1
	}
	return setup(in, out, errOut, root)
}

func setup(in io.Reader, out, errOut io.Writer, root string) int {
	if !filepath.IsAbs(root) {
		fmt.Fprintln(errOut, "User configuration directory unavailable.")
		return 1
	}
	dir := filepath.Join(root, "solowolf")
	path := filepath.Join(dir, "config.json")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		fmt.Fprintf(errOut, "Configuration exists or cannot be inspected at %q. No changes made.\n", path)
		return 1
	}

	scan := bufio.NewScanner(in)
	ask := func(prompt, fallback string, accept func(string) bool) bool {
		for {
			if _, err := fmt.Fprint(out, prompt); err != nil || !scan.Scan() {
				return false
			}
			value := scan.Text()
			if value == "" {
				value = fallback
			}
			if strings.EqualFold(value, "/cancel") {
				return false
			}
			if accept(value) {
				return true
			}
			fmt.Fprintln(out, "Invalid entry. Try again or type /cancel.")
		}
	}
	cancel := func() int {
		if scan.Err() != nil {
			fmt.Fprintln(errOut, "Input failed. Nothing saved.")
			return 1
		}
		fmt.Fprintln(out, "Cancelled. Nothing saved.")
		return 0
	}

	c := config.Defaults()
	fmt.Fprintln(out, "SoloWolf | First setup\nSettings only. Mining stays off. Type /cancel to exit.")
	if !ask("Bitcoin receiving address (bc1, never a private key): ", "", func(s string) bool {
		c.Wallet = s
		return config.ValidateWallet(s) == nil
	}) {
		return cancel()
	}
	fmt.Fprintln(out, "1  SoloLuck\n2  Solo CKPool\n3  Custom pool")
	var choice string
	if !ask("Select pool [1-3]: ", "", func(s string) bool {
		choice = s
		return s == "1" || s == "2" || s == "3"
	}) {
		return cancel()
	}
	switch choice {
	case "1":
		c.Pool = config.Pool{Host: "stratum.sololuck.io", Port: 3335}
	case "2":
		c.Pool = config.Pool{Host: "stratum.ckpool.org", Port: 3333}
	case "3":
		if !ask("Pool host:port (IPv6 uses [address]:port): ", "", func(s string) bool {
			host, port, err := net.SplitHostPort(s)
			n, parseErr := strconv.Atoi(port)
			c.Pool = config.Pool{Host: host, Port: n}
			return err == nil && parseErr == nil && c.Pool.Validate() == nil
		}) {
			return cancel()
		}
	}
	if !ask("Worker name [solowolf]: ", "solowolf", func(s string) bool {
		c.Worker = s
		return c.Validate() == nil
	}) {
		return cancel()
	}
	if !ask("CPU limit 1-100% [95]: ", "95", func(s string) bool {
		n, err := strconv.Atoi(s)
		c.CPU.LimitPercent = n
		return err == nil && c.CPU.Validate() == nil
	}) {
		return cancel()
	}
	if _, err := fmt.Fprintf(out, "\nVerify your receiving address: %s\nPool: %s\nWorker: %s\nCPU: auto threads, %d%% limit\nNetwork: direct\nAutostart: off\n",
		c.Wallet, net.JoinHostPort(c.Pool.Host, strconv.Itoa(c.Pool.Port)), c.Worker, c.CPU.LimitPercent); err != nil {
		return 1
	}
	var save bool
	if !ask("Save settings? [y/N] ", "n", func(s string) bool {
		save = strings.EqualFold(s, "y") || strings.EqualFold(s, "yes")
		return save || strings.EqualFold(s, "n") || strings.EqualFold(s, "no")
	}) || !save {
		return cancel()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		fmt.Fprintln(errOut, "Cannot create private settings directory.")
		return 1
	}
	if err := configstore.Create(path, c); err != nil {
		fmt.Fprintf(errOut, "Could not confirm save. Check %q and directory permissions.\n", path)
		return 1
	}
	if saved, err := configstore.Load(path); err != nil || saved != c {
		fmt.Fprintln(errOut, "Settings written but verification failed.")
		return 1
	}
	fmt.Fprintf(out, "Settings verified at %q. No service changes made.\n", path)
	return 0
}
