---
name: data-collection
description: "Collect datasets so every later number can be traced and rebuilt. Use when downloading, scraping, exporting, querying or receiving data (CSV, Excel, JSON, API responses, PDF tables, web pages), when starting an analysis or report that needs data, or when asked where a number came from."
---

# Data collection

A finding is only as good as the trail behind it. Collect data so that anyone can see where each dataset came from and fetch it again.

## Folder layout

Keep each analysis in one folder:

```
data/
  raw/          exactly as received, never edited
  clean/        derived from raw/ by a script
  SOURCES.md    one entry per raw file
scripts/
  fetch_*.py    how each raw file was obtained
  clean_*.py    how raw/ became clean/
```

Use whatever language the project uses. The rule is that scripts, not hand edits, produce `raw/` and `clean/`.

## Record every source

Add an entry to `data/SOURCES.md` the moment a file lands in `raw/`:

```markdown
## raw/prices_2026-11.csv
- Source: <URL, API endpoint and query, database and query, or the person who sent it>
- Retrieved: 2026-12-01T09:30Z by scripts/fetch_prices.py
- License or terms: <license name or link; "unknown" if you could not find one>
- Covers: <entities, period, frequency, time zone>
- Units: <currency and scale, percent or basis points, per-share or total>
- Known issues: <gaps, revisions, survivorship, delays>
- sha256: <hash of the file>
```

If you cannot fill in Source, say so to the user before you use the data.

## Fetch with scripts

- Write a script for each source instead of downloading by hand, so a rerun gets the same data or shows what changed.
- Save the response unchanged in `raw/`. Name files with the source and the period, such as `sec_10k_aapl_2025.json`.
- Pin what can move: the query parameters, the API version, the date range. Never fetch "latest" without recording which date that was.
- Read credentials from environment variables. Never write keys into scripts, notebooks or `SOURCES.md`.

## Respect the source

- Read the terms of use and robots.txt before you scrape a site. Prefer an official API or bulk download when one exists.
- Stay within published rate limits. Add a delay between requests and back off on HTTP 429 and 5xx.
- Do not collect personal data the task does not need. If a dataset holds personal data, tell the user.
- Record the license. Data you may read is not always data you may republish in a report.

## Files you receive

- For spreadsheets, note the sheet, the header row and any merged or hidden cells. Export each sheet you use to CSV in `clean/` with a script.
- For PDF tables, record the page numbers. Check extracted totals against the totals printed in the document.
- For pasted numbers, save them to a file in `raw/` with the date and who provided them.

## Clean a copy

- Do all cleaning in `scripts/clean_*.py`. Read from `raw/`, write to `clean/`.
- Parse types at load time: dates with an explicit format and time zone, numbers with their unit, and identifiers as strings so leading zeros survive.
- Count rows in and rows out of each step. Log every dropped or changed row with the reason.
- Do not fill gaps or remove outliers silently. Report what you changed so the analysis can say so.

## Before you analyze

- Every file in `raw/` has an entry in `SOURCES.md`.
- `clean/` can be rebuilt from `raw/` by running the clean scripts.
- Units, currency, time zone and period are stated for every numeric column.
- Next, profile the clean data with the `explore-data` skill.
