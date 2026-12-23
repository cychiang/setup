---
title: Project layout
description: The files init writes, and which agent reads which file.
weight: 20
---

`setup init` writes a small set of files.
Commit all of them except `setup.local.yaml`.

```text
my-project/
├── setup.yaml               # the catalog and the bundles you chose
├── setup.lock               # versions, checksums, file hashes
├── AGENTS.md                # your text + one setup block
├── CLAUDE.md                # holds the line @AGENTS.md
├── .agents/skills/<name>/   # the only real copy of each skill
└── .claude/skills/<name>    # symlink to ../../.agents/skills/<name>
```

```mermaid
flowchart LR
  claude["Claude Code"] --> cs[".claude/skills/NAME<br/>symlink"]
  cs -. "links to" .-> as[".agents/skills/NAME<br/>real copy"]
  codex["Codex"] --> as
  cursor["Cursor"] --> as
```

```mermaid
flowchart LR
  claude["Claude Code"] --> cm["CLAUDE.md<br/>@AGENTS.md"]
  cm -. "imports" .-> am["AGENTS.md<br/>setup block"]
  codex["Codex"] --> am
  cursor["Cursor"] --> am
```

Each agent reads the same skill copy and the same instructions, Claude Code through a symlink and an import, Codex and Cursor directly.
{.diagram-caption}

## Skills

Each skill has one real copy in `.agents/skills/<name>/`, which Codex and Cursor read.
Claude Code does not load `.agents/skills`, so setup adds a relative symlink per skill in `.claude/skills/`.
Editing a skill through the link edits the `.agents` copy.

setup refuses to write through a symlink it did not create.
On a Windows clone with `core.symlinks=false`, Git checks a link out as a text file, and `setup check` reports it.

## Instructions

`AGENTS.md` is the single source of instructions for all three agents.
setup owns one block between `<!-- setup:begin -->` and `<!-- setup:end -->`.
Each installed bundle's instructions sit inside it under their own heading.
Text outside the block is never changed.

When `AGENTS.md` does not exist, init writes a short template above the block, with Overview, Commands and Conventions headings.
Fill it in. setup writes it once and never tracks it.

`CLAUDE.md` holds only `@AGENTS.md`, so Claude Code loads each instruction once.
If you already have a `CLAUDE.md` without that line, init prepends it once and leaves the rest yours.

AGENTS.md loads into every session, so keep bundle instructions short.
`bundle check` warns when one bundle's instructions pass 15 lines, and init, add, remove and update warn when a project's bundles together add more than 60.

## Configuration and lock

`setup.yaml` names the catalog and the bundles. Init records the catalog it used there.
`setup.lock` records each bundle version and archive checksum, plus a hash of every generated file or the target of every generated link.
`setup.local.yaml` exists only in dev mode. It holds a local path, so init adds it to `.gitignore`.

setup never writes to user scope, such as `~/.claude`, `~/.agents` or `~/.cursor`.
