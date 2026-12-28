# setup

> [!WARNING]
> **Experimental.** This is a personal project for exploring how to manage agent skills. Commands, file formats and bundle contents may change without notice or migration, and there is no stable release yet. Review any skill before you let an agent use it, especially third-party ones. Use at your own risk.

`setup` builds reusable bundles of agent skills and installs them into projects for Claude Code, Codex and Cursor.

A bundle covers one concern, such as finance knowledge or producing PDF reports. A project combines bundles, for example `base + finance + pdf-reports`. After `setup init`, any coding agent opened in the project has the skills and instructions it needs. This works for local agents and for cloud agents that only see a clone of the repo.

## How it works

`setup` has two modes. A release archive connects them.

```
 BUILD MODE (your machine)                 INIT MODE (any agent, any sandbox)
 register sources, pick skills             setup init --bundles base,finance,...
 bundle check (names, pins, security)        -> download released archives
 bundle release ── finance-0.1.0.tar.gz ──▶  -> verify checksums
                                             -> write skills + AGENTS.md, CLAUDE.md
                                             -> setup.lock
```

- **Bundles** belong to one of three layers. `base` goes into every project. A **domain** bundle holds subject knowledge, such as `finance`. A **type** bundle covers a way of working, such as `pdf-reports`. A project uses `base` plus any number of domain bundles and any number of type bundles.
- **Skills** in a bundle are either your own or individual skills picked from registered third-party repos. Every third-party source is pinned to one commit, which all bundles share.
- **Releases** are reproducible `.tar.gz` archives with a checksum. A security gate must pass before a release is written.
- **Projects** get one real copy of each skill in `.agents/skills/` (Codex and Cursor) and a symlink to it in `.claude/skills/` (Claude Code). Instructions go into one managed block in `AGENTS.md`, the single source for every agent. The rest of `AGENTS.md` is yours. `CLAUDE.md` holds only an `@AGENTS.md` import, so Claude Code loads each instruction once. Everything is pinned in `setup.lock`. Commit these files, so that a fresh clone works with no install step.
- **Nothing is written at user scope.** `setup` never touches `~/.claude`, `~/.agents` or `~/.cursor`, so projects cannot affect each other.

## Install

Pick one. `setup --version` prints the version, commit and build date.

```sh
go install github.com/cychiang/setup/cmd/setup@latest    # needs Go 1.27 or later
```

```sh
curl -fsSL https://raw.githubusercontent.com/cychiang/setup/main/install.sh | sh
```

`install.sh` downloads a release archive, verifies its checksum and installs `setup` into `~/.local/bin`. Set `VERSION=v0.1.0` to pin a release and `SETUP_INSTALL_DIR` to change the target. No credentials are needed. `install.sh` also reads `GITHUB_TOKEN` or `GH_TOKEN` if set, which raises the GitHub API rate limit.

To build from a clone:

```sh
git clone git@github.com:cychiang/setup.git
cd setup
make build        # writes bin/setup
make install      # or install into your GOBIN
```

The binary has no runtime dependencies.

## Develop

`make help` lists the targets. You need Go, git, tar and a POSIX shell. `make e2e` and `make docs-check` also need Python 3, and `make site` needs npm.

| Command | What it does |
|---|---|
| `make build` | Builds `bin/setup` with the version stamped in. |
| `make run ARGS="check --json"` | Builds and runs `bin/setup` with those arguments. |
| `make test` | Runs the unit and in-process end-to-end tests. |
| `make lint` | Checks gofmt, runs `go vet` and staticcheck. |
| `make docs-check` | Checks the documented commands, flags, bundles and links against the code. |
| `make vuln` | Runs govulncheck. |
| `make e2e` | Replays the whole workflow against the real catalog in `bundles/`: sync, check, release, init, drift, update. Needs network access to GitHub. |
| `make dist VERSION=v0.1.0` | Cross-compiles release archives and `checksums.txt` into `dist/`. |
| `make release VERSION=v0.1.0` | Runs the tests, builds `dist/`, and publishes a GitHub release with `gh`. |
| `make clean` | Removes `bin/` and `dist/`. |

CI runs `lint`, `docs-check`, `test` (Linux and macOS), `vuln` and `e2e` on every pull request. Pushing a tag such as `v0.1.0` runs the tests and publishes the release archives, and `make release VERSION=v0.1.0` does the same from your machine. Bundle releases use tags like `finance/v0.1.0` and do not trigger a tool release.

## Quick start

To build the bundles and initialize a project from the local archives:

```sh
cd setup
setup bundle check                      # validate every bundle
setup bundle release --out dist --allow-missing-scanners   # every bundle; name some to build only those

cd ~/Projects/my-report-project
setup init --bundles base,finance,pdf-reports --catalog ~/path/to/setup/dist
setup check                             # prints "ok"
```

Open Claude Code, Codex or Cursor in the project. The skills are available from the first turn.

Without `--catalog`, init uses `SETUP_CATALOG` if it is set, and otherwise the built-in default `github:cychiang/setup`. Bundles must be published there before the default works. `setup bundle release --publish` publishes every bundle whose version has no release yet and skips the ones already published, so it is safe to rerun.

To see which third-party skills you can add, and which bundles exist:

```sh
setup skills --source anthropic-kwp --query finance   # REF, NAME, USED BY, DESCRIPTION
setup skills --markdown > skills.md                   # full catalog as a Markdown table
setup bundle list                                     # bundles by layer, with their skills
setup bundle add <bundle> <REF>                       # paste a REF from the list
setup list                                            # bundles in the project's catalog, and which are installed
setup list --json                                     # the same as data, for agents
setup versions --root ~/Projects                      # setup, every project below the folder, and their newest versions
```

