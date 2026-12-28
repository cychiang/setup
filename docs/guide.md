# Using setup, step by step

This guide covers both halves of the workflow:

- Part 1 builds and releases bundles. You do this on your own machine, in this repo.
- Part 2 initializes a project from those bundles. You or an agent can do this in any project, locally or in a cloud sandbox.

Every command accepts `--json` where machine-readable output makes sense. Commands never prompt, so agents and CI can run them. Flags can come before or after positional arguments.

## Part 0. Install the binary

```sh
go install github.com/cychiang/setup/cmd/setup@latest
setup --version
```

You can also run `install.sh` from the repo root, which installs a verified release archive into `~/.local/bin`, or build from a clone with `make build` and use `bin/setup`. The README lists the options. In a clone, `make e2e` replays Parts 1 and 2 against the real catalog and fails on any deviation.

`setup` caches third-party sources under `~/.setup/sources`. To put the cache somewhere else, set `SETUP_HOME`.

## Part 1. Build bundles

Run these commands from the repo root. Build-mode commands read the catalog from `./bundles` by default. Pass `--catalog <dir>` to use a different folder.

### 1. Register and pin a third-party source

A source is a git repo that holds skills you want to reuse.

```sh
setup source add anthropic-kwp https://github.com/anthropics/knowledge-work-plugins
setup source sync anthropic-kwp
```

`source add` writes the URL to `bundles/sources.yaml`. `source sync` fetches the repo and pins its current commit in `bundles/sources.lock`. Every bundle that uses the source shares that one pin. Run `setup source sync` with no name to re-pin every source to its latest commit.

Check the source's license before you use its skills. Release archives include the upstream `LICENSE` file next to each third-party skill.

### 2. Create a bundle

```sh
setup bundle new healthcare --layer domain
```

This creates `bundles/healthcare/` with `bundle.yaml`, `skills/` and `instructions/`. The layer must be `base`, `domain` or `type`:

- **domain** is knowledge about a subject. You would still want it if you switched from a notebook to a service.
- **type** is a way of working. You would still want it if you switched subjects.
- **base** is what every project gets. The catalog has exactly one base bundle.

Open `bundles/healthcare/bundle.yaml` and fill in `description`. If another bundle pairs well with this one, list it under `suggests`. This is advice only, and nothing is installed automatically.

If the skills were written against a particular version of a program, list it under `tools`, so `setup versions` can tell when the program or the skills fall behind:

```yaml
tools:
  - name: maestro                       # the program on PATH
    checked: 2.14.0                     # version the skills were checked against
    version: [--version]                # flags that print the installed version
    latest: github:mobile-dev-inc/maestro   # or npm:<package>
```

`setup versions` runs the program only from a catalog checkout, never from a downloaded bundle.

### 3. Find skills to add

List the skills your registered sources offer, so you do not need to know their folder paths:

```sh
setup skills --source anthropic-kwp --query finance
```

The output has the columns REF, NAME, USED BY and DESCRIPTION. USED BY names the bundles that already include the skill. `--query` matches the name, path and description without regard to case. Descriptions are shortened in the table. Use `--json` for the full data, or `--markdown > skills.md` for a Markdown table you can keep. Your own local skills appear too, with refs like `local:finance/money-precision`. A source that is registered but not pinned gives a warning. Run `setup source sync <name>` to pin it. A skill without valid frontmatter is marked `(invalid)`.

To see your bundles and what each one contains, run `setup bundle list`.

### 4. Add skills

You can add a skill you wrote yourself. Create `bundles/<bundle>/skills/<name>/SKILL.md` first, then register it:

```sh
setup bundle add healthcare --local hipaa-basics
```

You can also add a skill from a registered source. Copy its REF from `setup skills`. A REF is the source name followed by the path of the skill folder inside that repo:

```sh
setup bundle add finance anthropic-kwp/finance/skills/variance-analysis
```

To remove a skill reference:

```sh
setup bundle remove healthcare hipaa-basics
```

`bundle remove` removes the reference only. A local skill folder stays on disk until you delete it.

Every SKILL.md needs YAML frontmatter that follows the Agent Skills spec:

- `name` must match the folder name. It may contain lowercase letters, digits and hyphens, up to 64 characters.
- `description` must be present and at most 1024 characters. It says what the skill does and when to use it.

