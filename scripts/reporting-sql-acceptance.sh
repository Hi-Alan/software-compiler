#!/usr/bin/env bash
# S4-B SQL dialect golden (scripts/reporting-sql-acceptance.sh)
#
# Proves the reporting vocabulary's aggregate spellings — count,
# count_distinct, sum, avg, median (window-function whole-query form) — and
# the breakdown GROUP BY composition produce identical semantics on SQLite
# AND MySQL 8, executing the SQL the compiler actually generated for
# examples/crm: the all_time cells (which carry no window bindings) plus one
# substituted window cell for the half-open boundary rule.
#
# The vectors pin the acceptance matrix:
#   median [1,2,100] -> 2      median [1,2,3,100] -> 2.5
#   median [2,2,4]   -> 2      NULLs dropped before ranking; empty set -> 0
#   count counts rows (NULL amounts included); count_distinct drops NULLs
#   sum/avg coalesce to 0 on empty/all-NULL windows
#   a record exactly at the window's upper bound is excluded (half-open)
#
# Requirements: go, python3, docker (mysql:8.0 image), port 33099 free.
set -euo pipefail
cd "$(dirname "$0")/.."

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"; docker rm -f scc-mysql-golden >/dev/null 2>&1 || true' EXIT

echo "== building compiler"
go build -o "$WORK/scc" ./cmd/scc

echo "== compiling examples/crm (v2)"
"$WORK/scc" compile examples/crm -o "$WORK/out" --pipeline v2 >/dev/null

CTRL="$WORK/out/backend/app/Http/Controllers/Api/VisitController.php"
test -f "$CTRL" || { echo "FAIL: VisitController.php missing"; exit 1; }

echo "== extracting reporting SQL from the generated artifact"
python3 - "$CTRL" > "$WORK/sqls.json" <<'PY'
import json, re, sys

body = open(sys.argv[1]).read()
# One stats cell / breakdown query per line, PHP single-quoted strings.
cell = re.compile(r"\['range' => '([^']+)', 'metric' => '([^']+)', 'sql' => '((?:\\'|[^'])*)'\]")
qonly = re.compile(r"\['range' => '([^']+)', 'sql' => '((?:\\'|[^'])*)'\]")
# A region whose two dialects differ emits the driver switch instead of one
# string: both arms are the generated SQL and both are exercised here, in
# this engine's arm.
qswitch = re.compile(
    r"\['range' => '([^']+)', 'sql' => \(\$driver === 'mysql' \? '((?:\\'|[^'])*)' : '((?:\\'|[^'])*)'\)\]")

def unescape(s):
    return s.replace("\\'", "'").replace("\\\\", "\\")

out = {"cells": {}, "breakdowns": {}}
for m in cell.finditer(body):
    rng, metric, sql = m.group(1), m.group(2), unescape(m.group(3))
    out["cells"].setdefault(metric, {})[rng] = sql
# Breakdown queries live inside their own methods; split the controller by
# method so each breakdown keeps its own all_time GROUP BY query.
func_re = re.compile(r"public function (\w+)\s*\(")
parts = func_re.split(body)
for i in range(1, len(parts) - 1, 2):
    name, seg = parts[i], parts[i + 1]
    if not name.startswith("breakdownBy"):
        continue
    bd = re.sub(r"(?<!^)(?=[A-Z])", "_", name).lower().replace("breakdown_", "")
    per_range = out["breakdowns"].setdefault(bd, {})
    for regex, arms in ((qswitch, (2, 3)), (qonly, (1, 1))):
        for m in regex.finditer(seg):
            rng = m.group(1)
            mysql, sqlite = unescape(m.group(arms[0])), unescape(m.group(arms[1]))
            if "GROUP BY" not in sqlite:
                continue
            per_range[rng] = {"sqlite": sqlite, "mysql": mysql}
json.dump(out, sys.stdout)
PY