`setup skills` lists every skill in each pinned source plus your own local skills. `--json` gives the full data.

For the full walkthrough, which covers writing your own bundle, updates, CI and cloud agents, read [docs/guide.md](docs/guide.md).

## Iterate on bundles with dev mode

A released bundle only reaches a project after a release, a version bump and `setup update`. To try edits right away, link a project to your working catalog:

```sh
cd ~/Projects/my-report-project
setup init --catalog ~/path/to/setup/bundles   # or `setup link <dir>` in an initialized project
# edit a skill under bundles/, then:
setup update                                   # rebuilds from your checkout
setup unlink                                   # back to released bundles (the default catalog, or --catalog <dist>)
```

The link lives in `setup.local.yaml`, which init adds to `.gitignore`. Dev builds run the same security gate as a release and use the third-party commits pinned in `sources.lock`. The lock marks them `source: dev`, so `setup check` fails until you run `setup unlink`, and a dev-built install can't be committed by accident. The tool only reads your catalog. Releases stay the only way to share.

## Bundles in this catalog

| Bundle | Layer | What it gives the agent |
|---|---|---|
| `base` | base | `setup-workbench`, a skill for adding, removing and updating bundles from inside the agent. `scratch-space`, one hidden place per project for worktrees, clones and binaries, with a tool that lists and deletes them. Also general conventions. |
| `finance` | domain | `money-precision` (decimals, rounding, currency) and `financial-statements` (adapted from `anthropics/knowledge-work-plugins`, Apache-2.0). |
| `concise-explaining` | type | Answers that lead with the result and leave out filler, and `explaining-problems` for bugs, fixes, incidents and decisions in an order a reader can trust. |
| `diagrams-and-charts` | type | Choosing and drawing the right diagram or chart, with labelled units and sourced data, and `proving-improvements` for before and after measurements with spread and a noise check. |
| `pdf-reports` | type | Structured PDF reports with cited sources, built with Typst. Suggests `diagrams-and-charts`. |
| `visual-reports` | type | `report`, a one-page visual report made from Markdown by a bundled script that checks length, structure and numbers, in four styles that it can demo and suggest from, filed in a searchable library at `~/reports`. Also `tldr`, a summary held to a fixed length. Needs Python 3.9 or later. Suggests `concise-explaining` and `diagrams-and-charts`. |
| `delivering-changes` | type | `delivering-a-change`, a workflow from request to handover: agree on the goal, build, check, update the docs, independent review, fix, hand over, then clean up branches after a merge without losing unmerged work. A typo fix takes a short path. Suggests `tdd`. |
| `data-analysis` | type | `data-collection` (raw data kept unchanged, every source recorded, fetch and clean scripts), plus `explore-data`, `statistical-analysis` and `validate-data` from `anthropics/knowledge-work-plugins` (Apache-2.0). Suggests `diagrams-and-charts` and `pdf-reports`. |
| `pstack` | type | Shape B of pstack from `backnotprop/pstack` (MIT), 29 skills: the 24 `principle-*` skills, `unslop`, `technical-writing`, `tdd`, `benchmark-checklist` and `typescript-best-practices`. These skills do not load on their own, so the AGENTS.md block names when to read each one, for example the core principles before the first edit and `unslop` before writing a doc. |
| `tdd` | type | `test-driven-development` from `obra/superpowers` (MIT). |
| `playwright` | type | `playwright-cli`, Microsoft's official agent skill for browser automation and Playwright tests (Apache-2.0). Matches `@playwright/cli` 0.1.27. |
| `mobile-testing` | type | `maestro`, end-to-end tests for iOS and Android apps with the Maestro CLI, written from the Maestro docs (Apache-2.0), with a release gate on the commit that passed. `app-store-media`, App Store screenshots and previews that are the same every run and checked before upload. |
| `credentials` | type | `onepassword`, credentials from one 1Password vault that the user picks. A bundled script lists names and passes secrets to programs without showing their values. Needs Python 3.9 or later and the 1Password CLI. |
| `godot` | domain | 16 Godot 4.8 skills from `gamedev-skills/awesome-gamedev-agent-skills` (Apache-2.0): GDScript, scenes, physics, tilemaps, 3D, UI, audio, shaders, export, headless tests, C# and multiplayer. |
| `game-design` | domain | 9 engine-neutral game design skills from the same source: game feel, level design, cameras, AI, procedural generation, saves, dialogue, game UI and input. |
| `platformer`, `rpg`, `roguelike`, `puzzle` | type | One genre skill each from the same source. Each suggests `godot` and `game-design`. |

## Repository layout

```
cmd/setup/   main package of the setup binary
internal/    the Go packages behind it
bundles/     the catalog: sources.yaml, sources.lock, security-allow.yaml, one folder per bundle
docs/        design.md (decisions and formats), guide.md (step-by-step usage)
site/        the website, built with Hugo
scripts/     release, end-to-end and docs checks
install.sh   installer for release archives
Makefile     build, test, lint, e2e and dist targets
go.mod       Go module github.com/cychiang/setup
```

## Status

The following are not done yet:

- tracked forks of third-party skills
- a review step for third-party changes
- MCP servers and hooks in bundles
- update notifications
- an interactive bundle picker

Known gaps:

- The external scanners (Gitleaks, skill-scanner) are optional. They have not been run as part of a release yet.
- Archives store fixed file modes, so a script inside a skill loses its executable bit.

See [docs/design.md](docs/design.md) for the full design and the roadmap.
