#!/usr/bin/env python3
"""Check, render and file short visual reports. Standard library only.

A report is one Markdown file. The library is a folder of collections, at
~/reports or $REPORTS_HOME:  <collection>/<topic>/report.md
"""
import argparse
import datetime
import json
import os
import re
import subprocess
import sys
import tempfile
import time
from pathlib import Path

sys.dont_write_bytecode = True  # a cache here would count as a hand edit in `setup check`

import document  # noqa: E402
import render  # noqa: E402

SLUG = re.compile(r"[a-z0-9]+(-[a-z0-9]+)*")
PAGE_URL = re.compile(r"https://[^\s()<>\"]+")
SIMILAR = 0.55
TLDR = {"answer": 40, "points": 5, "total": 100}
STOP = set("a an and are as at be by can do does for from how i in is it me my of on or our should "
           "that the this to was we what when which why with you your 的 了 嗎 是 在".split())


def fail(message):
    sys.exit(f"error: {message}")


def root():
    return Path(os.environ.get("REPORTS_HOME") or Path.home() / "reports").expanduser()


def load(path):
    try:
        return document.parse(Path(path).read_text(encoding="utf-8"))
    except document.ReportError as error:
        sys.exit("\n".join(f"{path}: {p}" for p in error.problems))
    except UnicodeDecodeError:
        fail(f"{path} is not UTF-8 text")


def checked(path):
    report = load(path)
    errors, warnings = document.check(report, Path(path).resolve().parent)
    for w in warnings:
        print(f"{path}: note: {w}", file=sys.stderr)
    if errors:
        sys.exit("\n".join(f"{path}: {e}" for e in errors))
    return report


def write(path, text):
    path = Path(path)
    if path.exists() and path.read_text(encoding="utf-8") == text:
        return
    temporary = path.with_name(path.name + ".tmp")
    temporary.write_bytes(text.encode("utf-8"))
    os.replace(temporary, path)


def details(path):
    """The key: value lines between the two --- lines of a Markdown file."""
    found = {}
    lines = path.read_text(encoding="utf-8").splitlines()
    for line in lines[1:] if lines and lines[0].strip() == "---" else []:
        if line.strip() == "---":
            break
        key, sep, value = line.partition(":")
        if sep:
            found[key.strip()] = value.strip()
    return found


def collections():
    found = {}
    for path in sorted(root().glob("*/COLLECTION.md")):
        d = details(path)
        found[path.parent.name] = {"description": d.get("description", ""), "publish": d.get("publish", "ask")}
    return found


def read_json(path):
    try:
        return json.loads(Path(path).read_text(encoding="utf-8"))
    except ValueError as error:
        fail(f"{path} is not valid JSON: {error}")


def pages():
    path = root() / "pages.json"
    return read_json(path) if path.exists() else []


def entries():
    found = []
    for path in sorted(root().glob("*/*/report.md")):
        d = details(path)
        found.append({"collection": path.parent.parent.name, "topic": path.parent.name, "title": d.get("title", ""),
                      "question": d.get("question", ""), "tags": d.get("tags", ""), "updated": d.get("updated", ""),
                      "url": d.get("published", ""), "path": str(path)})
    linked = {e["url"] for e in found if e["url"]}
    for page in pages():
        if page["url"] not in linked:
            found.append({"question": "", "topic": "", "path": "", "tags": "", "updated": "", **page})
    return found


def tokens(text):
    text = text.lower()
    words = {w for w in re.findall(r"\d+(?:\.\d+)+|[a-z0-9]+", text) if w not in STOP}
    for run in re.findall(f"[{document.CJK}]+", text):
        words |= {run[i:i + 2] for i in range(len(run) - 1)} or {run}
    return words


def matches(word, have):
    """True for the same word, another form of it, or one Chinese character inside a pair."""
    if word in have:
        return True
    if len(word) == 1 and not word.isascii():
        return any(word in h for h in have)
    return any(min(len(word), len(h)) >= 4 and (word.startswith(h) or h.startswith(word)) for h in have if h.isascii())


