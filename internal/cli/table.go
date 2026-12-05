package cli

import (
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	colGap       = 2
	minFillWidth = 20
)

// column describes one table column. Wrap columns break their text at spaces
// to fit the terminal; at most one Fill column takes whatever width is left.
type column struct {
	Header string
	Wrap   bool
	Fill   bool
}

// table renders rows as aligned columns. With width 0 every row stays on one
// line, which keeps piped output greppable. With width > 0 the wrap columns
// fold onto continuation lines so lines fit the terminal. When even folded
// columns cannot fit, each row is stacked: the short columns on one line, then
// each wrap column on its own indented lines.
type table struct {
	cols []column
	rows [][]string
}

func newTable(cols ...column) *table { return &table{cols: cols} }

func (t *table) add(cells ...string) {
	row := make([]string, len(t.cols))
	for i := range row {
		if i < len(cells) {
			row[i] = oneLine(cells[i])
		}
	}
	t.rows = append(t.rows, row)
}

func (t *table) render(w io.Writer, width int) error {
	var b strings.Builder
	if widths, ok := t.widths(width); ok {
		t.writeRow(&b, widths, t.headers(), width > 0)
		for _, r := range t.rows {
			t.writeRow(&b, widths, r, width > 0)
		}
	} else {
		t.writeStacked(&b, width)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (t *table) headers() []string {
	h := make([]string, len(t.cols))
	for i, c := range t.cols {
		h[i] = c.Header
	}
	return h
}

// widths gives each column its natural width when the table fits. Otherwise
// wrap columns shrink to their longest word and the Fill column takes the rest.
// It reports false when the Fill column would get less than minFillWidth.
func (t *table) widths(width int) ([]int, bool) {
	natural := make([]int, len(t.cols))
	longestWord := make([]int, len(t.cols))
	for i, c := range t.cols {
		natural[i] = runeLen(c.Header)
		longestWord[i] = runeLen(c.Header)
	}
	for _, r := range t.rows {
		for i, cell := range r {
			natural[i] = max(natural[i], runeLen(cell))
			for _, word := range strings.Fields(cell) {
				longestWord[i] = max(longestWord[i], runeLen(word))
			}
		}
	}
	if width <= 0 || sum(natural)+colGap*(len(t.cols)-1) <= width {
		return natural, true
	}
	out := make([]int, len(t.cols))
	fill := -1
	used := colGap * (len(t.cols) - 1)
	for i, c := range t.cols {
		switch {
		case c.Fill:
			fill = i
			continue
		case c.Wrap:
			out[i] = longestWord[i]
		default:
			out[i] = natural[i]
		}
		used += out[i]
	}
	if fill < 0 {
		return out, used <= width
	}
	out[fill] = min(natural[fill], width-used)
	return out, out[fill] >= min(natural[fill], max(minFillWidth, longestWord[fill]))
}

// writeStacked prints the non-wrap columns as an aligned table and puts each
// wrap column under its row, indented. Non-Fill wrap columns are labelled with
// their header; the Fill column is not.
func (t *table) writeStacked(b *strings.Builder, width int) {
	var short []int
	for i, c := range t.cols {
		if !c.Wrap {
			short = append(short, i)
		}
	}
	pick := func(cells []string) []string {
		out := make([]string, len(short))
		for j, i := range short {
			out[j] = cells[i]
		}
		return out
	}
	head := &table{}
	for _, i := range short {
		head.cols = append(head.cols, t.cols[i])
	}
	head.rows = append(head.rows, pick(t.headers()))
	for _, r := range t.rows {
		head.rows = append(head.rows, pick(r))
	}
	widths, _ := head.widths(0)
	const indent = "    "
	for n, r := range head.rows {
		head.writeRow(b, widths, r, false)
		if n == 0 {
			continue
		}
		for i, c := range t.cols {
			cell := t.rows[n-1][i]
			if !c.Wrap || cell == "" {
				continue
			}
			if !c.Fill {
				cell = label(c.Header) + ": " + cell
			}
			for _, l := range wrapText(cell, max(width-len(indent), minFillWidth)) {
				b.WriteString(indent + l + "\n")
			}
		}
	}
}

// label turns a header such as "USED BY" into "Used by".
func label(h string) string {
	h = strings.ToLower(h)
	r, n := utf8.DecodeRuneInString(h)
	return strings.ToUpper(string(r)) + h[n:]
}

func (t *table) writeRow(b *strings.Builder, widths []int, cells []string, wrap bool) {
	lines := make([][]string, len(cells))
	height := 1
	for i, cell := range cells {
		if wrap && t.cols[i].Wrap {
			lines[i] = wrapText(cell, widths[i])
		} else {
			lines[i] = []string{cell}
		}
		height = max(height, len(lines[i]))
	}
	for l := 0; l < height; l++ {
		var line strings.Builder
		for i := range cells {
			cell := ""
			if l < len(lines[i]) {
				cell = lines[i][l]
			}
			line.WriteString(cell)
			if i < len(cells)-1 {
				line.WriteString(strings.Repeat(" ", widths[i]-runeLen(cell)+colGap))
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteByte('\n')
	}
}

// wrapText breaks s at spaces into lines of at most width runes. A word longer
// than width gets a line of its own rather than being cut.
func wrapText(s string, width int) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = word
		case runeLen(cur)+1+runeLen(word) <= width:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" || len(lines) == 0 {
		lines = append(lines, cur)
	}
	return lines
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// termWidth is the width tables wrap to: COLUMNS when set, else the terminal's
// width when Out is a terminal, else 0 (no wrapping).
func (e Env) termWidth() int {
	if c, err := strconv.Atoi(e.getenv("COLUMNS")); err == nil && c > 0 {
		return c
	}
	if f, ok := e.Out.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil {
			return w
		}
	}
	return 0
}
