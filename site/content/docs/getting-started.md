---
title: Getting started
description: Install the binary, give a project its skills, and keep them current.
weight: 20
---

## Install

Pick one. The binary has no runtime dependencies.

```sh
# a verified release archive, installed into ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/cychiang/setup/main/install.sh | sh

# or with Go 1.27 or later
go install github.com/cychiang/setup/cmd/setup@latest

# or from a clone
git clone https://github.com/cychiang/setup.git
cd setup && make build   # writes bin/setup
```

`install.sh` verifies the archive checksum before it installs.
Set `VERSION=v0.1.0` to pin a release and `SETUP_INSTALL_DIR` to change the target directory.
`setup --version` prints the version, commit and build date.

## Initialize a project

Run init from the project root.
Every project gets `base`. Add the domain and type bundles the project needs.

```sh
setup init --bundles base,finance,pdf-reports
setup check   # prints "ok"
```

Commit the result, so a fresh clone or a cloud sandbox works with no install step:

```sh
git add setup.yaml setup.lock .claude .agents AGENTS.md CLAUDE.md
git commit -m "Set up agent bundles"
```

Then open Claude Code, Codex or Cursor in the project. The skills load at session start.

```mermaid
flowchart TD
  start["setup init --bundles base,finance"] --> resolve["Resolve the catalog<br/>dev link, --catalog, setup.yaml,<br/>SETUP_CATALOG, built-in default"]
  resolve --> kind{"What kind of catalog?"}
  kind -- "github:owner/repo<br/>or a folder of archives" --> fetch["Download released archives"]
  fetch --> verify["Verify each sha256 checksum"]
  kind -- "a source catalog folder<br/>(dev mode)" --> devbuild["Build bundles in memory<br/>and run the security gate"]
  verify --> merge["Merge bundles<br/>skill names must be unique"]
  devbuild --> merge
  merge --> edited{"A generated file<br/>edited by hand?"}
  edited -- "yes" --> stop["Stop and name the file<br/>--force overwrites it"]
  edited -- "no" --> skills["Write .agents/skills copies<br/>and .claude/skills links"]
  skills --> instr["Write the AGENTS.md block<br/>and the CLAUDE.md import"]
  instr --> record["Write setup.yaml and setup.lock"]
  record --> note["Print an activation note<br/>listing the new files"]
```

Init resolves a catalog, gets verified bundles, refuses to overwrite hand edits, then writes skills, instructions and the lock.
{.diagram-caption}

Running init again with the same bundles changes nothing.
If an agent runs init partway through a session, read the files in the activation note, or start a new session.

## Change bundles

```sh
setup add diagrams-and-charts
setup remove pdf-reports
```

## Keep bundles current

```sh
setup outdated         # exit code 1 if newer versions exist
setup update           # update all bundles
setup update finance   # update one bundle
setup versions --root ~/Projects   # setup itself and every project below the folder
```

`setup versions` changes nothing. It exits 1 unless every row is `current`, and a check that could not run, for example with no network, is `unknown`.

Before `update`, `add` or `remove` writes anything, it compares every generated file with `setup.lock`.
If you edited a generated file, the command stops and names it.
Move the change into the bundle, or put it outside the managed block, or rerun with `--force` to discard it.

## Guard the project in CI

Add one step to the project's CI:

```sh
setup check
```

It exits 1 and names the file when any generated file differs from `setup.lock`.

## See what is available

```sh
setup list          # bundles, versions, skills
setup list --json   # the same as data, for agents
```

`setup list` also works before init.
To browse every bundle in this catalog, see the [bundle catalog]({{< relref "catalog" >}}).

## Choose a catalog

Without `--catalog`, init uses the built-in default `github:cychiang/setup`.
To use local release archives, pass a folder: `setup init --bundles base,finance --catalog path/to/dist`.
See [catalog resolution]({{< relref "concepts/catalog-resolution" >}}) for the full order.

Anonymous GitHub API calls are limited to 60 an hour per IP.
If `list`, `init`, `update` or `versions` hits the limit, set `GH_TOKEN` or `GITHUB_TOKEN`.
