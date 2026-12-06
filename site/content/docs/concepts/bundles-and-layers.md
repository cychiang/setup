---
title: Bundles and layers
description: A bundle covers one concern and belongs to one of three layers.
weight: 10
---

A **bundle** is a folder in the catalog that covers exactly one concern.
It holds skills, which are `SKILL.md` folders, and optional instruction snippets for `AGENTS.md`.
A skill is either one you wrote or a reference to a skill in a pinned third-party repo.

Each bundle belongs to one **layer**.
A project takes `base` plus any number of domain bundles plus any number of type bundles.

```mermaid
flowchart TB
  base["base<br/>one bundle,<br/>every project"]
  domain["domain<br/>subject knowledge<br/>finance, godot"]
  type["type<br/>way of working<br/>pdf-reports, tdd"]
  project(["Your project<br/>base + domains + types"])
  base --> project
  domain --> project
  type --> project
```

A project combines one base bundle with any number of domain and type bundles.
{.diagram-caption}

| Layer | Meaning | Test |
|---|---|---|
| `base` | Included in every project. | Would you want it regardless of the subject or the kind of work? |
| `domain` | Knowledge about a subject, such as finance. | Would you still want it if you switched from a notebook to a service? |
| `type` | A way of working, such as producing PDF reports. | Would you still want it if you switched subjects? |

## Rules

- **Bundles never include other bundles.** A bundle can list `suggests`, other bundles that pair well with it. This is advice only. Nothing is installed automatically.
- **Skill names are unique across the catalog.** `bundle check` enforces this, and init rejects collisions.
- **Instructions join in layer order.** Base comes first, then domains, then types. Each bundle's text goes under its own heading in one managed block of `AGENTS.md`. When instructions contradict, the project wins, then domain, then type, then base.
- **A project can switch items off.** `setup.yaml` can disable any bundle item by name, for example `disable: [finance/skills/x]`.
- **Each bundle has its own version**, released on its own schedule with a tag like `finance/v0.1.2`.

## What a bundle looks like

```yaml
# bundles/data-analysis/bundle.yaml
name: data-analysis
layer: type
version: 0.1.0
description: Collect data with recorded provenance, profile it, find statistically sound insights and check them before they are reported.
suggests: [diagrams-and-charts, pdf-reports]
skills:
  - local: data-collection           # bundles/data-analysis/skills/data-collection
  - source: anthropic-kwp            # registered in sources.yaml, pinned in sources.lock
    path: data/skills/explore-data
```

See the [bundle catalog]({{< relref "../catalog" >}}) for every bundle, or [authoring bundles]({{< relref "../authoring" >}}) to make your own.
