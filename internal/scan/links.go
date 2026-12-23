package scan

import (
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/cychiang/setup/internal/tree"
)

var (
	inlineLink  = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)>\s]+)>?(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	refLink     = regexp.MustCompile(`^\s{0,3}\[[^\]]+\]:\s*<?([^>\s]+)>?`)
	codeSpan    = regexp.MustCompile("`[^`\n]*`")
	urlScheme   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	fenceMarker = regexp.MustCompile("^\\s*(```|~~~)")
)

// skillLinks flags Markdown links and images whose relative target resolves outside
// the skill folder or to a file the skill does not contain. Once a skill is copied
// into a project, such a link points at nothing. A link into another skill of the
// same bundle is fine: bundle skills install side by side under .agents/skills.
func skillLinks(s Subject) []Hit {
	files := s.Files
	var hits []Hit
	for _, p := range files.Paths() {
		if !strings.HasSuffix(strings.ToLower(p), ".md") || !isText(files[p]) {
			continue
		}
		inFence := false
		for i, line := range strings.Split(string(files[p]), "\n") {
			if fenceMarker.MatchString(line) {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			for _, target := range linkTargets(codeSpan.ReplaceAllString(line, "")) {
				if msg := brokenLink(s, p, target); msg != "" {
					hits = append(hits, Hit{p, i + 1, msg})
				}
			}
		}
	}
	return hits
}

func linkTargets(line string) []string {
	var out []string
	for _, m := range inlineLink.FindAllStringSubmatch(line, -1) {
		out = append(out, m[1])
	}
	if m := refLink.FindStringSubmatch(line); m != nil {
		out = append(out, m[1])
	}
	return out
}

func brokenLink(s Subject, from, target string) string {
	files := s.Files
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" || strings.HasPrefix(target, "/") || urlScheme.MatchString(target) {
		return ""
	}
	// An encoded separator is not a separator to a Markdown renderer, so the link
	// names a file whose name holds a slash, which no skill can contain.
	if lower := strings.ToLower(target); strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") {
		return "link " + target + " encodes a path separator, so it points at nothing once rendered"
	}
	raw := target
	if dec, err := url.PathUnescape(target); err == nil {
		target = dec
	}
	resolved := path.Join(path.Dir(from), target)
	if self := "../" + s.Name; resolved == self || strings.HasPrefix(resolved, self+"/") {
		resolved = strings.TrimPrefix(strings.TrimPrefix(resolved, self), "/")
		if resolved == "" {
			resolved = "."
		}
	}
	target = raw
	switch {
	case strings.HasPrefix(resolved, "../") && inSibling(s, strings.TrimPrefix(resolved, "../")):
		return ""
	case resolved == ".." || strings.HasPrefix(resolved, "../"):
		return "link " + target + " leaves the skill folder, so it breaks once the skill is installed"
	case !has(files, resolved):
		return "link " + target + " points at a file the skill does not contain"
	}
	return ""
}

func has(files tree.Tree, p string) bool {
	if p == "." {
		return true
	}
	if _, ok := files[p]; ok {
		return true
	}
	for f := range files {
		if strings.HasPrefix(f, p+"/") {
			return true
		}
	}
	return false
}

// inSibling reports whether p, a path relative to the skills folder, names a file
// in another skill of the same bundle.
func inSibling(s Subject, p string) bool {
	name, rest, _ := strings.Cut(p, "/")
	files, ok := s.Siblings[name]
	return ok && has(files, path.Clean(rest))
}