python3 - "$WORK/sqls.json" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
need = {"visit_count", "customer_reach", "deal_total", "deal_avg", "deal_median"}
missing = need - set(d["cells"])
if missing:
    sys.exit("FAIL: extracted cells lack metrics %s" % sorted(missing))
# Both grouping shapes: by_status reads one relation; by_customer_level joins
# one (S7c §6.1 — the shape whose columns went unqualified, so both engines
# answered "ambiguous column name"). Only asserting the single-relation region
# is exactly how the joined one stayed broken through four green gate counts.
for bd in ("by_status", "by_customer_level"):
    if "all_time" not in d["breakdowns"].get(bd, {}):
        sys.exit("FAIL: extracted no %s breakdown query" % bd)
for m in need:
    if "all_time" not in d["cells"][m] or "this_month" not in d["cells"][m]:
        sys.exit("FAIL: metric %s lacks all_time/this_month cells" % m)
print("extracted: 5 metrics (all_time + this_month) + by_status + by_customer_level")
PY

cat > "$WORK/runner.py" <<'PY'
import json, sqlite3, subprocess, sys

sqls = json.load(open(sys.argv[1]))
engine = sys.argv[2]  # "sqlite" | "mysql"

# The agg matrix. Each set is inserted alone into (visits/customers); the
# all_time cells see exactly that set.
# Rows: (customer_id, status, amount, created_at)
SETS = [
    ("A [1,2,100]",   [(1, "done", 1, "2026-01-05 00:00:00"),
                       (1, "done", 2, "2026-01-09 00:00:00"),
                       (2, "lost", 100, "2026-01-15 00:00:00")],
     {"visit_count": 3, "customer_reach": 2, "deal_total": 3, "deal_avg": 1.5, "deal_median": 2}),
    ("B [1,2,3,100]", [(1, "done", 1, "2026-01-05 00:00:00"),
                       (2, "done", 2, "2026-01-09 00:00:00"),
                       (2, "done", 3, "2026-01-15 00:00:00"),
                       (3, "lost", 100, "2026-01-20 00:00:00")],
     {"visit_count": 4, "customer_reach": 3, "deal_total": 6, "deal_avg": 2, "deal_median": 2.5}),
    ("C dup [2,2,4]", [(1, "done", 2, "2026-01-05 00:00:00"),
                       (1, "done", 2, "2026-01-09 00:00:00"),
                       (2, "done", 4, "2026-01-15 00:00:00")],
     {"visit_count": 3, "customer_reach": 2, "deal_total": 8, "deal_avg": 8 / 3, "deal_median": 2}),
    ("D NULL [_,1,3]", [(1, "done", None, "2026-01-05 00:00:00"),
                        (2, "done", 1, "2026-01-09 00:00:00"),
                        (2, "lost", 3, "2026-01-15 00:00:00")],
     {"visit_count": 3, "customer_reach": 2, "deal_total": 1, "deal_avg": 1, "deal_median": 2}),
    ("E empty", [],
     {"visit_count": 0, "customer_reach": 0, "deal_total": 0, "deal_avg": 0, "deal_median": 0}),
]
# The scope filter (status one_of done) binds on the deal_total / deal_avg
# cells; the other all_time cells carry no bindings.
BINDINGS = {"deal_total": ["done"], "deal_avg": ["done"]}

# Both tables carry the managed timestamps the compiler's own migrations emit
# (every table gets created_at/updated_at). That is what puts two relations
# with a shared column name in scope at once — the condition under which an
# unqualified `created_at` stops resolving. A customers table without them
# would let the defect through, which is exactly how it survived S4-B.
SCHEMA = [
    "CREATE TABLE customers (id INTEGER PRIMARY KEY, level VARCHAR(32) NULL, created_at DATETIME NULL, updated_at DATETIME NULL)",
    "CREATE TABLE visits (id INTEGER PRIMARY KEY, customer_id INTEGER NULL, status VARCHAR(32) NULL, amount INTEGER NULL, created_at DATETIME NULL)",
    "INSERT INTO customers (id, level, created_at, updated_at) VALUES (1, 'normal', '2025-01-01 00:00:00', '2025-01-01 00:00:00'), (2, 'vip', '2025-01-01 00:00:00', '2025-01-01 00:00:00')",
]

