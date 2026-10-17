#!/usr/bin/env bash
# S7b analytics MySQL execution gate (packages/analytics-laravel/scripts/analytics-mysql-gate.sh)
#
# Proves the committed analytics.x6 MySQL statements — sql/<id>.mysql.sql, the
# compiler's own artifact — produce the committed results on a REAL MySQL 8
# engine, executing exactly what the PHP runtime would execute:
#
#   PHP emitter (no-op slot fill + window binding, no DB connection)
#     -> literal statements (mysql CLI has no named parameters)
#     -> mysql:8.0 container executes them against the committed seed
#     -> rows compared value-by-value against the committed results.json
#
# The seed comes from the committed generator (internal/conformance/testdata/
# agui-e2e/gen_results.py) — imported, never copied, so the gate cannot drift
# from the corpus the Go value gate uses.
#
# Engine configuration: the MySQL 8 DEFAULT sql_mode, which the repo's own
# evidence (reports/R27c-temporal-runtime-evidence.md) treats as the host
# configuration — ONLY_FULL_GROUP_BY + strict. Statements the default mode
# rejects are FAILURES, not something to configure away: the committed SQL is
# the compiler's artifact, and a shape it cannot run on the documented host
# configuration is a defect to report. For each rejection the gate re-runs the
# statement under a relaxed session mode to say precisely whether the values
# would otherwise match (arithmetic defect) or only the shape is rejected.
#
# Division of labour with the PHPUnit suite: the suite proves the runtime's
# shaping (catalog, field/row authorization, zero-fill, conservation) on
# SQLite through PDO; this gate proves the committed MySQL SQL on MySQL. The
# no-op slot fill is the same one the committed golden was generated with
# (gen_results.py's documented `1 = 1`), so both sides execute the same
# statements over the same rows.
#
# Requirements: docker (mysql:8.0 image, --pull=never), the acceptance PHP
# image (for the emitter), python3 on the host. No host PHP/composer needed.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PKG="$(dirname "$SCRIPT_DIR")"
REPO="$(dirname "$(dirname "$PKG")")"

ARTIFACTS="${ANALYTICS_ARTIFACTS_DIR:-$REPO/conformance/extensions/analytics.x6/expected}"
RESULTS="${ANALYTICS_RESULTS_JSON:-$REPO/internal/conformance/testdata/agui-e2e/results.json}"
GEN_RESULTS="${ANALYTICS_GEN_RESULTS_PY:-$REPO/internal/conformance/testdata/agui-e2e/gen_results.py}"
BASE_DATE="${ANALYTICS_BASE_DATE:-2026-01-01}"

CONTAINER="scc-analytics-mysql-gate"
DB_NAME="analytics_gate"
DB_PASSWORD="golden"
PHP_IMAGE="scc-acceptance-php:8.4"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"; docker rm -f "$CONTAINER" >/dev/null 2>&1 || true' EXIT

test -d "$ARTIFACTS" || { echo "FAIL: artifacts dir not found: $ARTIFACTS"; exit 1; }
test -f "$RESULTS" || { echo "FAIL: results.json not found: $RESULTS"; exit 1; }
test -f "$GEN_RESULTS" || { echo "FAIL: gen_results.py not found: $GEN_RESULTS"; exit 1; }

echo "== emitting the statements the runtime would execute (mysql dialect)"
docker run --rm --pull=never --user "$(id -u):$(id -g)" \
  -v "$REPO:$REPO" -w "$PKG" -e HOME=/tmp "$PHP_IMAGE" \
  php bin/golden-emit.php \
    --artifacts="$ARTIFACTS" --dialect=mysql --base-date="$BASE_DATE" \
  > "$WORK/emitted.json"

python3 - "$WORK/emitted.json" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))
if len(d["queries"]) != 16:
    sys.exit("FAIL: emitter produced %d statements, expected 16" % len(d["queries"]))
print("emitted %d statements (dialect %s, base %s)" % (len(d["queries"]), d["dialect"], d["base_date"]))
PY

echo "== starting mysql:8.0"
docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
docker run -d --pull=never --name "$CONTAINER" \
  -e MYSQL_ROOT_PASSWORD="$DB_PASSWORD" -e MYSQL_DATABASE="$DB_NAME" \
  mysql:8.0 >/dev/null

