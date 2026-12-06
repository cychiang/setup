#!/usr/bin/env python3
"""Summarize before/after benchmark runs from a CSV. Standard library only.

CSV columns: variant,value[,ok]. One row per run. `ok` is optional; a value of
0, false, no or fail marks a run whose work did not complete.

Usage: compare.py runs.csv [--base before] [--new after] [--lower-is-better | --higher-is-better]
"""
import argparse
import csv
import statistics
import sys

FAILED = {"0", "false", "no", "fail", "failed"}


def summarize(values):
    q1, med, q3 = statistics.quantiles(values, n=4, method="inclusive")
    return {"n": len(values), "median": med, "q1": q1, "q3": q3,
            "min": min(values), "max": max(values)}


def main():
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("csv")
    p.add_argument("--base", default="before")
    p.add_argument("--new", default="after")
    g = p.add_mutually_exclusive_group()
    g.add_argument("--lower-is-better", dest="lower", action="store_true", default=True)
    g.add_argument("--higher-is-better", dest="lower", action="store_false")
    a = p.parse_args()

    runs, failed = {}, {}
    with open(a.csv, newline="") as f:
        reader = csv.DictReader(f)
        if not {"variant", "value"} <= set(reader.fieldnames or []):
            sys.exit(f"{a.csv}: need columns variant,value (found {reader.fieldnames})")
        for line, row in enumerate(reader, start=2):
            v = row["variant"].strip()
            if (row.get("ok") or "").strip().lower() in FAILED:
                failed[v] = failed.get(v, 0) + 1
                continue
            try:
                runs.setdefault(v, []).append(float(row["value"]))
            except (TypeError, ValueError):
                sys.exit(f"{a.csv}:{line}: value {row['value']!r} is not a number")

    for v in (a.base, a.new):
        if len(runs.get(v, [])) < 2:
            sys.exit(f"INCONCLUSIVE: need at least 2 good runs of '{v}', found {len(runs.get(v, []))}")

    s = {v: summarize(runs[v]) for v in (a.base, a.new)}
    print("variant\tn\tmedian\tq1\tq3\tmin\tmax\tfailed")
    for v in (a.base, a.new):
        r = s[v]
        print(f"{v}\t{r['n']}\t{r['median']:g}\t{r['q1']:g}\t{r['q3']:g}\t{r['min']:g}\t{r['max']:g}\t{failed.get(v, 0)}")

    b, n = s[a.base], s[a.new]
    if b["median"] == 0:
        sys.exit(f"INCONCLUSIVE: the {a.base} median is 0, so a percent change is undefined; report the absolute change instead")
    change = (n["median"] - b["median"]) / b["median"] * 100
    print(f"\nchange: {change:+.1f}% of the {a.base} median ({b['median']:g} -> {n['median']:g})")

    better = n["median"] < b["median"] if a.lower else n["median"] > b["median"]
    if n["max"] < b["min"] or n["min"] > b["max"]:
        verdict = "clear: the min-max ranges do not overlap"
    elif n["q3"] < b["q1"] or n["q1"] > b["q3"]:
        verdict = "likely: the IQRs do not overlap, but the full ranges do"
    else:
        verdict = "within noise: the IQRs overlap"
    direction = "better" if better else "worse" if n["median"] != b["median"] else "unchanged"
    if verdict.startswith("within noise"):
        direction = f"no clear change (median looks {direction})"
    print(f"direction: {direction}\nnoise check: {verdict}")
    if min(b["n"], n["n"]) < 5:
        print("warning: fewer than 5 good runs per variant; spread is unreliable")
    if failed:
        print("warning: failed runs were excluded; fix them before claiming a speedup")


if __name__ == "__main__":
    main()
