package project_test

import (
	"strings"
	"testing"

	"github.com/cychiang/setup/internal/project"
	"github.com/cychiang/setup/internal/tree"
)

const (
	beginTag = "<!-- setup:begin -->"
	endTag   = "<!-- setup:end -->"
	noteLine = "<!-- Managed by setup from setup.yaml. Edit outside this block; changes inside are overwritten. -->"
	template = "# Project\n\n## Overview\n\n<!-- What this project is and who uses it. -->\n\n## Commands\n\n<!-- Exact build, test and lint commands. -->\n\n## Conventions\n\n<!-- Rules an agent cannot infer from the code. -->\n\n"
)

var oldSections = []struct{ bundle, body string }{
	{"base", "base rules"}, {"finance", "money rules"}, {"pdf-reports", "pdf rules"},
}

// regressAgents rewrites AGENTS.md and its lock entries into what the previous
// version produced: one marked block per bundle, between the given user text.
func regressAgents(t *testing.T, e env, before, after string) {
	t.Helper()
	lock, err := project.LoadLock(e.root)
	if err != nil {
		t.Fatal(err)
	}
	var files []project.LockFile
	for _, f := range lock.Files {
		if f.Path != "AGENTS.md" {
			files = append(files, f)
		}
	}
	var blocks []string
	for _, s := range oldSections {
		blocks = append(blocks, "<!-- setup:begin "+s.bundle+" -->\n"+s.body+"\n<!-- setup:end "+s.bundle+" -->\n")
		files = append(files, project.LockFile{Path: "AGENTS.md", SHA256: tree.SHA([]byte(s.body)), Bundle: s.bundle})
	}
	writeFile(t, e.root, "AGENTS.md", before+strings.Join(blocks, "\n")+after)
	lock.Files = files
	data, err := lock.JSON()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, e.root, project.LockName, string(data))
}

func block(t *testing.T, agents string) string {
	t.Helper()
	if strings.Count(agents, "<!-- setup:begin") != 1 || strings.Count(agents, "<!-- setup:end") != 1 {
		t.Fatalf("want exactly one managed block:\n%s", agents)
	}
	i := strings.Index(agents, beginTag)
	j := strings.Index(agents, endTag)
	if i < 0 || j < i {
		t.Fatalf("block markers missing or misordered:\n%s", agents)
	}
	return agents[i : j+len(endTag)+1]
}

func agentsEntries(t *testing.T, root string) []project.LockFile {
	t.Helper()
	lock, err := project.LoadLock(root)
	if err != nil {
		t.Fatal(err)
	}
	var out []project.LockFile
	for _, f := range lock.Files {
		if f.Path == "AGENTS.md" {
			out = append(out, f)
		}
	}
	return out
}

func TestFreshAgentsFileHasTemplateThenOneBlock(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	want := template + beginTag + "\n" + noteLine + "\n\nbase rules\n\nmoney rules\n\npdf rules\n" + endTag + "\n"
	if got := read(t, e.root, "AGENTS.md"); got != want {
		t.Fatalf("AGENTS.md:\n%s\nwant:\n%s", got, want)
	}
	entries := agentsEntries(t, e.root)
	body := noteLine + "\n\nbase rules\n\nmoney rules\n\npdf rules"
	if len(entries) != 1 || entries[0].Bundle != "setup" || entries[0].SHA256 != tree.SHA([]byte(body)) {
		t.Fatalf("lock entries for AGENTS.md = %+v", entries)
	}
}

func TestTemplateIsNeverRewrittenOrTracked(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	edited := strings.Replace(read(t, e.root, "AGENTS.md"), "<!-- What this project is and who uses it. -->", "A ledger tool.", 1)
	writeFile(t, e.root, "AGENTS.md", edited)
	if res := installFinance(t, e); len(res.Report.Written)+len(res.Report.Deleted) != 0 {
		t.Fatalf("editing the template made setup write: %+v", res.Report)
	}
	if read(t, e.root, "AGENTS.md") != edited {
		t.Fatal("template text was rewritten")
	}
}

func TestExistingFileWithoutMarkersGetsTheBlockAppended(t *testing.T) {
	for _, user := range []string{"# Mine\n\nRules.\n", "no trailing newline"} {
		e := standard(t)
		writeFile(t, e.root, "AGENTS.md", user)
		installFinance(t, e)
		got := read(t, e.root, "AGENTS.md")
		if !strings.HasPrefix(got, user) || strings.Contains(got, "## Overview") {
			t.Errorf("user text must come first and no template is added:\n%s", got)
		}
		if !strings.Contains(strings.TrimPrefix(got, user), "\n"+beginTag+"\n") {
			t.Errorf("block not appended after a blank line:\n%s", got)
		}
		block(t, got)
	}
}

func TestMigrationFromPerBundleBlocksKeepsUserTextAndPosition(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	regressAgents(t, e, "# Mine\n\nIntro.\n\n", "\nTail rules.\n")
	res := installFinance(t, e)
	if len(res.Report.Conflicts) != 0 {
		t.Fatalf("conflicts %v", res.Report.Conflicts)
	}
	got := read(t, e.root, "AGENTS.md")
	want := "# Mine\n\nIntro.\n\n" + beginTag + "\n" + noteLine + "\n\nbase rules\n\nmoney rules\n\npdf rules\n" + endTag + "\n\nTail rules.\n"
	if got != want {
		t.Fatalf("AGENTS.md:\n%s\nwant:\n%s", got, want)
	}
	if entries := agentsEntries(t, e.root); len(entries) != 1 || entries[0].Bundle != "setup" {
		t.Fatalf("lock entries for AGENTS.md = %+v", entries)
	}
	if again := installFinance(t, e); len(again.Report.Written)+len(again.Report.Deleted) != 0 {
		t.Fatalf("migration must converge: %+v", again.Report)
	}
}