def substitute(sql, bindings):
    for b in bindings:
        sql = sql.replace("?", "'" + b + "'", 1)
    return sql

class Sqlite:
    def __init__(self):
        self.db = sqlite3.connect(":memory:")
        for s in SCHEMA:
            self.db.execute(s)
        self.db.commit()
    def reset(self):
        self.db.execute("DELETE FROM visits")
        self.db.commit()
    def insert(self, rows):
        self.db.executemany(
            "INSERT INTO visits (id, customer_id, status, amount, created_at) "
            "VALUES ((SELECT COALESCE(MAX(id), 0) + 1 FROM visits), ?, ?, ?, ?)",
            [(c, s, a, t) for (c, s, a, t) in rows])
        self.db.commit()
    def query(self, sql, bindings=None):
        return self.db.execute(sql, bindings or []).fetchone()[0]
    def rows(self, sql):
        return {k: float(v) for (k, v) in self.db.execute(sql)}

class Mysql:
    def __init__(self, container):
        self.c = container
        for s in SCHEMA:
            self.raw(s)
    def raw(self, sql):
        subprocess.run(["docker", "exec", "-i", self.c, "mysql", "-uroot", "-pgolden", "golden"],
                       input=sql.encode(), check=True, stdout=subprocess.DEVNULL)
    def reset(self):
        self.raw("DELETE FROM visits")
    def insert(self, rows):
        values = ",".join(
            "(%d,%s,'%s',%s,'%s')" % (i + 1, "NULL" if cid is None else cid, st, "NULL" if a is None else a, t)
            for i, (cid, st, a, t) in enumerate(rows))
        self.raw("INSERT INTO visits (id, customer_id, status, amount, created_at) VALUES " + values)
    def query(self, sql, bindings=None):
        sql2 = sql if not bindings else substitute(sql, bindings)
        p = subprocess.run(["docker", "exec", "-i", self.c, "mysql", "-uroot", "-pgolden", "-N", "golden"],
                           input=sql2.encode(), check=True, stdout=subprocess.PIPE)
        out = p.stdout.decode().strip()
        if not out:
            return None
        return float(out.splitlines()[0].split("\t")[-1])
    def rows(self, sql):
        p = subprocess.run(["docker", "exec", "-i", self.c, "mysql", "-uroot", "-pgolden", "-N", "golden"],
                           input=sql.encode(), check=True, stdout=subprocess.PIPE)
        out = {}
        for line in p.stdout.decode().strip().splitlines():
            if not line:
                continue
            k, v = line.split("\t")
            out[k] = float(v)
        return out

def norm(v):
    return None if v is None else round(float(v), 6)

db = Sqlite() if engine == "sqlite" else Mysql(sys.argv[3])
# MySQL renders AVG of an integer column as DECIMAL with the CLI's default
# 4-decimal text scale (2.6667), a display-precision artifact, not a
# semantic divergence from SQLite's full-precision float. 1e-3 absorbs it.
tol = 1e-6 if engine == "sqlite" else 1e-3
failures = 0
print("== agg support matrix (%s)" % engine)
for name, rows, expected in SETS:
    db.reset()
    if rows:
        db.insert(rows)
    for metric, want in expected.items():
        got = norm(db.query(sqls["cells"][metric]["all_time"], BINDINGS.get(metric)))
        ok = got is not None and abs(got - want) < tol
        if not ok:
            failures += 1
        print("  %-16s %-15s got %-10s want %-10s %s"
              % (name, metric, got, want, "OK" if ok else "FAIL"))

