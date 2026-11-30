package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Report says what an apply changed. A re-run with nothing to do leaves every list empty.
type Report struct {
	Written   []string
	Deleted   []string
	Conflicts []string
}

var ErrConflicts = errors.New("hand-edited files would be overwritten; rerun with --force to replace them")

// unit is one thing the lock tracks: a whole file, a symlink, or one managed block of AGENTS.md.
type unit struct {
	path, bundle string
	want         PlanFile // desired state; ignored when !present
	present      bool     // desired
}

func unitKey(path, bundle string) string {
	if isBlockFile(path) {
		return path + "#" + bundle
	}
	return path
}

type action int

const (
	keep action = iota
	write
	remove
)

type step struct {
	unit
	do action
}

// Apply reconciles the plan against disk and the previous lock. Nothing is
// written when conflicts exist and force is false.
func Apply(root string, plan Plan, old Lock, force bool) (Report, []LockFile, error) {
	claudeOld, otherFiles := splitClaudeLock(old.Files)
	old.Files = otherFiles
	claudeDoc, err := readIfExists(filepath.Join(root, ClaudeFile))
	if err != nil {
		return Report{}, nil, err
	}
	claudeRest, claudeConflict, err := stripLegacy(claudeDoc, claudeOld.Legacy)
	if err != nil {
		return Report{}, nil, fmt.Errorf("%s: %w", ClaudeFile, err)
	}
	claude := desiredClaude(claudeRest, claudeOld.Owned)
	var units []unit
	for p, f := range plan.Files {
		units = append(units, unit{path: p, bundle: f.Bundle, want: f, present: true})
	}
	for _, b := range plan.Blocks {
		units = append(units, unit{path: AgentsFile, bundle: b.Bundle, want: PlanFile{Data: []byte(b.Body)}, present: true})
	}
	oldIdx := map[string]LockFile{}
	for _, f := range old.Files {
		oldIdx[unitKey(f.Path, f.Bundle)] = f
	}
	desired := map[string]bool{}
	for _, u := range units {
		desired[unitKey(u.path, u.bundle)] = true
	}
	for _, f := range old.Files {
		if !desired[unitKey(f.Path, f.Bundle)] {
			units = append(units, unit{path: f.Path, bundle: f.Bundle})
		}
	}
	sort.Slice(units, func(i, j int) bool {
		return unitKey(units[i].path, units[i].bundle) < unitKey(units[j].path, units[j].bundle)
	})

	var rep Report
	var steps []step
	var newLock []LockFile
	for _, u := range units {
		cur, onDisk, err := observe(root, u)
		if err != nil {
			return rep, nil, err
		}
		prev, locked := oldIdx[unitKey(u.path, u.bundle)]
		clean := locked && onDisk && prev.Digest() == cur
		if u.present {
			newLock = append(newLock, u.want.lockEntry(u.path, u.bundle))
			switch {
			case !onDisk:
				steps = append(steps, step{u, write})
			case cur == u.want.Digest():
			case clean:
				steps = append(steps, step{u, write})
			default:
				rep.Conflicts = append(rep.Conflicts, u.path)
				steps = append(steps, step{u, write})
			}
			continue
		}
		switch {
		case !onDisk:
		case clean:
			steps = append(steps, step{u, remove})
		default:
			rep.Conflicts = append(rep.Conflicts, u.path)
			steps = append(steps, step{u, remove})
		}
	}
	if claudeConflict {
		rep.Conflicts = append(rep.Conflicts, ClaudeFile)
	}
	if len(rep.Conflicts) > 0 && !force {
		return rep, nil, ErrConflicts
	}
	rep.Conflicts = nil

	type blockEdit struct {
		set    []Block
		remove map[string]bool
	}
	edits := map[string]*blockEdit{}
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].do == remove && steps[j].do != remove })
	for _, s := range steps {
		if isBlockFile(s.path) {
			e := edits[s.path]
			if e == nil {
				e = &blockEdit{remove: map[string]bool{}}
				edits[s.path] = e
			}
			if s.do == write {
				e.set = append(e.set, Block{Bundle: s.bundle, Body: string(s.want.Data)})
			} else {
				e.remove[s.bundle] = true
			}
			continue
		}
		if s.do == write {
			if err := place(root, s.path, s.want); err != nil {
				return rep, nil, err
			}
			rep.Written = append(rep.Written, s.path)
		} else {
			if err := discard(root, s.path); err != nil {
				return rep, nil, err
			}
			rep.Deleted = append(rep.Deleted, s.path)
		}
	}
	order := make([]string, len(plan.Blocks))
	for i, b := range plan.Blocks {
		order[i] = b.Bundle
	}
	for _, f := range BlockFiles {
		e := edits[f]
		if e == nil {
			continue
		}
		full := filepath.Join(root, f)
		data, err := readIfExists(full)
		if err != nil {
			return rep, nil, err
		}
		out, err := editBlocks(data, e.set, e.remove, order)
		if err != nil {
			return rep, nil, fmt.Errorf("%s: %w", f, err)
		}
		switch {
		case out == data:
		case out == "":
			if err := os.Remove(full); err != nil {
				return rep, nil, err
			}
			rep.Deleted = append(rep.Deleted, f)
		default:
			if err := writeAtomic(full, []byte(out)); err != nil {
				return rep, nil, err
			}
			rep.Written = append(rep.Written, f)
		}
	}
	if claude.Text != claudeDoc {
		if err := writeAtomic(filepath.Join(root, ClaudeFile), []byte(claude.Text)); err != nil {
			return rep, nil, err
		}
		rep.Written = append(rep.Written, ClaudeFile)
	}
	if claude.Owned {
		newLock = append(newLock, PlanFile{Data: []byte(claude.Text)}.lockEntry(ClaudeFile, "base"))
	}
	sort.Strings(rep.Written)
	sort.Strings(rep.Deleted)
	sort.Slice(newLock, func(i, j int) bool {
		a, b := newLock[i], newLock[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Bundle < b.Bundle
	})
	return rep, newLock, nil
}

func readIfExists(p string) (string, error) {
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

// place makes path hold the wanted state. It is the one writer: both kinds of
// entry take the same temp-then-rename route, so a crash leaves the old state or the new.
func place(root, rel string, want PlanFile) error {
	full := filepath.Join(root, filepath.FromSlash(rel))
	if want.Link != "" {
		return linkAtomic(full, want.Link)
	}
	return writeAtomic(full, want.Data)
}

// discard removes a path. It never follows a link: a link is unlinked, not its
// target. Only a real directory, which a version 1 lock tracked as a copied
// skill, is removed with its contents.
func discard(root, rel string) error {
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := removePath(full); err != nil {
		return err
	}
	pruneEmpty(root, filepath.Dir(full))
	return nil
}

func pruneEmpty(root, dir string) {
	for dir != root && len(dir) > len(root) {
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

// Drift lists generated content that no longer matches the lock.
func Drift(root string, lock Lock) ([]string, error) {
	var out []string
	for _, f := range lock.Files {
		cur, ok, err := observe(root, unit{path: f.Path, bundle: f.Bundle})
		if err != nil {
			return nil, err
		}
		label := f.Path
		if isBlockFile(f.Path) {
			label = fmt.Sprintf("%s (block %s)", f.Path, f.Bundle)
		}
		switch {
		case !ok:
			out = append(out, label+": missing")
		case cur != f.Digest():
			out = append(out, label+": modified")
		}
	}
	return out, nil
}
