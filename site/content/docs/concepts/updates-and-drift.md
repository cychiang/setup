---
title: Updates, drift and the lock
description: How setup.lock pins a project, catches hand edits, and moves to new versions.
weight: 30
---

`setup.lock` describes exactly what setup installed.
It records each bundle's version and archive checksum, and a hash of every generated file or the target of every generated link.
Every command that changes the project checks the lock first.

## Drift

A generated file **drifts** when its content no longer matches the lock, usually because someone edited it by hand.
`setup check` reports drift and exits 1, so a CI step catches it before it merges.
`update`, `add` and `remove` refuse to overwrite a drifted file and name it instead.

To resolve drift, pick one:

- **Keep the change.** Move it into the bundle and release a new version, or put it outside the managed block of `AGENTS.md`.
- **Discard the change.** Rerun the command with `--force`.

## Updating

```mermaid
%%{init: {"sequence": {"actorMargin": 30, "width": 110}}}%%
sequenceDiagram
  actor You
  participant CLI as setup
  participant Cat as Catalog
  participant Proj as Project
  You->>CLI: outdated
  CLI->>Cat: latest versions?
  CLI-->>You: newer found, exit 1
  You->>CLI: update
  CLI->>Proj: hash files, compare to lock
  alt a file was edited by hand
    CLI-->>You: conflict, nothing written
    You->>CLI: update --force
  end
  CLI->>Cat: download, verify sha256
  CLI->>Proj: write files and setup.lock
  Note over You,Proj: In CI, setup check fails on any drift
```

An update first proves the project matches its lock, then installs verified archives and records the new state.
{.diagram-caption}

Projects are pinned, so nothing changes until you run `setup update`.
Running it with no new versions and no edits writes nothing.

## Released bytes never change

A bundle version names one set of bytes.
`bundle release` refuses to replace an existing archive of the same version with different content, and `--publish` skips a version already published with the same content and fails if the content differs.
That keeps every checksum in every project lock valid.

## Dev-built bundles

In [dev mode]({{< relref "../authoring#try-edits-with-dev-mode" >}}), the lock marks bundles `source: dev` with no archive checksum.
`setup check` fails while any dev bundle is in the lock, even on a clone without `setup.local.yaml`.
`setup unlink` reinstalls released bundles and clears the marker.
