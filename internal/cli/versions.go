package cli

import (
	"fmt"
	"path/filepath"

	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/freshness"
	"github.com/cychiang/setup/internal/store"
	"github.com/cychiang/setup/internal/version"
)

type versionsResult struct {
	Rows    []freshness.Row         `json:"rows"`
	Summary map[freshness.State]int `json:"summary"`
}

// versionsCmd reports how far everything setup manages is from its newest
// version. It changes nothing. It exits 1 unless every row is current, so a
// lookup that failed is never taken for up to date.
func versionsCmd(args []string, env Env) error {
	fs := newFlags("versions", env)
	root := fs.String("root", "", "folder to search for projects (default: the current folder)")
	catDir := fs.String("catalog", "", "source catalog to check (default: ./bundles when it is one)")
	asJSON := fs.Bool("json", false, "machine-readable output")
	if _, err := parseFlags(fs, args); err != nil {
		return err
	}
	token := env.getenv("GITHUB_TOKEN")
	if token == "" {
		token = env.getenv("GH_TOKEN")
	}
	c := &freshness.Checker{HTTP: env.HTTP, Token: token, GitHubAPI: "https://api.github.com", NPM: "https://registry.npmjs.org"}

	rows := []freshness.Row{c.Setup(version.Number(), DefaultCatalog)}
	dir := env.Dir
	if *root != "" {
		dir = *root
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(env.Dir, dir)
		}
	}
	projects, err := c.Projects(dir)
	if err != nil {
		return err
	}
	rows = append(rows, projects...)
	cd := catalogDir(env, *catDir)
	if *catDir != "" || store.IsSourceCatalog(cd) {
		cat, err := catalog.Load(cd)
		if err != nil {
			return err
		}
		rows = append(rows, c.Catalog(cat, DefaultCatalog)...)
	}

	sum := freshness.Summary(rows)
	if *asJSON {
		if err := printJSON(env.Out, versionsResult{Rows: rows, Summary: sum}); err != nil {
			return err
		}
	} else {
		t := newTable(column{Header: "KIND"}, column{Header: "NAME", Wrap: true}, column{Header: "WHERE", Wrap: true},
			column{Header: "INSTALLED"}, column{Header: "CHECKED"}, column{Header: "LATEST"}, column{Header: "STATE"},
			column{Header: "NOTE", Wrap: true, Fill: true})
		for _, r := range rows {
			t.add(r.Kind, r.Name, dash(r.Where), dash(r.Current), dash(r.Checked), dash(r.Latest), string(r.State), dash(r.Note))
		}
		if err := t.render(env.Out, env.termWidth()); err != nil {
			return err
		}
		fmt.Fprintf(env.Out, "\n%d current, %d behind, %d unreleased, %d unknown\n",
			sum[freshness.Current], sum[freshness.Behind], sum[freshness.Unreleased], sum[freshness.Unknown])
		if sum[freshness.Current] == len(rows) {
			fmt.Fprintln(env.Out, "everything is up to date")
		}
	}
	if sum[freshness.Current] != len(rows) {
		return errExit
	}
	return nil
}
