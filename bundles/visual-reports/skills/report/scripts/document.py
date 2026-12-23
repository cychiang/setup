"""Parse and check a report written in Markdown. Standard library only."""
import re
import unicodedata
from dataclasses import dataclass, field
from pathlib import Path

STYLES = ("brief", "dashboard", "story", "map")
VISUALS = ("bars", "line", "steps", "compare", "flow")
BLOCKS = VISUALS + ("facts", "open", "derived")
REQUIRED = ("title", "question", "collection", "topic", "lang", "style", "updated", "sources")
OPTIONAL = ("tags", "changed", "published")

# Reading units: one Latin word or number, or 1.6 CJK characters.
LIMITS = {
    "total": 320, "answer": 50, "section": 60, "sections": 5, "visuals": 5,
    "facts": 4, "bars": 8, "points": 24, "steps": 7, "columns": 4, "rows": 7,
    "nodes": 12, "layer": 4, "cell": 16, "title": 16, "open": 4, "open item": 28,
}
CJK = r"\u3040-\u30ff\u3400-\u9fff\uf900-\ufaff\uac00-\ud7af"
URL = r"https?://(?:[^\s()<>\"]|\([^\s()<>\"]*\))+"
NUMBER = re.compile(r"(?:\d{1,3}(?:,\d{3})+(?!\d)|\d+)(?:\.\d+)*")
PLAIN_NUMBER = re.compile(r"-?\d[\d,]{0,14}(?:\.\d{1,9})?")


@dataclass
class Block:
    kind: str
    line: int
    options: dict
    rows: list


@dataclass
class Section:
    title: str
    line: int
    items: list = field(default_factory=list)

    def text(self):
        return [value for kind, value in self.items if kind in ("p", "li")]

    def blocks(self, *kinds):
        return [v for kind, v in self.items if kind == "block" and v.kind in kinds]


@dataclass
class Report:
    meta: dict
    sections: list

    @property
    def lead(self):
        return self.sections[0]

    def blocks(self, *kinds):
        return [b for s in self.sections for b in s.blocks(*kinds)]


class ReportError(Exception):
    def __init__(self, problems):
        self.problems = problems
        super().__init__("\n".join(problems))


def size(text):
    text = re.sub(rf"\]\({URL}\)", "]", text)
    cjk = len(re.findall(f"[{CJK}]", text))
    words = len(re.findall(r"[^\W_]+(?:[.,'’/-][^\W_]+)*", re.sub(f"[{CJK}]", " ", text)))
    return round(words + cjk / 1.6)


def cells(row):
    return [c.strip().replace("\\|", "|") for c in re.split(r"(?<!\\)\|", row)]


