package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/release"
)

func TestVersionAndUnsignedUpdate(t *testing.T) {
	var out, stderr bytes.Buffer
	if run([]string{"version", "--json"}, &out, &stderr) != 0 {
		t.Fatal(stderr.String())
	}
	var got release.Version
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Package == "" || got.Engine == "" {
		t.Fatal(got, err)
	}
	out.Reset()
	stderr.Reset()
	if updatePublicKey == "" {
		if run([]string{"update", "check"}, &out, &stderr) != 1 ||
			!strings.Contains(stderr.String(), "no trusted release key") || out.Len() != 0 {
			t.Fatal(out.String(), stderr.String())
		}
	}
	if run([]string{"update", "install"}, &out, &stderr) != 2 {
		t.Fatal("unexpected install action")
	}
}

func TestDebianVersionOrdering(t *testing.T) {
	if _, err := os.Stat("/usr/bin/dpkg"); err != nil {
		t.Skip("dpkg unavailable")
	}
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"0.1.0~dev3", "0.1.0", -1},
		{"0.1.10", "0.1.9", 1},
		{"0.1.0", "0.1.0", 0},
	} {
		if got, err := compareDebian(tc.a, tc.b); got != tc.want || err != nil {
			t.Fatal(tc, got, err)
		}
	}
}
