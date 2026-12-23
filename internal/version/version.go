// Package version reports the build identity of the setup binary.
package version

import (
	"fmt"
	"runtime/debug"
)

// Set at link time with -ldflags "-X github.com/cychiang/setup/internal/version.Version=...".
var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

// String formats the identity as one line. Values stamped at link time win;
// otherwise the module build info fills them in, which covers `go install`.
func String() string {
	info, _ := debug.ReadBuildInfo()
	return format(Version, Commit, Date, info)
}

// Number is the version alone, as String reports it.
func Number() string {
	info, _ := debug.ReadBuildInfo()
	if bv, _, _ := fromBuildInfo(info); Version == "dev" && bv != "" {
		return bv
	}
	return Version
}

func format(version, commit, date string, info *debug.BuildInfo) string {
	bv, bc, bd := fromBuildInfo(info)
	if version == "dev" && bv != "" {
		version = bv
	}
	if commit == "" {
		commit = bc
	}
	if date == "" {
		date = bd
	}
	if commit == "" {
		commit = "unknown"
	}
	if date == "" {
		date = "unknown"
	}
	return fmt.Sprintf("setup %s (commit %s, built %s)", version, commit, date)
}

// fromBuildInfo returns the module version, VCS revision and VCS time. A local
// build reports its module version as "(devel)", which is not a version.
func fromBuildInfo(info *debug.BuildInfo) (version, commit, date string) {
	if info == nil {
		return "", "", ""
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		version = v
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			commit = s.Value
		case "vcs.time":
			date = s.Value
		}
	}
	return version, commit, date
}
