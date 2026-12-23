package main

import (
	"io"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/config"
)

func TestEditSettings(t *testing.T) {
	old := config.Defaults()
	old.Wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	old.Worker = "lab"
	old.Pool = config.Pool{Host: "stratum.ckpool.org", Port: 3333}
	for _, input := range []string{"1\n1\n/cancel\n", "3\n60\n\nyes\n", "1\n1\n", "4\ninvalid\n\nsave\n", "3\n101\n\nsave\n"} {
		if got, ok := editSettings(strings.NewReader(input), io.Discard, old); ok || got != old {
			t.Fatal("unexpected change")
		}
	}
	got, ok := editSettings(strings.NewReader("1\n1\n2\nnew-worker\n3\n75\n\nsave\n"), io.Discard, old)
	if !ok || got.Pool.Host != "stratum.sololuck.io" || got.Pool.Port != 3335 || got.Wallet != old.Wallet ||
		got.Worker != "new-worker" || got.CPU.LimitPercent != 75 || got.Autostart {
		t.Fatal("incorrect settings")
	}
}

func TestPoolReview(t *testing.T) {
	old := config.Defaults()
	old.Wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	old.Worker = "lab"
	old.Pool = config.Pool{Host: "stratum.ckpool.org", Port: 3333}
	var out strings.Builder
	got, ok := editSettings(strings.NewReader("1\n\n1\n1\n1\n\n\nsave\n"), &out, old)
	menu, review, found := strings.Cut(out.String(), "Changes |")
	if !ok || !found || got.Pool.Port != 3335 || strings.Contains(menu, "Invalid pool") ||
		!strings.Contains(menu, "Solo CKPool (current)") || !strings.Contains(menu, "SoloLuck (current)") ||
		strings.Count(review, " -> ") != 1 || !strings.Contains(review, "Pool:") || strings.Contains(review, old.Wallet) {
		t.Fatal("unexpected menu or review")
	}
	got, ok = editSettings(strings.NewReader("1\n3\n[::1]:3333\n\nsave\n"), io.Discard, old)
	if !ok || got.Pool.Host != "::1" {
		t.Fatal("custom pool not selected")
	}
}
