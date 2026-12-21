package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/service"
)

func TestAdoptCLI(t *testing.T) {
	id := service.Identity{
		UnitID:       "cpuminer.service",
		FragmentPath: "/etc/systemd/system/cpuminer.service",
		ConfigDigest: strings.Repeat("a", 64),
	}

	tests := []struct {
		name         string
		unit         string
		input        string
		initialize   bool
		drift        bool
		inspectError bool
		wantCode     int
		wantManaged  bool
		wantCalls    int
	}{
		{
			"confirmed",
			id.UnitID, id.UnitID + "\n",
			true, false, false,
			0, true, 2,
		},
		{
			"cancelled",
			id.UnitID, "\n",
			true, false, false,
			1, false, 1,
		},
		{
			"wrong confirmation",
			id.UnitID, "other.service\n",
			true, false, false,
			1, false, 1,
		},
		{
			"generic yes rejected",
			id.UnitID, "yes\n",
			true, false, false,
			1, false, 1,
		},
		{
			"end of input",
			id.UnitID, "",
			true, false, false,
			1, false, 1,
		},
		{
			"identity drift",
			id.UnitID, id.UnitID + "\n",
			true, true, false,
			1, false, 2,
		},
		{
			"missing storage",
			id.UnitID, id.UnitID + "\n",
			false, false, false,
			1, false, 1,
		},
		{
			"inspection failure",
			id.UnitID, id.UnitID + "\n",
			true, false, true,
			1, false, 1,
		},
		{
			"invalid unit",
			"../invalid.service", "",
			true, false, false,
			2, false, 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(dir, "ownership.json")

			if tt.initialize {
				if err := ownershipstore.Initialize(path); err != nil {
					t.Fatal(err)
				}
			}

			calls := 0

			observe := func(unit string) (service.Identity, error) {
				calls++

				if unit != id.UnitID {
					t.Fatalf("unexpected unit: %s", unit)
				}

				if tt.inspectError {
					return service.Identity{}, errors.New("unavailable")
				}

				current := id

				if tt.drift && calls > 1 {
					current.ConfigDigest = strings.Repeat("b", 64)
				}

				return current, nil
			}

			var out, errOut bytes.Buffer

			code := adoptService(
				tt.unit,
				path,
				strings.NewReader(tt.input),
				&out,
				&errOut,
				observe,
			)

			if code != tt.wantCode {
				t.Fatalf(
					"code=%d want=%d output=%q error=%q",
					code, tt.wantCode, out.String(), errOut.String(),
				)
			}

			if calls != tt.wantCalls {
				t.Fatalf("calls=%d want=%d", calls, tt.wantCalls)
			}

			if !tt.initialize {
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("missing storage was unexpectedly created")
				}
				return
			}

			evidence, err := ownershipstore.ReadEvidence(path)
			if err != nil {
				t.Fatal(err)
			}

			want := service.Unmanaged
			if tt.wantManaged {
				want = service.Managed
			}

			if got := evidence.Resolve(id); got != want {
				t.Fatalf("ownership=%v want=%v", got, want)
			}

			if tt.wantManaged {
				for _, expected := range []string{
					id.UnitID,
					id.FragmentPath,
					id.ConfigDigest,
					"Ownership registered and verified.",
				} {
					if !strings.Contains(out.String(), expected) {
						t.Fatalf("missing output: %s", expected)
					}
				}
			} else if strings.Contains(out.String(), "Ownership registered") {
				t.Fatal("false success message")
			}
		})
	}
}
