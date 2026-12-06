// Package build assembles bundles from a catalog, gates them through the scanner, and releases archives.
package build

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/cychiang/setup/internal/archive"
	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/fetch"
	"github.com/cychiang/setup/internal/scan"
	"github.com/cychiang/setup/internal/tree"
)

type Builder struct {
	Catalog *catalog.Catalog
	Fetcher fetch.Fetcher
}

// Resolve loads every skill and instruction of a bundle, fetching pinned remote skills.
func (b *Builder) Resolve(bundle catalog.Bundle) (archive.Content, error) {
	skills := map[string]tree.Tree{}
	sources := map[string]archive.Source{}
	for _, ref := range bundle.Skills {
		var dir string
		var attribution tree.Tree
		switch ref := ref.(type) {
		case catalog.Local:
			dir = filepath.Join(b.Catalog.BundleDir(bundle.Name), "skills", ref.Name)
		case catalog.Remote:
			if _, ok := b.Catalog.Sources[ref.Source]; !ok {
				return archive.Content{}, fmt.Errorf("bundle %s: source %q is not registered in sources.yaml", bundle.Name, ref.Source)
			}
			commit, ok := b.Catalog.Pins[ref.Source]
			if !ok {
				return archive.Content{}, fmt.Errorf("bundle %s: source %q has no pin; run `setup source sync %s`", bundle.Name, ref.Source, ref.Source)
			}
			root, err := b.Fetcher.Materialize(ref.Source, commit)
			if err != nil {
				return archive.Content{}, err
			}
			if !tree.ValidPath(ref.Path) {
				return archive.Content{}, fmt.Errorf("bundle %s: unsafe source path %q", bundle.Name, ref.Path)
			}
			dir = filepath.Join(root, filepath.FromSlash(ref.Path))
			attribution = findAttribution(root)
			sources[ref.SkillName()] = archive.Source{Name: ref.Source, URL: b.Catalog.Sources[ref.Source], Commit: commit}
		}
		files, err := tree.ReadDir(dir)
		if err != nil {
			return archive.Content{}, fmt.Errorf("bundle %s: skill %s: %w", bundle.Name, ref.SkillName(), err)
		}
		if len(files) == 0 {
			return archive.Content{}, fmt.Errorf("bundle %s: skill %s: no files in %s", bundle.Name, ref.SkillName(), dir)
		}
		for name, data := range attribution {
			if _, ok := files[name]; !ok {
				files[name] = data
			}
		}
		skills[ref.SkillName()] = files
	}
	instr, err := readInstructions(filepath.Join(b.Catalog.BundleDir(bundle.Name), "instructions"))
	if err != nil {
		return archive.Content{}, err
	}
	return archive.Assemble(bundle, skills, sources, instr), nil
}

// findAttribution returns the source repo's top-level license and NOTICE, keyed by
// the file name each gets in the skill, so Apache-style attribution (license
// section 4) travels with every copied skill.
func findAttribution(root string) tree.Tree {
	out := tree.Tree{}
	for dst, names := range map[string][]string{
		"LICENSE.upstream": {"LICENSE", "LICENSE.md", "LICENSE.txt", "LICENCE"},
		"NOTICE.upstream":  {"NOTICE", "NOTICE.md", "NOTICE.txt"},
	} {
		for _, n := range names {
			if data, err := os.ReadFile(filepath.Join(root, n)); err == nil {
				out[dst] = data
				break
			}
		}
	}
	return out
}

func readInstructions(dir string) (tree.Tree, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return tree.Tree{}, nil
	}
	if err != nil {
		return nil, err
	}
	t := tree.Tree{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		t[e.Name()] = data
	}
	return t, nil
}

type Report struct {
	Findings []scan.Finding
	Warnings []string
	// MissingScanners names optional external scanners that were not on PATH.
	MissingScanners []string
}

func (r Report) Blocking() bool { return scan.Blocking(r.Findings) }

// CheckNames enforces catalog-wide skill-name uniqueness.
func (b *Builder) CheckNames() error {
	owner := map[string]string{}
	for _, bd := range b.Catalog.Bundles {
		for _, s := range bd.Skills {
			if prev, ok := owner[s.SkillName()]; ok {
				return fmt.Errorf("skill %q is in both bundle %s and bundle %s", s.SkillName(), prev, bd.Name)
			}
			owner[s.SkillName()] = bd.Name
		}
	}
	return nil
}

// ExternalPolicy decides what an external scanner finding does to a Report.
type ExternalPolicy int

const (
	// Blocking folds external findings into Findings, so a high severity one refuses the build.
	Blocking ExternalPolicy = iota
	// Advisory turns external findings into warnings.
	Advisory
)

// Check validates names and pins, then scans the named bundles (all when empty).
func (b *Builder) Check(names []string) (Report, error) {
	rep, _, err := b.Gate(names, Blocking)
	return rep, err
}

