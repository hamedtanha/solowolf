package host

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCgroupDiscovery(t *testing.T) {
	group, err := CgroupV2Path("0::/system.slice/miner.service\n")
	if err != nil || group != "/system.slice/miner.service" {
		t.Fatalf("group=%q err=%v", group, err)
	}

	raw := "29 23 0:26 / /sys/fs/cgroup rw - cgroup2 cgroup rw"

	mount, err := FindCgroupV2Mount(raw, group)
	if err != nil {
		t.Fatal(err)
	}

	path, err := ResolveCgroup(group, mount)
	if err != nil || path != "/sys/fs/cgroup/system.slice/miner.service" {
		t.Fatalf("path=%q err=%v", path, err)
	}
}

func TestCgroupSubtree(t *testing.T) {
	raw := "29 23 0:26 /tenant /sys/fs/cgroup rw - cgroup2 cgroup rw"

	mount, err := FindCgroupV2Mount(raw, "/tenant/miner")
	if err != nil {
		t.Fatal(err)
	}

	path, err := ResolveCgroup("/tenant/miner", mount)
	if err != nil || path != "/sys/fs/cgroup/miner" {
		t.Fatalf("path=%q err=%v", path, err)
	}

	if _, err := ResolveCgroup("/other/miner", mount); err == nil {
		t.Fatal("outside cgroup accepted")
	}
}

func TestCgroupUnavailable(t *testing.T) {
	for _, raw := range []string{
		"",
		"2:cpu:/legacy",
		"0::relative",
		"0::/tenant/../other",
	} {
		if _, err := CgroupV2Path(raw); err == nil {
			t.Fatalf("invalid membership accepted: %q", raw)
		}
	}

	if _, err := FindCgroupV2Mount("", "/"); err == nil {
		t.Fatal("missing mount accepted")
	}
}

func TestHierarchyQuota(t *testing.T) {
	tests := []struct {
		name   string
		parent string
		child  string
		want   float64
	}{
		{"parent-limited", "100000 100000", "max 100000", 1},
		{"child-limited", "400000 100000", "150000 100000", 1.5},
		{"parent-tighter", "50000 100000", "200000 100000", 0.5},
		{"unlimited", "max 100000", "max 100000", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			parent := filepath.Join(root, "tenant")
			child := filepath.Join(parent, "miner")

			if err := os.MkdirAll(child, 0700); err != nil {
				t.Fatal(err)
			}

			for path, content := range map[string]string{
				filepath.Join(parent, "cpu.max"): tt.parent,
				filepath.Join(child, "cpu.max"):  tt.child,
			} {
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			mount := CgroupMount{Root: "/", Point: root}

			got, err := ReadHierarchyQuota("/tenant/miner", mount)
			if err != nil || got != tt.want {
				t.Fatalf("quota=%v want=%v err=%v", got, tt.want, err)
			}
		})
	}
}

func TestHierarchyUnknown(t *testing.T) {
	root := t.TempDir()

	if _, err := ReadHierarchyQuota(
		"/tenant/miner",
		CgroupMount{Root: "/tenant", Point: root},
	); err == nil {
		t.Fatal("hidden ancestors accepted")
	}

	if _, err := ReadHierarchyQuota(
		"/missing",
		CgroupMount{Root: "/", Point: root},
	); err == nil {
		t.Fatal("missing quota accepted")
	}
}
