package scan

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/cychiang/setup/internal/tree"
)

type Finding struct {
	RuleID   string   `json:"rule"`
	Severity Severity `json:"-"`
	Skill    string   `json:"skill"`
	Path     string   `json:"path"`
	Line     int      `json:"line"`
	Msg      string   `json:"msg"`
	// SkillSHA256 is the hash a security-allow.yaml entry must name to suppress this finding.
	SkillSHA256 string `json:"skill_sha256,omitempty"`
}

func (f Finding) String() string {
	where := f.Skill + "/" + f.Path
	if f.Line > 0 {
		where += fmt.Sprintf(":%d", f.Line)
	}
	s := fmt.Sprintf("%s [%s] %s %s", f.Severity, f.RuleID, where, f.Msg)
	if f.SkillSHA256 != "" {
		s += " (skill sha256 " + f.SkillSHA256 + ")"
	}
	return s
}

// Allow suppresses one rule for one skill, only while the skill's content hash matches.
type Allow struct {
	Skill  string `yaml:"skill"`
	SHA256 string `yaml:"sha256"`
	Rule   string `yaml:"rule"`
	Reason string `yaml:"reason"`
}

func LoadAllow(path string) ([]Allow, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var allow []Allow
	if err := yaml.Unmarshal(data, &allow); err != nil {
		return nil, fmt.Errorf("security-allow.yaml: %w", err)
	}
	for i, a := range allow {
		if a.Skill == "" || a.SHA256 == "" || a.Rule == "" || a.Reason == "" {
			return nil, fmt.Errorf("security-allow.yaml: entry %d needs skill, sha256, rule and reason", i)
		}
	}
	return allow, nil
}

// Skill runs every built-in rule and drops findings covered by a current suppression.
func Skill(name string, files tree.Tree, allow []Allow) []Finding {
	return run(Subject{Name: name, Files: files}, allow, false)
}

// Bundle scans every skill of one bundle, each with the others as siblings, in
// name order.
func Bundle(skills map[string]tree.Tree, allow []Allow) []Finding {
	names := make([]string, 0, len(skills))
	for n := range skills {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []Finding
	for _, n := range names {
		out = append(out, run(Subject{Name: n, Files: skills[n], Siblings: skills}, allow, false)...)
	}
	return out
}

// Instructions runs the content rules on a bundle's instruction files. Findings
// name the subject "<bundle>/instructions", which no skill name can match, and
// suppressions use the same name.
func Instructions(bundle string, files tree.Tree, allow []Allow) []Finding {
	return run(Subject{Name: bundle + "/instructions", Files: files}, allow, true)
}

func run(s Subject, allow []Allow, contentOnly bool) []Finding {
	name, hash := s.Name, s.Files.Hash()
	var out []Finding
	for _, r := range Rules {
		if contentOnly && !r.Content {
			continue
		}
		for _, h := range r.Check(s) {
			if suppressed(allow, name, hash, r.ID) {
				continue
			}
			out = append(out, Finding{RuleID: r.ID, Severity: r.Severity, Skill: name, Path: h.Path, Line: h.Line, Msg: h.Msg, SkillSHA256: hash})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Line < out[j].Line
	})
	return out
}

func suppressed(allow []Allow, skill, hash, rule string) bool {
	for _, a := range allow {
		if a.Skill == skill && a.SHA256 == hash && a.Rule == rule {
			return true
		}
	}
	return false
}

// Blocking reports whether any finding is high severity.
func Blocking(fs []Finding) bool {
	for _, f := range fs {
		if f.Severity >= High {
			return true
		}
	}
	return false
}
