package host

import (
	"os"
	"path/filepath"
	"testing"

	domain "github.com/hamedtanha/solowolf/internal/host"
)

func TestProbeCPU(t *testing.T) {
	dir := t.TempDir()

	paths := CPUPaths{
		Status:  filepath.Join(dir, "status"),
		CPUInfo: filepath.Join(dir, "cpuinfo"),
		Quota:   filepath.Join(dir, "cpu.max"),
	}

	for path, content := range map[string]string{
		paths.Status:  "Cpus_allowed_list: 0-3\n",
		paths.CPUInfo: "flags: sse2 avx aes\n",
		paths.Quota:   "100000 100000\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	platform := domain.Platform{OS: "linux", Arch: "amd64"}
	r := ProbeCPU(platform, 8, paths)

	if len(r.Warnings) != 0 {
		t.Fatal(r.Warnings)
	}

	n, ok := r.EffectiveCPUs()
	if !ok || n != 1 {
		t.Fatalf("capacity=%v known=%v", n, ok)
	}

	budget, ok := r.Capacity.BudgetCPUs(95)
	if !ok || budget != 0.95 {
		t.Fatalf("budget=%v known=%v", budget, ok)
	}

	if !r.FeaturesKnown || !r.Features["aes"] {
		t.Fatal("CPU features missing")
	}

	if err := os.Remove(paths.Quota); err != nil {
		t.Fatal(err)
	}

	r = ProbeCPU(platform, 8, paths)

	if _, ok := r.EffectiveCPUs(); ok {
		t.Fatal("unverified capacity accepted")
	}
}

func TestUnsupportedProbe(t *testing.T) {
	r := ProbeCPU(
		domain.Platform{OS: "darwin", Arch: "amd64"},
		8,
		CPUPaths{},
	)

	if len(r.Warnings) != 1 {
		t.Fatal("missing incompatibility warning")
	}

	if _, ok := r.EffectiveCPUs(); ok {
		t.Fatal("unsupported platform accepted")
	}
}
