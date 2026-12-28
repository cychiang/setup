---
title: Overview
description: What setup is, why it exists, and what it can do.
weight: 10
---

setup builds reusable bundles of agent skills and installs them into projects for Claude Code, Codex and Cursor.

A bundle covers one concern, such as finance knowledge or producing PDF reports.
A project combines bundles, for example `base + finance + pdf-reports`.
After `setup init`, any coding agent opened in the project has the skills and instructions it needs.
This works for local agents and for cloud agents that only see a clone of the repo.

## Why setup

**Skills belong to the project.**
setup never writes to `~/.claude`, `~/.agents` or `~/.cursor`.
Each project carries its own skills, so one project cannot change how an agent behaves in another.

**Installs are pinned and reproducible.**
Every bundle has its own version.
Releases are checksummed archives, and the same input always produces the same bytes.
`setup.lock` records each bundle version and a hash of every generated file, so you control when updates happen.

**One source of truth serves three agents.**
Each skill has one real copy in `.agents/skills/`.
Claude Code reaches it through a symlink in `.claude/skills/`.
All bundle instructions live in one managed block of `AGENTS.md`, and `CLAUDE.md` only imports it.

## Architecture

setup has two modes.
In build mode you assemble and release bundles from a catalog repo.
In init mode you install released bundles into a project.
The release archive is the only interface between them.

```mermaid
flowchart TD
  subgraph build["Build mode, in the catalog repo"]
    srcs["sources.yaml and sources.lock<br/>third-party repos, one pinned commit each"]
    own["Your own skills"]
    bun["bundles/NAME/bundle.yaml<br/>skills and instructions"]
    gate{"bundle check<br/>structure and security gate"}
    srcs --> bun
    own --> bun
    bun --> gate
  end
  arc[("Release archive<br/>NAME-VERSION.tar.gz + .sha256<br/>GitHub release or local dir")]
  subgraph init["Init mode, in any project"]
    cli["setup init, add, remove, update"]
    files["Committed project files"]
    lock["setup.lock<br/>versions and hashes"]
    cli --> files
    cli --> lock
  end
  gate -- "bundle release" --> arc
  arc -- "download, verify sha256" --> cli
  files --> agents["Claude Code, Codex, Cursor"]
  lock -- "setup check in CI" --> files
```

Build mode turns skills into checksummed archives, init mode installs them as committed files, and `setup check` holds those files to the lock.
{.diagram-caption}

## Core capabilities

- **Install bundles into a project** with `setup init`, then `add`, `remove` and `update` them later.
- **Catch drift** with `setup check`, which fails when a generated file differs from `setup.lock`.
- **See what is available** with `setup list`, and what is newer with `setup outdated` for one project or `setup versions` for setup itself and every project below a folder.
- **Let the agent manage bundles.** The `base` bundle ships the `setup-workbench` skill, which proposes bundles and runs `setup add` after you confirm.
- **Build your own bundles** from your own skills and individual skills picked from pinned third-party repos.
- **Gate every release** on built-in security checks, with optional Gitleaks and skill-scanner runs.
- **Iterate fast** with dev mode, which builds bundles straight from your working catalog.

Commands never prompt, so agents and CI can run them.

## Current limits

`setup` is young, and some parts are not done yet.
Tracked forks of third-party skills, a review step for third-party changes, MCP servers and hooks in bundles, update notifications and an interactive bundle picker are not done yet.
Archives store fixed file modes, so a script inside a skill loses its executable bit.
