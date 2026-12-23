"""Turn a checked report into one self-contained HTML page. Same report, same bytes."""
import math
import re
from dataclasses import replace
from html import escape

import document

VERSION = "1"
LABELS = {
    "en": {"open": "Still open", "sources": "Sources", "updated": "Updated", "changed": "What changed",
           "derived": "Worked-out numbers", "numbers": "Show the numbers", "source": "Source", "more": "Details"},
    "zh": {"open": "尚未確認", "sources": "資料來源", "updated": "更新日期", "changed": "這次更新",
           "derived": "推算的數字", "numbers": "看數字", "source": "資料來源", "more": "細節"},
}
FONT = ('system-ui,-apple-system,"Segoe UI","PingFang TC","Noto Sans TC","Noto Sans CJK TC",'
        '"Microsoft JhengHei",sans-serif')
# background, panel, ink, muted, line, accent, quiet mark: light then dark
COLORS = {
    "brief": (("#ffffff", "#f5f6f8", "#16181d", "#5b606b", "#dcdfe5", "#1f6fd1", "#858c99"),
              ("#121417", "#1c1f24", "#eceef2", "#a3a9b5", "#32363e", "#5aa2f5", "#717988")),
    "dashboard": (("#eef1f1", "#ffffff", "#132022", "#55676a", "#d3dcdc", "#0b7681", "#768a8c"),
                  ("#0d1516", "#162123", "#e6efef", "#9db0b2", "#2a3a3c", "#3fb3bf", "#66807f")),
    "story": (("#fff5f1", "#ffe6de", "#241a19", "#6d5753", "#ecccc3", "#a3123f", "#a5786d"),
              ("#1a1312", "#281c1a", "#f6e9e5", "#c2a9a3", "#443230", "#f27596", "#947266")),
    "map": (("#ffffff", "#eef2ff", "#0d1330", "#535b7c", "#ccd5f5", "#1f49dc", "#7383c4"),
            ("#0b0f1f", "#161d38", "#e8ecff", "#a2acd2", "#2b3560", "#7f9dff", "#6b79b0")),
}
NAMES = ("bg", "panel", "ink", "muted", "line", "accent", "quiet")

BASE = """
*{box-sizing:border-box;min-width:0}
body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.6 FONT;overflow-wrap:anywhere;-webkit-text-size-adjust:100%}
main,footer .in,header .in{width:100%;max-width:var(--wide);margin:0 auto;padding-inline:clamp(16px,4vw,40px)}
h1{font-size:clamp(28px,4.6vw,42px);line-height:1.15;letter-spacing:-.015em;margin:0;text-wrap:balance}
h2{font-size:20px;line-height:1.3;margin:0;text-wrap:balance}
:lang(zh) h1,:lang(zh) h2{letter-spacing:0;line-height:1.35}
p,ul{margin:0;max-width:68ch}ul{padding-inline-start:1.2em}li+li{margin-top:4px}
a{color:var(--accent)}code{font:.9em ui-monospace,Menlo,Consolas,monospace;background:var(--panel);padding:1px 4px;border-radius:4px}
:focus-visible{outline:2px solid var(--accent);outline-offset:3px}
.question{color:var(--muted);margin-bottom:10px}
.answer{font-size:19px;line-height:1.55}
.facts{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,150px),1fr));margin:0;gap:16px 24px}
.facts div{display:flex;flex-direction:column}
.facts dd{order:-1;margin:0;font-size:clamp(24px,3vw,32px);font-weight:700;line-height:1.2}
.facts dt{color:var(--muted);font-size:14px;line-height:1.45;margin-top:4px}
figure{margin:0}figcaption{font-weight:650;line-height:1.4;margin-bottom:12px}
figcaption small,.note{display:block;font-weight:400;font-size:13px;color:var(--muted)}
.note{margin-top:10px}
.bars{display:grid;grid-template-columns:minmax(72px,auto) minmax(0,1fr);gap:10px 14px;align-items:center;margin:0}
.bars dt{font-size:14px;line-height:1.35;max-width:210px}
.bars dd{margin:0;display:flex;align-items:center;gap:8px;font-size:14px;font-variant-numeric:tabular-nums}
.track{flex:1;display:block}.bar{display:block;height:20px;min-width:2px;border-radius:0 4px 4px 0;background:var(--quiet)}
.on .bar{background:var(--accent)}.on{font-weight:650}.bars .value{flex:none;min-width:var(--digits);text-align:end}
.steps{list-style:none;padding:0;max-width:none;counter-reset:n;display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,170px),1fr));gap:18px}
.steps li{counter-increment:n;margin:0;padding-top:12px;border-top:3px solid var(--quiet);font-size:14px;line-height:1.5}
.steps li.on{border-color:var(--accent);font-weight:400}
.steps b{display:block;font-size:15px}.steps b::before{content:counter(n) ". "}
.scroll{overflow-x:auto}
table{border-collapse:collapse;width:100%;font-size:14px;line-height:1.45}
th,td{text-align:start;vertical-align:top;padding:9px 14px 9px 0;border-bottom:1px solid var(--line)}
th{font-weight:650}thead th{color:var(--muted);font-size:13px}tr.on>*{background:var(--panel)}tr.on th{color:var(--accent)}
svg{display:block;width:100%;height:auto;font-family:inherit}
details{margin-top:10px;font-size:14px}summary{cursor:pointer;color:var(--muted);padding:6px 0}
.open{border:1px solid var(--line);border-radius:8px;padding:16px 20px}.open h2{font-size:16px;margin-bottom:6px}
footer{color:var(--muted);font-size:13px;line-height:1.6;padding-block:24px 40px}footer p{max-width:none}
@media(max-width:420px){.facts div:last-child:nth-child(odd){grid-column:1/-1}}
@media(max-width:560px){.wide table,.wide tbody,.wide tr,.wide td,.wide th{display:block}.wide thead{display:none}
.wide tr{padding-block:10px;border-bottom:1px solid var(--line)}.wide td,.wide tbody th{border:0;padding:2px 0}
.wide td::before{content:attr(data-l) ": ";color:var(--muted)}}
@media print{details::details-content{content-visibility:visible}}
""".replace("FONT", FONT)

