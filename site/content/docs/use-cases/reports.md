---
title: Finance and data reports
linkTitle: Reports
description: Produce a PDF report with cited sources, or a one-page visual report and a short summary.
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

## One-page visual report

```sh
setup init --bundles base,visual-reports
```

Ask for a visual report, a one-page explainer or a TL;DR. The agent gets:

- `report`, which writes a short Markdown file and runs a bundled script on it. The script refuses a report that is too long or holds a number the source does not, and makes one self-contained HTML page. The same Markdown always gives the same page.
- `tldr`, for one answer and at most five points in the chat.

The script needs Python 3.9 or later. A report uses one of four styles: `brief`, `dashboard`, `story` or `map`. The agent suggests one from what the report contains and shows you your report in each style it can use, so that you can pick. `map` needs a diagram. To see the styles first, ask for a demo.

Reports are kept in `~/reports`, outside your projects, so that one library serves all of them. Set `REPORTS_HOME` to use another folder. Each collection has a `COLLECTION.md` that says what belongs in it. The agent looks for an existing report before it starts a new one, and earlier versions stay in the library's local Git history. `setup` itself writes only inside the project; the report script creates the library the first time you ask for a report.