Keep bundles small. One to three skills per bundle is a good size.

### 5. Add instructions (optional)

Put short Markdown snippets in `bundles/<bundle>/instructions/*.md`. Init puts each bundle's snippets, under the bundle's own heading, into the one managed block of the project's `AGENTS.md`. Claude Code reads it through the import in `CLAUDE.md`. Don't add `setup:begin` markers yourself, because the tool writes them.

AGENTS.md loads into every session, and Claude Code aims for under 200 lines in it, so keep instructions short. State only what the agent cannot infer from the code, and put procedures in a skill. `bundle check` warns when one bundle's instructions pass 15 lines, and `setup init`, `add`, `remove` and `update` warn when a project's bundles together add more than 60, so the project keeps room for its own rules. Instructions go through the same content checks as skills, such as hidden Unicode and `curl ... | sh`, because they load into every session.

### 6. Check the catalog

```sh
setup bundle check            # all bundles
setup bundle check finance    # one bundle
```

`bundle check` fails on any of the following:

- **Structure.** A skill name is used twice, a local skill is missing, a source isn't pinned, or a SKILL.md frontmatter is invalid.
- **Hidden Unicode.** The file contains invisible or bidirectional characters, tag characters, variation selectors, or a byte order mark (BOM) that isn't at the start of the file.
- **Not text.** A Markdown file isn't valid UTF-8 (rule `not-text`). Other checks still read the rest of such a file.
- **Dangerous patterns.** The file contains `curl ... | sh`, a long base64 blob, or a line starting with `` !` ``.

The hidden-Unicode and dangerous-pattern checks also run on each bundle's `instructions/` files, because those load into AGENTS.md in every session. Their findings name `<bundle>/instructions`.

`bundle check` also prints medium findings, which never fail the check or block a release or a dev install. A relative Markdown link or image that leaves the skill folder (such as `../../CONNECTORS.md`), or points at a file the skill does not contain, is one. It works in the source repo and breaks in an installed project. A link into another skill of the same bundle, such as `../benchmark-checklist/SKILL.md`, is fine, because bundle skills install side by side. Fix the link, or suppress the finding with rule `skill-link`. Instructions over the line budgets of step 5 are another medium finding, rule `instructions-size`.

If Gitleaks or skill-scanner is on your PATH, `bundle check` runs it too. When one of them is missing, `check` prints a warning.

To suppress a reviewed finding, add an entry to `bundles/security-allow.yaml`:

```yaml
- skill: some-skill
  sha256: <the "skill sha256" printed with the finding>
  rule: base64-blob
  reason: Embedded test fixture, reviewed 2026-11-27.