// Gate runs the security gate over the named bundles (all when empty) and returns
// them resolved, so a caller that builds from them scans exactly what it uses.
func (b *Builder) Gate(names []string, policy ExternalPolicy) (Report, []archive.Content, error) {
	var rep Report
	if err := b.CheckNames(); err != nil {
		return rep, nil, err
	}
	allow, err := scan.LoadAllow(filepath.Join(b.Catalog.Dir, "security-allow.yaml"))
	if err != nil {
		return rep, nil, err
	}
	targets := b.Catalog.Bundles
	if len(names) > 0 {
		targets = nil
		for _, n := range names {
			bd, ok := b.Catalog.Bundle(n)
			if !ok {
				return rep, nil, fmt.Errorf("unknown bundle %q", n)
			}
			targets = append(targets, bd)
		}
	}
	stage, err := os.MkdirTemp("", "setup-scan-")
	if err != nil {
		return rep, nil, err
	}
	defer os.RemoveAll(stage)
	var resolved []archive.Content
	for _, bd := range targets {
		c, err := b.Resolve(bd)
		if err != nil {
			return rep, nil, err
		}
		resolved = append(resolved, c)
		for _, name := range sortedKeys(c.Skills) {
			rep.Findings = append(rep.Findings, scan.Skill(name, c.Skills[name], allow)...)
			if err := stageSkill(stage, name, c.Skills[name]); err != nil {
				return rep, nil, err
			}
		}
		for _, s := range bd.Suggests {
			if _, ok := b.Catalog.Bundle(s); !ok {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("bundle %s suggests unknown bundle %q", bd.Name, s))
			}
		}
	}
	sizes, err := b.instructionSizeFindings()
	if err != nil {
		return rep, nil, err
	}
	rep.Findings = append(rep.Findings, sizes...)
	ext, missing, err := scan.RunExternal(stage)
	if err != nil {
		return rep, nil, err
	}
	switch policy {
	case Advisory:
		for _, f := range ext {
			rep.Warnings = append(rep.Warnings, fmt.Sprint("external scanner: ", f))
		}
	default:
		rep.Findings = append(rep.Findings, ext...)
	}
	rep.MissingScanners = missing
	for _, m := range missing {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("external scanner %s not found on PATH", m))
	}
	return rep, resolved, nil
}

// Instruction budgets. AGENTS.md loads into every session and Claude Code targets
// under 200 lines for it, so the bundles together must leave room for the project's own rules.
const (
	MaxBundleInstructionLines  = 15
	MaxCatalogInstructionLines = 60
)

// RuleInstructionsSize names the findings about instruction length. They are medium,
// so they are shown and never block.
const RuleInstructionsSize = "instructions-size"

// instructionLines counts the lines a bundle adds to AGENTS.md: each file
// trimmed, with a blank line between files.
func instructionLines(in tree.Tree) int {
	n := 0
	for _, p := range in.Paths() {
		text := strings.TrimSpace(string(in[p]))
		if text == "" {
			continue
		}
		if n > 0 {
			n++
		}
		n += strings.Count(text, "\n") + 1
	}
	return n
}

func (b *Builder) instructionSizeFindings() ([]scan.Finding, error) {
	var out []scan.Finding
	total := 0
	for _, bd := range b.Catalog.Bundles {
		in, err := readInstructions(filepath.Join(b.Catalog.BundleDir(bd.Name), "instructions"))
		if err != nil {
			return nil, err
		}
		n := instructionLines(in)
		total += n
		if n > MaxBundleInstructionLines {
			out = append(out, scan.Finding{RuleID: RuleInstructionsSize, Severity: scan.Medium, Skill: bd.Name, Path: "instructions",
				Msg: fmt.Sprintf("%d lines, over the %d line limit for one bundle; AGENTS.md loads every session, so move procedures into a skill", n, MaxBundleInstructionLines)})
		}
	}
	if total > MaxCatalogInstructionLines {
		out = append(out, scan.Finding{RuleID: RuleInstructionsSize, Severity: scan.Medium, Skill: "catalog", Path: "instructions",
			Msg: fmt.Sprintf("all bundles together add %d lines, over %d; that leaves too little room for the project's own rules under Claude Code's 200-line target", total, MaxCatalogInstructionLines)})
	}
	return out, nil
}

