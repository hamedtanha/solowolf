package host

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CgroupV2Path extracts the unified cgroup membership.
func CgroupV2Path(raw string) (string, error) {
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.SplitN(line, ":", 3)

		if len(fields) != 3 || fields[0] != "0" || fields[1] != "" {
			continue
		}

		path := fields[2]
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return "", fmt.Errorf("invalid cgroup path")
		}

		return path, nil
	}

	return "", fmt.Errorf("cgroup v2 unavailable")
}

type CgroupMount struct {
	Root  string
	Point string
}

// FindCgroupV2Mount finds a mount covering the process cgroup.
func FindCgroupV2Mount(raw, group string) (CgroupMount, error) {
	var best CgroupMount

	for _, line := range strings.Split(raw, "\n") {
		left, right, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}

		pre := strings.Fields(left)
		post := strings.Fields(right)

		if len(pre) < 6 || len(post) < 3 || post[0] != "cgroup2" {
			continue
		}

		root := decodeMountPath(pre[3])
		point := decodeMountPath(pre[4])

		if !filepath.IsAbs(root) || !filepath.IsAbs(point) {
			continue
		}

		if root != "/" && group != root &&
			!strings.HasPrefix(group, root+"/") {
			continue
		}

		// Prefer the mount exposing the most ancestors.
		if best.Point == "" || len(root) < len(best.Root) {
			best = CgroupMount{Root: root, Point: point}
		}
	}

	if best.Point == "" {
		return best, fmt.Errorf("cgroup v2 mount unavailable")
	}

	return best, nil
}

func decodeMountPath(raw string) string {
	return strings.NewReplacer(
		`\040`, " ",
		`\011`, "\t",
		`\012`, "\n",
		`\134`, "\\",
	).Replace(raw)
}

// ResolveCgroup maps membership to its visible filesystem path.
func ResolveCgroup(group string, mount CgroupMount) (string, error) {
	if !filepath.IsAbs(group) ||
		!filepath.IsAbs(mount.Root) ||
		!filepath.IsAbs(mount.Point) {
		return "", fmt.Errorf("invalid cgroup location")
	}

	rel, err := filepath.Rel(mount.Root, group)
	if err != nil || rel == ".." ||
		strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("cgroup outside mount root")
	}

	return filepath.Join(mount.Point, rel), nil
}

// ReadHierarchyQuota returns the smallest visible CPU quota.
// Zero with no error means no finite quota was found.
func ReadHierarchyQuota(group string, mount CgroupMount) (float64, error) {
	if mount.Root != "/" {
		return 0, fmt.Errorf("cgroup ancestors not fully visible")
	}

	current, err := ResolveCgroup(group, mount)
	if err != nil {
		return 0, err
	}

	root := filepath.Clean(mount.Point)
	var limit float64

	for current != root {
		raw, err := os.ReadFile(filepath.Join(current, "cpu.max"))
		if err != nil {
			return 0, fmt.Errorf("cgroup quota unavailable: %w", err)
		}

		quota, err := ParseCPUQuota(string(raw))
		if err != nil {
			return 0, err
		}

		if quota > 0 && (limit == 0 || quota < limit) {
			limit = quota
		}

		parent := filepath.Dir(current)
		if parent == current {
			return 0, fmt.Errorf("invalid cgroup hierarchy")
		}

		current = parent
	}

	return limit, nil
}

// DiscoverCPUQuota discovers the current visible cgroup hierarchy.
func DiscoverCPUQuota(cgroupFile, mountInfoFile string) (float64, error) {
	raw, err := os.ReadFile(cgroupFile)
	if err != nil {
		return 0, err
	}

	group, err := CgroupV2Path(string(raw))
	if err != nil {
		return 0, err
	}

	raw, err = os.ReadFile(mountInfoFile)
	if err != nil {
		return 0, err
	}

	mount, err := FindCgroupV2Mount(string(raw), group)
	if err != nil {
		return 0, err
	}

	return ReadHierarchyQuota(group, mount)
}