LOOKS = {
    "brief": """:root{--wide:760px}main{padding-block:clamp(28px,6vw,64px) 8px;display:grid;gap:30px}
.facts{border-block:2px solid var(--ink);padding-block:18px}
.more{border-top:1px solid var(--line);margin:0;font-size:16px}.more:last-of-type{border-bottom:1px solid var(--line)}
.more>summary{color:var(--ink);padding:14px 0;font-size:16px;font-weight:650}.more>div{display:grid;gap:16px;padding-bottom:22px}
.stack{display:grid;gap:14px}""",
    "dashboard": """:root{--wide:1240px}main{padding-block:clamp(20px,3vw,36px) 0;display:grid;gap:16px}
h1{font-size:clamp(24px,3vw,32px)}.top{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,340px),1fr));gap:12px 40px;align-items:end;padding-bottom:6px}
.answer{font-size:17px}.facts{gap:16px}.facts div,.card{background:var(--panel);border:0;border-radius:10px;padding:18px 20px}
.facts dd{color:var(--accent);font-size:clamp(26px,3vw,36px)}
.card{--ground:var(--panel)}.card:not(.full) .steps{grid-template-columns:minmax(0,1fr)}
.grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:16px;align-items:start}.card tr.on>*{background:var(--bg)}.card{grid-column:span 3;display:flex;flex-direction:column;gap:14px}
.card.full{grid-column:1/-1}.card h2{font-size:18px}.card .open{border:0;padding:0}
@media(max-width:860px){.card{grid-column:1/-1}}""",
    "story": """:root{--wide:1120px;--head:#a3123f}:root[data-theme=dark]{--head:#6b1230}
@media(prefers-color-scheme:dark){:root:not([data-theme=light]){--head:#6b1230}}header{background:var(--head);color:#fff;padding-block:clamp(36px,7vw,88px)}
.in{max-width:calc(var(--wide) + 2*clamp(16px,4vw,40px))!important}
header .question{color:inherit;opacity:.88}header h1{font-size:clamp(32px,6vw,58px);max-width:18ch}:lang(zh) header h1{max-width:14em}
header .answer{margin-top:20px;font-size:20px;max-width:60ch}header a{color:inherit}header code{background:none;padding:0}
main{padding-inline:0;max-width:none}.band>*{max-width:var(--wide);margin-inline:auto}
.band{padding:clamp(32px,5vw,64px) clamp(16px,4vw,40px)}.band:nth-child(even){background:var(--panel);--ground:var(--panel)}
.scene{display:grid;grid-template-columns:minmax(0,5fr) minmax(0,7fr);gap:24px 56px;align-items:center}.scene.alone{display:block}
.scene h2{font-size:clamp(24px,3vw,34px);line-height:1.2;margin-bottom:14px}.facts dd{font-size:clamp(32px,4.6vw,52px);color:var(--accent)}
.scene.full{display:grid;grid-template-columns:minmax(0,1fr)}.band:nth-child(even) :is(code,tr.on>*){background:var(--bg)}
@media(max-width:820px){.scene{grid-template-columns:minmax(0,1fr)}}""",
    "map": """:root{--wide:1180px}main{padding-block:clamp(24px,4vw,48px) 0;display:grid;gap:30px}
.top{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,360px),1fr));gap:16px 48px;align-items:start}
.hero{background:var(--panel);border-radius:12px;padding:clamp(16px,3vw,32px)}.hero h2+p{margin-top:8px}.hero h2~figure{margin-top:20px}
.notes{display:flex;flex-wrap:wrap;gap:30px 40px}
.notes section{flex:1 1 min(100%,330px);display:grid;gap:12px;align-content:start;border-top:2px solid var(--accent);padding-top:14px}.notes .full{flex-basis:100%}
.facts dd{font-size:24px}.notes .open{border-width:2px 0 0;border-radius:0;padding:14px 0 0}""",
}


