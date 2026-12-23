// Package scan checks skills for content that could steer an agent maliciously.
package scan

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/cychiang/setup/internal/catalog"
	"github.com/cychiang/setup/internal/tree"
)

type Severity int

const (
	Low Severity = iota
	Medium
	High
)

func (s Severity) String() string { return [...]string{"low", "medium", "high"}[s] }

// Hit is a rule's raw match; the scanner attaches rule and skill.
type Hit struct {
	Path string
	Line int
	Msg  string
}

// Rule inspects every file of one skill, keyed by path relative to the skill folder.
// A Content rule judges text an agent reads, whatever its role, so it also runs
// on bundle instructions, which load into AGENTS.md every session.
type Rule struct {
	ID       string
	Severity Severity
	Content  bool
	Check    func(Subject) []Hit
}

// Subject is what a rule inspects: one skill's files, keyed by path relative to
// its folder, and the other skills of its bundle, which install beside it.
type Subject struct {
	Name     string
	Files    tree.Tree
	Siblings map[string]tree.Tree
}

var Rules = []Rule{
	{ID: "hidden-unicode", Severity: High, Content: true, Check: hiddenUnicode},
	{ID: "not-text", Severity: High, Content: true, Check: notText},
	{ID: "frontmatter", Severity: High, Check: frontmatter},
	{ID: "curl-pipe-shell", Severity: High, Content: true, Check: lineRule(curlPipe, true, "downloads and pipes a script into a shell")},
	{ID: "base64-blob", Severity: High, Content: true, Check: lineRule(base64Blob, false, "long base64 blob")},
	{ID: "command-preamble", Severity: High, Content: true, Check: lineRule(preamble, false, "line starts with a !` command preamble")},
	{ID: "skill-link", Severity: Medium, Check: skillLinks},
}

var (
	curlPipe   = regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n]*\|\s*(sudo\s+)?(ba|z|da)?sh\b`)
	base64Blob = regexp.MustCompile(`[A-Za-z0-9+/]{200,}={0,2}`)
	preamble   = regexp.MustCompile("^\\s*!`")
)

func isText(b []byte) bool { return utf8.Valid(b) && !bytes.Contains(b, []byte{0}) }

// assetExt lists the binary formats a skill may ship as assets. Their bytes are
// random enough to form base64-like runs, !` lines and format characters, so
// only curl-pipe-shell reads them. Every other file is checked as text,
// whatever bytes it holds, because an agent can run any file with sh or python.
var assetExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".bmp": true, ".ico": true,
	".icns": true, ".tif": true, ".tiff": true, ".heic": true, ".avif": true, ".pdf": true,
	".otf": true, ".ttf": true, ".ttc": true, ".woff": true, ".woff2": true,
	".zip": true, ".gz": true, ".tgz": true, ".xz": true, ".bz2": true, ".7z": true,
	".mp3": true, ".wav": true, ".ogg": true, ".flac": true, ".mp4": true, ".mov": true, ".webm": true,
}

func asset(p string) bool { return assetExt[strings.ToLower(path.Ext(p))] }

// lineText returns a file's text for the line rules. A stray invalid byte or NUL
// must not hide the rest of a file, so NULs are deleted, as shells do, and
// invalid sequences become U+FFFD.
func lineText(b []byte) string {
	return strings.ToValidUTF8(strings.ReplaceAll(string(b), "\x00", ""), "\uFFFD")
}

// notText flags Markdown that is not valid UTF-8. Markdown reaches the agent as
// text, from a skill or from AGENTS.md, so it must decode as what the scan read.
func notText(s Subject) []Hit {
	var hits []Hit
	for _, p := range s.Files.Paths() {
		if strings.HasSuffix(strings.ToLower(p), ".md") && !isText(s.Files[p]) {
			hits = append(hits, Hit{p, 0, "Markdown file is not valid UTF-8 text"})
		}
	}
	return hits
}

// lineRule matches re against each line. Only rules that stay quiet on random
// bytes set onAssets; the others would block ordinary fonts, PDFs and images.
func lineRule(re *regexp.Regexp, onAssets bool, msg string) func(Subject) []Hit {
	return func(s Subject) []Hit {
		files := s.Files
		var hits []Hit
		for _, p := range files.Paths() {
			if !onAssets && asset(p) {
				continue
			}
			for i, line := range strings.Split(lineText(files[p]), "\n") {
				if re.MatchString(line) {
					hits = append(hits, Hit{p, i + 1, msg})
				}
			}
		}
		return hits
	}
}

func hiddenSuspect(r rune, offset int) bool {
	switch {
	case r == 0xFEFF:
		return offset != 0
	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF:
		return true
	case r >= 0xE0000 && r <= 0xE007F:
		return true
	case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return true
	}
	return unicode.Is(unicode.Cf, r)
}

func hiddenUnicode(s Subject) []Hit {
	files := s.Files
	var hits []Hit
	for _, p := range files.Paths() {
		if asset(p) {
			continue
		}
		line := 1
		for off, r := range lineText(files[p]) {
			if r == '\n' {
				line++
			}
			if hiddenSuspect(r, off) {
				hits = append(hits, Hit{p, line, fmt.Sprintf("hidden character U+%04X", r)})
			}
		}
	}
	return hits
}

type skillMeta struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// ParseFrontmatter extracts the YAML block between the leading --- fences.
func ParseFrontmatter(doc []byte) (skillMeta, error) {
	s := strings.ReplaceAll(string(doc), "\r\n", "\n")
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return skillMeta{}, fmt.Errorf("no YAML frontmatter")
	}
	block, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return skillMeta{}, fmt.Errorf("unterminated YAML frontmatter")
	}
	var m skillMeta
	if err := yaml.Unmarshal([]byte(block), &m); err != nil {
		return skillMeta{}, fmt.Errorf("invalid YAML frontmatter: %v", err)
	}
	return m, nil
}

func frontmatter(s Subject) []Hit {
	skill, files := s.Name, s.Files
	doc, ok := files["SKILL.md"]
	if !ok {
		return []Hit{{Path: "SKILL.md", Msg: "SKILL.md is missing"}}
	}
	hit := func(format string, a ...any) []Hit {
		return []Hit{{Path: "SKILL.md", Line: 1, Msg: fmt.Sprintf(format, a...)}}
	}
	m, err := ParseFrontmatter(doc)
	if err != nil {
		return hit("%v", err)
	}
	var hits []Hit
	if m.Name != skill {
		hits = append(hits, hit("name %q does not match folder %q", m.Name, skill)...)
	}
	if !catalog.ValidName(m.Name) {
		hits = append(hits, hit("name %q must be lowercase-hyphen and at most 64 characters", m.Name)...)
	}
	if d := strings.TrimSpace(m.Description); d == "" {
		hits = append(hits, hit("description is empty")...)
	} else if utf8.RuneCountInString(d) > 1024 {
		hits = append(hits, hit("description exceeds 1024 characters")...)
	}
	return hits
}
