#!/usr/bin/env python3
"""Generate results.json by REALLY executing the produced sqlite SQL.

Usage: gen_results.py <analytics.json> <sql_dir> <out.json> [--seed-only]

It builds a throwaway sqlite DB from the schema/seed below, binds each query's
params (each window param resolves its OWN `bound` against BASE; value params
taken from the manifest's `value`), executes sql/<id>.sqlite.sql, and records
every returned row keyed by query id.

S7b: every statement now carries one predicate HOLE per scanned relation, a
named-parameter token `:scc_auth_<n>` the HOST fills with a row-visibility
predicate (internal/analytics/sqlgen.go's authSlot). Python's sqlite3 raises
ProgrammingError on an unbound named parameter, so this generator replaces each
token with `1 = 1` — the semantically faithful no-op ("no visibility
restriction", the compiler's own documented fallback and the pre-S7b
behaviour). The same substitution lives in the value gate
(internal/conformance/value_gate_test.go); keep the two in lockstep.
"""
import datetime
import json
import re
import sqlite3
import sys

# S7b predicate-hole marker (see module docstring). Same shape the value gate
# matches.
SLOT_TOKEN = re.compile(r":scc_auth_[0-9]+")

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
    # R48 (valuegate-bound): customer 5 exists ONLY to carry seed rows in the
    # PAST windows the `compare` twins bind to. It owns NO deal inside any
    # duration window, so it cannot disturb the R44 INNER-JOIN signature; and
    # its visits are all outside [2026-01-01,2026-02-01), so the "current
    # period" corpus is untouched. See SEED_VISITS / SEED_DEALS below.
    (5, "Echo", "normal", "web"),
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
    # R48 — past-window coverage for the `compare` twins (customer 5, no in-window
    # deal). Anchor B = 2026-01-01 (month anchor day 1). Each row names the twin
    # window it feeds and the count it is meant to make discriminate:
    #   (7) 2025-11-10 -> visits_vs_prev_prev CORRECT [-2,-1)=[2025-11-01,2025-12-01)
    #   (8) 2025-10-10 -> visits_vs_prev_prev SHIFTED [-3,-1)=[2025-10-01,2025-12-01)
    #                    => correct=1, shifted=2 (平移一位可分辨)
    #   (9) 2025-01-15 -> visits_year_ago_prev CORRECT [-12,-11)=[2025-01-01,2025-02-01)
    #   (10)2024-12-15 -> visits_year_ago_prev SHIFTED [-13,-11)=[2024-12-01,2025-02-01)
    #                    => correct=1, shifted=2
    (7, 5, "done", "onsite", 10, 0, "2025-11-10T10:00:00Z", "2025-11-10"),
    (8, 5, "done", "onsite", 20, 0, "2025-10-10T10:00:00Z", "2025-10-10"),
    (9, 5, "done", "onsite", 30, 0, "2025-01-15T10:00:00Z", "2025-01-15"),
    (10, 5, "done", "onsite", 40, 0, "2024-12-15T10:00:00Z", "2024-12-15"),
]

# The reference instant the per-query `bound` anchors are measured from. It is
# the corpus's "now": `anchor: month, months: 0` is a month start, and the
# committed main-period queries (from {month,0} to {month,1}) land on
# [2026-01-01, 2026-02-01) — the window the previous fixed-WINDOW generator
# hard-coded for every query. R48 (valuegate-bound) instead resolves EACH query's
# own `bound` from this base, so a shifted twin binds a shifted window.
BASE = datetime.date(2026, 1, 1)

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
    # R48 — deals_year_ago_prev coverage (customer 5; closed_on outside every
    # duration window, and customer 5's visits are past-dated, so these do NOT
    # enter duration_*).
    #   (5) 2025-06-01 -> CORRECT [-1y,0y)=[2025-01-01,2026-01-01)
    #   (6) 2024-06-01 -> SHIFTED [-2y,0y)=[2024-01-01,2026-01-01)
    #                    => correct=1, shifted=2
    (5, 5, "2025-06-01", "won"),
    (6, 5, "2024-06-01", "won"),
]


def build_db(conn):
    conn.executescript(SCHEMA)
    conn.executemany("INSERT INTO customers VALUES (?,?,?,?)", SEED_CUSTOMERS)
    conn.executemany("INSERT INTO visits VALUES (?,?,?,?,?,?,?,?,NULL,NULL)", SEED_VISITS)
    conn.executemany("INSERT INTO deals VALUES (?,?,?,?)", SEED_DEALS)
    conn.commit()


def _add_months(d, n):
    m = d.month - 1 + n
    y = d.year + m // 12
    m = m % 12 + 1
    leap = y % 4 == 0 and (y % 100 != 0 or y % 400 == 0)
    dim = [31, 29 if leap else 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][m - 1]
    return datetime.date(y, m, min(d.day, dim))


def resolve_bound(b):
    """Resolve one param `bound` to a concrete YYYY-MM-DD against BASE.

    Mirrors internal/analytics/window.go's anchor semantics: the anchor names the
    calendar instant the offsets are measured from (month -> the month start,
    year -> the year start, day -> BASE itself), then years/months/days are added.
    """
    anchor = b.get("anchor")
    if not anchor:
        return None
    if anchor == "month":
        a = BASE.replace(day=1)
    elif anchor == "year":
        a = BASE.replace(month=1, day=1)
    else:  # "day" / "week" — BASE is already the instant
        a = BASE
    a = _add_months(a, 12 * b.get("years", 0) + b.get("months", 0))
    a = a + datetime.timedelta(days=b.get("days", 0))
    return a.isoformat()


def bindings(params):
    out = {}
    for p in params or []:
        name = p.get("name")
        if not name:
            continue
        if p.get("bound"):
            # R48: bind the query's OWN bound, not a global fixed window.
            val = resolve_bound(p["bound"])
            if val is not None:
                out[name] = val
        elif "value" in p:
            out[name] = p["value"]
        elif p.get("kind") == "date":
            # A window param with no materialised bound/value: bind the anchor.
            out[name] = BASE.isoformat()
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
        # Fill the S7b predicate holes with the no-op predicate (see module
        # docstring) before executing; the token itself is not a bindable value.
        sql = SLOT_TOKEN.sub("1 = 1", sql)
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
