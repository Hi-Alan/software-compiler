#!/usr/bin/env python3
"""Merge the six extraction batches and mark cross-batch duplicates.

Rule (owner-approved 2026-11-24): two points are duplicates when they have the
same kind, come from different batches, and their primary source ranges (the
first file:line entry of `source`) overlap. In each duplicate group the point
from the earliest batch in ORDER is kept; the others get `dup_of`. Nothing is
deleted. Denominator = status ok and dup_of is null.

Run from this directory: python3 merge.py   (rewrites requirements.merged.jsonl)
"""
import collections, json, re, sys

ORDER = ["E1-AU", "E1-PD", "E1-PT", "E2-SO", "E2-PO", "E2-SEC"]


def primary(source):
    m = re.match(r"\s*([^:,，;；]+):(\d+)(?:-(\d+))?", source)
    if not m:
        return None
    a = int(m.group(2))
    return m.group(1).strip(), a, int(m.group(3) or a)


rows = []
for rank, batch in enumerate(ORDER):
    for line in open(f"requirements.{batch}.jsonl", encoding="utf-8"):
        if line.strip():
            r = json.loads(line)
            r["batch"], r["_rank"], r["_n"] = batch, rank, len(rows)
            rows.append(r)

parent = list(range(len(rows)))


def find(i):
    while parent[i] != i:
        parent[i] = parent[parent[i]]
        i = parent[i]
    return i


index = collections.defaultdict(list)
for r in rows:
    p = primary(r["source"])
    if p:
        index[(r["kind"], p[0])].append((p[1], p[2], r["_n"]))
for group in index.values():
    for i, (a1, b1, n1) in enumerate(group):
        for a2, b2, n2 in group[i + 1:]:
            if rows[n1]["batch"] != rows[n2]["batch"] and a1 <= b2 and a2 <= b1:
                parent[find(n1)] = find(n2)

keeper = {}
for r in rows:
    g = find(r["_n"])
    if g not in keeper or (r["_rank"], r["_n"]) < (rows[keeper[g]]["_rank"], keeper[g]):
        keeper[g] = r["_n"]

with open("requirements.merged.jsonl", "w", encoding="utf-8") as out:
    for r in rows:
        k = keeper[find(r["_n"])]
        r["dup_of"] = None if k == r["_n"] else rows[k]["id"]
        out.write(json.dumps({x: v for x, v in r.items() if not x.startswith("_")}, ensure_ascii=False) + "\n")

ids = [r["id"] for r in rows]
assert len(ids) == len(set(ids)), "duplicate ids"
den = [r for r in rows if r["status"] == "ok" and r["dup_of"] is None]
dup = [r for r in rows if r["dup_of"]]
blk = [r for r in rows if r["status"] == "blocked" and r["dup_of"] is None]
w = lambda xs: sum(x["weight"] for x in xs)
print(f"rows {len(rows)} | denominator {len(den)} points weight {w(den)} | "
      f"blocked {len(blk)} weight {w(blk)} | duplicates {len(dup)} weight {w(dup)}")
print("duplicates by kind", dict(collections.Counter(r["kind"] for r in dup)))
print("denominator weight by kind", {k: w([r for r in den if r["kind"] == k]) for k in sorted({r["kind"] for r in den})})
