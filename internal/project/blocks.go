package project

import (
	"fmt"
	"strings"

	"github.com/cychiang/setup/internal/catalog"
)

// The marker format is a versioned contract. Setup owns one block in AGENTS.md.
// Earlier versions wrote one block per bundle, marked with the bundle name; those
// are still read so a project can migrate.
const (
	beginMarker  = "<!-- setup:begin -->"
	endMarker    = "<!-- setup:end -->"
	legacyBegin  = "<!-- setup:begin "
	legacySuffix = " -->"

	// managedBundle is the lock's bundle field for the one block. The block
	// belongs to the tool, not to a bundle, so no bundle name fits.
	managedBundle = catalog.ReservedBundle

	managedNote = "<!-- Managed by setup from setup.yaml. Edit outside this block; changes inside are overwritten. -->"

	// agentsTemplate is written above the block when AGENTS.md does not exist.
	// The user owns it from then on; setup never tracks or rewrites it.
	agentsTemplate = "# Project\n\n" +
		"## Overview\n\n<!-- What this project is and who uses it. -->\n\n" +
		"## Commands\n\n<!-- Exact build, test and lint commands. -->\n\n" +
		"## Conventions\n\n<!-- Rules an agent cannot infer from the code. -->\n\n"
)

func legacyEnd(bundle string) string { return "<!-- setup:end " + bundle + legacySuffix }

func renderBlock(body string) string { return beginMarker + "\n" + body + "\n" + endMarker + "\n" }

// blockBody is the text between the markers: the managed note, then each section.
func blockBody(sections []Section) string {
	if len(sections) == 0 {
		return ""
	}
	parts := []string{managedNote}
	for _, s := range sections {
		parts = append(parts, s.Body)
	}
	return strings.Join(parts, "\n\n")
}

type segKind int

const (
	textSeg segKind = iota
	managedSeg
	legacySeg
)

// seg is plain text, or one managed block including its marker lines.
type seg struct {
	kind   segKind
	bundle string // legacySeg only
	text   string
}

func (s seg) body() string {
	lines := strings.Split(strings.TrimSuffix(s.text, "\n"), "\n")
	return strings.Join(lines[1:len(lines)-1], "\n")
}

// agentsDoc is the current AGENTS.md read as alternating user text and managed blocks.
type agentsDoc struct{ segs []seg }

func parseAgents(doc string) (agentsDoc, error) {
	var segs []seg
	var text strings.Builder
	var cur *seg
	end := ""
	flush := func() {
		if text.Len() > 0 {
			segs = append(segs, seg{text: text.String()})
			text.Reset()
		}
	}
	for _, line := range strings.SplitAfter(doc, "\n") {
		trim := strings.TrimSpace(line)
		switch {
		case cur != nil:
			cur.text += line
			if trim == end {
				segs = append(segs, *cur)
				cur = nil
			}
		case trim == beginMarker:
			flush()
			cur, end = &seg{kind: managedSeg, text: line}, endMarker
		case strings.HasPrefix(trim, legacyBegin) && strings.HasSuffix(trim, legacySuffix):
			flush()
			name := strings.TrimSuffix(strings.TrimPrefix(trim, legacyBegin), legacySuffix)
			cur, end = &seg{kind: legacySeg, bundle: name, text: line}, legacyEnd(name)
		default:
			text.WriteString(line)
		}
	}
	if cur != nil {
		return agentsDoc{}, fmt.Errorf("unterminated managed block")
	}
	flush()
	return agentsDoc{segs}, nil
}

// managed is the body of the first managed block.
func (d agentsDoc) managed() (string, bool) {
	for _, s := range d.segs {
		if s.kind == managedSeg {
			return s.body(), true
		}
	}
	return "", false
}

// legacy maps each per-bundle block to its body.
func (d agentsDoc) legacy() map[string]string {
	m := map[string]string{}
	for _, s := range d.segs {
		if s.kind == legacySeg {
			m[s.bundle] = s.body()
		}
	}
	return m
}

// render is the desired AGENTS.md as a pure function of the current one and the
// block body setup wants. Text outside the markers is never touched. The block
// takes the place of the first block, old or new, and every other block goes.
// With no block the body is appended, or follows the template when the file is empty.
// An empty body removes every block.
func (d agentsDoc) render(body string) string {
	if len(d.segs) == 0 || (len(d.segs) == 1 && strings.TrimSpace(d.segs[0].text) == "") {
		if body == "" {
			return ""
		}
		return agentsTemplate + renderBlock(body)
	}
	placed := false
	text := d.rebuild(func(s seg) (seg, bool) {
		if body == "" || placed {
			return s, false
		}
		placed = true
		return seg{kind: managedSeg, text: renderBlock(body)}, true
	})
	if body != "" && !placed {
		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += "\n" + renderBlock(body)
	}
	return text
}

// withoutLegacy is the text with the named per-bundle blocks removed.
func (d agentsDoc) withoutLegacy(bundles map[string]bool) string {
	return d.rebuild(func(s seg) (seg, bool) { return s, !(s.kind == legacySeg && bundles[s.bundle]) })
}

// rebuild joins the segments again. For each block, fn returns what stands in
// its place and false to drop it. A dropped block takes one adjacent blank line with it.
func (d agentsDoc) rebuild(fn func(seg) (seg, bool)) string {
	out := make([]seg, 0, len(d.segs))
	trimNext := false
	for _, s := range d.segs {
		if s.kind == textSeg {
			if trimNext {
				s.text = strings.TrimPrefix(s.text, "\n")
				trimNext = false
			}
			out = append(out, s)
			continue
		}
		r, keep := fn(s)
		if keep {
			out = append(out, r)
			continue
		}
		if n := len(out); n > 0 && out[n-1].kind == textSeg && (out[n-1].text == "\n" || strings.HasSuffix(out[n-1].text, "\n\n")) {
			out[n-1].text = strings.TrimSuffix(out[n-1].text, "\n")
		} else {
			trimNext = true
		}
	}
	var sb strings.Builder
	for _, s := range out {
		sb.WriteString(s.text)
	}
	return sb.String()
}
