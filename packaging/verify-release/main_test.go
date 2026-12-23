package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/release"
)

func TestVerifyRelease(t *testing.T) {
	dir := t.TempDir()

	// Test key only.
	key := ed25519.NewKeyFromSeed(make([]byte, 32))
	pub := key.Public().(ed25519.PublicKey)

	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(
			filepath.Join(dir, name), data, 0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	pkg := []byte("synthetic package fixture")
	digest := sha256.Sum256(pkg)

	m := release.Manifest{
		Schema: 1,
		Version: release.Version{
			Package:        "0.1.0",
			Revision:       strings.Repeat("a", 40),
			Engine:         "26.1",
			EngineRevision: strings.Repeat("b", 40),
			Target:         release.Target,
		},
		Artifact: release.Artifact,
		SHA256:   hex.EncodeToString(digest[:]),
		Changes: []release.Change{
			{Kind: "feature", Summary: "Test release"},
		},
	}

	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}

	write("public.hex", []byte(hex.EncodeToString(pub)))
	write(release.Artifact, pkg)
	write("update-manifest.json", raw)
	write("update-manifest.sig",
		[]byte(hex.EncodeToString(ed25519.Sign(key, raw))))

	keyPath := filepath.Join(dir, "public.hex")

	t.Run("valid_release", func(t *testing.T) {
		if err := check(dir, keyPath); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("tampered_package", func(t *testing.T) {
		write(release.Artifact, []byte("tampered"))
		if err := check(dir, keyPath); err == nil {
			t.Fatal("tampered package accepted")
		}
		write(release.Artifact, pkg)
	})

	t.Run("tampered_manifest", func(t *testing.T) {
		write("update-manifest.json", append(
			append([]byte(nil), raw...), ' ',
		))
		if err := check(dir, keyPath); err == nil {
			t.Fatal("tampered manifest accepted")
		}
		write("update-manifest.json", raw)
	})
}
