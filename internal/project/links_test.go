package project_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cychiang/setup/internal/project"
	"github.com/cychiang/setup/internal/tree"
)

func install(t *testing.T, e env, opt project.Options) (project.Config, project.Result) {
	t.Helper()
	cfg := project.Config{Catalog: e.catalog, Bundles: []string{"finance"}}
	res, err := project.Install(e.root, cfg, e.st, opt)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, res
}

func lstat(t *testing.T, root, rel string) fs.FileInfo {
	t.Helper()
	fi, err := os.Lstat(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return fi
}

func TestFreshInstallHoldsRealFilesOnlyUnderAgentsAndLinksUnderClaude(t *testing.T) {
	e := standard(t)
	install(t, e, project.Options{})

	entries, err := os.ReadDir(filepath.Join(e.root, ".claude/skills"))
	if err != nil || len(entries) != 2 {
		t.Fatalf("want 2 skill links, got %v %v", entries, err)
	}
	for _, en := range entries {
		rel := ".claude/skills/" + en.Name()
		if lstat(t, e.root, rel).Mode()&fs.ModeSymlink == 0 {
			t.Errorf("%s is not a symlink", rel)
		}
		target, _ := os.Readlink(filepath.Join(e.root, rel))
		if target != "../../.agents/skills/"+en.Name() {
			t.Errorf("%s -> %s", rel, target)
		}
		if !strings.Contains(read(t, e.root, rel+"/SKILL.md"), "name: "+en.Name()) {
			t.Errorf("SKILL.md does not resolve through %s", rel)
		}
	}
	err = filepath.WalkDir(filepath.Join(e.root, ".agents"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !d.Type().IsRegular() {
			t.Errorf("%s under .agents is not a regular file", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRerunWritesNothingAndLeavesLinksAlone(t *testing.T) {
	e := standard(t)
	cfg, _ := install(t, e, project.Options{})
	before := lstat(t, e.root, ".claude/skills/money").ModTime()
	time.Sleep(20 * time.Millisecond)
	res, err := project.Install(e.root, cfg, e.st, project.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Report.Written)+len(res.Report.Deleted) != 0 {
		t.Fatalf("rerun changed %+v", res.Report)
	}
	if !lstat(t, e.root, ".claude/skills/money").ModTime().Equal(before) {
		t.Error("a correct link was recreated")
	}
	left, _ := filepath.Glob(filepath.Join(e.root, ".claude/skills/.setup-tmp-*"))
	if len(left) != 0 {
		t.Errorf("temp links left behind: %v", left)
	}
}

// downgradeToV1 rewrites a fresh install into what the previous release left: a
// real copy under .claude/skills and a version 1 lock with one entry per file.
func downgradeToV1(t *testing.T, root string) {
	t.Helper()
	lockPath := filepath.Join(root, "setup.lock")
	var lock struct {
		FormatVersion int              `json:"format_version"`
		Bundles       []map[string]any `json:"bundles"`
		Files         []map[string]any `json:"files"`
	}
	if err := json.Unmarshal([]byte(read(t, root, "setup.lock")), &lock); err != nil {
		t.Fatal(err)
	}
	lock.FormatVersion = 1
	var files []map[string]any
	for _, f := range lock.Files {
		link, _ := f["link"].(string)
		if link == "" {
			files = append(files, f)
			continue
		}
		dir := f["path"].(string)
		src := filepath.Join(root, ".agents", filepath.FromSlash(strings.TrimPrefix(dir, ".claude/")))
		if err := os.Remove(filepath.Join(root, dir)); err != nil {
			t.Fatal(err)
		}
		err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(src, p)
			dst := filepath.Join(root, dir, rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			files = append(files, map[string]any{"path": dir + "/" + filepath.ToSlash(rel), "sha256": tree.SHA(data), "bundle": f["bundle"]})
			return os.WriteFile(dst, data, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	lock.Files = files
	data, _ := json.Marshal(lock)
	if err := os.WriteFile(lockPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func v1Project(t *testing.T) (env, project.Config) {
	t.Helper()
	e := standard(t)
	cfg, _ := install(t, e, project.Options{})
	downgradeToV1(t, e.root)
	if fi := lstat(t, e.root, ".claude/skills/money"); !fi.IsDir() {
		t.Fatal("fixture should hold a real copy")
	}
	return e, cfg
}

func TestMigrationFromVersion1ReplacesCopiesWithLinks(t *testing.T) {
	e, cfg := v1Project(t)
	lock, err := project.LoadLock(e.root)
	if err != nil {
		t.Fatal(err)
	}
	if drift, _ := project.Drift(e.root, lock); len(drift) != 0 {
		t.Fatalf("check must accept an untouched version 1 layout: %v", drift)
	}
	res, err := project.Install(e.root, cfg, e.st, project.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Report.Written) != 2 {
		t.Fatalf("want 2 links written, got %v", res.Report.Written)
	}
	for _, n := range []string{"money", "workbench"} {
		if lstat(t, e.root, ".claude/skills/"+n).Mode()&fs.ModeSymlink == 0 {
			t.Errorf("%s was not replaced by a link", n)
		}
		if read(t, e.root, ".claude/skills/"+n+"/SKILL.md") == "" {
			t.Errorf("%s does not resolve", n)
		}
	}
	if !strings.Contains(read(t, e.root, "setup.lock"), `"format_version": 2`) || strings.Contains(read(t, e.root, "setup.lock"), `".claude/skills/money/SKILL.md"`) {
		t.Fatalf("lock was not migrated:\n%s", read(t, e.root, "setup.lock"))
	}
	again, err := project.Install(e.root, cfg, e.st, project.Options{})
	if err != nil || len(again.Report.Written)+len(again.Report.Deleted) != 0 {
		t.Fatalf("migration must converge: %+v %v", again.Report, err)
	}
}

func TestMigrationConflictsOnEditedOrExtraFilesUnlessForced(t *testing.T) {
	cases := map[string]func(t *testing.T, root string){
		"edited": func(t *testing.T, root string) {
			os.WriteFile(filepath.Join(root, ".claude/skills/money/SKILL.md"), []byte("hand edited"), 0o644)
		},
		"extra": func(t *testing.T, root string) {
			os.WriteFile(filepath.Join(root, ".claude/skills/money/notes.md"), []byte("mine"), 0o644)
		},
	}
	for name, tamper := range cases {
		t.Run(name, func(t *testing.T) {
			e, cfg := v1Project(t)
			tamper(t, e.root)
			lockBefore := read(t, e.root, "setup.lock")
			_, err := project.Install(e.root, cfg, e.st, project.Options{})
			if err == nil || !strings.Contains(err.Error(), "--force") {
				t.Fatalf("err = %v, want a conflict", err)
			}
			if !lstat(t, e.root, ".claude/skills/money").IsDir() || !lstat(t, e.root, ".claude/skills/workbench").IsDir() {
				t.Error("nothing may be replaced while a conflict stands")
			}
			if read(t, e.root, "setup.lock") != lockBefore {
				t.Error("the lock changed although the run was refused")
			}
			if _, err := project.Install(e.root, cfg, e.st, project.Options{Force: true}); err != nil {
				t.Fatal(err)
			}
			if lstat(t, e.root, ".claude/skills/money").Mode()&fs.ModeSymlink == 0 {
				t.Error("--force should replace the copy with the link")
			}
		})
	}
}

func TestCheckReportsAnyChangeToALink(t *testing.T) {
	outside := t.TempDir()
	cases := map[string]struct {
		change func(t *testing.T, path string)
		want   string
	}{
		"replaced by a real directory": {func(t *testing.T, p string) {
			os.Remove(p)
			os.Mkdir(p, 0o755)
			os.WriteFile(filepath.Join(p, "SKILL.md"), []byte("x"), 0o644)
		}, "modified"},
		"replaced by a file": {func(t *testing.T, p string) {
			os.Remove(p)
			os.WriteFile(p, []byte("../../.agents/skills/money"), 0o644)
		}, "modified"},
		"pointing elsewhere": {func(t *testing.T, p string) {
			os.Remove(p)
			os.Symlink(outside, p)
		}, "modified"},
		"missing": {func(t *testing.T, p string) { os.Remove(p) }, "missing"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := standard(t)
			install(t, e, project.Options{})
			lock, _ := project.LoadLock(e.root)
			tc.change(t, filepath.Join(e.root, ".claude/skills/money"))
			drift, err := project.Drift(e.root, lock)
			want := ".claude/skills/money: " + tc.want
			if err != nil || len(drift) != 1 || drift[0] != want {
				t.Fatalf("drift = %v err = %v, want [%s]", drift, err, want)
			}
		})
	}
}

func TestRemovingABundleDeletesLinkAndCopyButNeverFollowsALink(t *testing.T) {
	e := standard(t)
	_, _ = install(t, e, project.Options{})
	slim := project.Config{Catalog: e.catalog}
	res, err := project.Install(e.root, slim, e.st, project.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(e.root, ".claude/skills/money")); !os.IsNotExist(err) {
		t.Error("the link must be removed")
	}
	if _, err := os.Lstat(filepath.Join(e.root, ".agents/skills/money")); !os.IsNotExist(err) {
		t.Error("the real copy must be removed")
	}
	if len(res.Report.Deleted) != 2 {
		t.Errorf("deleted = %v", res.Report.Deleted)
	}

	t.Run("a link retargeted outside the project", func(t *testing.T) {
		e := standard(t)
		cfg, _ := install(t, e, project.Options{})
		outside := t.TempDir()
		keep := filepath.Join(outside, "keep.md")
		os.WriteFile(keep, []byte("mine"), 0o644)
		link := filepath.Join(e.root, ".claude/skills/money")
		os.Remove(link)
		os.Symlink(outside, link)
		cfg.Bundles = nil
		if _, err := project.Install(e.root, cfg, e.st, project.Options{}); err == nil {
			t.Fatal("a retargeted link is a conflict without --force")
		}
		if _, err := project.Install(e.root, cfg, e.st, project.Options{Force: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(link); !os.IsNotExist(err) {
			t.Error("the link should be gone")
		}
		if data, err := os.ReadFile(keep); err != nil || string(data) != "mine" {
			t.Fatalf("a file behind the link was touched: %q %v", data, err)
		}
	})
}

func TestForeignSymlinkInTargetPathIsRefused(t *testing.T) {
	for _, linkAt := range []string{".agents", ".claude", ".agents/skills", ".claude/skills", ".agents/skills/money"} {
		t.Run(linkAt, func(t *testing.T) {
			e := standard(t)
			outside := t.TempDir()
			if parent := filepath.Dir(filepath.Join(e.root, linkAt)); parent != e.root {
				os.MkdirAll(parent, 0o755)
			}
			if err := os.Symlink(outside, filepath.Join(e.root, linkAt)); err != nil {
				t.Skip("symlinks unavailable:", err)
			}
			cfg := project.Config{Catalog: e.catalog, Bundles: []string{"finance"}}
			_, err := project.Install(e.root, cfg, e.st, project.Options{Force: true})
			if err == nil || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("err = %v, want a refusal naming the symlink", err)
			}
			if entries, _ := os.ReadDir(outside); len(entries) != 0 {
				t.Fatalf("wrote through the link into %v", entries)
			}
			if _, err := os.Lstat(filepath.Join(e.root, "setup.lock")); err == nil {
				t.Error("setup.lock was written although the run was refused")
			}
		})
	}
}
