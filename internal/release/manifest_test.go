package release

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func fixture() Manifest {
	return Manifest{
		Schema: 1,
		Version: Version{
			Package:        "0.1.1",
			Revision:       strings.Repeat("a", 40),
			Engine:         "26.1",
			EngineRevision: strings.Repeat("b", 40),
			Target:         Target,
		},
		Artifact: Artifact,
		SHA256:   strings.Repeat("c", 64),
		Changes:  []Change{{Kind: "feature", Summary: "New feature"}},
	}
}

func signed(t *testing.T, m Manifest) ([]byte, []byte, ed25519.PublicKey) {
	t.Helper()
	// Deterministic test key only. Never an actual release key.
	key := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return raw, []byte(hex.EncodeToString(ed25519.Sign(key, raw))), key.Public().(ed25519.PublicKey)
}

func TestVerifyManifest(t *testing.T) {
	m := fixture()
	raw, sig, key := signed(t, m)
	if got, err := Verify(raw, sig, key); err != nil || got.Version != m.Version {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	if _, err := Verify(append(raw, ' '), sig, key); err == nil {
		t.Fatal("tampered bytes accepted")
	}
	if _, err := Verify(raw, sig, make(ed25519.PublicKey, ed25519.PublicKeySize)); err == nil {
		t.Fatal("wrong key accepted")
	}
	for _, alter := range []func(*Manifest){
		func(x *Manifest) { x.Target = "other" },
		func(x *Manifest) { x.Artifact = "../bad.deb" },
		func(x *Manifest) { x.Changes = nil },
		func(x *Manifest) { x.Changes[0].Summary = "bad\x1b" },
		func(x *Manifest) { x.SHA256 = "bad" },
	} {
		x := fixture()
		alter(&x)
		raw, sig, key := signed(t, x)
		if _, err := Verify(raw, sig, key); err == nil {
			t.Fatal("invalid signed metadata accepted")
		}
	}
}

func TestStrictSignedManifest(t *testing.T) {
	raw, sig, key := signed(t, fixture())
	private := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	cases := map[string]string{
		"duplicate":        strings.Replace(string(raw), `"schema":1`, `"schema":1,"schema":1`, 1),
		"case variant":     strings.Replace(string(raw), `"revision":`, `"Revision":`, 1),
		"unexpected":       strings.Replace(string(raw), `"schema":1`, `"schema":1,"extra":true`, 1),
		"missing":          strings.Replace(string(raw), `"engine_version":"26.1",`, "", 1),
		"duplicate change": strings.Replace(string(raw), `"kind":"feature"`, `"kind":"feature","kind":"fix"`, 1),
		"bad summary":      strings.Replace(string(raw), "New feature", `\ud800`, 1),
		"boolean schema":   strings.Replace(string(raw), `"schema":1`, `"schema":true`, 1),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if content == string(raw) {
				t.Fatal("fixture not modified")
			}
			b := []byte(content)
			s := []byte(hex.EncodeToString(ed25519.Sign(private, b)))
			if _, err := Verify(b, s, key); err == nil {
				t.Fatal("invalid signed metadata accepted")
			}
		})
	}
	if _, err := Verify(raw, append(sig, '\n'), key); err != nil {
		t.Fatal("valid newline rejected", err)
	}
	for _, invalid := range []string{" " + string(sig), strings.ToUpper(string(sig)), string(sig) + "\n\n"} {
		if _, err := Verify(raw, []byte(invalid), key); err == nil {
			t.Fatal("noncanonical signature accepted")
		}
	}
}

func TestAssessComponents(t *testing.T) {
	compare := func(a, b string) (int, error) { return strings.Compare(a, b), nil }
	m := fixture()
	installed := m.Version
	installed.Package = "0.1.0"
	for _, engineOnly := range []bool{false, true} {
		x := fixture()
		if engineOnly {
			x.Engine = "26.2"
			x.EngineRevision = strings.Repeat("d", 40)
			x.Changes = []Change{{Kind: "engine", Summary: "Engine update"}}
		}
		if got, err := Assess(installed, x, compare); err != nil || got != "update available" {
			t.Fatal(got, err)
		}
	}
	if got, err := Assess(m.Version, m, compare); err != nil || got != "up to date" {
		t.Fatal(got, err)
	}
	m.Package = "0.0.9"
	if _, err := Assess(installed, m, compare); err == nil {
		t.Fatal("older signed manifest accepted")
	}
	m.Package = installed.Package
	m.Engine = "26.2"
	if _, err := Assess(installed, m, compare); err == nil {
		t.Fatal("same version with different engine accepted")
	}
}
