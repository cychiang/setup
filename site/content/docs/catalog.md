---
title: Bundle catalog
linkTitle: Bundle catalog
description: Every bundle in this catalog, with its layer, version, skills, source and license.
weight: 40
---

This table is generated from `bundles/*/bundle.yaml` each time the site is built, so it always matches the repo.
Versions are the ones in the repo. Every bundle here is released on the default catalog; a version bump reaches projects once it is published.
Run `setup list` in a project to see what its catalog has released.

{{< catalog-table >}}

**Notes on local skills.**
Skills marked "this repo" are written in this repo.
Two of them build on upstream work.
`financial-statements` is adapted from `anthropics/knowledge-work-plugins` (Apache-2.0) and ships with its `LICENSE.upstream`.
`maestro` was written from the Maestro documentation (Apache-2.0).

Third-party licenses are read from the `LICENSE` file at the commit pinned in `bundles/sources.lock`.
Release archives carry that file next to each third-party skill.
See [security and licensing]({{< relref "security" >}}).
