package host

import "testing"

func TestParseCPUList(t *testing.T) {
	tests := map[string]int{
		"0":         1,
		"0-3":       4,
		"0-3,6,8-9": 7,
		"0-3,2-5":   6,
		"0,0":       1,
	}

	for raw, want := range tests {
		got, err := ParseCPUList(raw)
		if err != nil || got != want {
			t.Fatalf("%q: got %d, want %d, err=%v",
				raw, got, want, err)
		}
	}

	for _, raw := range []string{
		"", "-1", "3-1", "a", "0-", "0-999999999",
	} {
		if _, err := ParseCPUList(raw); err == nil {
			t.Fatalf("accepted invalid CPU list: %q", raw)
		}
	}
}

func TestParseCPUQuota(t *testing.T) {
	tests := map[string]float64{
		"max 100000":    0,
		"100000 100000": 1,
		"150000 100000": 1.5,
		"50000 100000":  0.5,
		"400000 100000": 4,
	}

	for raw, want := range tests {
		got, err := ParseCPUQuota(raw)
		if err != nil || got != want {
			t.Fatalf("%q: got %v, want %v, err=%v",
				raw, got, want, err)
		}
	}

	for _, raw := range []string{
		"", "max", "max 0", "0 100000",
		"-1 100000", "100000 0", "invalid 100000",
	} {
		if _, err := ParseCPUQuota(raw); err == nil {
			t.Fatalf("accepted invalid quota: %q", raw)
		}
	}
}

func TestParseAffinity(t *testing.T) {
	raw := "Name:\tsolowolf\nCpus_allowed_list:\t0-3,6\n"

	got, err := ParseAffinity(raw)
	if err != nil || got != 5 {
		t.Fatalf("affinity=%d, err=%v", got, err)
	}

	if _, err := ParseAffinity("Name:\tsolowolf\n"); err == nil {
		t.Fatal("missing affinity accepted")
	}
}

func TestParseCPUFeatures(t *testing.T) {
	raw := "processor: 0\nflags: sse2 avx avx2 aes\n" +
		"processor: 1\nflags: sse2 avx aes\n"

	features, err := ParseCPUFeatures(raw)
	if err != nil {
		t.Fatal(err)
	}

	if !features["sse2"] || !features["avx"] || !features["aes"] {
		t.Fatal("common features missing")
	}

	if features["avx2"] {
		t.Fatal("non-common feature accepted")
	}

	if _, err := ParseCPUFeatures(""); err == nil {
		t.Fatal("missing features accepted")
	}
}

func TestAvailableCPUCount(t *testing.T) {
	tests := []struct {
		name    string
		online  string
		allowed string
		want    int
	}{
		{"vm-offline-cpus", "0-3", "0-127", 4},
		{"sparse-mask", "0-3,8-11", "2,8,10,20", 3},
		{"partial-overlap", "0-3", "2-7", 2},
		{"single-cpu", "0-3", "2", 1},
		{"disjoint", "0-3", "8-11", 0},
		{"invalid-online", "", "0-3", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := "Cpus_allowed_list: " + tt.allowed
			got, err := AvailableCPUCount(tt.online, status)

			if tt.want == 0 {
				if err == nil {
					t.Fatal("expected unavailable capacity")
				}
				return
			}

			if err != nil || got != tt.want {
				t.Fatalf("got=%d want=%d err=%v",
					got, tt.want, err)
			}
		})
	}
}
