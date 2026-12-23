package freshness

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/semver"
)

// server answers like the GitHub and npm APIs.
func server(t *testing.T) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/acme/setup/releases":
			fmt.Fprint(w, `[{"tag_name":"v0.1.5"},{"tag_name":"v0.1.3"},{"tag_name":"base/v0.1.2"},{"tag_name":"finance/v0.1.2"}]`)
		case "/repos/acme/maestro/releases/latest":
			fmt.Fprint(w, `{"tag_name":"cli-2.14.0"}`)
		case "/repos/acme/godot/releases/latest":
			fmt.Fprint(w, `{"tag_name":"4.8-stable"}`)
		case "/@acme/cli/latest":
			fmt.Fprint(w, `{"version":"0.1.27"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

// fakeRun answers git ls-remote and tool version commands from a table.
func fakeRun(answers map[string]string) func(dir, name string, args ...string) (string, error) {
	return func(_, name string, args ...string) (string, error) {
		key := strings.TrimSpace(name + " " + strings.Join(args, " "))
		if out, ok := answers[key]; ok {
			return out, nil
		}
		return "", errors.New("not found: " + key)
	}
}

func checker(t *testing.T, answers map[string]string) *Checker {
	s := server(t)
	return &Checker{HTTP: s.Client(), GitHubAPI: s.URL, NPM: s.URL, Run: fakeRun(answers)}
}

func TestSetupVersionStates(t *testing.T) {
	c := checker(t, nil)
	for _, tc := range []struct {
		version string
		want    State
	}{
		{"v0.1.5", Current},
		{"v0.1.3", Behind},
		{"v0.1.5-0.20261223095034-cb5657adbfad", Behind},  // go install of a commit before v0.1.5
		{"v0.1.6-0.20261223095034-cb5657adbfad", Current}, // a commit after v0.1.5
		{"v0.1.6-0.20261223213012-c36331816e0b+dirty", Current},
		{"v0.1.3-16-gb12b89f-dirty", Behind}, // make build, 16 commits after v0.1.3
		{"v0.1.5-2-gabc1234", Current},
		{"dev", Unknown},
	} {
		if got := c.Setup(tc.version, "github:acme/setup"); got.State != tc.want || got.Latest != "v0.1.5" {
			t.Errorf("%s: got %s (latest %q, note %q), want %s", tc.version, got.State, got.Latest, got.Note, tc.want)
		}
	}
}

func TestCatalogStates(t *testing.T) {
	c := checker(t, map[string]string{
		"git ls-remote https://x/fresh HEAD":                                       "aaaa\tHEAD\n",
		"git ls-remote https://x/moved HEAD":                                       "cccc\tHEAD\n",
		"git ls-remote https://x/quiet HEAD":                                       "ffff\tHEAD\n",
		"git ls-remote https://x/broken HEAD":                                      "9999\tHEAD\n",
		"git ls-remote https://x/unused HEAD":                                      "7777\tHEAD\n",
		"git init --quiet --bare":                                                  "",
		"git fetch --quiet --depth=1 --filter=blob:none https://x/moved bbbb cccc": "",
		"git ls-tree -d -z bbbb -- skills/a skills/gone":                           "040000 tree t1\tskills/a\x00040000 tree t2\tskills/gone\x00",
		"git ls-tree -d -z cccc -- skills/a skills/gone":                           "040000 tree t1\tskills/a\x00", // skills/gone removed upstream
		"git fetch --quiet --depth=1 --filter=blob:none https://x/quiet eeee ffff": "",
		"git ls-tree -d -z eeee -- skills/b":                                       "040000 tree t3\tskills/b\x00",
		"git ls-tree -d -z ffff -- skills/b":                                       "040000 tree t3\tskills/b\x00",
		// https://x/broken: the fetch fails, so the comparison cannot run
		"maestro --version":          "2.14.0\n",
		"godot --headless --version": "4.8.stable.official.6b1d9928d\n",
		"acme-cli --version":         "banner\n0.1.18\n",
	})
	v := func(s string) semver.Version { x, _ := semver.Parse(s); return x }
	cat := &catalog.Catalog{
		Sources: map[string]string{"fresh": "https://x/fresh", "moved": "https://x/moved", "gone": "https://x/gone", "unpinned": "https://x/fresh",
			"quiet": "https://x/quiet", "broken": "https://x/broken", "unused": "https://x/unused"},
		Pins: map[string]string{"fresh": "aaaa", "moved": "bbbb", "gone": "dddd", "quiet": "eeee", "broken": "8888", "unused": "6666"},
		Bundles: []catalog.Bundle{
			{Name: "base", Version: v("0.2.0"), Tools: []catalog.Tool{
				{Name: "maestro", Checked: "2.14.0", Version: []string{"--version"}, Latest: "github:acme/maestro"},
				{Name: "godot", Checked: "4.7", Version: []string{"--headless", "--version"}, Latest: "github:acme/godot"},
				{Name: "acme-cli", Checked: "0.1.25", Version: []string{"--version"}, Latest: "npm:@acme/cli"},
				{Name: "missing", Checked: "1.0", Version: []string{"--version"}, Latest: "github:acme/maestro"},
				{Name: "maestro", Checked: "2.14.0", Version: []string{"--version"}, Latest: "github:acme/none"},
			}},
			{Name: "finance", Version: v("0.1.2"), Skills: []catalog.SkillRef{
				catalog.Remote{Source: "moved", Path: "skills/a"},
				catalog.Remote{Source: "moved", Path: "skills/gone"},
				catalog.Remote{Source: "quiet", Path: "skills/b"},
				catalog.Remote{Source: "broken", Path: "skills/c"},
				catalog.Local{Name: "own"},
			}},
			{Name: "fresh-bundle", Version: v("0.1.0")},
		},
	}
	got := map[string]State{}
	for _, r := range c.Catalog(cat, "github:acme/setup") {
		got[r.Kind+" "+r.Name+" "+r.Latest] = r.State
	}
	want := map[string]State{
		"release base 0.1.2":    Unreleased,
		"release finance 0.1.2": Current,
		"release fresh-bundle ": Unreleased,
		"source fresh aaaa":     Current,
		"source moved cccc":     Behind,  // a shipped skill was removed upstream
		"source quiet ffff":     Current, // HEAD moved, shipped skills identical
		"source broken 9999":    Unknown, // the comparison could not run
		"source unused 7777":    Current, // no bundle ships from it
		"source gone ":          Unknown,
		"source unpinned ":      Unknown,
		"tool maestro 2.14.0":   Current,
		"tool godot 4.8":        Behind, // installed is newest, but the skills were checked against 4.7
		"tool acme-cli 0.1.27":  Behind,
		"tool missing 2.14.0":   Unknown,
		"tool maestro ":         Unknown, // newest release not readable
	}
	for k, s := range want {
		if got[k] != s {
			t.Errorf("%s: got %q, want %s (all: %v)", k, got[k], s, got)
		}
	}
}

// With no network, every lookup fails, and nothing may be reported as current.
func TestNoNetworkIsUnknownNeverCurrent(t *testing.T) {
	offline := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network is unreachable")
	})}
	c := &Checker{HTTP: offline, GitHubAPI: "https://api.github.com", NPM: "https://registry.npmjs.org",
		Run: fakeRun(map[string]string{"maestro --version": "2.14.0"})}
	rows := []Row{c.Setup("v0.1.5", "github:acme/setup")}
	rows = append(rows, c.Catalog(&catalog.Catalog{
		Sources: map[string]string{"s": "https://x/s"},
		Pins:    map[string]string{"s": "aaaa"},
		Bundles: []catalog.Bundle{{Name: "base", Tools: []catalog.Tool{{Name: "maestro", Checked: "2.14.0", Version: []string{"--version"}, Latest: "github:acme/maestro"}}}},
	}, "github:acme/setup")...)
	for _, r := range rows {
		if r.State != Unknown || r.Note == "" {
			t.Errorf("%s %s: offline must be unknown with a reason, got %s %q", r.Kind, r.Name, r.State, r.Note)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A real upstream over file://. GIT_DIR points at a repository of the user's,
// as it does inside a git hook; the check must neither read nor change it.
func TestSourceComparesShippedFoldersWithRealGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	tmp := t.TempDir()
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		cmd.Env = gitEnv(os.Environ())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(p, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	up := filepath.Join(tmp, "up")
	git(tmp, "init", "-q", "-b", "main", up)
	write(filepath.Join(up, "skills", "café", "SKILL.md"), "one")
	write(filepath.Join(up, "skills", "other", "SKILL.md"), "one")
	git(up, "add", "-A")
	git(up, "commit", "-q", "-m", "pin")
	pin := git(up, "rev-parse", "HEAD")
	write(filepath.Join(up, "skills", "other", "SKILL.md"), "two")
	git(up, "commit", "-q", "-am", "unshipped change")

	mine := filepath.Join(tmp, "mine")
	git(tmp, "init", "-q", mine)
	git(mine, "commit", "-q", "--allow-empty", "-m", "mine")
	t.Setenv("GIT_DIR", filepath.Join(mine, ".git"))

	url := "file://" + up
	c := &Checker{}
	if r := c.source("up", url, pin, []string{"skills/café"}); r.State != Current {
		t.Errorf("unshipped change: got %s (%s), want current", r.State, r.Note)
	}
	if r := c.source("up", url, pin, []string{"skills/other"}); r.State != Behind {
		t.Errorf("shipped change: got %s (%s), want behind", r.State, r.Note)
	}
	if cfg, _ := os.ReadFile(filepath.Join(mine, ".git", "config")); strings.Contains(string(cfg), "bare = true") || strings.Contains(string(cfg), "promisor") {
		t.Errorf("the user's repository was changed:\n%s", cfg)
	}
	if _, err := os.Stat(filepath.Join(mine, ".git", "shallow")); err == nil {
		t.Error("the user's repository was made shallow")
	}
}
