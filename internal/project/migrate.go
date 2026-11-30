package project

import (
	"sort"
	"strings"
)

// migrateV1 folds the per-file entries a version 1 lock kept for the copies
// under .claude/skills into one directory entry per skill. The planner then
// compares that directory with what is on disk: an untouched copy is replaced
// by the symlink, and a copy with an edited or extra file is a conflict.
func migrateV1(files []LockFile) []LockFile {
	type copyOf struct {
		bundle  string
		members map[string]string
	}
	copies := map[string]*copyOf{}
	var out []LockFile
	for _, f := range files {
		rest, ok := strings.CutPrefix(f.Path, ClaudeSkills+"/")
		name, rel, nested := strings.Cut(rest, "/")
		if !ok || !nested {
			out = append(out, f)
			continue
		}
		c := copies[name]
		if c == nil {
			c = &copyOf{bundle: f.Bundle, members: map[string]string{}}
			copies[name] = c
		}
		c.members[rel] = f.Digest()
	}
	names := make([]string, 0, len(copies))
	for n := range copies {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := copies[n]
		out = append(out, LockFile{Path: ClaudeSkills + "/" + n, Bundle: c.bundle, Tree: treeDigest(c.members)})
	}
	return out
}