def inline(text):
    text = escape(text)
    text = re.sub(r"`([^`]+)`", r"<code>\1</code>", text)
    text = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", text)
    return re.sub(rf"\[([^\]]+)\]\(({document.URL})\)", r'<a href="\2">\1</a>', text)


def num(value):
    return f"{value:.2f}".rstrip("0").rstrip(".")


def star(text):
    return text.startswith("*"), text.lstrip("*").strip()


def colors(style):
    def names(values):
        return ";".join(f"--{n}:{v}" for n, v in zip(NAMES, values))
    light, dark = COLORS[style]
    return (f":root{{color-scheme:light;{names(light)}}}\n"
            f"@media(prefers-color-scheme:dark){{:root:not([data-theme=light]){{color-scheme:dark;{names(dark)}}}}}\n"
            f":root[data-theme=dark]{{color-scheme:dark;{names(dark)}}}\n")


def figure(block, words):
    body = {"bars": bars, "line": line, "steps": steps, "compare": compare, "flow": flow}[block.kind](block, words)
    unit = f"<small>{inline(block.options['unit'])}</small>" if block.options.get("unit") else ""
    source = f'<p class="note">{words["source"]}: {inline(block.options["source"])}</p>' if block.options.get("source") else ""
    return f'<figure><figcaption>{inline(block.options["title"])}{unit}</figcaption>{body}{source}</figure>'


def bars(block, _):
    rows = [(star(label), text, document.to_number(text)) for _, (label, text) in block.rows]
    top = max(v for *_, v in rows) or 1
    marked = any(on for (on, _), *_ in rows)
    digits = max(len(text) for _, text, _ in rows)
    out = []
    for (on, label), text, value in rows:
        cls = ' class="on"' if on or not marked else ""
        out.append(f'<dt{cls if marked else ""}>{inline(label)}</dt><dd{cls}><span class="track">'
                   f'<span class="bar" style="width:{num(100 * value / top)}%"></span></span>'
                   f'<span class="value">{escape(text)}</span></dd>')
    return f'<dl class="bars" style="--digits:{digits}ch">{"".join(out)}</dl>'


