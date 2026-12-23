// Package freshness compares what is installed or pinned with the newest
// version available: the setup binary, the bundles of every project below a
// folder, dev-linked catalogs, and, for a source catalog, unreleased bundles,
// upstream source pins and the tools that skills were checked against.
//
// It only reads. Every lookup that fails yields an Unknown row with the
// reason, never a Current one.
package freshness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/project"
	"github.com/cychiang/setup/internal/semver"
	"github.com/cychiang/setup/internal/store"
)

type State string

const (
	Current    State = "current"
	Behind     State = "behind"
	Unreleased State = "unreleased"
	Unknown    State = "unknown"
)

// Kinds of row.
const (
	KindSetup   = "setup"    // the setup binary
	KindBundle  = "bundle"   // a released bundle installed in a project
	KindDevLink = "dev-link" // a project that builds bundles from a local catalog
	KindRelease = "release"  // a catalog bundle compared with its published releases
	KindSource  = "source"   // an upstream source pin in sources.lock
	KindTool    = "tool"     // a program that a bundle's skills were checked against
)

// Row is one thing compared with its newest version.
type Row struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Where   string `json:"where,omitempty"`
	Current string `json:"current"`
	Checked string `json:"checked,omitempty"`
	Latest  string `json:"latest"`
	State   State  `json:"state"`
	Note    string `json:"note,omitempty"`
}

func unknown(r Row, format string, a ...any) Row {
	r.State = Unknown
	r.Note = fmt.Sprintf(format, a...)
	return r
}

// Checker holds what the comparisons read from outside the process.
type Checker struct {
	HTTP      *http.Client
	Token     string // GitHub token, optional
	GitHubAPI string // https://api.github.com
	NPM       string // https://registry.npmjs.org
	// Run runs a program in dir and returns its standard output. Nil means exec.
	Run func(dir, name string, args ...string) (string, error)

	stores map[string]store.Store
}