def search(query):
    """Entries that share words with the query, best first. The score is the share of query words found."""
    wanted, scored = tokens(query), []
    for entry in entries():
        have = tokens(" ".join(entry[k] for k in ("title", "question", "tags", "topic")))
        hits = sum(matches(w, have) for w in wanted)
        if hits:
            scored.append((hits / len(wanted), entry))
    return sorted(scored, key=lambda x: (-x[0], x[1]["title"]))


def near_duplicates(title, topic):
    """Entries whose title and topic share most of their words. Questions are too alike to compare."""
    new, found = tokens(f"{title} {topic.replace('-', ' ')}"), []
    for entry in entries():
        have = tokens(f"{entry['title']} {entry['topic'].replace('-', ' ')}")
        score = 2 * sum(matches(w, have) for w in new) / (len(new) + len(have) or 1)
        if score >= SIMILAR:
            found.append((score, entry))
    return sorted(found, key=lambda x: (-x[0], x[1]["title"]))


def show(score, entry):
    print(f"{score:.2f}  {entry['collection']}/{entry['topic'] or '(page)'}  {entry['title']}")
    for key in ("path", "url"):
        if entry[key]:
            print(f"      {entry[key]}")


def git(*args):
    command = ["git", "-C", str(root()), *args]
    try:
        for _ in range(20):
            done = subprocess.run(command, capture_output=True, text=True)
            if "index.lock" not in done.stderr:
                break
            time.sleep(0.1)
        return done
    except FileNotFoundError:
        return subprocess.CompletedProcess(command, 1, "", "git is not installed")


def commit(message, *paths):
    if not (root() / ".git").exists():
        return
    add = git("add", "--", *paths)
    result = add if add.returncode else git("commit", "-q", "-m", message, "--", *paths)
    if result.returncode and "nothing" not in result.stdout and "no changes" not in result.stdout:
        print(f"warning: saved, but Git did not record it: {(result.stderr or result.stdout).strip()}", file=sys.stderr)


def write_index():
    known, listed = collections(), entries()
    lines = ["# Reports", ""]
    for name in sorted(known):
        lines += [f"## {name}", "", known[name]["description"], ""]
        for e in sorted((e for e in listed if e["collection"] == name), key=lambda e: (e["topic"], e["title"])):
            link = e["url"] or f"{name}/{e['topic']}/report.html"
            title = re.sub(r"([\\\[\]<>`])", r"\\\1", e["title"])
            lines.append(f"- [{title}]({link})" + (f", {e['updated']}" if e["updated"] else ""))
        lines.append("")
    write(root() / "INDEX.md", "\n".join(lines))
    write(root() / "index.html", render.index_page(known, listed))


def need_library():
    if not root().is_dir():
        fail(f"no library at {root()}; run: report.py init")


def need_collection(name):
    if name not in collections():
        fail(f"no collection {name!r}; run: report.py collections. Ask the user before you add one.")


def slug(value):
    if not SLUG.fullmatch(value):
        fail(f"{value!r} must be lowercase letters, digits and hyphens")
    return value


def cmd_init(_):
    root().mkdir(parents=True, exist_ok=True)
    if not (root() / ".git").exists() and git("init", "-q").returncode:
        print("warning: no Git here, so old versions are not kept", file=sys.stderr)
    write_index()
    commit("Update index", "INDEX.md", "index.html")
    print(root())


def cmd_collections(_):
    need_library()
    for name, c in collections().items():
        print(f"{name}\tpublish={c['publish']}\t{c['description']}")


def cmd_new_collection(a):
    need_library()
    path = root() / slug(a.name) / "COLLECTION.md"
    if path.exists():
        fail(f"{path} exists; edit it instead")
    path.parent.mkdir(exist_ok=True)
    write(path, f"---\nname: {a.name}\ndescription: {' '.join(a.description.split())}\npublish: {a.publish}\n---\n")
    write_index()
    commit(f"Add collection {a.name}", str(path.relative_to(root())), "INDEX.md", "index.html")
    print(path)


def cmd_find(a):
    need_library()
    found = search(a.query)[:8]
    if not found:
        print("no match")
    for score, entry in found:
        show(score, entry)


