---
title: Authoring bundles
description: Register upstream repos, assemble bundles, check them, and release them.
weight: 60
---

Build mode runs on your machine, in a clone of the catalog repo.
Commands read the catalog from `./bundles` by default. Pass `--catalog <dir>` to use another folder.

```mermaid
flowchart TD
  up["Upstream skill repo"] -- "source add" --> reg["sources.yaml<br/>name and git URL"]
  reg -- "source sync" --> pin["sources.lock<br/>one pinned commit per source"]
  pin --> find["setup skills<br/>find a REF"]
  newb["bundle new NAME --layer L"] --> yml["bundles/NAME/bundle.yaml"]
  find -- "bundle add NAME REF" --> yml
  own["Your own SKILL.md"] -- "bundle add NAME --local SKILL" --> yml
  yml --> chk{"bundle check"}
  chk -- "fails" --> fix["Fix the skill, or allow-list<br/>a reviewed finding"]
  fix --> yml
  chk -- "passes" --> rel["bundle release<br/>NAME-VERSION.tar.gz + .sha256"]
  rel -- "--publish" --> ghr["GitHub release<br/>tag NAME/vVERSION"]
  ghr --> proj["setup init or update<br/>in a project"]
  rel -- "--catalog dist" --> proj
  yml -. "dev mode, setup link" .-> proj
```

Skills flow from a pinned upstream repo or your own folder into a bundle, through the check, and out as a release that projects install.
{.diagram-caption}

## 1. Register and pin a source

```sh
setup source add anthropic-kwp https://github.com/anthropics/knowledge-work-plugins
setup source sync anthropic-kwp
```

`source add` writes the URL to `bundles/sources.yaml`.
`source sync` fetches the repo and pins its current commit in `bundles/sources.lock`.
Every bundle that uses the source shares that one pin. `setup source sync` with no name re-pins every source.
Check the source's license before you use its skills.

## 2. Create a bundle

```sh
setup bundle new healthcare --layer domain
```

This creates `bundles/healthcare/` with `bundle.yaml`, `skills/` and `instructions/`.
Fill in `description`, and list pairing bundles under `suggests`.
If the skills were written against a particular version of a program, list it under `tools`, so `setup versions` can tell when the program or the skills fall behind:

```yaml
tools:
  - name: maestro                       # the program on PATH
    checked: 2.14.0                     # version the skills were checked against
    version: [--version]                # flags that print the installed version
    latest: github:mobile-dev-inc/maestro   # or npm:<package>
```

## 3. Find and add skills

```sh
# list skills with their REF, then add one by REF
setup skills --source anthropic-kwp --query finance
setup bundle add finance anthropic-kwp/finance/skills/variance-analysis

# add your own skill from bundles/healthcare/skills/hipaa-basics/
setup bundle add healthcare --local hipaa-basics

setup bundle remove healthcare hipaa-basics
setup bundle list   # bundles by layer, with their skills
```

Every `SKILL.md` needs frontmatter. `name` must match the folder name, using lowercase letters, digits and hyphens, up to 64 characters.
`description` must be present and at most 1024 characters.
Keep bundles small. One to three skills is a good size.

## 4. Add instructions

Put short Markdown snippets in `bundles/<bundle>/instructions/*.md`.
Init places them in the managed block of the project's `AGENTS.md`.
State only what the agent cannot infer from the code, and put procedures in a skill.

### Write a workflow

A workflow is a skill whose numbered steps tie other work together, such as review and docs. It needs no special format.
See `delivering-a-change` in the `delivering-changes` bundle for an example.

- Give each step an action and a result that someone can check.
- Say what to do when a step cannot be done, and which small tasks may skip steps.
- In the bundle's instructions, name the moment to start: "Before your first edit, read `.agents/skills/<name>/SKILL.md`". Agents tend to ignore a vague pointer.
- Try it on fresh agents with and without the workflow. Score the files and logs they leave, not what they say they did.

## 5. Check and release

```sh
setup bundle check   # all bundles
setup bundle release base finance --out dist   # the bundles you name
setup bundle release --publish                 # every bundle not yet published
```

A release needs Gitleaks and skill-scanner on your `PATH`. Without them, add `--allow-missing-scanners`.

Bump `version` in `bundle.yaml` whenever the content changes.
`bundle release` runs the full check first and writes nothing if it fails.
The same input always produces the same bytes.
`--publish` also creates a GitHub release tagged `finance/v<version>` with `gh`. A version already published with the same content is skipped, so rerunning is safe.
See [security and licensing]({{< relref "security" >}}) for what the check looks for.

## Try edits with dev mode

You do not need a release to test an edit. Link a project to your working catalog with `init --catalog`, or with `setup link <dir>` in a project that is already initialized:

```sh
cd my-project
# link the project to your working catalog
setup init --bundles base,finance --catalog path/to/setup/bundles

# edit a skill under bundles/, then rebuild
setup update

# go back to released bundles
setup unlink --catalog path/to/setup/dist
```

`dist` must hold every bundle the project uses, `base` included. Leave out `--catalog` to use the one in `setup.yaml`, then `SETUP_CATALOG`, then the default.

While linked, `update`, `add` and `remove` rebuild bundles in memory.
Each build runs the same security gate as a release and uses the commits pinned in `sources.lock`.
The link lives in `setup.local.yaml`, which init adds to `.gitignore`.
The lock marks dev bundles `source: dev`, so `setup check` fails until you run `setup unlink`.
setup only reads your catalog and never writes to it.

## Commit the catalog

Commit `bundles/`, so the sources, pins and bundle definitions are versioned. Do not commit `dist/`.
