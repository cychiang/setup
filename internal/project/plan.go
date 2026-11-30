package project

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/cychiang/setup/internal/archive"
	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/tree"
)

// AgentsSkills holds the only real copy of every skill. Codex and Cursor read it
// directly. ClaudeSkills holds one relative symlink per skill that points into it,
// because Claude Code does not read .agents/skills.
const (
	AgentsSkills = ".agents/skills"
	ClaudeSkills = ".claude/skills"
)

var SkillRoots = []string{ClaudeSkills, AgentsSkills}

// skillLink is the symlink target for ClaudeSkills/<skill>, relative to its directory.
func skillLink(skill string) string { return "../../" + AgentsSkills + "/" + skill }

// PlanFile is the desired state of one path: a file with Data, or a symlink
// to Link when Link is set.
type PlanFile struct {
	Data   []byte
	Link   string
	Bundle string
}

func (f PlanFile) lockEntry(path, bundle string) LockFile {
	if f.Link != "" {
		return LockFile{Path: path, Link: f.Link, Bundle: bundle}
	}
	return LockFile{Path: path, SHA256: tree.SHA(f.Data), Bundle: bundle}
}

// Section is one bundle's instructions.
type Section struct {
	Bundle string
	Body   string
}

// Plan is the desired tree: files and symlinks by path, and each bundle's
// instructions in layer order. The sections together make the one managed block of AGENTS.md.
type Plan struct {
	Files    map[string]PlanFile
	Sections []Section
}

// MakePlan merges bundles by the fixed merge rules. It is pure.
func MakePlan(contents []archive.Content, disable []string) (Plan, error) {
	cs := append([]archive.Content(nil), contents...)
	sort.Slice(cs, func(i, j int) bool {
		a, b := cs[i].Manifest, cs[j].Manifest
		if a.Layer != b.Layer {
			return a.Layer < b.Layer
		}
		return a.Name < b.Name
	})
	hasBase := false
	byName := map[string]archive.Content{}
	for _, c := range cs {
		n := c.Manifest.Name
		if _, dup := byName[n]; dup {
			return Plan{}, fmt.Errorf("bundle %s selected twice", n)
		}
		byName[n] = c
		hasBase = hasBase || c.Manifest.Layer == catalog.Base
	}
	if !hasBase {
		return Plan{}, fmt.Errorf("the base bundle must always be included")
	}

	off := map[string]bool{}
	for _, d := range disable {
		parts := strings.SplitN(d, "/", 3)
		c, ok := byName[parts[0]]
		if len(parts) != 3 || !ok {
			return Plan{}, fmt.Errorf("unknown disable entry %q", d)
		}
		switch parts[1] {
		case "skills":
			_, ok = c.Skills[parts[2]]
		case "instructions":
			_, ok = c.Instructions[parts[2]]
		default:
			ok = false
		}
		if !ok {
			return Plan{}, fmt.Errorf("unknown disable entry %q", d)
		}
		off[d] = true
	}

	p := Plan{Files: map[string]PlanFile{}}
	owner := map[string]string{}
	for _, c := range cs {
		name := c.Manifest.Name
		for skill, files := range c.Skills {
			if prev, ok := owner[skill]; ok {
				return Plan{}, fmt.Errorf("skill %q is provided by both bundle %s and bundle %s", skill, prev, name)
			}
			owner[skill] = name
			if off[name+"/skills/"+skill] {
				continue
			}
			for rel, data := range files {
				p.Files[path.Join(AgentsSkills, skill, rel)] = PlanFile{Data: data, Bundle: name}
			}
			p.Files[path.Join(ClaudeSkills, skill)] = PlanFile{Link: skillLink(skill), Bundle: name}
		}
		var parts []string
		for _, f := range c.Instructions.Paths() {
			if !off[name+"/instructions/"+f] {
				parts = append(parts, strings.TrimSpace(string(c.Instructions[f])))
			}
		}
		if len(parts) > 0 {
			p.Sections = append(p.Sections, Section{Bundle: name, Body: strings.Join(parts, "\n\n")})
		}
	}
	return p, nil
}