def cmd_new(a):
    need_library()
    need_collection(a.collection)
    title, question = " ".join(a.title.split()), " ".join(a.question.split())
    folder = root() / a.collection / slug(a.topic)
    if (folder / "report.md").exists():
        fail(f"{folder / 'report.md'} exists; update that report")
    similar = near_duplicates(title, a.topic)
    if similar and not a.distinct:
        for score, entry in similar[:5]:
            show(score, entry)
        fail("similar work exists; update it, or ask the user and rerun with --distinct")
    folder.mkdir(parents=True, exist_ok=True)
    write(folder / "report.md", "---\n" + "".join(f"{k}: {v}\n" for k, v in (
        ("title", title), ("question", question), ("collection", a.collection), ("topic", a.topic),
        ("lang", a.lang), ("style", a.style), ("tags", ""), ("updated", a.date), ("sources", "source.md"))) + "---\n\n")
    print(folder / "report.md")


def cmd_check(a):
    for path in a.files:
        checked(path)
        print(f"{path}: ok")


def cmd_render(a):
    report = load(a.file)
    if a.style:
        report.meta["style"] = a.style
    errors, warnings = document.check(report, Path(a.file).resolve().parent)
    for w in warnings:
        print(f"note: {w}", file=sys.stderr)
    if errors:
        sys.exit("\n".join(f"{a.file}: {e}" for e in errors))
    write_page(a.out or Path(a.file).with_suffix(".html"), render.page(report))


def write_page(out, html):
    if Path(out).suffix != ".html":
        fail("the --out file must end in .html")
    write(out, html)
    print(out)


def cmd_styles(a):
    path = Path(a.file) if a.file else Path(__file__).resolve().parent.parent / "sample" / "report.md"
    report = load(path)
    report.meta["style"] = "brief"
    errors, _ = document.check(report, path.resolve().parent)
    if errors:
        sys.exit("\n".join(f"{path}: {e}" for e in errors))
    suggested = render.suggest(report, a.reader) if a.file else None
    write_page(a.out or Path(tempfile.mkdtemp(prefix="report-styles-")) / "index.html", render.demo_page(report, suggested))
    words = render.DEMO["en"]
    if suggested:
        print(f"suggested: {suggested}, because {words['reasons'][suggested]}")
    for style, text in words["about"].items():
        missing = style == "map" and not report.blocks("flow")
        print(f"{style}: {'needs a flow block' if missing else text}")


def in_place(file):
    """The checked report, once it is known to sit where its details say it belongs."""
    need_library()
    path = Path(file).resolve()
    report = checked(path)
    place = root().resolve() / report.meta["collection"] / report.meta["topic"] / "report.md"
    if path != place:
        fail(f"collection and topic say this belongs at {place}")
    need_collection(report.meta["collection"])
    return path, report


def cmd_save(a):
    path, report = in_place(a.file)
    write(path.with_suffix(".html"), render.page(report))
    write_index()
    commit(report.meta.get("changed") or f"Save {report.meta['topic']}",
           str(path.parent.relative_to(root().resolve())), "INDEX.md", "index.html")
    print(path.with_suffix(".html"))
    print(f"publish: {collections()[report.meta['collection']]['publish']}")
    print(f"page: {report.meta.get('published') or 'none yet'}")


def cmd_link(a):
    if not PAGE_URL.fullmatch(a.url):
        fail("the link must be one https:// address")
    _, report = in_place(a.file)
    text = Path(a.file).read_text(encoding="utf-8")
    if "published" in report.meta:
        text = re.sub(r"(?m)^\s*published\s*:.*$", lambda _: f"published: {a.url}", text, count=1)
    else:
        text = re.sub(r"(?m)^(\s*sources\s*:)", lambda m: f"published: {a.url}\n{m[1]}", text, count=1)
    write(a.file, text)
    cmd_save(a)


