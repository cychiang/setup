---
name: proving-improvements
description: "Proves that a change made something better with honest before/after numbers. Covers defining the metric, measuring baseline and change under the same conditions, repeated runs with median and spread, a noise check, and a claim backed by a table and one chart. Use when claiming something is faster, smaller, cheaper, more accurate or has fewer errors, when making a before/after comparison or running a benchmark, or when showing the impact of a change in a PR, report or slide."
---

# Proving improvements

A claim of improvement is only as good as the measurement behind it. Measure so that a skeptical reader can check every number.

## Before you measure

- Name the metric and its unit. "p50 request latency in ms" is a metric. "Speed" is not.
- Say which direction is better, and what size of change would matter.
- Write down the conditions: machine, data set, load, versions, warm-up. Baseline and change must run under the same conditions. Change one thing only.
- Decide how many runs you will take before you start. Use at least 5 per side, more when runs are noisy.

## Measure

- Run the baseline and the change the same way. Alternate them (A, B, A, B) so drift in the machine hits both sides.
- Warm up first and discard the warm-up runs, or measure cold starts on purpose for both sides. Never compare cold against warm.
- Keep every run. Do not drop a run because it looks bad. If a run failed, fix the cause and rerun the set.
- Check correctness separately from speed. Confirm the work still happened: same output, same row count, tests pass, no errors. A faster run that skipped work is not an improvement. Record a pass or fail for each run.

## Summarize

- Report the median and the spread for each side: the interquartile range (IQR) or min and max. Do not report one run. Do not use the mean when the data is skewed, as latency usually is.
- State percent change with its base: "-27 percent from the baseline median of 405 ms". Compute it as (after - before) / before.
- Run the noise check. The difference must be larger than the run-to-run variation. If the IQRs overlap, call it within noise. When unsure, run an A/A test: measure the baseline against itself. The gap it shows is your noise floor.

`scripts/compare.py` does this from a CSV with columns `variant,value` and an optional `ok` column. It prints median, quartiles, min and max per side, percent change of the median with its base, and a noise verdict. It excludes failed runs and warns about them. It refuses when a side has fewer than 2 good runs.

```bash
python3 .agents/skills/proving-improvements/scripts/compare.py runs.csv --base before --new after   # add --higher-is-better for throughput or accuracy
```

## Present

Use this shape, in this order:

1. **Claim.** One line with the metric, the change, the base and the noise verdict.
2. **Table.** Before and after, with n, median and spread, and the unit in the header.
3. **Chart.** One chart that shows the runs, not only the medians. Follow the diagrams-and-charts skill to choose and draw it.
4. **Method.** Conditions, run count, warm-up, how correctness was checked, and a link to the raw runs and the script.
5. **Limitations.** What you did not test: other hardware, larger data, other load, and anything that could explain the result another way.

Put the raw runs next to the chart as a table, or link the CSV. A reader must be able to recompute every number.

## Common lies

- **Cherry-picked runs.** Best after against worst before. Report every run, and use the median.
- **Truncated y-axis.** A bar axis that starts at 380 makes a 5 percent gain look like 80 percent.
- **Cold against warm.** The second run hits a cache the first run filled.
- **Mean of skewed data.** One slow outlier moves the mean. Use the median and show the spread.
- **Percent without a base.** "50 percent faster" can mean half the time or twice the throughput. Name the base and the metric.
- **Speed without correctness.** The new code is faster because it skipped work, hit an error early or returned cached results.
- **Different conditions.** Another machine, a smaller data set, or a quieter time of day.

## Worked example

A PR adds an index to speed up the order search endpoint. The metric is p50 latency of `GET /orders?q=...` in ms, lower is better. Both sides ran on the same staging host and database snapshot, with 3 warm-up runs discarded and 5 measured runs each, alternated. Every run returned the same 1,240 rows.

**Claim:** median search latency fell 27 percent, from 405 ms to 295 ms. The ranges do not overlap, so the gain is well above run-to-run noise.

| Variant | n | Median (ms) | IQR (ms) | Min to max (ms) |
|---|---|---|---|---|
| before | 5 | 405 | 401 to 412 | 398 to 431 |
| after (index) | 5 | 295 | 293 to 301 | 288 to 312 |

Raw runs, before: 412, 398, 405, 431, 401. After: 288, 301, 295, 293, 312.

**Chart:** a strip plot or box plot of the 10 runs, two groups, value axis "Latency (ms)" starting at zero, titled "Index cut search latency by 27 percent".

**Method:** `runs.csv` and `compare.py` are linked in the PR. An A/A run of the baseline showed a 0.5 percent gap with overlapping IQRs, so the noise floor sits far below 27 percent.

**Limitations:** one host and one snapshot of 2 million orders. Write latency on order insert was not measured and may rise with the new index.

## Checks before you finish

- Are the metric, unit and better direction stated?
- Did both sides run under the same conditions, with warm-up handled the same way?
- Do you report median and spread from repeated runs, with the base of the percent change named?
- Is the difference bigger than the noise?
- Did every run do the full, correct work?
- Are the raw numbers beside the chart?