```

A suppression is tied to the skill's content hash. If the skill changes, the finding comes back.

### 7. Release a bundle

Bump `version` in `bundle.yaml` whenever the bundle's content changes. Then release:

```sh
setup bundle release finance --out dist
```

This writes `dist/finance-0.1.0.tar.gz` and `dist/finance-0.1.0.tar.gz.sha256`. Name several bundles to build them together, or none to build every bundle in the catalog. A failure in one bundle does not stop the rest; the command exits non-zero at the end. The same input always produces the same bytes. The release step runs the full check first and writes nothing if the check fails. A version names one set of bytes: if `dist/finance-0.1.0.tar.gz` already exists with different content, the release fails and asks you to bump the version. Identical content is a no-op.

- If an external scanner is missing, the release fails. Pass `--allow-missing-scanners` to release anyway.
- Pass `--publish` to also create a GitHub release tagged `finance/v0.1.0`, using `gh`. If that release already exists with the same archive checksum, the bundle is skipped; with different content, the release fails and asks you to bump the version. So `setup bundle release --publish` publishes everything new in the catalog and is safe to rerun. Projects can then use `--catalog github:cychiang/setup`.

### 8. Try edits in a project with dev mode

A release is the only way to share a bundle, but you don't need one to test an edit. Point a project at your working catalog:

```sh
cd ~/Projects/my-report-project
setup init --bundles base,finance --catalog ~/path/to/setup/bundles
```

You can run `setup link ~/path/to/setup/bundles` instead in a project that is already initialized. Any `--catalog` directory that holds `sources.yaml` or `<bundle>/bundle.yaml` enters dev mode. A directory of `.tar.gz` archives still means released bundles.

While linked:

- `setup update`, `add` and `remove` rebuild from the catalog in memory. Edit a skill, run `setup update`, and the project files change. A rerun with no edit writes nothing.
- Each build runs the same security gate as a release. A high-severity finding, such as hidden Unicode, refuses the install and writes nothing. External scanners only warn.
- Third-party skills come from the commits pinned in `sources.lock`, never the latest upstream.
- The link is saved in `setup.local.yaml` as an absolute path. `init` and `link` add that file to `.gitignore`. `setup.yaml` and `setup.lock` never contain the path.
- `setup.lock` marks each bundle `source: dev` with an empty `archive_sha256`. `setup check` fails while any dev bundle is in the lock, even on a clone that has no `setup.local.yaml`. `setup outdated` lists these bundles as `dev-linked`.
- Setup only reads your catalog and never writes to it.

When you are done, release the bundles and leave dev mode:

```sh
setup unlink --catalog ~/path/to/setup/dist   # or omit --catalog to use the one in setup.yaml
```

`unlink` removes `setup.local.yaml` and reinstalls every bundle from the released catalog, so the lock has no dev markers. With no `--catalog` and none in `setup.yaml`, it uses `SETUP_CATALOG`, then the built-in default. Hand edits are protected as usual, and `--force` overwrites them.

### 9. Commit the catalog

Commit `bundles/` so that the source registry, the pins and the bundle definitions are versioned. Don't commit `dist/`.

## Part 2. Initialize a project

### 1. Choose bundles

Every project gets `base`. Add the domain and type bundles the project needs, for example:

- a finance report project: `base,finance,concise-explaining,diagrams-and-charts,pdf-reports`
- a data report project: `base,data-analysis,diagrams-and-charts,pdf-reports` (collect, analyze, check, then a PDF with charts)
- a project that only needs clear explanations: `base,concise-explaining`
- a project whose results are shared as short web pages: `base,visual-reports`
- a project where agents change code: add `delivering-changes`, so that each change gets an independent review and matching docs
- a web app: `base,pstack,playwright` (`pstack` brings its own `tdd`; use the `tdd` bundle instead when you don't want pstack)
- a mobile app: `base,tdd,mobile-testing`
- a project whose scripts need passwords or tokens: add `credentials`, so that agents use them from 1Password without seeing them
- a Godot 2D platformer: `base,godot,game-design,platformer`. Pick the genre bundle that matches the game; add more than one if it mixes genres.

### 2. Run init

Run init from the project root:

```sh
# from the default catalog, github:cychiang/setup
setup init --bundles base,finance,pdf-reports

# from local release archives
setup init --bundles base,finance,pdf-reports --catalog ~/Projects/github.com/cychiang/setup/dist
```

You rarely need `--catalog`. The catalog is chosen in this order:

1. The dev link in `setup.local.yaml`, if the project is in dev mode.
2. `--catalog` on the command line.
3. `catalog:` in the project's `setup.yaml`. Init records the catalog it used here.
4. The `SETUP_CATALOG` environment variable. Set it once to use your own catalog everywhere.
5. The built-in default, `github:cychiang/setup`.

Init writes the following files:

| File | Purpose |
|---|---|
| `setup.yaml` | The catalog and the bundles you chose. |
| `setup.lock` | The version of each bundle, its archive checksum and a hash of every generated file, or the target of every generated link. |
| `.agents/skills/<name>/` | The only real copy of each skill. Codex and Cursor read it directly. |
| `.claude/skills/<name>` | A relative symlink to `../../.agents/skills/<name>`, one per skill, for Claude Code. Setup creates and removes these links. Editing a skill through one edits the `.agents` copy. |
| `AGENTS.md` | The single source of instructions for Codex, Cursor and Claude Code. Setup owns one block, between `<!-- setup:begin -->` and `<!-- setup:end -->`, that holds every installed bundle's instructions, each under its own heading. Text outside the block is never changed. See the layout below. |
| `CLAUDE.md` | Holds only `@AGENTS.md`, so Claude Code loads the shared instructions once. Created when absent, and then tracked in `setup.lock`. If your own `CLAUDE.md` has no such line, init prepends it once and leaves the rest of the file yours. If it already has one, init leaves it alone. |

Running init again with the same bundles changes nothing.

A project installed by an older version has a real copy of each skill in `.claude/skills/<name>/`. The next `setup init` or `setup update` replaces each copy with the link and writes `setup.lock` in format 2. A copy with a hand edit or an extra file is a conflict, and `--force` replaces it.

#### The AGENTS.md layout

When AGENTS.md does not exist, init writes a short template for you above the block, then the block:

```markdown
# Project

