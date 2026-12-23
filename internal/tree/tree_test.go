package tree

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadDirSkipsLocalJunk(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"SKILL.md", "scripts/run.py", "scripts/__pycache__/run.cpython-313.pyc", ".DS_Store", "scripts/.DS_Store", ".git/HEAD"} {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"SKILL.md", "scripts/run.py"}; !reflect.DeepEqual(got.Paths(), want) {
		t.Errorf("paths = %v, want %v", got.Paths(), want)
	}
}