# The half-open boundary: the this_month count cell with the two window
# bindings substituted — a record exactly at the upper bound is outside.
b_sql = sqls["cells"]["visit_count"]["this_month"].replace(
    "?", "'2026-02-01 00:00:00'", 1).replace("?", "'2026-03-01 00:00:00'", 1)
db.reset()
db.insert([(1, "done", 1, "2026-02-01 00:00:00"),
           (1, "done", 1, "2026-02-28 23:59:59"),
           (1, "done", 1, "2026-03-01 00:00:00")])
got = norm(db.query(b_sql))
ok = got == 2.0
if not ok:
    failures += 1
print("  boundary [feb window]  visit_count        got %-10s want %-10s %s"
      % (got, 2, "OK" if ok else "FAIL"))

# The breakdown GROUP BY composition over ONE relation: the keys are the key
# cast of the grouping column. The deal_total breakdown carries the scope
# filter binding (status done).
def resolve(name, engine, bindings):
    sql = sqls["breakdowns"][name]["all_time"][engine]
    if bindings:
        sql = substitute(sql, bindings)
    return sql

br_sql = resolve("by_status", engine, ["done"] if "?" in sqls["breakdowns"]["by_status"]["all_time"][engine] else None)
db.reset()
db.insert([(1, "done", 1, "2026-01-05 00:00:00"),
           (2, "lost", 5, "2026-01-09 00:00:00"),
           (1, "lost", 7, "2026-01-15 00:00:00")])
br = db.rows(br_sql)
want = {"done": 1.0, "lost": 2.0}
ok = br == want
if not ok:
    failures += 1
print("  breakdown by_status    got %-10s want %-10s %s" % (br, want, "OK" if ok else "FAIL"))

# The same composition over a JOINED relation (S7c §6.1): the dimension runs
# through visits.customer_id -> customers, so the query has TWO relations in
# scope and every base-table column must carry its owner. Two things make this
# assertion different from the one above, and both are what let the defect
# through S4-B:
#   - a BOUNDED range (this_month), because the ambiguity lives in the window
#     predicate — the unbounded all_time cell mentions no date column at all;
#   - the joined table carrying created_at, so `created_at` names two columns.
# The group key comes from the joined column, including the NULL group a visit
# with no customer lands on — the key cast's whole job.
jr_sql = sqls["breakdowns"]["by_customer_level"]["this_month"][engine]
jr_sql = substitute(jr_sql, ["2026-01-01 00:00:00", "2026-02-01 00:00:00", "done"])
db.reset()
db.insert([(1, "done", 10, "2026-01-05 00:00:00"),
           (1, "done", 5, "2026-01-09 00:00:00"),
           (2, "done", 7, "2026-01-15 00:00:00"),
           (1, "lost", 99, "2026-01-16 00:00:00"),
           (None, "done", 4, "2026-01-17 00:00:00")])
jr = db.rows(jr_sql)
# customers: id 1 = normal, id 2 = vip; the orphan visit lands on the '' key.
want = {"normal": 15.0, "vip": 7.0, "": 4.0}
ok = jr == want
if not ok:
    failures += 1
print("  breakdown JOIN         got %-10s want %-10s %s" % (jr, want, "OK" if ok else "FAIL"))

sys.exit(1 if failures else 0)
PY

echo "== SQLite"
python3 "$WORK/runner.py" "$WORK/sqls.json" sqlite

echo "== MySQL 8 (docker mysql:8.0)"
docker rm -f scc-mysql-golden >/dev/null 2>&1 || true
docker run -d --pull=never --name scc-mysql-golden -e MYSQL_ROOT_PASSWORD=golden -e MYSQL_DATABASE=golden mysql:8.0 >/dev/null
for i in $(seq 1 60); do
  if docker exec scc-mysql-golden mysqladmin ping -uroot -pgolden >/dev/null 2>&1; then break; fi
  sleep 2
done
python3 "$WORK/runner.py" "$WORK/sqls.json" mysql scc-mysql-golden

echo "PASS: reporting SQL dialect golden (SQLite + MySQL 8)"
