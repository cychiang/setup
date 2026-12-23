package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestStringUsesStampedValues(t *testing.T) {
	v, c, d := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = v, c, d })
	Version, Commit, Date = "v1.2.3", "abc123", "2026-01-02T03:04:05Z"
	want := "setup v1.2.3 (commit abc123, built 2026-01-02T03:04:05Z)"
	if got := String(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestStringDefaultsToDev(t *testing.T) {
	v, c, d := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = v, c, d })
	Version, Commit, Date = "dev", "", ""
	got := String()
	if !strings.HasPrefix(got, "setup dev (commit ") || !strings.Contains(got, "built ") {
		t.Fatalf("unexpected default: %q", got)
	}
}

func TestGoInstallReportsTheModuleVersion(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/cychiang/setup", Version: "v0.1.3"}}
	if got := format("dev", "", "", info); got != "setup v0.1.3 (commit unknown, built unknown)" {
		t.Fatalf("got %q", got)
	}
}

func TestLocalBuildsAndStampedValuesKeepTheirVersion(t *testing.T) {
	devel := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}}}
	if got := format("dev", "", "", devel); got != "setup dev (commit abc, built unknown)" {
		t.Fatalf("local build: got %q", got)
	}
	tagged := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}}
	if got := format("v9.9.9", "c", "d", tagged); got != "setup v9.9.9 (commit c, built d)" {
		t.Fatalf("stamped values must win: got %q", got)
	}
}