func stageSkill(stage, name string, files tree.Tree) error {
	for p, data := range files {
		dst := filepath.Join(stage, name, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type ReleaseOptions struct {
	OutDir               string
	AllowMissingScanners bool
	Mtime                time.Time
}

type Released struct {
	Archive string
	SHA256  string
	SumFile string
}

// Release gates the bundle through Check and writes <bundle>-<version>.tar.gz and .sha256.
func (b *Builder) Release(name string, opt ReleaseOptions) (Released, Report, error) {
	bd, ok := b.Catalog.Bundle(name)
	if !ok {
		return Released{}, Report{}, fmt.Errorf("unknown bundle %q", name)
	}
	rep, err := b.Check([]string{name})
	if err != nil {
		return Released{}, rep, err
	}
	if rep.Blocking() {
		return Released{}, rep, fmt.Errorf("release blocked by %d high-severity finding(s)", countHigh(rep.Findings))
	}
	if len(rep.MissingScanners) > 0 && !opt.AllowMissingScanners {
		return Released{}, rep, fmt.Errorf("external scanner(s) missing: %s (install them or pass --allow-missing-scanners)", strings.Join(rep.MissingScanners, ", "))
	}
	c, err := b.Resolve(bd)
	if err != nil {
		return Released{}, rep, err
	}
	var buf bytes.Buffer
	if err := archive.Write(&buf, c, opt.Mtime); err != nil {
		return Released{}, rep, err
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return Released{}, rep, err
	}
	file := archive.FileName(bd.Name, bd.Version)
	out := Released{Archive: filepath.Join(opt.OutDir, file), SHA256: tree.SHA(buf.Bytes())}
	out.SumFile = out.Archive + ".sha256"
	// A version names one set of bytes. Refuse to put different bytes under a name that is taken.
	switch existing, err := os.ReadFile(out.Archive); {
	case err == nil && tree.SHA(existing) != out.SHA256:
		return Released{}, rep, fmt.Errorf("%s already exists with different content; bump the version of bundle %s in bundle.yaml instead of overwriting a release", out.Archive, bd.Name)
	case err == nil:
	case os.IsNotExist(err):
		if err := os.WriteFile(out.Archive, buf.Bytes(), 0o644); err != nil {
			return Released{}, rep, err
		}
	default:
		return Released{}, rep, err
	}
	if err := os.WriteFile(out.SumFile, []byte(out.SHA256+"  "+file+"\n"), 0o644); err != nil {
		return Released{}, rep, err
	}
	return out, rep, nil
}

func countHigh(fs []scan.Finding) int {
	n := 0
	for _, f := range fs {
		if f.Severity >= scan.High {
			n++
		}
	}
	return n
}

// Tag is the release tag of a bundle version.
func Tag(bd catalog.Bundle) string { return fmt.Sprintf("%s/v%s", bd.Name, bd.Version) }

// Forge is the place releases are published to.
type Forge interface {
	// PublishedSHA256 returns the checksum recorded in the release asset
	// <asset>.sha256 of release tag, and whether that release exists.
	PublishedSHA256(tag, asset string) (sha string, found bool, err error)
	CreateRelease(tag, notes string, files ...string) error
}

// GitHub publishes through the gh CLI.
type GitHub struct{}

func (GitHub) PublishedSHA256(tag, asset string) (string, bool, error) {
	out, err := exec.Command("gh", "release", "download", tag, "--pattern", asset+".sha256", "--output", "-").Output()
	if err != nil {
		var stderr string
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		switch {
		case strings.Contains(stderr, "release not found"):
			return "", false, nil
		case strings.Contains(stderr, "no assets match"):
			return "", true, nil
		}
		return "", false, fmt.Errorf("gh release download %s: %w: %s", tag, err, strings.TrimSpace(stderr))
	}
	return parseSHA256(out), true, nil
}

// parseSHA256 returns the hex checksum that starts a .sha256 file, or "" when
// the content does not start with one.
func parseSHA256(b []byte) string {
	f := strings.Fields(string(b))
	if len(f) == 0 || len(f[0]) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(f[0]); err != nil {
		return ""
	}
	return f[0]
}

func (GitHub) CreateRelease(tag, notes string, files ...string) error {
	args := append([]string{"release", "create", tag}, files...)
	args = append(args, "--title", tag, "--notes", notes, "--latest=false")
	if out, err := exec.Command("gh", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("gh release create %s: %w: %s", tag, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Publish creates the release <bundle>/v<version> and reports whether it did.
// A release that already holds the same archive checksum is left alone, so
// publishing is safe to repeat. One with different content is an error: the
// version must be bumped instead.
func Publish(f Forge, bd catalog.Bundle, r Released) (bool, error) {
	tag := Tag(bd)
	sha, found, err := f.PublishedSHA256(tag, filepath.Base(r.Archive))
	if err != nil {
		return false, err
	}
	if found {
		switch sha {
		case r.SHA256:
			return false, nil
		case "":
			return false, fmt.Errorf("release %s exists without a readable %s.sha256 asset; fix or delete that release", tag, filepath.Base(r.Archive))
		}
		return false, fmt.Errorf("release %s already exists with different content; bump the version of bundle %s in bundle.yaml", tag, bd.Name)
	}
	return true, f.CreateRelease(tag, bd.Description, r.Archive, r.SumFile)
}
