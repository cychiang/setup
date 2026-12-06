---
title: Catalog resolution
description: Where setup looks for bundles, in order.
weight: 40
---

A **catalog** is where setup finds bundles.
It can be a GitHub repo with bundle releases (`github:owner/repo`), a local folder of release archives, or a source catalog folder for dev mode.

You rarely need `--catalog`.
setup picks the first catalog it finds in this order:

```mermaid
flowchart TD
  q1{"Dev link in<br/>setup.local.yaml?"} -- "yes" --> dev["Linked source catalog<br/>(dev mode)"]
  q1 -- "no" --> q2{"--catalog flag?"}
  q2 -- "yes" --> flag["--catalog"]
  q2 -- "no" --> q3{"catalog: in<br/>setup.yaml?"}
  q3 -- "yes" --> cfg["setup.yaml"]
  q3 -- "no" --> q4{"SETUP_CATALOG<br/>set?"}
  q4 -- "yes" --> env["SETUP_CATALOG"]
  q4 -- "no" --> def["Default<br/>github:cychiang/setup"]
```

setup checks five places in a fixed order and uses the first catalog it finds.
{.diagram-caption}

1. The dev link in `setup.local.yaml`, if the project is in dev mode.
2. `--catalog` on the command line.
3. `catalog:` in the project's `setup.yaml`. Init records the catalog it used here, so a project keeps its catalog when the default changes.
4. The `SETUP_CATALOG` environment variable. Set it once to use your own catalog everywhere.
5. The built-in default, `github:cychiang/setup`.

A `--catalog` folder that holds `sources.yaml` or `<bundle>/bundle.yaml` is a source catalog and enters dev mode.
A folder of `.tar.gz` archives means released bundles.

Build-mode commands, such as `bundle check`, read `./bundles` by default and take `--catalog <dir>` for another folder.
