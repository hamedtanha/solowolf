package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hamedtanha/solowolf/internal/release"
)

func check(dir, keyPath string) error {
	keyHex, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(keyHex)))
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "update-manifest.json"))
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(filepath.Join(dir, "update-manifest.sig"))
	if err != nil {
		return err
	}
	m, err := release.Verify(raw, sig, key)
	if err != nil {
		return err
	}

	f, err := os.Open(filepath.Join(dir, m.Artifact))
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != m.SHA256 {
		return fmt.Errorf("package SHA256 mismatch")
	}

	fmt.Printf("PASS: verified release %s (%s)\n",
		m.Package, m.Revision)
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: verify-release DIST PUBLIC_KEY")
		os.Exit(2)
	}
	if err := check(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
