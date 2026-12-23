package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/host"
)

func TestSetup(t *testing.T) {
	const wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4\n"
	for input, host := range map[string]string{
		"1\n":                         "stratum.sololuck.io",
		"2\n":                         "stratum.ckpool.org",
		"3\nbad\npool.example:3333\n": "pool.example",
	} {
		root := t.TempDir()
		runSetup := func() int {
			return setup(strings.NewReader("bad\n"+wallet+input+"\n101\n\ny\n"), io.Discard, io.Discard, root)
		}
		if runSetup() != 0 || runSetup() == 0 {
			t.Fatal("expected one successful setup")
		}
		c, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
		if err != nil || c.Pool.Host != host || c.Autostart || c.CPU.LimitPercent != 95 || c.Worker != "solowolf" {
			t.Fatalf("unexpected settings for %s: %v", host, err)
		}
	}
	for _, input := range []string{"/cancel\n", wallet, wallet + "1\n\n\n\n"} {
		root := t.TempDir()
		if setup(strings.NewReader(input), io.Discard, io.Discard, root) != 0 {
			t.Fatal("cancel failed")
		}
		if _, err := os.Stat(filepath.Join(root, "solowolf")); !os.IsNotExist(err) {
			t.Fatal("cancel created directory")
		}
	}
}

func TestSetupPlatformAndPrivilege(t *testing.T) {
	const input = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4\n1\n\n\ny\n"
	for _, tc := range []struct {
		name     string
		platform host.Platform
		uid      int
		allowed  bool
	}{
		{"supported", host.Platform{OS: "linux", Arch: "amd64"}, 1000, true},
		{"root", host.Platform{OS: "linux", Arch: "amd64"}, 0, false},
		{"unsupported OS", host.Platform{OS: "darwin", Arch: "amd64"}, 1000, false},
		{"unsupported architecture", host.Platform{OS: "linux", Arch: "arm64"}, 1000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			in := strings.NewReader(input)
			var out, errOut bytes.Buffer
			code := setupForPlatform(in, &out, &errOut, root, tc.platform, tc.uid)
			if tc.allowed {
				if code != 0 {
					t.Fatalf("setup failed: %s", errOut.String())
				}
				if _, err := configstore.Load(filepath.Join(root, "solowolf", "config.json")); err != nil {
					t.Fatal(err)
				}
				return
			}
			if code != 1 || out.Len() != 0 || errOut.Len() == 0 || in.Len() != len(input) {
				t.Fatalf("unexpected rejected setup: code=%d out=%q err=%q", code, out.String(), errOut.String())
			}
			if _, err := os.Lstat(filepath.Join(root, "solowolf")); !os.IsNotExist(err) {
				t.Fatal("rejected setup created directory")
			}
		})
	}
}
