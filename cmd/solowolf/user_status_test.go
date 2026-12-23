package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUserStatusSelection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
[ "$1" = "--user" ] || exit 1
echo 'Id=solowolf-miner.service
LoadState=loaded
ActiveState=inactive
SubState=dead
MainPID=0
UnitFileState=static
FragmentPath=/tmp/unit
DropInPaths=
NeedDaemonReload=no'
`
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"solowolf-miner.service"}} {
		var out strings.Builder
		if showStatus(args, &out, io.Discard, renderRuntime) != 0 || !strings.Contains(out.String(), "solowolf-miner.service") {
			t.Fatal("user unit unavailable")
		}
	}
}
