#!/usr/bin/env python3
"""Generate results.json by REALLY executing the produced sqlite SQL.

Usage: gen_results.py <analytics.json> <sql_dir> <out.json> [--seed-only]

It builds a throwaway sqlite DB from the schema/seed below, binds each query's
params (window edges from/ to supplied here; value params taken from the
manifest's `value`), executes sql/<id>.sqlite.sql, and records every returned
row keyed by query id.
"""
import json
import sqlite3
import sys

SCHEMA = """
CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, level TEXT, source TEXT);
CREATE TABLE visits (
  id INTEGER PRIMARY KEY,
  customer_id INTEGER,
  status TEXT,
  kind TEXT,
  amount INTEGER,
  is_priority BOOLEAN,
  created_at TEXT,
  visited_on TEXT,
  remark TEXT,
  internal_token TEXT
);
CREATE TABLE deals (
  id INTEGER PRIMARY KEY,
  customer_id INTEGER,
  closed_on TEXT,
  stage TEXT
);
"""

SEED_CUSTOMERS = [
    (1, "Acme", "vip", "web"),
    (2, "Borealis", "normal", "store"),
    (3, "Cinder", "vip", "web"),
    # Customer 4 has NO visit. Its one `open` deal is the row the R44
    # discriminating corpus (duration_by_stage) needs: every row of the `open`
    # stage lacks a correlated MIN(date) row, so the INNER JOIN drops the group
    # whole while a LEFT JOIN keeps it as COALESCE(AVG(NULL),0)=0.
    (4, "Delta", "normal", "web"),
]

# (id, customer_id, status, kind, amount, is_priority, created_at, visited_on).
# visited_on is the real temporal field the analysis corpus declares (BIR 0.5,
# RFC-0023); the bucket query visits_by_month reads it. Its value mirrors the
# created_at day so the two agree.
SEED_VISITS = [
    (1, 1, "planned", "onsite", 100, 1, "2026-01-05T09:00:00Z", "2026-01-05"),
    (2, 1, "done", "phone", 250, 1, "2026-01-06T10:00:00Z", "2026-01-06"),
    (3, 2, "done", "onsite", 40, 0, "2026-01-07T11:00:00Z", "2026-01-07"),
    (4, 2, "lost", "phone", 0, 0, "2026-01-08T12:00:00Z", "2026-01-08"),
    (5, 3, "done", "onsite", 500, 1, "2026-01-09T13:00:00Z", "2026-01-09"),
    (6, 3, "planned", "phone", 75, 0, "2025-12-31T23:00:00Z", "2025-12-31"),  # outside window
]

WINDOW = {"from": "2026-01-01", "to": "2026-02-01"}

# (id, customer_id, closed_on, stage). The duration queries (duration_decision_days
# / median_decision_days, T-F3/R44) read these: a span is the customer's EARLIEST
# visit (the INNER JOIN's MIN(visited_on)) to the deal's close. The three `won`
# deals belong to customers that HAVE visits, so every `won` deal matches and the
# INNER JOIN's row-dropping is invisible at the value layer for them. The `open`
# deal (id 4) belongs to customer 4, which has NO visit: it is the one row whose
# group (`open`, in duration_by_stage) the INNER JOIN drops whole — the R44
# discriminating corpus. Spans: c1 2026-01-05→2026-01-20 = 15, c2 2026-01-07→
# 2026-01-16 = 9, c3 2025-12-31→2026-01-31 = 31; AVG over the matched = 55/3, and
# duration_by_stage's `won` group is that same 55/3 under INNER; median = 15.
SEED_DEALS = [
    (1, 1, "2026-01-20", "won"),
    (2, 2, "2026-01-16", "won"),
    (3, 3, "2026-01-31", "won"),
    (4, 4, "2026-01-15", "open"),
]


def build_db(conn):
    conn.executescript(SCHEMA)
    conn.executemany("INSERT INTO customers VALUES (?,?,?,?)", SEED_CUSTOMERS)
    conn.executemany("INSERT INTO visits VALUES (?,?,?,?,?,?,?,?,NULL,NULL)", SEED_VISITS)
    conn.executemany("INSERT INTO deals VALUES (?,?,?,?)", SEED_DEALS)
    conn.commit()


def bindings(params):
    out = {}
    for p in params or []:
        name = p.get("name")
        if not name:
            continue
        if name in WINDOW:
            out[name] = WINDOW[name]
        elif "value" in p:
            out[name] = p["value"]
        elif p.get("kind") == "date":
            # A window param with no materialised value: bind the low edge.
            out[name] = WINDOW.get(name, "2026-01-01")
    return out


def main():
    contract_path, sql_dir, out_path = sys.argv[1], sys.argv[2], sys.argv[3]
    with open(contract_path) as f:
        man = json.load(f)

    conn = sqlite3.connect(":memory:")
    build_db(conn)

    results = {}
    for q in man["queries"]:
        qid = q["id"]
        sql_path = f"{sql_dir}/{qid}.sqlite.sql"
        with open(sql_path) as f:
            sql = f.read()
        binds = bindings(q.get("params"))
        cur = conn.execute(sql, binds)
        names = [d[0] for d in cur.description]
        rows = [dict(zip(names, r)) for r in cur.fetchall()]
        results[qid] = rows

    with open(out_path, "w") as f:
        json.dump(results, f, indent=2, sort_keys=True, ensure_ascii=False)
        f.write("\n")
    print(json.dumps({k: len(v) for k, v in results.items()}, ensure_ascii=False))


if __name__ == "__main__":
    main()
