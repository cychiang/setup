---
title: Finance and data reports
linkTitle: Reports
description: Collect data, analyze it, and produce a PDF report with cited sources and honest charts.
weight: 10
---

## Finance report

```sh
setup init --bundles base,finance,concise-explaining,diagrams-and-charts,pdf-reports
```

The agent gets:

- `money-precision` for decimals, rounding and currency, and `financial-statements`, adapted from `anthropics/knowledge-work-plugins` (Apache-2.0).
- `concise-explaining`, for answers that lead with the result.
- `diagrams-and-charts`, for choosing and drawing the right labelled chart.
- `pdf-reports`, for structured PDF reports with cited sources, built with Typst.

## Data report

```sh
setup init --bundles base,data-analysis,diagrams-and-charts,pdf-reports
```

The agent collects, analyzes, checks, then writes a PDF with charts. It gets:

- `data-collection`, which keeps raw data unchanged, records every source, and writes fetch and clean scripts.
- `explore-data`, `statistical-analysis` and `validate-data` from `anthropics/knowledge-work-plugins` (Apache-2.0).
- The same chart and PDF skills as the finance report.

All of these bundles are released on the default catalog.
The repo already has newer versions of two of them.
`concise-explaining` 0.2.0 adds `explaining-problems`, and `diagrams-and-charts` 0.2.0 adds `proving-improvements`.
They reach projects once they are released. Run `setup list` to see what the catalog offers.
