package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cychiang/setup/internal/cli"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type versionsRow struct {
	Kind, Name, Where, State, Note string
}

// With no network, setup versions must never call anything up to date that it
// could not check: the setup release, GitHub catalogs and upstream sources
// are unknown, and the command exits 1.
func TestVersionsWithNoNetworkReportsUnknownNotCurrent(t *testing.T) {
	e := newDevEnv(t)
	dist := filepath.Join(e.work, "dist")
	for _, b := range []string{"base", "finance"} {
		mustRun(t, e.work, "bundle", "release", b, "--out", dist, "--allow-missing-scanners")
	}
	root := t.TempDir()
	released, online := filepath.Join(root, "released"), filepath.Join(root, "online")
	for _, p := range []string{released, online} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		mustRun(t, p, "init", "--bundles", "finance", "--catalog", dist, "--yes")
	}
	// One project reads releases from GitHub, which is unreachable here.
	write(t, online, "setup.yaml", strings.Replace(readFile(t, online, "setup.yaml"), dist, "github:acme/catalog", 1))
	// The catalog's upstream source points nowhere.
	write(t, e.work, "bundles/sources.yaml", "fixture: https://unreachable.invalid/fixture.git\n")

	offline := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network is unreachable")
	})}
	var out, errb bytes.Buffer
	code := cli.Run([]string{"versions", "--root", root, "--catalog", e.cat, "--json"},
		cli.Env{Dir: e.work, Out: &out, Err: &errb, HTTP: offline})
	if code != 1 {
		t.Fatalf("offline must exit 1, got %d\nstdout: %s\nstderr: %s", code, out.String(), errb.String())
	}
	var res struct{ Rows []versionsRow }
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	seen := map[string]bool{}
	for _, r := range res.Rows {
		key := r.Kind + " " + r.Where
		seen[key] = true
		switch {
		case r.Kind == "bundle" && r.Where == "released":
			if r.State != "current" {
				t.Errorf("a project on a local archive folder needs no network: %+v", r)
			}
		case r.State != "unknown" || r.Note == "":
			t.Errorf("could not be checked offline, so it must be unknown with a reason: %+v", r)
		}
	}
	for _, k := range []string{"setup ", "bundle released", "bundle online", "release ", "source "} {
		if !seen[k] {
			t.Errorf("no %q row in %+v", k, res.Rows)
		}
	}

	out.Reset()
	cli.Run([]string{"versions", "--root", root, "--catalog", e.cat}, cli.Env{Dir: e.work, Out: &out, Err: &errb, HTTP: offline})
	if strings.Contains(out.String(), "everything is up to date") || !strings.Contains(out.String(), "unknown") {
		t.Fatalf("the text report must not claim up to date:\n%s", out.String())
	}
}