func (c *Checker) run(dir, name string, args ...string) (string, error) {
	if c.Run != nil {
		return c.Run(dir, name, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(gitEnv(os.Environ()), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return "", fmt.Errorf("%s: %s", err, firstLine(string(ee.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}

// gitEnv drops the variables that point git at a repository other than the
// one in its working folder. Git sets GIT_DIR for hooks, and a write meant
// for a temporary repository must never reach the user's own.
func gitEnv(environ []string) []string {
	var out []string
	for _, kv := range environ {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_NAMESPACE", "GIT_PREFIX":
			continue
		}
		out = append(out, kv)
	}
	return out
}

// firstLine picks git's fatal message when there is one; warnings come first.
func firstLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "fatal:") || strings.HasPrefix(l, "error:") {
			return l
		}
	}
	return lines[0]
}

// store opens a catalog spec once per Checker, so one GitHub release list
// serves every project that uses the same catalog.
func (c *Checker) store(spec, baseDir string) (store.Store, error) {
	key := spec
	if !strings.HasPrefix(spec, "github:") {
		key = filepath.Join(baseDir, spec)
	}
	if s, ok := c.stores[key]; ok {
		return s, nil
	}
	var s store.Store
	if repo, ok := strings.CutPrefix(spec, "github:"); ok && strings.Count(repo, "/") == 1 {
		s = &store.GitHub{Repo: repo, Token: c.Token, API: c.GitHubAPI, HTTP: c.HTTP}
	} else {
		var err error
		if s, err = store.Open(spec, baseDir, func(string) string { return "" }); err != nil {
			return nil, err
		}
	}
	if c.stores == nil {
		c.stores = map[string]store.Store{}
	}
	c.stores[key] = s
	return s, nil
}

// Setup compares the running binary's version with the newest vX.Y.Z release
// in the repository that publishes setup.
func (c *Checker) Setup(version, releases string) Row {
	r := Row{Kind: KindSetup, Name: "setup", Current: version}
	st, err := c.store(releases, "")
	if err != nil {
		return unknown(r, "%v", err)
	}
	gh, ok := st.(*store.GitHub)
	if !ok {
		return unknown(r, "setup releases are only read from github:owner/repo, not %s", releases)
	}
	vs, err := gh.ToolVersions()
	if err != nil {
		return unknown(r, "newest release: %v", err)
	}
	if len(vs) == 0 {
		return unknown(r, "%s has no setup releases", releases)
	}
	latest := maxVersion(vs)
	r.Latest = "v" + latest.String()
	base, rel, ok := parseBuild(version)
	if !ok {
		return unknown(r, "version %q is not a release or a build from a tagged commit", version)
	}
	switch cmp := base.Compare(latest); {
	case cmp < 0, cmp == 0 && rel == beforeBase:
		r.State = Behind
	case cmp == 0 && rel == afterBase:
		r.State = Current
		r.Note = "built from commits after v" + base.String()
	case cmp > 0:
		r.State = Current
		r.Note = "built from commits after the newest release"
	default:
		r.State = Current
	}
	return r
}

type buildRel int

const (
	atBase     buildRel = iota // the release itself
	beforeBase                 // a Go pseudo-version, which sorts before its base
	afterBase                  // git describe output: commits after the base tag
)

var (
	pseudoVersion = regexp.MustCompile(`^v?([0-9]+\.[0-9]+\.[0-9]+)-0\.[0-9]{14}-[0-9a-f]{12}$`)
	describe      = regexp.MustCompile(`^v?([0-9]+\.[0-9]+\.[0-9]+)-[0-9]+-g[0-9a-f]+(-dirty)?$`)
)

// parseBuild reads the version setup reports: a release, a pseudo-version
// from go install of a commit, or git describe output from make build.
func parseBuild(s string) (semver.Version, buildRel, bool) {
	s, _, _ = strings.Cut(s, "+") // build metadata such as +dirty does not order versions
	rel, text := atBase, strings.TrimPrefix(s, "v")
	if m := pseudoVersion.FindStringSubmatch(s); m != nil {
		rel, text = beforeBase, m[1]
	} else if m := describe.FindStringSubmatch(s); m != nil {
		rel, text = afterBase, m[1]
	}
	v, err := semver.Parse(text)
	return v, rel, err == nil
}

func maxVersion(vs []semver.Version) semver.Version {
	m := vs[0]
	for _, v := range vs[1:] {
		if v.Compare(m) > 0 {
			m = v
		}
	}
	return m
}

// Projects finds every initialized project at or below root and compares
// its bundles. Hidden folders, node_modules and vendor are not searched.
func (c *Checker) Projects(root string) ([]Row, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root {
				return err
			}
			return nil
		}
		if d.IsDir() && p != root {
			if n := d.Name(); strings.HasPrefix(n, ".") || n == "node_modules" || n == "vendor" {
				return filepath.SkipDir
			}
		}
		if !d.IsDir() && d.Name() == project.ConfigFile {
			if _, err := os.Stat(filepath.Join(filepath.Dir(p), project.LockName)); err == nil {
				dirs = append(dirs, filepath.Dir(p))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var rows []Row
	for _, dir := range dirs {
		where, _ := filepath.Rel(root, dir)
		rows = append(rows, c.project(dir, where)...)
	}
	return rows, nil
}

func (c *Checker) project(dir, where string) []Row {
	base := Row{Kind: KindBundle, Where: where}
	cfg, err := project.LoadConfig(dir)
	if err != nil {
		return []Row{unknown(base, "%v", err)}
	}
	lock, err := project.LoadLock(dir)
	if err != nil {
		return []Row{unknown(base, "%v", err)}
	}
	local, err := project.LoadLocal(dir)
	if err != nil {
		return []Row{unknown(base, "%v", err)}
	}
	var rows []Row
	if dev := lock.DevBundles(); len(dev) > 0 {
		rows = append(rows, c.devLink(local.DevCatalog, where, dev))
	}
	for _, b := range lock.Bundles {
		if b.Dev() {
			continue
		}
		r := base
		r.Name, r.Current = b.Name, b.Version.String()
		st, err := c.store(cfg.Catalog, dir)
		if err != nil {
			rows = append(rows, unknown(r, "%v", err))
			continue
		}
		latest, err := store.Latest(st, b.Name)
		if err != nil {
			rows = append(rows, unknown(r, "newest release: %v", err))
			continue
		}
		r.Latest = latest.String()
		r.State = Current
		if b.Version.Compare(latest) < 0 {
			r.State = Behind
		}
		rows = append(rows, r)
	}
	return rows
}

// devLink compares a dev-linked project's catalog checkout with its upstream
// branch. Bundles built from a checkout are as new as the checkout.
func (c *Checker) devLink(catalogDir, where string, bundles []string) Row {
	r := Row{Kind: KindDevLink, Name: strings.Join(bundles, ","), Where: where}
	if catalogDir == "" {
		return unknown(r, "the lock has dev bundles but %s names no dev catalog", project.LocalFile)
	}
	r.Note = "builds from " + catalogDir
	head, err := c.run(catalogDir, "git", "rev-parse", "HEAD")
	if err != nil {
		return unknown(r, "%s is not a git checkout: %v", catalogDir, err)
	}
	r.Current = short(head)
	up, err := c.run(catalogDir, "git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil {
		return unknown(r, "%s has no upstream branch", catalogDir)
	}
	remote, branch, _ := strings.Cut(strings.TrimSpace(up), "/")
	out, err := c.run(catalogDir, "git", "ls-remote", remote, "refs/heads/"+branch)
	if err != nil || strings.TrimSpace(out) == "" {
		return unknown(r, "reading %s: %v", strings.TrimSpace(up), err)
	}
	tip := strings.Fields(out)[0]
	r.Latest = short(tip)
	r.State = Behind
	if _, err := c.run(catalogDir, "git", "merge-base", "--is-ancestor", tip, "HEAD"); err == nil {
		r.State = Current
	}
	r.Note = fmt.Sprintf("builds from %s; compared with %s", catalogDir, strings.TrimSpace(up))
	return r
}

func short(sha string) string {
	sha = strings.TrimSpace(sha)
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// Catalog compares a source catalog with its published releases, its upstream
// sources, and the tools its skills were checked against.
func (c *Checker) Catalog(cat *catalog.Catalog, releases string) []Row {
	var rows []Row
	st, stErr := c.store(releases, "")
	for _, bd := range cat.Bundles {
		r := Row{Kind: KindRelease, Name: bd.Name, Current: bd.Version.String()}
		if stErr != nil {
			rows = append(rows, unknown(r, "%v", stErr))
			continue
		}
		vs, err := st.Versions(bd.Name)
		if err != nil {
			rows = append(rows, unknown(r, "published releases: %v", err))
			continue
		}
		if len(vs) == 0 {
			r.State, r.Note = Unreleased, "never released"
			rows = append(rows, r)
			continue
		}
		latest := maxVersion(vs)
		r.Latest = latest.String()
		switch cmp := bd.Version.Compare(latest); {
		case cmp > 0:
			r.State, r.Note = Unreleased, "bundle.yaml is newer than the newest release"
		case cmp == 0:
			r.State = Current
		default:
			r = unknown(r, "bundle.yaml is older than the published %s; this checkout may be behind", latest)
		}
		rows = append(rows, r)
	}
	rows = append(rows, c.sources(cat)...)
	for _, bd := range cat.Bundles {
		for _, t := range bd.Tools {
			rows = append(rows, c.tool(bd.Name, t))
		}
	}
	return rows
}

func (c *Checker) sources(cat *catalog.Catalog) []Row {
	names := make([]string, 0, len(cat.Sources))
	for n := range cat.Sources {
		names = append(names, n)
	}
	sort.Strings(names)
	shipped := shippedPaths(cat)
	var rows []Row
	for _, n := range names {
		rows = append(rows, c.source(n, cat.Sources[n], cat.Pins[n], shipped[n]))
	}
	return rows
}

// shippedPaths lists, per source, the skill folders that bundles take from it.
func shippedPaths(cat *catalog.Catalog) map[string][]string {
	seen := map[string]map[string]bool{}
	for _, b := range cat.Bundles {
		for _, ref := range b.Skills {
			if r, ok := ref.(catalog.Remote); ok {
				if seen[r.Source] == nil {
					seen[r.Source] = map[string]bool{}
				}
				seen[r.Source][r.Path] = true
			}
		}
	}
	out := map[string][]string{}
	for src, paths := range seen {
		for p := range paths {
			out[src] = append(out[src], p)
		}
		sort.Strings(out[src])
	}
	return out
}

// source is behind only when a skill folder that a bundle ships differs
// between the pin and upstream HEAD. Upstream changes elsewhere don't count.
func (c *Checker) source(name, url, pin string, paths []string) Row {
	r := Row{Kind: KindSource, Name: name, Current: short(pin)}
	if pin == "" {
		return unknown(r, "not pinned in sources.lock; run setup source sync %s", name)
	}
	out, err := c.run("", "git", "ls-remote", url, "HEAD")
	if err != nil || strings.TrimSpace(out) == "" {
		return unknown(r, "reading %s: %v", url, err)
	}
	tip := strings.Fields(out)[0]
	r.Latest = short(tip)
	if tip == pin {
		r.State = Current
		return r
	}
	if len(paths) == 0 {
		r.State = Current
		r.Note = "upstream HEAD moved; no bundle ships a skill from it"
		return r
	}
	old, now, err := c.trees(url, pin, tip, paths)
	if err != nil {
		return unknown(r, "upstream HEAD moved; comparing the shipped skills: %v", err)
	}
	var changed []string
	for _, p := range paths {
		if old[p] == "" {
			return unknown(r, "upstream HEAD moved; %s is not in the pinned commit", p)
		}
		if old[p] != now[p] {
			changed = append(changed, p)
		}
	}
	if len(changed) == 0 {
		r.State = Current
		r.Note = fmt.Sprintf("upstream HEAD moved; the %s shipped from it did not change", skills(len(paths)))
		return r
	}
	r.State = Behind
	list := strings.Join(changed, ", ")
	if len(changed) > 3 {
		list = strings.Join(changed[:3], ", ") + fmt.Sprintf(" and %d more", len(changed)-3)
	}
	r.Note = fmt.Sprintf("%d of the %s shipped from it changed (%s); review the changes, then run setup source sync %s", len(changed), skills(len(paths)), list, name)
	return r
}

func skills(n int) string {
	if n == 1 {
		return "1 skill"
	}
	return fmt.Sprintf("%d skills", n)
}

// trees fetches only the trees of two commits into a temporary repository
// and returns the tree id of each path in each. Equal ids mean equal files.
func (c *Checker) trees(url, pin, tip string, paths []string) (old, now map[string]string, err error) {
	dir, err := os.MkdirTemp("", "setup-versions-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	if _, err := c.run(dir, "git", "init", "--quiet", "--bare"); err != nil {
		return nil, nil, err
	}
	if _, err := c.run(dir, "git", "fetch", "--quiet", "--depth=1", "--filter=blob:none", url, pin, tip); err != nil {
		return nil, nil, err
	}
	if old, err = c.lsTree(dir, pin, paths); err != nil {
		return nil, nil, err
	}
	if now, err = c.lsTree(dir, tip, paths); err != nil {
		return nil, nil, err
	}
	return old, now, nil
}

// lsTree maps each path that exists in commit to its tree id. A path missing
// from the commit is missing from the map.
func (c *Checker) lsTree(dir, commit string, paths []string) (map[string]string, error) {
	out, err := c.run(dir, "git", append([]string{"ls-tree", "-d", "-z", commit, "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, line := range strings.Split(out, "\x00") {
		meta, p, ok := strings.Cut(line, "\t")
		if f := strings.Fields(meta); ok && len(f) == 3 {
			ids[p] = f[2]
		}
	}
	return ids, nil
}

var looseVersion = regexp.MustCompile(`[0-9]+(\.[0-9]+)+`)

func (c *Checker) tool(bundle string, t catalog.Tool) Row {
	r := Row{Kind: KindTool, Name: t.Name, Where: bundle, Checked: t.Checked}
	var notes []string
	out, err := c.run("", t.Name, t.Version...)
	if err != nil {
		notes = append(notes, fmt.Sprintf("installed version: %v", err))
	} else if r.Current = looseVersion.FindString(out); r.Current == "" {
		notes = append(notes, fmt.Sprintf("no version in the output of %s %s", t.Name, strings.Join(t.Version, " ")))
	}
	latest, err := c.latestTool(t.Latest)
	if err != nil {
		notes = append(notes, fmt.Sprintf("newest version from %s: %v", t.Latest, err))
	}
	r.Latest = latest
	if r.Current == "" || r.Latest == "" {
		return unknown(r, "%s", strings.Join(notes, "; "))
	}
	r.State = Current
	if compareLoose(t.Checked, r.Latest) < 0 {
		r.State = Behind
		notes = append(notes, fmt.Sprintf("skills were checked against %s; recheck them against %s", t.Checked, r.Latest))
	}
	if compareLoose(r.Current, r.Latest) < 0 {
		r.State = Behind
		notes = append(notes, fmt.Sprintf("installed %s is older than %s", r.Current, r.Latest))
	}
	if compareLoose(r.Current, t.Checked) != 0 {
		notes = append(notes, fmt.Sprintf("installed %s differs from the checked %s", r.Current, t.Checked))
	}
	r.Note = strings.Join(notes, "; ")
	return r
}

// latestTool reads the newest release of a tool: the latest GitHub release's
// tag, or the npm dist-tag latest.
func (c *Checker) latestTool(spec string) (string, error) {
	var url, field string
	if repo, ok := strings.CutPrefix(spec, "github:"); ok {
		url, field = c.GitHubAPI+"/repos/"+repo+"/releases/latest", "tag_name"
	} else if pkg, ok := strings.CutPrefix(spec, "npm:"); ok {
		url, field = c.NPM+"/"+pkg+"/latest", "version"
	} else {
		return "", fmt.Errorf("unsupported source %q", spec)
	}
	body, err := c.get(url, strings.HasPrefix(spec, "github:"))
	if err != nil {
		return "", err
	}
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", err
	}
	s, _ := doc[field].(string)
	v := looseVersion.FindString(s)
	if v == "" {
		return "", fmt.Errorf("no version in %s %q", field, s)
	}
	return v, nil
}

func (c *Checker) get(url string, github bool) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if github {
		req.Header.Set("Accept", "application/vnd.github+json")
		if c.Token != "" {
			req.Header.Set("Authorization", "Bearer "+c.Token)
		}
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return body, nil
}

// compareLoose compares dotted versions of any length, missing parts as 0.
func compareLoose(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Summary counts rows by state.
func Summary(rows []Row) map[State]int {
	m := map[State]int{Current: 0, Behind: 0, Unreleased: 0, Unknown: 0}
	for _, r := range rows {
		m[r.State]++
	}
	return m
}
