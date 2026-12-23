# setup: design

`setup` is a tool for building reusable bundles of agent skills and for initializing projects from those bundles. A bundle is a curated set of skills and instructions for one concern. A project combines several bundles, for example `base + finance + pdf-reports`. Once a project is initialized, any coding agent that opens it, local or cloud, has everything it needs.

This document holds the concepts, the decisions with their reasons, and the file formats. The first decisions come from a design interview on 2026-11-26/27. For commands and flags, run `setup help` or read the [CLI reference](../site/content/docs/cli.md). For the bundles, read the table in the [README](../README.md#bundles-in-this-catalog).

## Goals

- Build bundles from existing skills: your own skills plus individual skills picked from third-party repos.
- Initialize any project from a set of bundles, in any agent, including cloud sandboxes.
- Keep projects pinned, isolated from each other, and easy to update.
- Support Claude Code, Codex and Cursor.

## Not done yet

The following are deferred:

- Tracked forks with three-way merge.
- `source approve`, a step where you review new or changed third-party skills before bundles can use them.
- Agent-assisted research for new sources.
- MCP servers and hooks. The bundle format reserves `mcp/` and `hooks/` folders, but the tool ignores them.
- Session-start update notification and update PRs.
- Setup snippets for each agent's pre-session setup step.
- `agent` workspace bundles and repo creation.
- The interactive picker. Bundles are chosen through flags only.
- An LLM judge as part of the security scan.

## Concepts

### Bundle

A bundle is a folder in the catalog. It describes exactly one concern and belongs to one layer:

| Layer | Meaning | Test |
|---|---|---|
| `base` | Included in every project. | Would you want it regardless of the subject or the kind of work? |
| `domain` | Knowledge about a subject, such as finance. | Would you still want it if you switched from a notebook to a service? |
| `type` | A way of working, such as producing PDF reports. | Would you still want it if you switched domains? |

A project takes `base` plus any number of domain bundles plus any number of type bundles.

A bundle contains:

- **Skills.** These are SKILL.md folders. A skill is either one you wrote (stored in the bundle) or a reference to a skill in a registered third-party source, pinned through `sources.lock`.
- **Instructions.** These are Markdown snippets that are compiled into AGENTS.md.
- **`mcp/` and `hooks/`.** These folders are reserved and not packed into releases.

A bundle never includes another bundle. A bundle can list `suggests`, which names other bundles that pair well with it (for example, `pdf-reports` suggests `diagrams-and-charts`). This is advice only: the workbench skill mentions the suggestion, and nothing is installed automatically.

### Catalog

The catalog is the folder of bundles plus `sources.yaml` (the registered sources) and `sources.lock` (one pinned commit for each source, shared by every bundle). Because bundles share one pin for each source, two bundles can never disagree about the version of a source.

The tool finds the catalog only through a setting (`--catalog` or a config file). It never uses a path relative to its own location. For now, the catalog lives in this repo under `bundles/`.

### Two modes

```
 BUILD MODE (your machine)                  INIT MODE (any agent, any sandbox)
 source add / sync                          setup init --bundles base,finance,...
 bundle new / add / remove                    -> download released archives
 bundle check (names, pins, rules, scan)      -> verify checksums
 bundle release ──── finance/v1.0.0 ────▶     -> merge, then write files per agent
                    (self-contained archive)  -> setup.lock
```

The released archive is the only interface between the two modes. For released bundles, init mode has no knowledge of sources, forks or scanners. Dev mode is the exception: it runs the build code inside the project (decisions 25 to 27).

## Decisions

| # | Decision | Reason |
|---|---|---|
| 1 | Support Claude Code, Codex and Cursor. | You use all three. |
| 2 | Bundles mix your own skills with individual skills picked from third-party sources. | You need to reuse existing skills and fill the gaps with your own. |
| 3 | Tracked forks keep a record of their upstream (deferred). | You can see when you fall behind upstream without having to merge patches into prose. |
| 4 | Layers are base, domain and type. Bundles don't nest. | The layers are separate axes, and the design avoids a dependency graph between bundles. |
| 5 | Projects are pinned, and you are told about updates. | Results are reproducible, and you control when updates happen. |
| 6 | The tool is a CLI, plus a workbench skill that calls it. | The CLI is deterministic and can be tested. The skill makes it convenient to use from an agent. |
| 7 | Build mode resolves sources directly with git. This replaces the original plan to use APM there. | Git is enough to fetch a pinned commit, and the tool stays a single binary with no dependencies. |
| 8 | Bundles can contain skills, instructions, MCP and hooks. Only skills and instructions work today. | A domain bundle may need more than skills, but the tool starts minimal. |
| 9 | A project can use any number of domains and types. | Real projects span more than one domain or type. |
| 10 | Bundle selection works through flags, an inferring agent, and later a picker. All three produce explicit bundle names. | Nothing about the selection is hidden, and `setup.lock` shows what was chosen. |
| 11 | Each bundle has its own version, for example `finance/v1.2.0`. | Bundles are released on their own schedules. |
| 12 | The tool is separate from the catalog. Both were private at first and are now public. | Other people can use the tool with their own catalog. |
| 13 | One repo for now. The Go module sits at the repo root next to `bundles/`. | Early on the tool and the bundles change together. |
| 14 | Sources are pinned once for the whole catalog. | This prevents version conflicts when a project combines bundles. |
| 15 | Search covers registered sources only. The agent proposes new sources (deferred). | Only trusted text can reach agents. |
| 16 | Forks are updated with a copier-style three-way merge (deferred). | Most upstream edits merge cleanly, and conflicts are visible. |
| 17 | Merge rules are fixed (see below). | Most conflicts are caught when the bundle is built rather than in a project. |
| 18 | Implementation language is Go. | It produces one clean binary that ships easily. |
| 19 | The tool never writes to user scope. The workbench skill lives in `base`. | Projects can't affect each other. |
| 20 | Initialization starts with `base`. The agent then infers further bundles from inside the project. | No user-level skill is needed before init. |
| 21 | Generated files are committed. Secrets are referenced as `${ENV}`. Decision 30 replaces the original "real copies, no symlinks" rule. | A clone works in any cloud sandbox. |
| 22 | Releases are self-contained archives with checksums. | Init in a sandbox is one download per bundle, and upstream changes can't break it. |
| 23 | `bundle release` runs a security gate. | Skills are text that steers agents, so they are checked before release. |
| 24 | Init should run before the session through each agent's setup step (deferred). Init can also run mid-session and print an activation note. | Instructions and MCP changes aren't picked up mid-session. |
| 25 | Dev mode links a project to a local source catalog. The link is stored only in the gitignored `setup.local.yaml`. | You can iterate on bundles without a release and version bump, and the public repo never receives a local path. |
| 26 | Dev bundles are built in memory through the build code and marked `source: dev` in `setup.lock`. `setup check` fails while any exist. | A dev-built install can't pass CI or be shared by accident, even on a clone without `setup.local.yaml`. |
| 27 | Dev builds run the release security gate. External scanners only warn. Third-party skills use the `sources.lock` pins. | Dev mode is not a way around the gate or the pins. |
| 28 | Bundle instructions live only in AGENTS.md. CLAUDE.md holds a plain `@AGENTS.md` line and no markers. | Claude Code loads CLAUDE.md in preference to AGENTS.md and expands `@path` imports, so writing blocks to both files made Claude read every instruction twice. A created CLAUDE.md is tracked whole in `setup.lock`. A CLAUDE.md the user wrote gets the line prepended once and stays untracked. One that already imports AGENTS.md is untouched. Older installs migrate on the next init or update. |
| 29 | `setup list` shows the bundles in the project's active catalog and what is installed. | The agent proposes bundles from live catalog data, not a table baked into a skill that goes stale. Released catalogs are read from the latest manifest, so the manifest carries the description. |
| 30 | Each skill has one real copy in `.agents/skills/<name>/`. `.claude/skills/<name>` is a relative symlink `../../.agents/skills/<name>`, one per skill. The lock records `link: <target>` for these entries. | Two real copies were redundant. Claude Code 2.1.332 does not load `.agents/skills` (tested with `claude -p`), but it does load a per-skill symlink (tested, and documented: a skill entry can be a symlink to a directory elsewhere on disk). Codex reads only `.agents/skills` and follows symlinks. Cursor reads `.agents/skills` natively and `.claude/skills` for compatibility. A whole-directory link `.claude/skills -> ../.agents/skills` is undocumented, so it is not used. Setup refuses to write through any symlink it did not create, deletes with `os.Remove` on a link and never follows one, and reports a link that was replaced, retargeted or removed as drift. A clone with `core.symlinks=false` checks a link out as a text file, which `setup check` reports. |
| 31 | AGENTS.md holds one managed block for the whole tool, between `<!-- setup:begin -->` and `<!-- setup:end -->`, with each bundle's instructions under its own heading. A new AGENTS.md starts with a short template the user owns (overview, commands, conventions). The lock has one entry for the block, with bundle `setup`. This supersedes the per-bundle blocks of decision 28. | AGENTS.md loads every session, so the project's own overview and commands come first, and setup's text is one block that is easy to find and replace. Claude Code targets under 200 lines and OpenAI suggests about 100, so `bundle check` warns past 15 lines for a bundle, and install warns past 60 for a project's bundles together (decision 38). Bundle text stays inline because only Claude Code expands `@path` imports; Codex 0.172 and Cursor do not. The lock needs a bundle field, and no bundle owns the block, so it names the tool. Format 2 is still unreleased, so it is kept and old per-bundle entries are read for migration. `setup check` prints a migration line while the old layout stands. |
| 32 | `bundle release` never replaces an existing archive of the same version with different bytes, and `--publish` fails if the tag exists. | Released bytes are pinned by checksum in project locks. Replacing them would break every project that pinned them. |
| 33 | `setup list`, `setup skills` and `setup bundle list` fit their tables to the terminal. Long columns wrap at spaces; when they still cannot fit, each row stacks its long columns on indented lines. Piped output keeps one line per row. | Descriptions and skill lists are too long for one terminal line, and a terminal that wraps them by itself breaks the columns. Text is wrapped rather than cut so nothing is hidden. One line per row when piped keeps `grep` and scripts working. `COLUMNS` overrides the detected width. |
| 34 | Upstream skills that set `disable-model-invocation: true`, such as pstack's, ship unchanged. The bundle's AGENTS.md block names concrete moments to read them by path, for example "before your first edit in a task, read `.agents/skills/principle-laziness-protocol/SKILL.md`". | Measured on a bug-fix prompt. With a vague pointer ("read the one that fits"), Claude read none of the skills, with or without the flag. With the concrete rule it read both named skills in 2 of 2 runs, and Codex read them in every run. Keeping upstream frontmatter keeps the pin tracking upstream. |
| 35 | A skill built from a source carries the source's top-level LICENSE as `LICENSE.upstream` and its NOTICE as `NOTICE.upstream`. | Apache-2.0 section 4 requires the NOTICE file to travel with copies. |
| 36 | Godot ships as two domain bundles (`godot`, `game-design`) plus one small type bundle per genre. | Skills are unique per project, so shared disciplines must live in exactly one bundle. A project opts in to one genre out of several, but opts out of only a few engine skills, which `disable` already handles. In a trial with `godot,game-design,platformer`, Claude and Codex both picked up the `platformer` skill for a jump-feel request. |
| 37 | `bundle release` takes any number of bundles, or none for the whole catalog. `--publish` compares the built archive's sha256 with the published `.sha256` asset: equal skips, different fails, missing publishes. | Publishing a catalog was a shell loop that failed on the first bundle already released. Builds are byte-reproducible, so a checksum match proves the release is current, and the command is safe to rerun after a partial failure. |
| 38 | The 60-line AGENTS.md budget is checked per project at install time: init, add, remove and update warn when the project's bundles together add more than 60 lines. `bundle check` keeps only the 15-line warning per bundle. | No project installs the whole catalog, so a catalog total grew with every new bundle and said nothing about any one project. |
| 39 | Bundle instructions go through the content rules (`hidden-unicode`, `curl-pipe-shell`, `base64-blob`, `command-preamble`) in `bundle check`, release and dev builds, and are staged for the external scanners. Findings name `<bundle>/instructions`, which is also the name a suppression uses. | Instructions load into AGENTS.md in every session, so they reach the agent more often than any skill. Before this, a `curl ... \| sh` line or a U+202E character in instructions passed the gate. Frontmatter and link rules stay skill-only because instructions have neither. |
| 40 | A workflow is an ordinary skill with ordered steps, not a new kind of bundle content. | Tested on a small sample project with fresh Claude agents, three runs for each format: a skill, steps added to an existing skill, and a separate workflows folder. All three led to an independent review in every run, against none without a workflow. A new content type would add tool code and gain nothing. |
| 41 | The `skill-link` rule accepts a link into another skill of the same bundle when that file exists, such as `../benchmark-checklist/SKILL.md`. Links to a skill in another bundle still warn. | Skills of one bundle always install side by side under `.agents/skills`, so the link resolves. pstack needed a hash-bound allow entry for such a link, which had to be redone on every upstream update. Another bundle may not be installed, so cross-bundle links stay a warning. A skill the project disables with `disable:` can still break the link; that is the project's choice. |
| 42 | The content rules read through invalid UTF-8 and NUL bytes instead of skipping the file. A file with an image, font, PDF, archive, audio or video extension is an asset: `curl-pipe-shell` still reads it, while `base64-blob`, `command-preamble` and `hidden-unicode` skip it. Every other file gets every rule. A Markdown file that is not valid UTF-8 is a high `not-text` finding. A link with an encoded separator (`%2F`, `%5C`) is a `skill-link` finding. Install commands report every warning they print in `--json` output as `warnings`. | Reviews found that one stray byte made the rules skip a whole file, so `curl ... \| sh` reached AGENTS.md unflagged, and that a NUL byte hid a script, which shells still run because they drop NUL bytes. Scanning assets with every rule blocked ordinary fonts and PDFs, whose random bytes form base64-like runs and format characters, so only the `curl` rule reads them. Assets are named by extension, not guessed from content: a NUL-byte heuristic missed PDFs without NUL bytes and let one NUL byte turn the rules off in a script named `.dat`. An unknown binary format gets every rule and may need a reviewed suppression. A renderer does not split a path at an encoded separator, so such a link points at nothing. |
| 43 | Agents put worktrees, clones and binaries in `<project>/.agent-tmp/<task>/`, through the `scratch-space` skill in `base`. | Every project has agents that leave files behind, whatever the subject. One folder per task makes them easy to list and delete. The folder ignores itself with its own `.gitignore`, so no project file changes. The name is not `.scratch`, because another popular skill set keeps specs there. A script does the deleting, because `git worktree remove` does not warn about ignored files such as `.env` or about commits on no branch. |
| 44 | `setup versions` reports how far everything setup manages is from its newest version: the binary, every project's bundles below a folder, dev-linked checkouts and, in a catalog, unreleased bundles, upstream pins and tools listed under `tools` in `bundle.yaml`. It only reads, and a check that could not run is `unknown`, never `current`; the command exits 1 unless every row is current. The `setup-workbench` skill tells agents to run it, rather than a new skill. | The comparison has to give the same answer each time, so it lives in code, not in skill prose. `setup outdated` covered one project's released bundles, and the binary, unreleased bundles, upstream pins and tool versions went unnoticed. One skill per tool keeps a single place for "update my skills" requests; a second base skill would compete for the same requests in every project. Tool commands run only from a local catalog checkout, because a downloaded bundle must not choose a program to run. A pin is behind only when a skill folder a bundle ships differs between the pin and upstream HEAD, compared by tree id; a pin behind on unshipped files alone would keep the exit code at 1 and teach people to ignore it. |

### Merge rules (init mode)

| Content | Rule |
|---|---|
| Skills | Every skill from every selected bundle is installed. Skill names must be unique across the catalog. `bundle check` enforces this, and init also rejects collisions. |
| Instructions | Snippets are joined in layer order (base, then domains, then types, then the project's own). Each bundle's snippet goes under its own heading in the one managed block of AGENTS.md. When instructions contradict, precedence is project, then domain, then type, then base. |
| Project-level | `setup.yaml` can disable any bundle item by name, for example `disable: [finance/skills/x]`. |

### Security gate (build mode)

`bundle check` and `bundle release` run these checks, all locally:

1. Built-in Go checks:
   - hidden Unicode (Cf, tag characters U+E0000–E007F, bidi overrides and isolates, variation selectors, mid-file BOM)
   - SKILL.md frontmatter validity (`name` matches the folder, `description` is present)
   - dangerous patterns (`curl … | sh`, long base64 blobs, `` !`cmd` `` lines)
   - skill links (medium, never blocking): a relative Markdown link that leaves the skill folder or points at a missing file, unless it points at a file in another skill of the same bundle
2. Gitleaks (secrets), if it is installed.
3. Cisco skill-scanner (`--fail-on-severity high`, with no cloud options), if it is installed.

A high-severity finding blocks the release. To suppress a finding, add an entry to `security-allow.yaml` with a written reason. The entry is tied to the skill and to its content hash, so it stops applying when the content changes. If an external scanner is missing, `check` warns, and `release` fails unless `--allow-missing-scanners` is passed.

## Files

### Repository

```
go.mod, go.sum        # module github.com/cychiang/setup
cmd/setup/            # main package
internal/             # the Go packages behind it
bundles/              # the catalog (below)
docs/                 # this file and guide.md
site/                 # the website
scripts/              # release, end-to-end and docs checks
install.sh            # installs a release archive after verifying its checksum
Makefile              # `make help` lists the targets
```

Tool releases are tagged `vX.Y.Z` and publish `setup_<version>_<os>_<arch>.tar.gz` archives plus `checksums.txt`. Bundle releases are tagged `<bundle>/vX.Y.Z`. CI (`.github/workflows/ci.yml`) runs lint, docs-check, test, vuln and e2e on every pull request. Pushing a `vX.Y.Z` tag runs `.github/workflows/release.yml`, or run `make release VERSION=vX.Y.Z` locally. The release workflow runs only on tags that start with `v`, so a bundle tag never triggers it.

### Catalog (`bundles/`)

```
bundles/
  sources.yaml            # registered sources: name -> git URL
  sources.lock            # name -> pinned commit
  security-allow.yaml     # suppressions (skill, hash, finding, reason)
  base/
    bundle.yaml
    skills/<name>/SKILL.md
    instructions/*.md
  finance/ ...
```

`bundle.yaml`:

```yaml
name: finance
layer: domain            # base | domain | type
version: 1.0.0
description: Finance domain — money precision, statements, terminology.
suggests: []
skills:
  - local: money-precision                 # bundles/finance/skills/money-precision
  - source: anthropic-fs                   # from sources.yaml, pinned by sources.lock
    path: plugins/financial-analysis/skills/comps
```

### Release archive

The archive is named `<bundle>-<version>.tar.gz` and comes with a `.sha256` file. It is published as a GitHub Release tagged `<bundle>/v<version>`. Contents:

```
manifest.json        # name, layer, version, description, suggests, skills[] with content hashes
skills/<name>/...    # fully resolved: own skills and third-party skills, ready to copy
instructions/*.md
```

### Project

```
setup.yaml       # catalog location + selected bundles (+ disable list)
setup.lock       # format_version 2: bundle -> version + archive sha256; per-file sha256, or link: <target> for a symlink (dev bundles: source dev, no sha256)
setup.local.yaml # dev_catalog: absolute path of a linked source catalog; gitignored, never committed
.agents/skills/<name>/...     # the real skill copy, for Codex and Cursor
.claude/skills/<name>         # symlink to ../../.agents/skills/<name>, for Claude Code
AGENTS.md                     # your text, plus one managed block between <!-- setup:begin --> and <!-- setup:end -->
CLAUDE.md                     # `@AGENTS.md` import; whole file tracked only when setup created it
```

Instructions are written into the one managed block of AGENTS.md, so text outside the markers is never modified. When AGENTS.md is absent, setup writes a template (overview, commands, conventions) above the block once and never tracks it. The lock has one `AGENTS.md` entry with bundle `setup`, hashed over the text between the markers. Projects with one block per bundle migrate on the next init or update: the single block takes the place of the first old block. `setup check` prints a migration line until then. CLAUDE.md is only the line `@AGENTS.md`. `setup check` fails if any generated file or link differs from what `setup.lock` describes. A version 1 lock is read as is and rewritten as version 2 on the next init or update.

## Catalog resolution

A project's catalog is resolved in this order: the dev link in `setup.local.yaml`, then `--catalog`, then `catalog:` in `setup.yaml`, then the `SETUP_CATALOG` environment variable, then the built-in default `github:cychiang/setup`. Init records the released catalog it used in `setup.yaml`, so a project keeps its catalog when the default changes.
