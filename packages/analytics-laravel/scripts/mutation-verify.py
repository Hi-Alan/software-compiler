#!/usr/bin/env python3
"""Mutation verification harness for the S7b analytics-laravel slice.

For each mutation: patch the implementation, run the package's PHPUnit suite
in the acceptance container, collect the tests that went RED, revert the patch,
and verify the file is byte-identical to its original content.

A mutation "passes" when every expected red test is in the observed red set
(substring match on the test method). The full observed set is recorded so the
report can show which OTHER gates caught the mutation too — a mutation no test
catches is a gap, and a mutation that turns the suite green is a lie.

Usage: python3 scripts/mutation-verify.py
"""
import hashlib
import os
import re
import subprocess
import sys

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
PKG = f"{REPO}/packages/analytics-laravel"
IMAGE = "scc-acceptance-php:8.4"

# (id, file, old, new, expected_red_substrings, what the mutation breaks)
MUTATIONS = [
    (
        "M1-nonadditive-zero-filled",
        "src/Support/ZeroFiller.php",
        "        if (isset($measure['filter']) && is_array($measure['filter']) && $measure['filter'] !== []) {\n            return false;\n        }\n\n        return in_array(($measure['agg'] ?? null), ['count', 'sum'], true);",
        "        return true;",
        ["non_additive_measures_are_never_zero_filled",
         "a_synthetic_count_distinct_measure_is_never_zero_filled",
         "a_synthetic_filtered_measure_is_never_zero_filled"],
        "D-41 #3: only additive measures may be zero-filled",
    ),
    (
        "M2-unknown-token-not-refused",
        "src/Support/SlotFiller.php",
        "                $slot = $slotsByToken[$token] ?? null;\n                if ($slot === null) {\n                    throw new UnreplacedSlotException($queryId, $token);\n                }",
        "                $slot = $slotsByToken[$token] ?? null;\n                if ($slot === null) {\n                    return '1 = 1';\n                }",
        ["a_token_the_manifest_does_not_declare_refuses_execution"],
        "D-36 #3: an undeclared :scc_auth_ token must refuse execution",
    ),
    (
        "M3-authorizer-ignored",
        "src/Support/SlotFiller.php",
        "                [$predicate, $bindings] = $this->predicateFor($slot, $user);",
        "                [$predicate, $bindings] = ['1 = 1', []];",
        ["with_no_authorization_source_the_predicate_is_0_equals_1"],
        "D-36 #3: no authorization source => 0 = 1, not 1 = 1",
    ),
    (
        "M4-catalog-leaks-projection",
        "src/Support/QueryRunner.php",
        "        return $this->artifacts->catalog;",
        "        return $this->artifacts->projection;",
        ["catalog_returns_the_committed_intersection_verbatim"],
        "D-36 #4: the catalog response must not carry table/column names",
    ),
    (
        "M5-month-anchor-not-normalized",
        "src/Support/WindowBinder.php",
        "            'month' => $base->modify('first day of this month'),",
        "            'month' => $base,",
        ["anchors_normalize_a_mid_period_base"],
        "RFC-0018 window semantics: month anchor is the month start",
    ),
    (
        "M6-bind-everything-declared",
        "src/Support/QueryRunner.php",
        "        $declared = array_merge($windowBindings, $slotBindings);\n        $bindings = [];",
        "        $declared = array_merge($windowBindings, $slotBindings);\n        $bindings = $declared;",
        ["a_declared_param_the_statement_does_not_reference_is_not_bound"],
        "only the tokens the statement references are bound",
    ),
    (
        "M7-dialect-closure-open",
        "src/Support/QueryRunner.php",
        "        if (! in_array($dialect, ['mysql', 'sqlite'], true)) {",
        "        if ($dialect === '') {",
        ["a_dialect_outside_the_stage_closure_is_refused"],
        "the stage dialect closure (mysql/sqlite)",
    ),
    (
        "M8-manifest-gate-skipped",
        "src/Support/QueryRunner.php",
        "        $query = $this->artifacts->query($queryId);\n        if ($query === null) {\n            throw new UncoveredShapeException(\"Query [{$queryId}] is not in the analytics manifest.\");\n        }\n\n        $sql = $this->artifacts->sqlFor($queryId, $dialect);",
        "        $query = $this->artifacts->query($queryId) ?? ['id' => $queryId, 'params' => [], 'columns' => []];\n\n        $sql = $this->artifacts->sqlFor($queryId, $dialect);",
        ["a_shape_with_no_manifest_entry_and_no_tokens_is_refused"],
        "D-36: an uncovered shape is refused, not run",
    ),
    (
        "M9-string-literal-unquoted",
        "src/Support/SqlBindings.php",
        "        return \"'\".str_replace(['\\\\', \"'\"], ['\\\\\\\\', \"\\\\'\"], (string) $value).\"'\";",
        "        return (string) $value;",
        ["a_string_value_is_quoted_with_mysql_escape_semantics"],
        "the MySQL gate's literal substitution must quote string values",
    ),
    (
        "M10-noop-fill-is-1-equals-0",
        "src/Support/SlotFiller.php",
        "                if ($mode === SlotMode::Noop) {\n                    return '1 = 1';\n                }",
        "                if ($mode === SlotMode::Noop) {\n                    return '1 = 0';\n                }",
        ["the_documented_noop_fill_is_the_only_fill_the_golden_uses"],
        "the golden's no-op fill is 1 = 1 (gen_results.py's documented no-op)",
    ),
    (
        "M11-where-keyword-rides-along",
        "src/Support/WhereExtractor.php",
        "        if (str_starts_with($sql, 'where ')) {\n            $sql = substr($sql, 6);",
        "        if (false) {\n            $sql = substr($sql, 6);",
        ["a_real_grant_source_replaces_the_token_with_its_predicate"],
        "compileWheres' leading `where` keyword must not be substituted mid-statement",
    ),
    (
        "M12-slot-counter-collides",
        "src/Support/SlotFiller.php",
        "                if (! array_key_exists($position, $bindings)) {",
        "                if (! array_key_exists($next, $bindings)) {",
        ["every_declared_token_in_every_query_is_replaced"],
        "slot parameter names must be unique across the statement",
    ),
]