def parse(text):
    lines = text.lstrip("\ufeff").replace("\r\n", "\n").split("\n")
    problems, meta = [], {}
    if lines[0].strip() != "---" or "---" not in [x.strip() for x in lines[1:]]:
        raise ReportError(["line 1: start the file with a --- details block, then close it with ---"])
    i = 1
    while lines[i].strip() != "---":
        key, sep, value = lines[i].partition(":")
        key = key.strip()
        if lines[i].strip():
            if not sep or key not in REQUIRED + OPTIONAL:
                problems.append(f"line {i + 1}: unknown detail {key!r}; use one of {', '.join(REQUIRED + OPTIONAL)}")
            elif key in meta:
                problems.append(f"line {i + 1}: {key} appears twice")
            else:
                meta[key] = value.strip()
        i += 1
    i += 1
    sections, paragraph = [Section("", i + 1)], []

    def flush():
        if paragraph:
            joined = paragraph[0]
            for part in paragraph[1:]:
                both_cjk = re.search(f"[{CJK}，。、；：]$", joined) and re.match(f"[{CJK}]", part)
                joined += part if both_cjk else " " + part
            sections[-1].items.append(("p", joined))
            paragraph.clear()

    while i < len(lines):
        line = lines[i].strip()
        if line.startswith("```"):
            flush()
            kind, start = line[3:].strip(), i + 1
            body = []
            i += 1
            while i < len(lines) and lines[i].strip() != "```":
                body.append((i + 1, lines[i].strip()))
                i += 1
            if i == len(lines):
                problems.append(f"line {start}: this block is never closed with ```")
            if kind not in BLOCKS:
                problems.append(f"line {start}: unknown block {kind!r}; use one of {', '.join(BLOCKS)}")
            else:
                sections[-1].items.append(("block", read_block(kind, start, body, problems)))
        elif line.startswith("## "):
            flush()
            sections.append(Section(line[3:].strip(), i + 1))
        elif line.startswith("#"):
            flush()
            problems.append(f"line {i + 1}: use only ## headings; the title goes in the details block")
        elif re.match(r"[-*] ", line):
            flush()
            sections[-1].items.append(("li", line[2:].strip()))
        elif not line:
            flush()
        elif line.startswith("|"):
            flush()
            problems.append(f"line {i + 1}: write a table as a compare block")
        elif re.match(r"\d+[.)] ", line):
            flush()
            problems.append(f"line {i + 1}: write numbered items as a steps block, or start each with -")
        else:
            paragraph.append(line)
        i += 1
    flush()
    if problems:
        raise ReportError(problems)
    return Report(meta, sections)


def read_block(kind, start, body, problems):
    options = {}
    split = next((n for n, (_, text) in enumerate(body) if text == "---"), None)
    if split is not None:
        for number, text in body[:split]:
            key, sep, value = text.partition(":")
            if not sep or key.strip() not in ("title", "unit", "source"):
                problems.append(f"line {number}: a block takes title, unit and source above its ---")
            else:
                options[key.strip()] = value.strip()
        body = body[split + 1:]
    rows = []
    for number, text in body:
        if not text:
            continue
        if kind == "flow":
            m = re.fullmatch(r"(.+?)\s*->\s*(.+?)(?:\s*::\s*(.+))?", text)
            if m and "->" in m[2]:
                problems.append(f"line {number}: use one arrow per row")
            elif m:
                rows.append((number, [box(m[1]), box(m[2]), (m[3] or "").strip()]))
            else:
                problems.append(f"line {number}: write a flow row as: from -> to :: label")
        elif kind == "open":
            rows.append((number, [re.sub(r"^[-*] ", "", text)]))
        else:
            rows.append((number, cells(text)))
    return Block(kind, start, options, rows)


def box(name):
    """A flow box name, with its * mark in one fixed form."""
    return "*" * name.startswith("*") + name.lstrip("*").strip()


def to_number(text):
    return float(text.replace(",", "")) if PLAIN_NUMBER.fullmatch(text) else None


def layers(rows):
    """Longest-path layer of every flow node, or None when the flow has a cycle."""
    nodes, edges = [], []
    for _, (a, b, _label) in rows:
        a, b = a.lstrip("*"), b.lstrip("*")
        nodes += [n for n in (a, b) if n not in nodes]
        edges.append((a, b))
    depth = {n: 0 for n in nodes}
    for _ in nodes:
        changed = False
        for a, b in edges:
            if depth[b] < depth[a] + 1:
                depth[b], changed = depth[a] + 1, True
        if not changed:
            return depth
    return None


