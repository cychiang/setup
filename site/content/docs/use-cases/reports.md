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
- `concise-explaining`, for answers that lead with the result, and `explaining-problems`, for bugs, fixes and decisions in an order a reader can trust.
- `diagrams-and-charts`, for choosing and drawing the right labelled chart, and `proving-improvements`, for before and after measurements with spread and a noise check.
- `pdf-reports`, for structured PDF reports with cited sources, built with Typst.

## Data report

```sh
setup init --bundles base,data-analysis,diagrams-and-charts,pdf-reports
```

The agent collects, analyzes, checks, then writes a PDF with charts. It gets:

- `data-collection`, which keeps raw data unchanged, records every source, and writes fetch and clean scripts.
- `explore-data`, `statistical-analysis` and `validate-data` from `anthropics/knowledge-work-plugins` (Apache-2.0).
- The same chart and PDF skills as the finance report.
