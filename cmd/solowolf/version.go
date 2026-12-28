package main

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"

	"github.com/hamedtanha/solowolf/internal/release"
)

// Set only by the package builder. Development binaries report unknown components.
var packageVersion = "development"
var engineVersion = "unknown"
var engineRevision = "unknown"
var updatePublicKey = ""

func currentVersion() release.Version {
	v := release.Version{
		Package:        packageVersion,
		Revision:       "unknown",
		Engine:         engineVersion,
		EngineRevision: engineRevision,
		Target:         runtime.GOOS + "/" + runtime.GOARCH,
	}
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" && packageVersion != "development" {
		v.Target = release.Target
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		modified := false
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				v.Revision = s.Value
			}
			if s.Key == "vcs.modified" && s.Value == "true" {
				modified = true
			}
		}
		if modified {
			v.Revision = "unknown"
		}
	}
	return v
}

func showVersion(args []string, out, errOut io.Writer) int {
	v := currentVersion()
	if len(args) == 1 && args[0] == "--json" {
		if err := json.NewEncoder(out).Encode(v); err != nil {
			return 1
		}
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(errOut, "usage: solowolf version [--json]")
		return 2
	}
	fmt.Fprintf(out, "SoloWolf: %s\nRevision: %s\nPackaged engine: %s\nEngine revision: %s\nTarget: %s\n", v.Package, v.Revision, v.Engine, v.EngineRevision, v.Target)
	return 0
}