for _ in $(seq 1 60); do
  if docker exec "$CONTAINER" mysqladmin ping -uroot -p"$DB_PASSWORD" >/dev/null 2>&1; then break; fi
  sleep 2
done
docker exec "$CONTAINER" mysqladmin ping -uroot -p"$DB_PASSWORD" >/dev/null 2>&1 || {
  echo "FAIL: mysql container did not become ready"; exit 1;
}

echo "== executing the committed statements and comparing against results.json"
EMITTED="$WORK/emitted.json" RESULTS="$RESULTS" GEN_RESULTS="$GEN_RESULTS" \
CONTAINER="$CONTAINER" DB_NAME="$DB_NAME" DB_PASSWORD="$DB_PASSWORD" \
python3 - <<'PY'
import json, os, subprocess, sys

sys.path.insert(0, os.path.dirname(os.environ["GEN_RESULTS"]))
import gen_results  # the committed generator: SCHEMA / SEED_* / BASE, single source

CONTAINER, DB, PW = os.environ["CONTAINER"], os.environ["DB_NAME"], os.environ["DB_PASSWORD"]

# The MySQL 8 default, stated explicitly and read back (R27c's lesson: an
# unstated mode is session state that can silently differ between runs).
DEFAULT_SQL_MODE = ("ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,"
                    "NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION")


def mysql(sql, want_output=False, sql_mode=None):
    """Run SQL in the container; return (header, rows) for a result set."""
    prelude = ""
    if sql_mode is not None:
        prelude = "SET SESSION sql_mode='%s'; " % sql_mode
    proc = subprocess.run(
        ["docker", "exec", "-i", CONTAINER, "mysql", "-uroot", "-p"+PW, "--batch", DB],
        input=(prelude + sql).encode(), capture_output=True)
    if proc.returncode != 0:
        raise EngineError(proc.stderr.decode().strip())
    if not want_output:
        return None
    lines = proc.stdout.decode().splitlines()
    if not lines:
        return [], []
    header = lines[0].split("\t")
    rows = [dict(zip(header, ln.split("\t"))) for ln in lines[1:] if ln]
    return header, rows


class EngineError(Exception):
    pass


def engine_message(error):
    """The engine's ERROR line (the CLI's password warning is not part of it)."""
    lines = [ln for ln in str(error).splitlines() if ln.strip()]
    return lines[-1] if lines else str(error)


def q(value):
    if value is None:
        return "NULL"
    if isinstance(value, (int, float)):
        return str(value)
    return "'" + str(value).replace("\\", "\\\\").replace("'", "\\'") + "'"


def column_count(create_sql):
    """The table's arity, from the committed DDL itself (never hard-coded)."""
    body = create_sql[create_sql.index("(") + 1:create_sql.rindex(")")]
    depth, count = 0, 1
    for c in body:
        if c == "(":
            depth += 1
        elif c == ")":
            depth -= 1
        elif c == "," and depth == 0:
            count += 1
    return count


def seed_insert(table, rows):
    """One INSERT for the whole seed, padded to the table's arity with NULLs
    (gen_results.py's SEED_VISITS tuples omit the two always-NULL columns)."""
    create = next(s for s in gen_results.SCHEMA.split(";") if table in s)
    arity = column_count(create)
    values = []
    for row in rows:
        if len(row) > arity:
            raise RuntimeError("%s seed row wider than the table: %r" % (table, row))
        values.append("(%s)" % ",".join(q(v) for v in list(row) + [None] * (arity - len(row))))
    mysql("INSERT INTO %s VALUES %s" % (table, ",".join(values)))


# --- the committed seed, from the committed generator (no second copy) ---
for statement in [s.strip() for s in gen_results.SCHEMA.split(";") if s.strip()]:
    mysql(statement)
seed_insert("customers", gen_results.SEED_CUSTOMERS)
seed_insert("visits", gen_results.SEED_VISITS)
seed_insert("deals", gen_results.SEED_DEALS)

actual_mode = mysql("SELECT @@session.sql_mode;", want_output=True)[1][0]["@@session.sql_mode"]
if actual_mode != DEFAULT_SQL_MODE:
    print("  note: container sql_mode is %r (expected the MySQL 8 default %r)"
          % (actual_mode, DEFAULT_SQL_MODE))

