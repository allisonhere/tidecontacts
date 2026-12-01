// Package version reports which release of TideContacts is running.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// Version is stamped into release builds:
//
//	go build -ldflags "-X github.com/allisonhere/tidecontacts/internal/version.Version=v1.2.3"
//
// A build from a working tree leaves it "dev", which the updater treats as "not
// a release": it never claims an update is available and never replaces it.
var Version = "dev"

var release = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// Current is the running version: the stamped release, else a tagged module
// version (go install ...@v1.2.3), else "dev". Pseudo-versions and dirty
// builds are "dev".
func Current() string {
	if v := strings.TrimSpace(Version); v != "" && v != "dev" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok && release.MatchString(info.Main.Version) {
		return info.Main.Version
	}
	return "dev"
}

// IsRelease reports whether v is a tagged release such as v1.2.3.
func IsRelease(v string) bool { return release.MatchString(strings.TrimSpace(v)) }
