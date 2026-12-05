package cli_test

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/semver"
)

const longDesc = "Collect data with recorded provenance, profile it, find statistically sound insights and check them before they are reported."

func wideCatalog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	publishArchive(t, dir, "data-analysis", catalog.Type, semver.Version{Minor: 1}, longDesc, "data-collection")
	publishArchive(t, dir, "base", catalog.Base, semver.Version{Minor: 1}, "Base.", "workbench")
	return dir
}

func listAt(t *testing.T, columns string) (string, []string) {
	t.Helper()
	t.Setenv("COLUMNS", columns)
	out := mustRun(t, t.TempDir(), "list", "--catalog", wideCatalog(t))
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	w, _ := strconv.Atoi(columns)
	for _, l := range lines {
		if n := utf8.RuneCountInString(l); n > w {
			t.Errorf("line is %d columns, want <= %d: %q", n, w, l)
		}
	}
	if got := strings.Join(strings.Fields(out), " "); !strings.Contains(got, longDesc) {
		t.Errorf("output lost words of the description:\n%s", out)
	}
	return out, lines
}

func TestListWrapsTheDescriptionColumnToTheTerminalWidth(t *testing.T) {
	out, lines := listAt(t, "100")
	descCol := strings.Index(lines[0], "DESCRIPTION")
	if descCol < 0 || len(lines) <= 3 {
		t.Fatalf("want a DESCRIPTION column that wraps onto extra lines:\n%s", out)
	}
	for _, l := range lines[1:] {
		if strings.HasPrefix(l, " ") && len(l)-len(strings.TrimLeft(l, " ")) != descCol {
			t.Errorf("continuation line not aligned under DESCRIPTION (col %d): %q", descCol, l)
		}
	}
}

func TestListStacksLongColumnsWhenTheTerminalIsNarrow(t *testing.T) {
	out, lines := listAt(t, "60")
	if strings.Contains(lines[0], "DESCRIPTION") || !strings.HasPrefix(lines[0], "NAME") {
		t.Fatalf("narrow header should hold only the short columns:\n%s", out)
	}
	if !strings.Contains(out, "\n    Skills: data-collection\n") {
		t.Errorf("skills should sit on an indented, labelled line:\n%s", out)
	}
}

func TestListKeepsOneLinePerBundleWhenPiped(t *testing.T) {
	out := mustRun(t, t.TempDir(), "list", "--catalog", wideCatalog(t))
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header plus one line per bundle, got %d lines:\n%s", len(lines), out)
	}
	if !strings.Contains(out, longDesc) {
		t.Errorf("piped output should carry the full description:\n%s", out)
	}
}
