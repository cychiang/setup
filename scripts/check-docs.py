"""Fail when the docs name a command, flag, bundle or file that does not exist.

Usage: python3 scripts/check-docs.py <setup-binary>
"""
import re
import shlex
import subprocess
import sys
from functools import lru_cache
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BINARY = str(Path(sys.argv[1]).resolve())
GROUPS = ("source", "bundle")
GLOBAL = ("help", "version")
START = r"\s*(?:\$ )?(?:[A-Z_]+=\S+ )*(?:\S*/)?setup "


def output(*args):
    done = subprocess.run([BINARY, *args], capture_output=True, text=True)
    return done.stdout + done.stderr


@lru_cache(None)
def flags(command):
    """The flags a command accepts, or None when there is no such command."""
    if command[0] in GROUPS and not re.search(rf"(?m)^  {' '.join(command)}\b", output("help")):
        return None  # every bundle command prints the same flags, even one that does not exist
    text = output(*command, "--help")
    found = set(re.findall(r"(?m)^  -([a-z-]+)", text))
    return found if text.startswith("Usage of") else None


def commands(text):
    """Each documented setup command, with its line number: shell lines and `setup ...` in prose."""
    shell = False
    for number, line in enumerate(text.splitlines(), 1):
        if line.lstrip().startswith("```"):
            shell = not shell and line.strip()[3:] in ("sh", "bash", "shell", "console")
        elif shell:
            for part in re.split(r"&&|\|\||;| \| ", line.split(" #")[0]):
                if re.match(START, part):
                    yield number, re.sub(START, "setup ", part, count=1)
        elif not shell:
            for code in re.findall(r"`(setup [^`]+)`", line):
                yield number, code


def check_command(line):
    try:
        words = shlex.split(re.sub(r"[\[\]]|\.\.\.", " ", line.replace("\\|", "|")))[1:]
    except ValueError:
        return None
    if not words or words[0] in GLOBAL or not re.fullmatch(r"[a-z][a-z-]*", words[0]):
        return None
    if words[0] in GROUPS and len(words) < 2:
        return None
    command = tuple(words[: 2 if words[0] in GROUPS else 1])
    known = flags(command)
    if known is None:
        return f"no such command: setup {' '.join(command)}"
    unknown = [w for w in words if re.match(r"--?[a-z]", w) and w.lstrip("-").split("=")[0] not in known]
    return f"setup {' '.join(command)} has no {', '.join(unknown)}" if unknown else None


def main():
    problems = []
    pages = [ROOT / "README.md", *sorted((ROOT / "docs").glob("*.md")), *sorted((ROOT / "site/content").rglob("*.md")),
             *sorted((ROOT / "bundles").glob("*/instructions/*.md")), *sorted((ROOT / "bundles").glob("*/skills/*/SKILL.md"))]
    count = 0
    for page in pages:
        text, name = page.read_text(encoding="utf-8"), page.relative_to(ROOT)
        for number, line in commands(text):
            count += 1
            problem = check_command(line)
            if problem:
                problems.append(f"{name}:{number}: {problem}")
        prose = re.sub(r"(?s)```.*?```|`[^`\n]+`", "", text)
        for target in re.findall(r"\]\(([^)\s]+)(?: \"[^\"]*\")?\)", prose):
            path = target.split("#")[0]
            if path and not re.match(r"[a-z]+:|/|\{", path) and not (page.parent / path).exists():
                problems.append(f"{name}: broken link: {target}")
    readme = (ROOT / "README.md").read_text(encoding="utf-8")
    table = readme.partition("## Bundles in this catalog")[2].partition("\n## ")[0]
    listed = {n for row in re.findall(r"(?m)^\| (`.*?) \|", table) for n in re.findall(r"`([^`]+)`", row)}
    real = {p.parent.name for p in (ROOT / "bundles").glob("*/bundle.yaml")}
    problems += [f"README.md: bundle {n} is missing from the table" for n in sorted(real - listed)]
    problems += [f"README.md: bundle {n} does not exist" for n in sorted(listed - real)]
    reference = (ROOT / "site/content/docs/cli.md").read_text(encoding="utf-8")
    for name in re.findall(r"(?m)(?:^|\s)\s((?:source |bundle )?[a-z]+)(?= [<\[-])", output("help")):
        if f"`setup {name} " not in reference:
            problems.append(f"site/content/docs/cli.md: setup {name} is missing")
    if count < 50:
        problems.append(f"found only {count} documented commands, so this check is not reading the docs")
    print("\n".join(problems) or f"docs ok: {count} commands in {len(pages)} pages")
    sys.exit(bool(problems))


if __name__ == "__main__":
    main()
