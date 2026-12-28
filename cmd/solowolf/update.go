package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/hamedtanha/solowolf/internal/release"
)

const updateURL = "https://github.com/hamedtanha/solowolf/releases/latest/download/"

func supportedUpdateHost() bool {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return false
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return false
	}
	values := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			values[k] = strings.Trim(v, "\"'")
		}
	}
	return values["ID"] == "ubuntu" && values["VERSION_ID"] == "24.04"
}

func compareDebian(a, b string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, v := range []string{a, b} {
		if err := exec.CommandContext(ctx, "/usr/bin/dpkg", "--validate-version", v).Run(); err != nil {
			return 0, errors.New("package version not verified")
		}
	}
	for _, c := range []struct {
		op    string
		order int
	}{{"lt", -1}, {"gt", 1}} {
		err := exec.CommandContext(ctx, "/usr/bin/dpkg", "--compare-versions", a, c.op, b).Run()
		if err == nil {
			return c.order, nil
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return 0, errors.New("package version comparison unavailable")
		}
	}
	return 0, nil
}

func releaseClient() *http.Client {
	return &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.User != nil ||
				(req.URL.Port() != "" && req.URL.Port() != "443") {
				return errors.New("release redirect refused")
			}
			switch req.URL.Hostname() {
			case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
				return nil
			default:
				return errors.New("release redirect refused")
			}
		},
	}
}

func fetchRelease(client *http.Client, asset string, limit int64) ([]byte, error) {
	resp, err := client.Get(updateURL + asset)
	if err != nil {
		return nil, errors.New("release metadata unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("release metadata unavailable")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return nil, errors.New("release metadata unavailable or oversized")
	}
	return raw, nil
}

func checkUpdate(args []string, out, errOut io.Writer) int {
	if len(args) != 1 || args[0] != "check" {
		fmt.Fprintln(errOut, "usage: solowolf update check")
		return 2
	}
	key, err := hex.DecodeString(updatePublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		fmt.Fprintln(errOut, "Update check unavailable: no trusted release key in this build.")
		return 1
	}
	v := currentVersion()
	if !v.Valid() || !supportedUpdateHost() {
		fmt.Fprintln(errOut, "Update check unavailable: unsupported or unverified package.")
		return 1
	}
	client := releaseClient()
	raw, err := fetchRelease(client, "update-manifest.json", release.MaxManifest)
	if err != nil {
		fmt.Fprintln(errOut, err)
		fmt.Fprintln(errOut, "Update check uses public stable releases; private and prerelease candidates are not listed.")
		return 1
	}
	sig, err := fetchRelease(client, "update-manifest.sig", 130)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	m, err := release.Verify(raw, sig, ed25519.PublicKey(key))
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	state, err := release.Assess(v, m, compareDebian)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintf(out, "Signed release manifest verified: %s\nInstalled: %s | Available: %s\nPackaged engine: %s | Available: %s\n", state, v.Package, m.Package, v.Engine, m.Engine)
	if state == "update available" {
		for _, change := range m.Changes {
			fmt.Fprintf(out, "%s: %+q\n", change.Kind, change.Summary)
		}
	}
	fmt.Fprintln(out, "No package downloaded, installed or service changed.")
	return 0
}