def line(block, words):
    rows = [(star(label)[1], text, document.to_number(text)) for _, (label, text) in block.rows]
    raw = (max(v for *_, v in rows) or 1) / 4
    power = 10 ** math.floor(math.log10(raw))
    step = next(m * power for m in (1, 2, 2.5, 5, 10) if m * power >= raw * 0.999999)
    ticks = [step * i for i in range(5)]
    places = max(0, 1 - math.floor(math.log10(step)))
    names = [f"{t:,.{places}f}" for t in ticks]
    if places:
        names = [t.rstrip("0").rstrip(".") for t in names]
    left, right, top, bottom, width = 52, 58, 12, 176, 380
    xs = [left + (width - left - right) * i / (len(rows) - 1) for i in range(len(rows))]
    ys = [bottom - (bottom - top) * v / ticks[-1] for *_, v in rows]
    out = [f'<svg viewBox="0 0 {width} 204" style="max-width:480px" role="img" aria-label="{escape(block.options["title"])}">']
    for t, name in zip(ticks, names):
        y = num(bottom - (bottom - top) * t / ticks[-1])
        out.append(f'<path d="M{left} {y}H{width - right}" stroke="var(--line)"/>'
                   f'<text x="{left - 8}" y="{y}" dy="4" text-anchor="end" font-size="13" fill="var(--muted)">{name}</text>')
    points = " ".join(f"{num(x)},{num(y)}" for x, y in zip(xs, ys))
    out.append(f'<polyline points="{points}" fill="none" stroke="var(--accent)" stroke-width="2" stroke-linejoin="round"/>')
    shown = sorted({0, len(rows) - 1} | ({len(rows) // 2} if len(rows) > 4 else set()))
    for i, (label, text, _) in enumerate(rows):
        out.append(f'<circle cx="{num(xs[i])}" cy="{num(ys[i])}" r="{4 if i == len(rows) - 1 else 2.5}" fill="var(--accent)">'
                   f'<title>{escape(label)}: {escape(text)}</title></circle>')
        if i in shown:
            anchor = "start" if i == 0 else "end" if i == len(rows) - 1 else "middle"
            out.append(f'<text x="{num(xs[i])}" y="198" text-anchor="{anchor}" font-size="13" fill="var(--muted)">{escape(label)}</text>')
    out.append(f'<text x="{num(xs[-1] + 9)}" y="{num(ys[-1])}" dy="5" font-size="15" font-weight="700" fill="var(--ink)">{escape(rows[-1][1])}</text></svg>')
    table = "".join(f"<tr><th scope=row>{escape(a)}</th><td>{escape(b)}</td></tr>" for a, b, _ in rows)
    return f'{"".join(out)}<details><summary>{words["numbers"]}</summary><table>{table}</table></details>'


def steps(block, _):
    out = []
    for _, row in block.rows:
        on, label = star(row[0])
        detail = inline(row[1]) if len(row) > 1 else ""
        out.append(f'<li{" class=on" if on else ""}><b>{inline(label)}</b>{detail}</li>')
    return f'<ol class="steps">{"".join(out)}</ol>'


def compare(block, _):
    head = block.rows[0][1]
    out = [f"<th scope=col>{inline(c)}</th>" for c in head]
    body = []
    for _, row in block.rows[1:]:
        on, first = star(row[0])
        rest = "".join(f'<td data-l="{escape(h)}">{inline(c)}</td>' for h, c in zip(head[1:], row[1:]))
        body.append(f'<tr{" class=on" if on else ""}><th scope=row>{inline(first)}</th>{rest}</tr>')
    return f'<div class="scroll wide"><table><thead><tr>{"".join(out)}</tr></thead><tbody>{"".join(body)}</tbody></table></div>'


def width_of(text, px):
    return sum(px if ord(c) > 0x2E7F else px * 0.56 for c in text)


def wrap(text, px, room):
    longest = int(room / (px * 0.62))
    parts = re.findall(f"[{document.CJK}][，。、；：）」]*|\\s+|[^\\s{document.CJK}]{{1,{longest}}}", text)
    lines, current = [], ""
    for part in parts:
        if current.strip() and width_of((current + part).rstrip(), px) > room:
            lines.append(current.strip())
            current = part.lstrip()
        else:
            current += part
    return [x for x in lines + [current.strip()] if x]


def flow(block, _):
    """A top-down layered diagram. Arrows that skip a layer get a lane of their own."""
    marked, edges = set(), []
    for _, (a, b, label) in block.rows:
        for n in (a, b):
            if n.startswith("*"):
                marked.add(n.lstrip("*").strip())
        edges.append((a.lstrip("*").strip(), b.lstrip("*").strip(), label))
    plain = [(n, [a, b, label]) for n, (a, b, label) in enumerate(edges)]
    depth = document.layers(plain)
    rows = [[] for _ in range(max(depth.values()) + 1)]
    for n in depth:
        rows[depth[n]].append(n)
    links, chains = [], []
    for k, (a, b, label) in enumerate(edges):
        chain = [a] + [(k, d) for d in range(depth[a] + 1, depth[b])] + [b]
        for lane in chain[1:-1]:
            rows[lane[1]].append(lane)
        links += zip(chain, chain[1:])
        chains.append((chain, label))
    for sweep in range(6):
        down = sweep % 2 == 0
        order = range(1, len(rows)) if down else range(len(rows) - 2, -1, -1)
        for d in order:
            near = {n: i for i, n in enumerate(rows[d - 1 if down else d + 1])}
            def middle(n):
                found = [near[a if down else b] for a, b in links if (b if down else a) == n and (a if down else b) in near]
                return sum(found) / len(found) if found else rows[d].index(n)
            keys = {n: middle(n) for n in rows[d]}
            rows[d] = sorted(rows[d], key=lambda n: keys[n])
    box, lane, gap, pad = 190, 40, 34, 8
    text = {n: wrap(n, 15, box - 28) for n in depth}
    height = {n: 24 + 20 * len(text[n]) for n in depth}
    wide = max(sum(lane if isinstance(n, tuple) else box for n in r) + gap * (len(r) - 1) for r in rows)
    width, x, y, y0, tall = max(wide, 240) + 2 * pad, {}, {}, pad, {}
    for r in rows:
        used = sum(lane if isinstance(n, tuple) else box for n in r) + gap * (len(r) - 1)
        cx, row_height = (width - used) / 2, max(height.get(n, 0) for n in r)
        for n in r:
            w = lane if isinstance(n, tuple) else box
            x[n], y[n], tall[n] = cx + w / 2, y0, height.get(n, row_height)
            cx += w + gap
        y0 += row_height + 72
    total = y0 - 72 + pad + 4
    ident = f"a{block.line}"
    out = [f'<div class="scroll"><svg viewBox="0 0 {num(width)} {num(total)}" role="img" aria-label="{escape(block.options["title"])}" '
           f'style="min-width:{num(width * 0.72)}px;max-width:{num(width)}px;margin:0 auto"><defs><marker id="{ident}" viewBox="0 0 8 8" refX="7" refY="4" '
           f'markerWidth="8" markerHeight="8" orient="auto" markerUnits="userSpaceOnUse"><path d="M0 0L8 4L0 8z" fill="var(--muted)"/></marker></defs>']
    leaving = {n: sum(a == n for a, _, _ in edges) for n in depth}
    labels = []
    for chain, label in chains:
        a = chain[0]
        path = f"M{num(x[a])} {num(y[a] + tall[a])}"
        px, py = x[a], y[a] + tall[a]
        for n in chain[1:]:
            half = (y[n] - py) / 2
            path += f"C{num(px)} {num(py + half)} {num(x[n])} {num(py + half)} {num(x[n])} {num(y[n] - (2 if n == chain[-1] else 0))}"
            if isinstance(n, tuple):
                path += f"V{num(y[n] + tall[n])}"
            px, py = x[n], y[n] + tall[n]
        out.append(f'<path d="{path}" fill="none" stroke="var(--muted)" stroke-width="1.5" marker-end="url(#{ident})"/>')
        if label:
            if leaving[a] > 1:
                end = chain[1]
                lx, ly = x[a] + (x[end] - x[a]) * 0.84, y[a] + tall[a] + (y[end] - y[a] - tall[a]) * 0.68
            else:
                end = chain[-2]
                lx, ly = x[end] + (x[chain[-1]] - x[end]) * 0.16, y[end] + tall[end] + (y[chain[-1]] - y[end] - tall[end]) * 0.34
            labels.append((lx, ly, wrap(label, 14, box)))
    for n in depth:
        on = n in marked
        out.append(f'<rect x="{num(x[n] - box / 2)}" y="{num(y[n])}" width="{box}" height="{height[n]}" rx="8" '
                   f'fill="{"var(--accent)" if on else "var(--bg)"}" stroke="{"var(--accent)" if on else "var(--quiet)"}" stroke-width="1.5"/>')
        for i, part in enumerate(text[n]):
            out.append(f'<text x="{num(x[n])}" y="{num(y[n] + 27 + 20 * i)}" text-anchor="middle" font-size="15" font-weight="{650 if on else 500}" '
                       f'fill="{"var(--bg)" if on else "var(--ink)"}">{escape(part)}</text>')
    for lx, ly, parts in labels:
        w, h = max(width_of(part, 14) for part in parts) + 10, 17 * len(parts) + 4
        out.append(f'<rect x="{num(lx - w / 2)}" y="{num(ly - h / 2)}" width="{num(w)}" height="{h}" fill="var(--ground,var(--bg))"/>')
        for i, part in enumerate(parts):
            out.append(f'<text x="{num(lx)}" y="{num(ly + 5 + 17 * (i - (len(parts) - 1) / 2))}" text-anchor="middle" font-size="14" fill="var(--ink)">{escape(part)}</text>')
    return "".join(out) + "</svg></div>"


def prose(section):
    out, points = [], []
    for kind, value in section.items + [("end", None)]:
        if kind == "li":
            points.append(f"<li>{inline(value)}</li>")
            continue
        if points:
            out.append(f"<ul>{''.join(points)}</ul>")
            points = []
        if kind == "p":
            out.append(f"<p>{inline(value)}</p>")
    return "".join(out)


def facts(report):
    rows = [row for b in report.blocks("facts") for _, row in b.rows]
    return f'<dl class="facts">{"".join(f"<div><dt>{inline(b)}</dt><dd>{inline(a)}</dd></div>" for a, b in rows)}</dl>' if rows else ""


def still_open(report, words):
    rows = [row[0] for b in report.blocks("open") for _, row in b.rows]
    return f'<section class="open"><h2>{words["open"]}</h2><ul>{"".join(f"<li>{inline(r)}</li>" for r in rows)}</ul></section>' if rows else ""


def visuals(section, words):
    return "".join(figure(b, words) for b in section.blocks(*document.VISUALS))


def is_wide(section, flow_from=1):
    """True when the visual needs the full width. `flow_from`: boxes side by side that make a flow wide."""
    for block in section.blocks(*document.VISUALS):
        if block.kind == "compare" or block.kind == "steps" and len(block.rows) > 3:
            return True
        if block.kind == "flow":
            depth = list(document.layers(block.rows).values())
            return max(depth.count(d) for d in depth) >= flow_from
    return False


def brief(report, words, top, answer):
    lead, rest = report.lead, report.sections[1:]
    first = visuals(lead, words)
    if not first:
        chosen = next((s for s in rest if s.blocks(*document.VISUALS)), None)
        if chosen:
            first = f"<section class=stack><h2>{inline(chosen.title)}</h2>{prose(chosen)}{visuals(chosen, words)}</section>"
            rest = [s for s in rest if s is not chosen]
    more = "".join(f'<details class="more"{" open" if s.blocks("steps") else ""}><summary>{inline(s.title)}</summary><div>{prose(s)}{visuals(s, words)}</div></details>' for s in rest)
    return f'<main><div>{top}</div>{answer}{facts(report)}{first}{still_open(report, words)}{f"<div>{more}</div>" if more else ""}</main>'


def dashboard(report, words, top, answer):
    cards = []
    if report.lead.blocks(*document.VISUALS):
        cards.append((is_wide(report.lead, 3), visuals(report.lead, words)))
    for s in report.sections[1:]:
        cards.append((is_wide(s, 3), f"<h2>{inline(s.title)}</h2>{prose(s)}{visuals(s, words)}"))
    if report.blocks("open"):
        cards.append((False, still_open(report, words)))
    out, half = [], False
    for i, (wide, body) in enumerate(cards):
        alone = not half and (i + 1 == len(cards) or cards[i + 1][0])
        out.append(f'<section class="card{" full" if wide or alone else ""}">{body}</section>')
        half = False if wide or alone else not half
    return (f'<main><div class="top"><div>{top}</div>{answer}</div>{facts(report)}'
            f'<div class="grid">{"".join(out)}</div></main>')


def story(report, words, top, answer):
    bands = [facts(report), visuals(report.lead, words)]
    for s in report.sections[1:]:
        seen = visuals(s, words)
        kind = " alone" if not seen else " full" if is_wide(s) else ""
        bands.append(f'<section class="scene{kind}"><div><h2>{inline(s.title)}</h2>{prose(s)}</div>{seen}</section>')
    bands.append(still_open(report, words))
    return (f'<header><div class="in">{top}{answer}</div></header><main>'
            f'{"".join(f"<div class=band>{b}</div>" for b in bands if b)}</main>')


def chart_map(report, words, top, answer):
    hero = report.blocks("flow")[0]
    notes, hero_text = [], ""
    for s in report.sections:
        shown = "".join(figure(b, words) for b in s.blocks(*document.VISUALS) if b is not hero)
        if s is report.lead:
            body = shown
        elif hero in s.blocks("flow"):
            hero_text, body = f"<h2>{inline(s.title)}</h2>{prose(s)}", ""
        else:
            body = f"<h2>{inline(s.title)}</h2>{prose(s)}{shown}"
        if body:
            notes.append(f'<section{" class=full" if s.blocks("compare", "line") else ""}>{body}</section>')
    last = still_open(report, words)
    return (f'<main><div class="top"><div>{top}</div>{answer}</div><div class="hero" style="--ground:var(--panel)">{hero_text}{figure(hero, words)}</div>'
            f'{facts(report)}<div class="notes">{"".join(notes)}{last}</div></main>')


def page(report):
    meta, words = report.meta, LABELS[report.meta["lang"]]
    top = f'<p class="question">{inline(meta["question"])}</p><h1>{inline(meta["title"])}</h1>'
    answer = f'<p class="answer">{inline(report.lead.items[0][1])}</p>'
    body = {"brief": brief, "dashboard": dashboard, "story": story, "map": chart_map}[meta["style"]](report, words, top, answer)
    sources = []
    for s in document.split_list(meta["sources"]):
        sources.append(f'<a href="{escape(s)}">{escape(s)}</a>' if re.match(r"https?://", s) else escape(s))
    foot = [f'{words["updated"]}: {escape(meta["updated"])}']
    if meta.get("changed"):
        foot.append(f'{words["changed"]}: {inline(meta["changed"])}')
    foot.append(f'{words["sources"]}: {", ".join(sources)}')
    derived = [f"{inline(a)} = {inline(b)}" for b_ in report.blocks("derived") for _, (a, b) in b_.rows]
    if derived:
        foot.append(f'{words["derived"]}: {"; ".join(derived)}')
    footer = "".join(f"<p>{f}</p>" for f in foot)
    return document_page(meta["lang"], meta["title"], f'{meta["title"]}. {meta["question"]}', meta["style"], body, footer)


def document_page(lang, title, about, style, body, footer):
    lang = "zh-Hant" if lang == "zh" else "en"
    return (f'<!DOCTYPE html>\n<html lang="{lang}">\n<head>\n<meta charset="utf-8">\n<title>{escape(title)}</title>\n'
            f'<meta name="claude:search" content="{escape(about)}">\n<meta name="viewport" content="width=device-width,initial-scale=1">\n'
            f'<meta name="generator" content="visual-reports {VERSION}">\n<style>\n{colors(style)}{BASE}{LOOKS[style]}\n</style>\n</head>\n'
            f'<body class="{style}">\n{body}\n<footer><div class="in">{footer}</div></footer>\n</body>\n</html>\n')


DEMO = {
    "en": {
        "title": "Pick a report style", "mark": " (suggested)", "why": "Suggested for this report, because {}.",
        "names": {"brief": "Brief", "dashboard": "Dashboard", "story": "Story", "map": "Map"},
        "about": {"brief": "Shortest to read: one visual, the rest folded.",
                  "dashboard": "Many numbers and charts to scan at once.",
                  "story": "One point at a time, for showing to other people.",
                  "map": "One large diagram first, for how parts connect."},
        "reasons": {"brief": "it is the shortest to read",
                    "dashboard": "it has many numbers and charts to scan",
                    "story": "it walks other people through three or more visuals",
                    "map": "it opens with a diagram of how parts connect"}},
    "zh": {
        "title": "選擇報告樣式", "mark": "（建議）", "why": "建議這份報告用這個樣式，因為{}。",
        "names": {"brief": "精簡", "dashboard": "儀表板", "story": "故事", "map": "關係圖"},
        "about": {"brief": "最快讀完：只顯示一張圖，其餘收合。",
                  "dashboard": "一次瀏覽許多數字和圖表。",
                  "story": "一次講一個重點，適合給別人看。",
                  "map": "先看一張大圖，了解各部分的關係。"},
        "reasons": {"brief": "讀起來最短",
                    "dashboard": "有許多數字和圖表要瀏覽",
                    "story": "要帶別人看三張以上的圖",
                    "map": "一開始就用圖說明各部分的關係"}},
}


def suggest(report, reader):
    """The style that fits the content. A rule of thumb, so the user still decides."""
    shown = report.blocks(*document.VISUALS)
    if shown and shown[0].kind == "flow":
        boxes = {name.lstrip("*") for _, row in shown[0].rows for name in row[:2]}
        if len(boxes) >= 4:
            return "map"
    if reader == "others" and sum(bool(s.blocks(*document.VISUALS)) for s in report.sections[1:]) >= 3:
        return "story"
    if sum(len(b.rows) for b in report.blocks("facts")) >= 3 and len(report.blocks("bars", "line", "compare")) >= 2:
        return "dashboard"
    return "brief"


DEMO_LOOK = """
html,body{height:100%}
body{display:flex;flex-direction:column}
nav{display:flex;flex-wrap:wrap;gap:8px;padding:10px 16px 6px}
button{font:inherit;min-height:44px;padding:0 14px;color:inherit;background:var(--bg);border:1px solid var(--line);border-radius:8px;cursor:pointer}
button[aria-pressed=true]{background:var(--ink);color:var(--bg);border-color:var(--ink)}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
body>p{max-width:none;margin:0;padding:0 16px 10px;font-size:14px;color:var(--muted);border-bottom:1px solid var(--line)}
iframe{flex:1;width:100%;border:0}
iframe[hidden],p[hidden]{display:none}
"""
DEMO_SCRIPT = """{
const root=document.documentElement,buttons=[...document.querySelectorAll('button')],frames=[...document.querySelectorAll('iframe')];
const theme=()=>frames.forEach(f=>{const d=f.contentDocument?.documentElement;if(d)root.dataset.theme?d.dataset.theme=root.dataset.theme:delete d.dataset.theme});
const show=style=>{buttons.forEach(b=>b.setAttribute('aria-pressed',b.value===style));
[...frames,...document.querySelectorAll('p[data-style]')].forEach(e=>e.hidden=(e.dataset.style||e.id)!==style)};
buttons.forEach(b=>b.addEventListener('click',()=>show(b.value)));
frames.forEach(f=>f.addEventListener('load',theme));theme();
new MutationObserver(theme).observe(root,{attributes:true,attributeFilter:['data-theme']});
}"""


def demo_page(report, suggested=None):
    """One page with a tab for each style the report can use. The suggested one is marked and open."""
    words, first = DEMO[report.meta["lang"]], suggested or "brief"
    buttons, notes, frames = [], [], []
    for style in document.STYLES:
        if style == "map" and not report.blocks("flow"):
            continue
        shown = page(replace(report, meta={**report.meta, "style": style})).replace("<head>", '<head><base target="_blank">', 1)
        hidden = "" if style == first else " hidden"
        name = words["names"][style]
        text = words["why"].format(words["reasons"][style]) if style == suggested else words["about"][style]
        buttons.append(f'<button value="{style}" aria-pressed="{"false" if hidden else "true"}">{name}{words["mark"] if style == suggested else ""}</button>')
        notes.append(f'<p data-style="{style}"{hidden}>{escape(text)}</p>')
        frames.append(f'<iframe id="{style}" title="{name}" srcdoc="{escape(shown)}"{hidden}></iframe>')
    lang = "zh-Hant" if report.meta["lang"] == "zh" else "en"
    return (f'<!DOCTYPE html>\n<html lang="{lang}">\n<head>\n<meta charset="utf-8">\n<title>{words["title"]}</title>\n'
            f'<meta name="claude:search" content="One report shown in each style, to pick one.">\n'
            f'<meta name="viewport" content="width=device-width,initial-scale=1">\n<style>\n{colors("brief")}{BASE}{DEMO_LOOK}</style>\n</head>\n'
            f'<body>\n<nav aria-label="Style">{"".join(buttons)}</nav>\n{"".join(notes)}\n{"".join(frames)}\n'
            f'<script>{DEMO_SCRIPT}</script>\n</body>\n</html>\n')


def index_page(known, entries):
    parts = []
    for name in sorted(known):
        rows = sorted((e for e in entries if e["collection"] == name), key=lambda e: (e["topic"], e["title"]))
        items = "".join(
            f'<li><a href="{escape(e["url"] or name + "/" + e["topic"] + "/report.html")}">{escape(e["title"])}</a>'
            f'{" · " + escape(e["updated"]) if e["updated"] else ""}</li>' for e in rows)
        parts.append(f'<section class="card"><h2>{escape(name)}</h2><p>{escape(known[name]["description"])}</p><ul>{items}</ul></section>')
    body = f'<main><h1>Reports</h1><div class="grid">{"".join(parts)}</div></main>'
    return document_page("en", "Reports", "An index of saved reports by collection.", "dashboard", body, "")
