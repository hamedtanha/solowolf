package host

import "runtime"

type Platform struct {
	OS   string
	Arch string
}

func CurrentPlatform() Platform {
	return Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
}

// Compatibility assesses the supported deployment platform.
// It does not modify the host.
func (p Platform) Compatibility() (bool, string) {
	if p.OS != "linux" {
		return false, "deployment requires Linux"
	}

	if p.Arch != "amd64" {
		return false, "deployment requires amd64"
	}

	return true, ""
}