def cmd_import(a):
    need_library()
    known, added = collections(), read_json(a.file)
    if not isinstance(added, list):
        fail("the file must hold a JSON list of pages")
    seen = {p["url"]: p for p in pages()}
    for page in added:
        if not isinstance(page, dict) or not all(page.get(k) for k in ("title", "url", "collection")):
            fail(f"each page needs title, url and collection: {page}")
        kept = {k: page[k] for k in ("title", "url", "collection", "tags", "updated") if k in page}
        if not all(isinstance(v, str) for v in kept.values()):
            fail(f"every value must be text: {page}")
        if page["collection"] not in known:
            fail(f"no collection {page['collection']!r} for {page['title']!r}")
        if not PAGE_URL.fullmatch(page["url"]):
            fail(f"not an https address: {page['url']}")
        seen[page["url"]] = {**kept, "title": " ".join(page["title"].split())}
    write(root() / "pages.json", json.dumps(sorted(seen.values(), key=lambda p: p["url"]), ensure_ascii=False, indent=2) + "\n")
    write_index()
    commit("Import pages", "pages.json", "INDEX.md", "index.html")
    print(f"{len(seen)} pages in the index")


def cmd_tldr(_):
    lines = [x.strip() for x in sys.stdin.read().strip().split("\n") if x.strip()]
    if not lines:
        fail("nothing to check")
    points = lines[1:]
    problems = []
    if re.match(r"([-*#|>]|\d+\. )", re.sub(r"^\*\*", "", lines[0])):
        problems.append("start with one plain sentence that answers the question")
    if document.size(lines[0]) > TLDR["answer"]:
        problems.append(f"the answer is {document.size(lines[0])} words, the limit is {TLDR['answer']}")
    if any(not x.startswith("- ") for x in points):
        problems.append("after the answer, use only '- ' points")
    if len(points) > TLDR["points"]:
        problems.append(f"there are {len(points)} points, the limit is {TLDR['points']}")
    total = sum(document.size(x) for x in lines)
    if total > TLDR["total"]:
        problems.append(f"it is {total} words, the limit is {TLDR['total']}")
    if problems:
        sys.exit("\n".join(f"error: {p}" for p in problems))
    print(lines[0] + ("\n\n" + "\n".join(points) if points else ""))


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = p.add_subparsers(required=True, metavar="command")

    def command(name, run, text):
        c = sub.add_parser(name, help=text, description=text)
        c.set_defaults(run=run)
        return c

    command("init", cmd_init, "create the library and its index")
    command("collections", cmd_collections, "list collections and what belongs in each")
    c = command("new-collection", cmd_new_collection, "add a collection the user approved")
    c.add_argument("name")
    c.add_argument("--description", required=True, help="what belongs here and what does not")
    c.add_argument("--publish", choices=("auto", "ask"), default="ask")
    c = command("find", cmd_find, "find reports and pages on a topic")
    c.add_argument("query")
    c = command("new", cmd_new, "start a report; refuses when similar work exists")
    c.add_argument("--collection", required=True)
    c.add_argument("--topic", required=True, help="folder name, such as idle-cpu")
    c.add_argument("--title", required=True)
    c.add_argument("--question", required=True)
    c.add_argument("--lang", choices=("en", "zh"), default="en")
    c.add_argument("--style", choices=document.STYLES, default="brief")
    c.add_argument("--date", default=datetime.date.today().isoformat(), help=argparse.SUPPRESS)
    c.add_argument("--distinct", action="store_true", help="the user agreed this is a separate topic")
    c = command("check", cmd_check, "check limits, structure and numbers")
    c.add_argument("files", nargs="+")
    c = command("render", cmd_render, "check, then write the HTML page")
    c.add_argument("file")
    c.add_argument("--style", choices=document.STYLES, help="try another style without editing the file")
    c.add_argument("--out")
    c = command("styles", cmd_styles, "suggest a style and write one page that shows the report in each")
    c.add_argument("file", nargs="?", help="a report; leave out to show a built-in sample")
    c.add_argument("--for", dest="reader", choices=("me", "others"), default="me", help="who will read it")
    c.add_argument("--out")
    c = command("save", cmd_save, "check, render, index and record a report in the library")
    c.add_argument("file")
    c = command("link", cmd_link, "record where a report is published, then save it")
    c.add_argument("file")
    c.add_argument("url")
    c = command("import", cmd_import, "index existing pages from a JSON list of title, url and collection")
    c.add_argument("file")
    command("tldr", cmd_tldr, "check a short summary read from standard input")
    a = p.parse_args()
    try:
        a.run(a)
    except OSError as error:
        fail(f"{error.filename}: {error.strerror}")
    except UnicodeError:
        fail("the text is not valid UTF-8")


if __name__ == "__main__":
    main()
