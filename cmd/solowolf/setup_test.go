package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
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