def check(report, base=None):
    """Return (errors, warnings). `base` is the folder that source paths start from."""
    errors, warnings, meta = [], [], report.meta

    def limit(name, value, line, what):
        if value > LIMITS[name]:
            errors.append(f"line {line}: {what} is {value}, the limit is {LIMITS[name]}; cut it")

    for key in REQUIRED:
        if not meta.get(key):
            errors.append(f"details: {key} is missing")
    if meta.get("style") and meta["style"] not in STYLES:
        errors.append(f"details: style must be one of {', '.join(STYLES)}")
    if meta.get("lang") and meta["lang"] not in ("en", "zh"):
        errors.append("details: lang must be en or zh")
    for key in ("collection", "topic"):
        if meta.get(key) and not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", meta[key]):
            errors.append(f"details: {key} must be lowercase letters, digits and hyphens")
    if meta.get("updated") and not re.fullmatch(r"\d{4}-\d{2}-\d{2}", meta["updated"]):
        errors.append("details: updated must be a date like 2026-12-23")
    if meta.get("published") and not re.match(r"https://", meta["published"]):
        errors.append("details: published must be an https link")
    limit("title", size(meta.get("title", "")), 1, "the title, in words,")

    lead = report.lead
    if not lead.items or lead.items[0][0] != "p":
        errors.append(f"line {lead.line}: start with one paragraph that answers the question")
    else:
        limit("answer", size(lead.items[0][1]), lead.line, "the answer, in words,")
        if len(lead.text()) > 1:
            errors.append(f"line {lead.line}: keep one paragraph before the first ## heading; move the rest into a section")
    limit("sections", len(report.sections) - 1, 1, "the number of sections")
    limit("visuals", len(report.blocks(*VISUALS)), 1, "the number of visuals")
    for kind in ("facts", "open", "derived"):
        if len(report.blocks(kind)) > 1:
            errors.append(f"line {report.blocks(kind)[1].line}: use one {kind} block")
    if report.blocks("facts") and not lead.blocks("facts"):
        errors.append(f"line {report.blocks('facts')[0].line}: put the facts block before the first ## heading")
    if meta.get("style") == "map" and not report.blocks("flow"):
        errors.append("details: the map style needs a flow block; add one or pick another style")
    if not report.blocks(*VISUALS):
        warnings.append("no visual: right when nothing here has a shape, order or size worth seeing")

    for section in report.sections:
        if section is not lead:
            limit("section", sum(size(t) for t in section.text()), section.line, "this section's text, in words,")
            limit("title", size(section.title), section.line, "this heading, in words,")
        if len(section.blocks(*VISUALS)) > 1:
            errors.append(f"line {section.line}: use one visual per section")
        if section is not lead and not section.text() and not section.blocks(*VISUALS):
            errors.append(f"line {section.line}: this section has no text or visual; fill it or remove its heading")
        for block in section.blocks(*BLOCKS):
            check_block(block, errors, limit)

    words = [t for s in report.sections for t in [s.title] + s.text()]
    words += [c for b in report.blocks("facts", "open", *VISUALS) for _, row in b.rows for c in row]
    limit("total", sum(size(t) for t in words), 1, "the whole report, in words,")
    check_numbers(report, base, errors)
    return errors, warnings


