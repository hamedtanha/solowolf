package host

import "testing"

func TestPlatformCompatibility(t *testing.T) {
	tests := []struct {
		platform Platform
		want     bool
	}{
		{Platform{"linux", "amd64"}, true},
		{Platform{"linux", "arm64"}, false},
		{Platform{"darwin", "amd64"}, false},
		{Platform{"darwin", "arm64"}, false},
		{Platform{"windows", "amd64"}, false},
		{Platform{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.platform.OS+"/"+tt.platform.Arch,
			func(t *testing.T) {
				ok, reason := tt.platform.Compatibility()
				if ok != tt.want {
					t.Fatalf("compatibility = %v, want %v",
						ok, tt.want)
				}
				if !ok && reason == "" {
					t.Fatal("missing incompatibility reason")
				}
			})
	}
}
