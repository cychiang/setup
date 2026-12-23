---
title: Security and licensing
description: Pins, the security gate, suppressions, and upstream licenses.
weight: 70
---

Skills are text that steers agents.
setup pins what reaches a project and checks every bundle before it can be released or dev-installed.
Still, review any skill before you let an agent use it, especially third-party ones.

## Pins

- **Sources** are pinned to one commit in `bundles/sources.lock`, shared by every bundle that uses them.
- **Releases** are archives with a `.sha256` checksum. Init verifies it before it writes anything.
- **Projects** record each bundle version, archive checksum and file hash in `setup.lock`.
- **Released bytes never change.** A version that already exists with different content is refused.

## The security gate

`bundle check` and `bundle release` run these checks locally. Dev-mode builds run them too.

```mermaid
flowchart TD
  bundle["Bundle skills and instructions"] --> structure{"Structure valid?<br/>unique names, local skills present,<br/>sources pinned"}
  structure -- "no" --> block["Blocked<br/>nothing is written"]
  structure -- "yes" --> rules["Built-in rules on skills<br/>and instructions"]
  rules --> allow{"Finding listed in<br/>security-allow.yaml<br/>for this content hash?"}
  allow -- "yes" --> dropped["Finding dropped"]
  allow -- "no" --> severity{"High severity?"}
  severity -- "yes" --> block
  severity -- "no, medium" --> warn["Printed as a warning"]
  bundle --> ext["Gitleaks and skill-scanner,<br/>if installed"]
  ext -- "blocking finding in<br/>check or release" --> block
  ext -- "finding in a dev build" --> warn
  dropped --> pass["Release or dev install proceeds"]
  warn --> pass
```

Structure errors always block. A scanner finding blocks `bundle check` and `bundle release`, and only warns in a dev build. A built-in rule finding blocks only when it is high severity and not allow-listed.
{.diagram-caption}

**These block:**

- **Structure.** A duplicate skill name, a missing local skill, or an unpinned source.
- **`frontmatter`.** Invalid `SKILL.md` frontmatter.
- **`hidden-unicode`.** Invisible or bidirectional characters, tag characters, variation selectors, or a byte order mark that is not at the start of the file.
- **`curl-pipe-shell`, `base64-blob`, `command-preamble`.** `curl ... | sh`, a long base64 blob, or a line that starts with `` !` ``. An invalid or NUL byte does not hide the rest of a file from these checks. Files with an image, font, PDF, archive, audio or video extension are assets and are checked only for `curl ... | sh`, so ordinary assets don't block. Every other file gets every check.
- **`not-text`.** A Markdown file that is not valid UTF-8.
- **External scanners.** Any Gitleaks finding, or a skill-scanner finding of high severity or above, in `bundle check` or `bundle release`. In a dev build it only warns.

The content rules (`hidden-unicode`, `not-text`, `curl-pipe-shell`, `base64-blob`, `command-preamble`) also run on each bundle's instructions, because they load into AGENTS.md in every session. Those findings name `<bundle>/instructions`.

**These warn and never block:**

- **`skill-link`.** A relative Markdown link that leaves the skill folder, points at a missing file, or encodes a path separator such as `%2F`. A link into another skill of the same bundle is fine.
- **`instructions-size`.** One bundle's instructions pass 15 lines. Separately, init, add, remove and update warn when a project's bundles together add more than 60 lines to AGENTS.md.
If Gitleaks or skill-scanner is on your `PATH`, `bundle check` runs it.
When one is missing, `check` warns, and `release` fails unless you pass `--allow-missing-scanners`.

## Suppressing a reviewed finding

Add an entry to `bundles/security-allow.yaml`:

```yaml
- skill: some-skill
  sha256: <the "skill sha256" printed with the finding>
  rule: base64-blob
  reason: Embedded test fixture, reviewed 2026-11-27.
```

A suppression is tied to the skill's content hash.
If the skill changes, the finding comes back.
Only built-in rule findings can be suppressed. Structure errors and scanner findings cannot.

## Upstream licenses

A skill built from a third-party source carries that source's top-level `LICENSE` as `LICENSE.upstream`, and its `NOTICE` as `NOTICE.upstream` when one exists.
Apache-2.0 requires the NOTICE file to travel with copies.
The [bundle catalog]({{< relref "catalog" >}}) lists the license of every source.
