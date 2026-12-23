---
name: report
description: "Make a short visual report: one web page with an answer, key numbers, and charts or diagrams, built from a Markdown file by a script and filed in a searchable library. Use only when the user asks for a visual report, a one-page explainer, or a page with charts to explain or share something, asks to find, update or restyle a saved report, or wants to see or compare the report styles. Not for a quick summary in chat (use tldr), a PDF, or an ordinary answer."
---

# Report

You choose what matters and write Markdown. `scripts/report.py` checks it and makes the page, so every report has the same shape and the same Markdown always gives the same page. It needs Python 3.9 or later and nothing else.

In the commands below, `report.py` is short for `python3 .agents/skills/report/scripts/report.py`.

## Steps

1. **Look for what exists.** Run `report.py find "<topic words>"`, in every language the user works in.
   - Same topic: read that `report.md` and update it. Save the new facts as another source file and add it to `sources`, even when they came from the chat. Correct the title, answer and `open`, set `updated`, and say what is new in `changed`. Then go to step 5.
   - A page with only a link: read the page, then start a report from it. Keep its link in step 8 only when it is a web page you can republish.
   - Similar topic: show the matches and ask.
   - "no library": run `report.py init` once.
2. **Choose its place.** Run `report.py collections` and pick by description. When none fits, propose a name and description and wait for a yes, unless the user already named one. Then run `report.py new-collection <name> --description "<what belongs>"`.
3. **Start it.** Run `report.py new --collection <c> --topic <folder-name> --title "<the finding>" --question "<what the reader asks>" --lang en|zh`. It prints the path. Use the language of the user's request.
4. **Keep the source.** Save the material you are condensing as `source.md` beside the report, without secrets. The check looks up every number there. It proves a number was copied, not that you described it correctly, so reread each one against the source. `sources` can list more files, split by commas. An https link there is shown to the reader but not checked, so save the text you used from it as a file too.
5. **Write it** with the format below. Run `report.py check <report.md>` until it says ok.
6. **Let the user pick the style.** Skip this for an update, which keeps its style, and when the user or their standing instructions already name one. Run `report.py styles <report.md>`, with `--for others` when other people will read it. It suggests a style, says why, and writes a picker: one page with a tab for each style this report can use. Show the picker: open it, or publish it privately when the collection is `publish: auto`. It is not the report's page, so do not `link` it. Give your pick with one reason, and ask. Set `style:` to the answer. When the user cannot answer now, use the suggestion and say so.
7. **Save it.** Run `report.py save <report.md>`. Look at the page once, at phone and desktop width, if you can open one.
8. **Publish it** when `save` prints `publish: auto` and you have a tool that publishes private pages. For `publish: ask`, ask first. Update the page that `page:` names when there is one, and never make a second page for the same report. Then run `report.py link <report.md> <url>`.

Reply with the answer in one sentence and the link or path. Do not repeat the report.

## Decide before you write

- Write the question, then the answer, then the three to five facts the reader must not lose. Everything else has to earn its place.
- Keep what failed, what is unchecked and what is only inferred. Put it in `open`.
- Pick each visual by what it shows. Use none when a sentence does the job.

| The reader needs to see | Block |
|---|---|
| Which is bigger | `bars` |
| How a value changed | `line` |
| What to do or what happened, in order | `steps` |
| Options or items on the same attributes | `compare` |
| What leads to what, or how parts connect | `flow` |

## Format

````markdown
---
title: The finding, as a sentence
question: What the reader asked
collection: work
topic: idle-cpu
lang: en
style: brief
tags: cpu, virtual machine
updated: 2026-01-31
changed: What is new since the last version
sources: source.md
---

The answer, in one short paragraph.

```facts
2.8 cores | used by the virtual machine while idle
```

## A heading that states a point

One or two sentences.

```bars
title: The finding this chart shows
unit: CPU cores
---
*Virtual machine | 2.8
Everything else | 1
```

```open
Not measured on battery.
```

```derived
3.8 | 2.8 + 1 cores
```
````

- Every visual starts with `title:`, then `unit:` for `bars` and `line`, then an optional `source:`, then `---`. The other blocks hold only rows.
- `facts` rows are `value | label`, up to 4, before the first heading. `open` has up to 4 rows. `derived` explains each number that is not in a source.
- `*` marks the one row or box that matters.
- `bars` and `line` rows are `label | number`, from zero up. `steps` rows are `name | detail`. The first `compare` row is the header, with up to 4 columns.
- `flow` rows are `from -> to :: label`, up to 12 boxes and 4 side by side, with no loops.
- Up to 8 `bars`, 24 `line` points, 7 `steps` and 7 `compare` rows. A cell holds up to 16 words.
- The answer has up to 50 words. Up to 5 sections follow, with one visual and 60 words of text each. The whole report stays under 320 words. A Chinese character counts as about 0.6 of a word.
- Put the section the reader must see first. `brief` folds the later ones, except `steps`.
- `tags` are words people may search for that the title lacks, in each language the user works in.
- When the check says to cut, cut a point. Do not shorten words or move text into a chart to get under a limit.

## Styles

| Style | Shape | Suggested when |
|---|---|---|
| `map` | One large diagram with notes; needs a `flow` block | The first visual is a `flow` with 4 or more boxes |
| `story` | Full-width bands, one point and one visual each | Others will read it, and 3 or more headed sections have a visual |
| `dashboard` | Number tiles and a grid of panels | 3 or more `facts`, and 2 or more of `bars`, `line` and `compare` |
| `brief` | One column: answer, key numbers, one visual, the rest folded | Anything else |

The first row that fits wins. It is a rule of thumb about the content, so go against it when you know better, and say why.

When the user only wants to see the styles, run `report.py styles` with no file. It shows a built-in sample.

## Library

The library is `~/reports`, or `$REPORTS_HOME`. Each saved version is kept in its local Git history. `INDEX.md` and `index.html` list everything. In a sandbox that is thrown away, set `REPORTS_HOME` to a folder the user keeps.

To list pages that already exist elsewhere, write a JSON list of `title`, `url` and `collection`, then run `report.py import <file.json>`. It only adds links.