def check_block(block, errors, limit):
    rows, where = block.rows, f"line {block.line}"
    if not rows:
        errors.append(f"{where}: this {block.kind} block is empty")
        return
    if block.kind in VISUALS and not block.options.get("title"):
        errors.append(f"{where}: give this {block.kind} block a title that states the finding")
    if block.kind != "compare":
        width = {"facts": (2, 2), "bars": (2, 2), "line": (2, 2), "steps": (1, 2), "derived": (2, 2),
                 "flow": (3, 3), "open": (1, 1)}[block.kind]
        for number, row in rows:
            if not width[0] <= len(row) <= width[1] or not all(row[:2]):
                errors.append(f"line {number}: a {block.kind} row has {width[1]} parts split by |")
                return
    for number, row in rows:
        for cell in row:
            if block.kind not in ("open", "derived"):
                limit("cell", size(cell), number, "this cell, in words,")
    if block.kind == "facts":
        limit("facts", len(rows), block.line, "the number of facts")
        for number, row in rows:
            if size(row[0]) > 5:
                errors.append(f"line {number}: keep the value of a fact to 5 words; put the rest in its label")
    elif block.kind in ("bars", "line"):
        limit("bars" if block.kind == "bars" else "points", len(rows), block.line, f"the number of {block.kind} rows")
        if block.kind == "line" and any(size(row[0]) > 4 for _, row in rows):
            errors.append(f"{where}: keep each line label to 4 words")
        if len(rows) < 2:
            errors.append(f"{where}: one number is not a chart; use a facts block")
        if not block.options.get("unit"):
            errors.append(f"{where}: name the unit")
        for number, row in rows:
            value = to_number(row[1])
            if value is None:
                errors.append(f"line {number}: {row[1]!r} is not a plain number; the unit goes in unit:")
            elif value < 0:
                errors.append(f"line {number}: charts here start at zero, so {row[1]} cannot be drawn; use a compare block")
    elif block.kind == "steps":
        limit("steps", len(rows), block.line, "the number of steps")
    elif block.kind == "compare":
        limit("columns", len(rows[0][1]), block.line, "the number of columns")
        limit("rows", len(rows) - 1, block.line, "the number of table rows")
        if len(rows) < 2:
            errors.append(f"{where}: a compare block needs a header row and at least one more")
        for number, row in rows[1:]:
            if len(row) != len(rows[0][1]):
                errors.append(f"line {number}: this row has {len(row)} cells, the header has {len(rows[0][1])}")
    elif block.kind == "open":
        limit("open", len(rows), block.line, "the number of open items")
        for number, row in rows:
            limit("open item", size(row[0]), number, "this open item, in words,")
    elif block.kind == "flow":
        pairs = [(a.lstrip("*"), b.lstrip("*")) for _, (a, b, _label) in rows]
        for (number, _), pair in zip(rows, pairs):
            if pairs.count(pair) > 1:
                errors.append(f"line {number}: this arrow appears twice; keep one row and join the labels")
                return
        depth = layers(rows)
        if depth is None:
            errors.append(f"{where}: this flow loops back on itself; use steps, or drop the arrow back")
            return
        limit("nodes", len(depth), block.line, "the number of boxes")
        widest = max(list(depth.values()).count(d) for d in set(depth.values()))
        limit("layer", widest, block.line, "the number of boxes side by side")


def numbers(text):
    text = re.sub(r"https?://[!-~]+", " ", unicodedata.normalize("NFKC", text))
    return {n.replace(",", "") for n in NUMBER.findall(text)}


def check_numbers(report, base, errors):
    """Every number shown must appear in a source. This proves it was copied, not what it means."""
    local = [s for s in split_list(report.meta.get("sources", "")) if not re.match(r"https?://", s)]
    known, readable = numbers(report.meta.get("updated", "")), True
    for source in local:
        path = Path(base or ".") / source
        if path.name.lower() in ("report.md", "report.html"):
            errors.append("details: a report cannot be its own source")
            readable = False
        elif path.is_file():
            known |= numbers(path.read_text(encoding="utf-8", errors="replace"))
        else:
            errors.append(f"details: source {source} was not found; keep a copy beside the report")
            readable = False
    derived = set()
    for block in report.blocks("derived"):
        for _, row in block.rows:
            derived |= numbers(row[0])
    used = {}

    def note(text, line):
        for n in numbers(text):
            used.setdefault(n, line)

    for key in ("title", "question", "changed"):
        note(report.meta.get(key, ""), 1)
    for block in report.blocks("derived"):
        for number, row in block.rows:
            note(row[-1], number)
    for s in report.sections:
        for text in [s.title] + s.text():
            note(text, s.line)
        for block in s.blocks("facts", "open", *VISUALS):
            note(" ".join(block.options.values()), block.line)
            for number, row in block.rows:
                note(" ".join(row), number)
    missing = sorted((line, n) for n, line in used.items() if n not in known | derived)
    if readable:
        for line, n in missing:
            errors.append(f"line {line}: {n} is not in any source file; fix it, save the text it came from as a source, or explain it in a derived block")


def split_list(text):
    return [part.strip() for part in text.split(",") if part.strip()]