func TestMigrationFromVersion1LockWithPerBundleBlocks(t *testing.T) {
	e := standard(t)
	cfg, _ := install(t, e, project.Options{})
	regressAgents(t, e, "", "")
	downgradeToV1(t, e.root)
	lock, _ := project.LoadLock(e.root)
	if !lock.Legacy() {
		t.Fatal("a version 1 lock is legacy")
	}
	if _, err := project.Install(e.root, cfg, e.st, project.Options{}); err != nil {
		t.Fatal(err)
	}
	block(t, read(t, e.root, "AGENTS.md"))
	lock, _ = project.LoadLock(e.root)
	if lock.Legacy() || lock.FormatVersion != 2 {
		t.Fatalf("lock still legacy after migration: %+v", lock)
	}
	if again, err := project.Install(e.root, cfg, e.st, project.Options{}); err != nil || len(again.Report.Written)+len(again.Report.Deleted) != 0 {
		t.Fatalf("migration must converge: %+v %v", again.Report, err)
	}
}

func TestHandEditedOldBlockIsConflictUnlessForced(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	regressAgents(t, e, "Mine.\n\n", "")
	edited := strings.Replace(read(t, e.root, "AGENTS.md"), "money rules", "money rules EDITED", 1)
	writeFile(t, e.root, "AGENTS.md", edited)
	lockBefore := read(t, e.root, project.LockName)
	cfg := project.Config{Catalog: e.catalog, Bundles: []string{"finance", "pdf-reports"}}
	res, err := project.Install(e.root, cfg, e.st, project.Options{})
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(res.Report.Conflicts) != 1 || res.Report.Conflicts[0] != "AGENTS.md" {
		t.Fatalf("conflicts = %v", res.Report.Conflicts)
	}
	if read(t, e.root, "AGENTS.md") != edited || read(t, e.root, project.LockName) != lockBefore {
		t.Fatal("nothing may change while a conflict stands")
	}
	if _, err := project.Install(e.root, cfg, e.st, project.Options{Force: true}); err != nil {
		t.Fatal(err)
	}
	got := read(t, e.root, "AGENTS.md")
	if strings.Contains(got, "EDITED") || !strings.HasPrefix(got, "Mine.\n\n"+beginTag) {
		t.Fatalf("forced AGENTS.md:\n%s", got)
	}
	block(t, got)
}

func TestHandEditedManagedBlockIsConflictUnlessForced(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	edited := strings.Replace(read(t, e.root, "AGENTS.md"), "money rules", "money rules EDITED", 1)
	writeFile(t, e.root, "AGENTS.md", edited)
	cfg := project.Config{Catalog: e.catalog, Bundles: []string{"finance"}}
	if _, err := project.Install(e.root, cfg, e.st, project.Options{}); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want conflict, got %v", err)
	}
	if read(t, e.root, "AGENTS.md") != edited {
		t.Fatal("nothing may change while a conflict stands")
	}
	if _, err := project.Install(e.root, cfg, e.st, project.Options{Force: true}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(read(t, e.root, "AGENTS.md"), "EDITED") {
		t.Fatal("force should restore the block")
	}
}

func TestDroppingEveryOptionalBundleShrinksTheBlock(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	cfg := project.Config{Catalog: e.catalog}
	if _, err := project.Install(e.root, cfg, e.st, project.Options{}); err != nil {
		t.Fatal(err)
	}
	got := read(t, e.root, "AGENTS.md")
	if got != template+beginTag+"\n"+noteLine+"\n\nbase rules\n"+endTag+"\n" {
		t.Fatalf("AGENTS.md:\n%s", got)
	}
	if res, err := project.Install(e.root, cfg, e.st, project.Options{}); err != nil || len(res.Report.Written)+len(res.Report.Deleted) != 0 {
		t.Fatalf("rerun: %+v %v", res.Report, err)
	}
}

func TestRerunLeavesAgentsFileBytesAndLockAlone(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	agents, lock := read(t, e.root, "AGENTS.md"), read(t, e.root, project.LockName)
	installFinance(t, e)
	if read(t, e.root, "AGENTS.md") != agents || read(t, e.root, project.LockName) != lock {
		t.Fatal("a rerun changed AGENTS.md or the lock")
	}
}

func TestLegacyLayoutIsReportedUntilMigrated(t *testing.T) {
	e := standard(t)
	installFinance(t, e)
	if lock, _ := project.LoadLock(e.root); lock.Legacy() {
		t.Fatal("a fresh install is not legacy")
	}
	regressAgents(t, e, "", "")
	if lock, _ := project.LoadLock(e.root); !lock.Legacy() {
		t.Fatal("per-bundle blocks are legacy")
	}
	installFinance(t, e)
	if lock, _ := project.LoadLock(e.root); lock.Legacy() {
		t.Fatal("migrated project still legacy")
	}
}