def run_suite() -> tuple[int, list[str], str]:
    """Run the package suite; return (exit_code, red_test_names, tail_of_output)."""
    proc = subprocess.run(
        ["docker", "run", "--rm", "--pull=never",
         "--user", subprocess.run(["id", "-u"], capture_output=True, text=True).stdout.strip()
         + ":" + subprocess.run(["id", "-g"], capture_output=True, text=True).stdout.strip(),
         "-v", f"{REPO}:{REPO}", "-w", f"{PKG}",
         "-e", "HOME=/tmp", IMAGE, "vendor/bin/phpunit", "--no-coverage"],
        capture_output=True, text=True, timeout=600,
    )
    out = proc.stdout + proc.stderr
    red = re.findall(r"^\d+\) (\S+::\S+)", out, re.MULTILINE)
    return proc.returncode, red, out


def main() -> int:
    print(f"mutation verification: {len(MUTATIONS)} mutations\n")
    failures = 0
    matrix = []

    for mid, relpath, old, new, expected, rationale in MUTATIONS:
        path = f"{PKG}/{relpath}"
        with open(path) as f:
            original = f.read()

        if old not in original:
            print(f"  {mid}: PATCH DID NOT APPLY (anchor not found) — mutation is INVALID")
            failures += 1
            matrix.append((mid, "INVALID", [], expected))
            continue

        digest_before = hashlib.sha256(original.encode()).hexdigest()
        with open(path, "w") as f:
            f.write(original.replace(old, new, 1))

        try:
            code, red, out = run_suite()
        finally:
            with open(path, "w") as f:
                f.write(original)

        with open(path) as f:
            digest_after = hashlib.sha256(f.read().encode()).hexdigest()
        reverted = digest_before == digest_after

        caught = [t for t in expected if any(t in r for r in red)]
        missing = [t for t in expected if t not in caught]
        ok = not missing and reverted and code != 0

        status = "PASS" if ok else "FAIL"
        if not ok:
            failures += 1
        matrix.append((mid, status, red, expected))

        print(f"  {mid}: {status}")
        print(f"      breaks: {rationale}")
        print(f"      red ({len(red)}): {', '.join(sorted(set(r.split('::')[-1] for r in red))) or '(none)'}")
        if missing:
            print(f"      EXPECTED-BUT-GREEN: {', '.join(missing)}")
        if not reverted:
            print(f"      REVERT FAILED — file not byte-identical")
        if code == 0:
            print(f"      SUITE STAYED GREEN under the mutation — the gate does not guard this")

    print("\n== mutation matrix ==")
    for mid, status, red, expected in matrix:
        others = sorted({r.split("::")[-1] for r in red} - set(expected))
        print(f"{mid:38s} {status:5s} expected {len(expected)} caught {len(red)} (+{len(others)} collateral)")

    print(f"\n{'ALL MUTATIONS CAUGHT' if failures == 0 else str(failures) + ' MUTATION(S) NOT CAUGHT'}")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
