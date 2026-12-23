package main

import (
	"io"
	"strings"
	"testing"
)

func TestAutostartSummary(t *testing.T) {
	for linger, want := range map[string]string{"yes": "at boot", "no": "at login", "unknown": "unknown"} {
		if !strings.Contains(autoSummary(true, linger), want) || autoSummary(false, linger) != "off" {
			t.Fatal(linger)
		}
	}
	if run([]string{"autostart", "invalid"}, io.Discard, io.Discard) != 2 {
		t.Fatal("invalid action accepted")
	}
}