emitted = json.load(open(os.environ["EMITTED"]))
expected_all = json.load(open(os.environ["RESULTS"]))

# MySQL renders AVG over integers as DECIMAL with the CLI's default 4-decimal
# text scale (18.3333), a display-precision artifact rather than a semantic
# divergence from SQLite's full-precision float. 1e-3 absorbs it (same
# tolerance the S4-B reporting gate uses).
TOL = 1e-3


def norm(v):
    if v is None or v == "NULL":
        return None
    try:
        return float(v)
    except ValueError:
        return v


def values_match(expected, actual):
    e, a = norm(expected), norm(actual)
    if isinstance(e, float) or isinstance(a, float):
        return e is not None and a is not None and abs(e - a) < TOL
    return e == a


def canonical(rows):
    return sorted(
        (tuple(sorted((k, norm(v)) for k, v in row.items())) for row in rows),
        key=repr,
    )


def compare(actual_rows, expected_rows):
    if len(actual_rows) != len(expected_rows):
        return False, "row count: mysql %d, golden %d" % (len(actual_rows), len(expected_rows))
    matched = [False] * len(expected_rows)
    for actual in actual_rows:
        hit = None
        for i, expected in enumerate(expected_rows):
            if matched[i] or set(actual.keys()) != set(expected.keys()):
                continue
            if all(values_match(expected[k], actual.get(k)) for k in expected):
                hit = i
                break
        if hit is None:
            return False, "values\n      mysql:  %s\n      golden: %s" % (
                canonical(actual_rows), canonical(expected_rows))
        matched[hit] = True
    return True, "%d rows" % len(actual_rows)


rejected, mismatched, ok = [], [], 0
for entry in emitted["queries"]:
    qid = entry["query"]
    expected_rows = expected_all.get(qid)
    if expected_rows is None:
        rejected.append((qid, "no committed golden rows"))
        continue

    try:
        _, actual_rows = mysql(entry["literal_sql"], want_output=True, sql_mode=DEFAULT_SQL_MODE)
    except EngineError as error:
        # The engine refused the statement under the documented host mode.
        # Re-run relaxed to say whether the VALUES would otherwise match, so
        # the finding names the shape defect precisely.
        try:
            _, relaxed_rows = mysql(entry["literal_sql"], want_output=True, sql_mode="")
            good, detail = compare(relaxed_rows, expected_rows)
            rejected.append((qid, "%s\n      values under relaxed mode: %s"
                             % (engine_message(error), "MATCH" if good else "MISMATCH — " + detail)))
        except EngineError as relaxed_error:
            rejected.append((qid, "%s\n      relaxed mode also failed: %s"
                             % (engine_message(error), engine_message(relaxed_error))))
        continue

    good, detail = compare(actual_rows, expected_rows)
    if good:
        ok += 1
        print("  %-24s OK (%s)" % (qid, detail))
    else:
        mismatched.append((qid, detail))
        print("  %-24s FAIL (%s)" % (qid, detail))

for qid, detail in rejected:
    print("  %-24s REJECTED BY ENGINE under the MySQL 8 default sql_mode\n      %s" % (qid, detail))

total = len(emitted["queries"])
print("\n  %d/%d executed and matched the committed golden; %d rejected by the engine; %d mismatched"
      % (ok, total, len(rejected), len(mismatched)))

if rejected or mismatched:
    print("  BLOCKING: the committed mysql SQL does not run (or does not answer) on the")
    print("  documented host configuration — internal/analytics/sqlgen.go and the committed")
    print("  conformance SQL are outside this slice's writable scope.")
    sys.exit(1)
print("  PASS: every committed statement executes on MySQL 8's default mode and matches results.json")
PY
GATE_STATUS=$?

if [ "$GATE_STATUS" -ne 0 ]; then
  echo "FAIL: analytics MySQL execution gate"
  exit 1
fi

QUERY_COUNT="$(python3 -c 'import json,sys; print(len(json.load(open(sys.argv[1]))["queries"]))' "$WORK/emitted.json")"
echo "PASS: analytics MySQL execution gate (${QUERY_COUNT} queries, committed seed, results.json golden)"
