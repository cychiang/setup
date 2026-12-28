---
title: CLI reference
description: Every setup command and flag.
weight: 80
---

This page mirrors `setup help`.
Commands never prompt. Flags can come before or after positional arguments.

## Init mode

Run these in a project.

| Command | What it does |
|---|---|
| `setup init --bundles a,b [--catalog <dir\|github:owner/repo>] [--json] [--force]` | Installs the bundles and writes the project files. `--catalog` with a source catalog folder enters dev mode. |
| `setup add <bundle>...` | Adds bundles to the project. |
| `setup remove <bundle>...` | Removes bundles from the project. |
| `setup list [--json] [--catalog <dir\|github:owner/repo>]` | Lists the bundles in the project's catalog, with what is installed. Works before init. |
| `setup outdated [--json]` | Lists newer bundle versions. Exits 1 if any exist. |
| `setup versions [--root <dir>] [--catalog <dir>] [--json]` | Compares setup, every project's bundles below a folder and, in a catalog checkout, unreleased bundles, upstream pins and tools with their newest versions. Changes nothing. Exits 1 unless everything is current; a check that could not run is `unknown`. |
| `setup update [<bundle>...] [--force]` | Updates all bundles, or the ones named. |
| `setup check [--json]` | Exits 1 when a generated file differs from `setup.lock`, or while dev bundles are in the lock. |
| `setup link <source-catalog-dir>` | Dev mode. Builds bundles from a local catalog. `init --catalog <dir>` does the same. |
| `setup unlink [--catalog <dir\|github:owner/repo>] [--force]` | Leaves dev mode and reinstalls released bundles. |

`add`, `remove` and `update` also accept `--catalog`, `--force` and `--json`.
`--force` overwrites hand-edited generated files.
`--yes` is accepted for compatibility and does nothing, because commands never prompt.

## Build mode

Run these in a clone of the catalog repo. They read `./bundles` unless you pass `--catalog <dir>`.

| Command | What it does |
|---|---|
| `setup source add <name> <git-url>` | Registers a third-party repo in `sources.yaml`. |
| `setup source sync [<name>]` | Fetches a source, or every source, and pins its commit in `sources.lock`. |
| `setup skills [--source <name>] [--query <text>] [--json] [--markdown]` | Lists skills you can add, with the REF to pass to `bundle add`. |
| `setup bundle list [--json]` | Lists bundles by layer, with their skills. |
| `setup bundle new <name> --layer base\|domain\|type` | Creates a bundle folder. |
| `setup bundle add <bundle> <source>/<path>` | Adds a skill from a registered source. |
| `setup bundle add <bundle> --local <name>` | Adds a skill from `bundles/<bundle>/skills/<name>/`. |
| `setup bundle remove <bundle> <skill>` | Removes a skill reference. A local skill folder stays on disk. |
| `setup bundle check [<bundle>] [--json]` | Checks structure and runs the security gate. |
| `setup bundle release [<bundle>...] [--publish] [--out dist] [--allow-missing-scanners]` | Writes a reproducible archive and checksum for each named bundle, or every bundle when none is named. `--publish` also creates the GitHub releases that do not exist yet and skips versions already published with the same content. |

## Other

| Command | What it does |
|---|---|
| `setup version` | Prints the version, commit and build date. `setup --version` does the same. |
| `setup help` | Prints the command summary. |

## Environment

| Variable | Effect |
|---|---|
| `SETUP_CATALOG` | Catalog to use when no flag, dev link or `setup.yaml` names one. |
| `SETUP_HOME` | Folder for the third-party source cache, kept in its `sources` subfolder. Defaults to `~/.setup`. |
| `GH_TOKEN`, `GITHUB_TOKEN` | Raise the GitHub API rate limit for `list`, `init`, `update` and `versions`. |
| `COLUMNS` | Width for the `list`, `skills` and `bundle list` tables. |
