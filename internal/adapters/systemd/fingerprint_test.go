package systemd

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func writeConfig(t *testing.T, path, data string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func mustFingerprint(t *testing.T, fragment string, dropIns []string) string {
	t.Helper()

	digest, err := Fingerprint(fragment, dropIns)
	if err != nil {
		t.Fatal(err)
	}

	if len(digest) != 64 {
		t.Fatal("invalid SHA-256 digest")
	}

	return digest
}

func TestFingerprint(t *testing.T) {
	dir := t.TempDir()

	fragment := filepath.Join(dir, "miner.service")
	first := filepath.Join(dir, "10-cpu.conf")
	second := filepath.Join(dir, "20-limit.conf")

	writeConfig(t, fragment, "[Service]\nExecStart=/usr/bin/true\n")
	writeConfig(t, first, "[Service]\nCPUQuota=95%\n")
	writeConfig(t, second, "[Service]\nNice=10\n")

	dropIns := []string{first, second}

	before := mustFingerprint(t, fragment, dropIns)

	if before != mustFingerprint(t, fragment, dropIns) {
		t.Fatal("fingerprint is not deterministic")
	}

	if before == mustFingerprint(t, fragment, []string{second, first}) {
		t.Fatal("drop-in order change not detected")
	}

	if before == mustFingerprint(t, fragment, []string{first}) {
		t.Fatal("drop-in removal not detected")
	}

	writeConfig(t, first, "[Service]\nCPUQuota=50%\n")

	after := mustFingerprint(t, fragment, dropIns)

	if before == after {
		t.Fatal("drop-in modification not detected")
	}

	writeConfig(t, fragment, "[Service]\nExecStart=/usr/bin/false\n")

	if after == mustFingerprint(t, fragment, dropIns) {
		t.Fatal("fragment modification not detected")
	}
}

func TestFingerprintInvalidInput(t *testing.T) {
	dir := t.TempDir()
	fragment := filepath.Join(dir, "miner.service")

	writeConfig(t, fragment, "[Service]\n")

	link := filepath.Join(dir, "link.conf")
	if err := os.Symlink(fragment, link); err != nil {
		t.Fatal(err)
	}

	fifo := filepath.Join(dir, "fifo.conf")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}

	large := filepath.Join(dir, "large.conf")
	writeConfig(t, large, strings.Repeat("x", maxConfigSize+1))

	tests := []struct {
		name     string
		fragment string
		dropIns  []string
	}{
		{"empty", "", nil},
		{"relative", "miner.service", nil},
		{"missing", filepath.Join(dir, "missing"), nil},
		{"directory", dir, nil},
		{"symlink", link, nil},
		{"fifo", fifo, nil},
		{"oversized", large, nil},
		{"duplicate", fragment, []string{fragment}},
		{"missing drop-in", fragment, []string{filepath.Join(dir, "missing.conf")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			digest, err := Fingerprint(tt.fragment, tt.dropIns)

			if err == nil || digest != "" {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
}