## Overview

<!-- What this project is and who uses it. -->

## Commands

<!-- Exact build, test and lint commands. -->

## Conventions

<!-- Rules an agent cannot infer from the code. -->

<!-- setup:begin -->
<!-- Managed by setup from setup.yaml. Edit outside this block; changes inside are overwritten. -->

## General conventions
...
<!-- setup:end -->
```

Fill in the template. Setup writes it once and never tracks or rewrites it. Put the project overview and the exact commands first, because they matter most to the agent, and list only rules it cannot infer from the code. If AGENTS.md already exists without the markers, init appends the block at the end and leaves your text as it is. Each later run replaces only the text between the markers. Bundle instructions stay inline because only Claude Code expands `@path` imports. Codex and Cursor do not.

A project installed by an older version has one block per bundle in `AGENTS.md`, each marked with the bundle name. The next `setup init` or `setup update` replaces them with the single block at the place of the first old block, and removes the others. A block you edited by hand is a conflict, and `--force` replaces it. Until then `setup check` prints `run setup update to migrate this project to the current layout`.

A project installed by an older version has every bundle block in `CLAUDE.md` too. The next `setup init` or `setup update` removes those blocks and adds the import. A block you edited by hand is a conflict, and `--force` replaces it.

To see what the catalog offers, and what the project already has, run:

```sh
setup list            # table: name, layer, latest version, installed version, skills, description
setup list --json     # the same as data
```

`setup list` uses the catalog resolved as above, and also works before init. In a terminal, long descriptions and skill lists wrap to fit its width; in a narrow terminal each bundle's skills and description go on indented lines under it. Piped output keeps one line per bundle. Set `COLUMNS` to choose a width. Bundles released before the description field existed list an empty description.

### 3. Commit the result

```sh
git add setup.yaml setup.lock .claude .agents AGENTS.md CLAUDE.md
git commit -m "Set up agent bundles"
```

Committing the generated files is what makes the project work in a fresh clone or a cloud sandbox with no install step.

### 4. Open your agent

Start Claude Code, Codex or Cursor in the project. The skills are loaded at session start.

If an agent ran `setup init` partway through a session, init prints an activation note that lists the new files. Claude Code and Codex usually pick up new skills live. Cursor fixes its skill list when a chat starts, and none of the three reloads instruction files mid-session. So either read the listed files in that session, or start a new session or chat.

### 5. Let the agent manage bundles

The `base` bundle installs the `setup-workbench` skill. You can ask the agent things like "this project also needs PDF reports". The agent proposes the bundles that fit, waits for you to confirm, and then runs `setup add`.

### 6. Clean up what agents leave behind

The `base` bundle also installs the `scratch-space` skill. Agents then put worktrees, clones and binaries in `.agent-tmp/<task>/` inside the project, which Git ignores. Ask the agent "what did agents leave behind?", or run the tool yourself:

```sh
python3 .agents/skills/scratch-space/scripts/scratch.py list --under ~/Projects
python3 .agents/skills/scratch-space/scripts/scratch.py clean --older-than 14 --under ~/Projects
```

`clean` only shows what it would delete until you add `--yes`. It keeps a task that holds uncommitted changes, commits it cannot find on a branch or a remote, or a settings file such as `.env` that the project does not have. Everything else is deleted without a warning: files that Git ignores, and files outside a Git repository. The tool trusts what a clone last saw of its remote, so a branch that was deleted on the remote since then still counts as pushed.

## Part 3. Keep projects current

```sh
setup outdated          # lists newer bundle versions; exit code 1 if any exist
setup versions --root ~/Projects   # setup itself and every project below the folder
setup update            # update all bundles
setup update finance    # update one bundle
setup add diagrams-and-charts
setup remove pdf-reports
```

`setup versions` changes nothing. It prints one row per thing it compared: the `setup` binary against the newest release, each project's bundles, and each dev-linked project's catalog checkout against its upstream branch. Run in a catalog checkout, or with `--catalog <dir>`, it also lists bundles whose `bundle.yaml` version is not released yet, upstream pins in `sources.lock` where a skill folder that a bundle ships has changed upstream, and the tools that skills were checked against. Each row is `current`, `behind`, `unreleased` or `unknown`. A check that could not run, for example with no network, is `unknown`, and the command exits 1 unless every row is `current`.

Before `update`, `add` or `remove` writes anything, it compares every generated file with `setup.lock`. If you edited a generated file by hand, the command stops and names the file. Choose one of these:

- To keep your change, move it into the bundle and release a new version, or put it outside the managed markers.
- To discard your change, rerun with `--force`.

## Part 4. Guard projects in CI

Add this step to the project's CI:

```sh
setup check
```

It exits 1 and names the file when any generated file differs from `setup.lock`. That catches hand edits and partial updates before they merge.

## Part 5. Cloud agents

A cloud agent clones the repo into a fresh sandbox. You can set up a project for one in either of two ways.

- **Commit the generated files (recommended).** Run init locally, as in Part 2, and commit. The cloud agent sees everything in the clone. It needs no binary, no token and no network access.
- **Let the agent initialize the project.** Tell the agent which bundles to use. The agent then installs the `setup` binary in the sandbox and runs `setup init --bundles ... --catalog github:cychiang/setup --json`. Prefer the environment's setup step (setup script, install script or `environment.json`) over running init in the chat, because instructions only load at session start.

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `drift: <file>: modified` | A generated file was edited. Run `setup update --force` to restore it, or move the change into the bundle. |
| `conflict (hand-edited): <file>` | `update`, `add` or `remove` refused to overwrite your edit. The fix is the same as for drift. |
| `drift: .claude/skills/<name>: modified` on a Windows clone | Git checked the link out as a text file because `core.symlinks` is false. Claude Code then cannot load the skill. Run `git config core.symlinks true` and check the files out again, or run `setup update --force` to write the links. |
| `warning: external scanner ... not found on PATH` | Install Gitleaks or skill-scanner, or pass `--allow-missing-scanners` when you release. |
| `dev link active: ... run \`setup unlink\`` from `setup check` | The lock has bundles built from a local catalog. Run `setup unlink --catalog <dist-or-github:owner/repo>` to reinstall released bundles. Check passes afterwards. |
| `run setup update to migrate this project to the current layout` from `setup check` | The project still has a layout an older version wrote: a version 1 lock, one `AGENTS.md` block per bundle, or skill copies in `.claude/skills`. Run `setup update`. A hand edit inside an old block or copy is a conflict, and `--force` replaces it. |
| `medium [instructions-size] ...` from `bundle check`, release or a dev install | A bundle's instructions pass 15 lines. It does not block anything. Move procedures into a skill and keep only short rules, so the project's own rules fit under Claude Code's 200-line target for AGENTS.md. |
| `warning: the installed bundles add N lines to AGENTS.md, over 60` from init, add, remove or update | The bundles this project installs add more than 60 lines to AGENTS.md. Nothing is blocked. Drop bundles the project does not need. |
| `<file> already exists with different content` or `release <tag> already exists with different content` from `bundle release` | A version names one set of bytes. Bump `version` in `bundle.yaml` and release again. |
| `medium [skill-link] ...` from `bundle check`, release or a dev install | A link in a skill points outside the skill folder, at a missing file, or at a skill that is not in the same bundle. It does not block anything. Fix the link, inline the content, or add a `security-allow.yaml` entry for rule `skill-link`. |
| `bundle "<name>" has no release` right after you published it | GitHub can serve a release list that is up to a minute old. Wait a minute and run the command again. |
| `GitHub API rate limit reached` from `list`, `init` or `update`, or `unknown` rows from `versions` | Anonymous GitHub API calls are limited to 60 an hour per IP, and shared sandboxes often use them up. Set `GH_TOKEN` or `GITHUB_TOKEN`, for example `GH_TOKEN=$(gh auth token) setup list`. |
| A skill doesn't appear in the agent | Start a new session or chat. In Claude Code, `/reload-skills` also works. |
| A skill name collision during `bundle check` or `init` | Two bundles ship a skill with the same name. Rename one of them. Names must be unique across the catalog. |
