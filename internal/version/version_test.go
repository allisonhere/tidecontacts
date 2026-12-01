package version

import "testing"

func TestCurrentPrefersTheStampedReleaseAndRejectsEverythingElse(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })
	for stamp, want := range map[string]string{"v1.2.3": "v1.2.3", " v0.9.0 ": "v0.9.0", "dev": "dev", "": "dev"} {
		Version = stamp
		got := Current()
		// A test binary has no tagged module version, so unstamped is "dev".
		if got != want {
			t.Errorf("Version %q: Current() = %q, want %q", stamp, got, want)
		}
	}
	for v, want := range map[string]bool{"v1.2.3": true, "1.2.3": false, "v1.2": false, "v1.2.3-rc1": false, "v0.0.0-20260101-abc": false, "dev": false} {
		if IsRelease(v) != want {
			t.Errorf("IsRelease(%q) = %v", v, !want)
		}
	}
}
