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

// unit is one thing the lock tracks: a whole file or a symlink.
type unit struct {
	path, bundle string
	want         PlanFile // desired state; ignored when !present
	present      bool     // desired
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

// agentsPlan is the decided state of AGENTS.md: its text, the lock entry for the
// block, and whether a hand edit inside a managed block stands in the way.
type agentsPlan struct {
	Text     string
	Lock     []LockFile
	Conflict bool
}

// planAgents decides AGENTS.md from its current text and the lock entries it has.
// It is pure. A block is clean when it holds what the lock recorded, or, for a
// block the lock does not know, what the plan wants. Replacing a clean block is
// safe; replacing an edited one is a conflict.
func planAgents(doc string, locked []LockFile, plan Plan) (agentsPlan, error) {
	d, err := parseAgents(doc)
	if err != nil {
		return agentsPlan{}, fmt.Errorf("%s: %w", AgentsFile, err)
	}
	digests := map[string]string{}
	for _, f := range locked {
		digests[f.Bundle] = f.Digest()
	}
	want := blockBody(plan.Sections)
	var ap agentsPlan
	if body, ok := d.managed(); ok {
		prev, known := digests[managedBundle]
		ap.Conflict = body != want && !(known && prev == fileDigest([]byte(body)))
	}
	sections := map[string]string{}
	for _, s := range plan.Sections {
		sections[s.Bundle] = s.Body
	}
	for bundle, body := range d.legacy() {
		prev, known := digests[bundle]
		if known {
			ap.Conflict = ap.Conflict || prev != fileDigest([]byte(body))
		} else {
			want, ok := sections[bundle]
			ap.Conflict = ap.Conflict || !ok || want != body
		}
	}
	ap.Text = d.render(want)
	if want != "" {
		ap.Lock = []LockFile{PlanFile{Data: []byte(want)}.lockEntry(AgentsFile, managedBundle)}
	}
	return ap, nil
}

// Apply reconciles the plan against disk and the previous lock. Nothing is
// written when conflicts exist and force is false.
func Apply(root string, plan Plan, old Lock, force bool) (Report, []LockFile, error) {
	claudeOld, otherFiles := splitClaudeLock(old.Files)
	agentsOld, otherFiles := splitAgentsLock(otherFiles)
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
	agentsDoc, err := readIfExists(filepath.Join(root, AgentsFile))
	if err != nil {
		return Report{}, nil, err
	}
	agents, err := planAgents(agentsDoc, agentsOld, plan)
	if err != nil {
		return Report{}, nil, err
	}
	var units []unit
	for p, f := range plan.Files {
		units = append(units, unit{path: p, bundle: f.Bundle, want: f, present: true})
	}
	oldIdx := map[string]LockFile{}
	for _, f := range old.Files {
		oldIdx[f.Path] = f
	}
	desired := map[string]bool{}
	for _, u := range units {
		desired[u.path] = true
	}
	for _, f := range old.Files {
		if !desired[f.Path] {
			units = append(units, unit{path: f.Path, bundle: f.Bundle})
		}
	}
	sort.Slice(units, func(i, j int) bool { return units[i].path < units[j].path })

	var rep Report
	var steps []step
	newLock := append([]LockFile(nil), agents.Lock...)
	for _, u := range units {
		cur, onDisk, err := observe(root, u)
		if err != nil {
			return rep, nil, err
		}
		prev, locked := oldIdx[u.path]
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
	if agents.Conflict {
		rep.Conflicts = append(rep.Conflicts, AgentsFile)
	}
	if claudeConflict {
		rep.Conflicts = append(rep.Conflicts, ClaudeFile)
	}
	if len(rep.Conflicts) > 0 && !force {
		return rep, nil, ErrConflicts
	}
	rep.Conflicts = nil

	sort.SliceStable(steps, func(i, j int) bool { return steps[i].do == remove && steps[j].do != remove })
	for _, s := range steps {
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
	full := filepath.Join(root, AgentsFile)
	switch {
	case agents.Text == agentsDoc:
	case agents.Text == "":
		if err := os.Remove(full); err != nil {
			return rep, nil, err
		}
		rep.Deleted = append(rep.Deleted, AgentsFile)
	default:
		if err := writeAtomic(full, []byte(agents.Text)); err != nil {
			return rep, nil, err
		}
		rep.Written = append(rep.Written, AgentsFile)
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
	agentsText, err := readIfExists(filepath.Join(root, AgentsFile))
	if err != nil {
		return nil, err
	}
	doc, err := parseAgents(agentsText)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", AgentsFile, err)
	}
	legacy := doc.legacy()
	var out []string
	for _, f := range lock.Files {
		label := f.Path
		var cur string
		var ok bool
		if f.Path == AgentsFile {
			var body string
			if f.Bundle == managedBundle {
				body, ok = doc.managed()
				label = f.Path + " (setup block)"
			} else {
				body, ok = legacy[f.Bundle]
				label = fmt.Sprintf("%s (block %s)", f.Path, f.Bundle)
			}
			cur = fileDigest([]byte(body))
		} else if cur, ok, err = observe(root, unit{path: f.Path, bundle: f.Bundle}); err != nil {
			return nil, err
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

// Legacy reports whether the lock records a layout an older setup wrote: a
// version 1 lock with skill copies, one AGENTS.md block per bundle, or blocks
// copied into CLAUDE.md. Running setup update migrates it.
func (l Lock) Legacy() bool {
	claude, _ := splitClaudeLock(l.Files)
	if l.FormatVersion < LockFormatVersion || len(claude.Legacy) > 0 {
		return true
	}
	for _, f := range l.Files {
		if f.Path == AgentsFile && f.Bundle != managedBundle {
			return true
		}
	}
	return false
}
