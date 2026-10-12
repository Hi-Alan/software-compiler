#!/usr/bin/env bash
# regress.sh — Low-cost `go test` + golden regression toolkit for integrate-sc-mini
# (Bundled with the `scc-lowcost-regress` skill.)
#
# ─────────────────────────────────────────────────────────────────────────────
# WHY THIS EXISTS (the cost model)
# ─────────────────────────────────────────────────────────────────────────────
# Two long agentic sessions each burned ~2100 points because they:
#   1. Rebuilt the `scc` binary DOZENS of times (61× in one session) — every
#      `go run ./cmd/scc` recompiles the whole compiler from scratch.
#   2. Ran `go test ./...` and piped the full multi-megabyte output straight
#      back into the LLM context every round, bloating the prompt and cooling
#      the prompt-cache.
#   3. Hand-edited golden files with `sed` and re-ran in a slow manual loop.
#
# This toolkit removes all three wastes:
#   1. Build `scc` ONCE into /tmp/scc-regress/scc and reuse it for every
#      conformance run. Go skips the rebuild when sources are unchanged, so
#      repeats are free.
#   2. Every `go test` / `scc conformance` writes to /tmp/scc-regress/*.log.
#      The script prints ONLY a one-line per-package result + any failures.
#      The agent reads the summary, never the raw logs — prompt stays tiny and
#      prompt-cache stays hot.
#   3. Golden regeneration is batched into a SINGLE `go test` pass using the
#      project's own regen env vars, then `git diff` shows exactly what moved.
#
# ─────────────────────────────────────────────────────────────────────────────
# USAGE
# ─────────────────────────────────────────────────────────────────────────────
#   ./regress.sh build                              build scc binary once
#   ./regress.sh test                               test only CHANGED packages (git diff)
#   ./regress.sh test ./internal/bir ./internal/pass   test specific packages
#   ./regress.sh test -r TestActions                run one test across all packages
#   ./regress.sh conformance                        run full conformance (all extensions)
#   ./regress.sh conformance service.x6 wire.x6     run only those extensions
#   ./regress.sh regen all                          regenerate ALL file-based goldens (one pass)
#   ./regress.sh regen v2ir|contract|masterdetail   regenerate one golden type
#   ./regress.sh all                                build + test changed + conformance all
#
set -u

# Resolve repo root by walking up to the directory containing go.mod (robust to
# script location — works whether this file lives in <repo>/scripts/regress/ or
# inside the skill directory <repo>/.workbuddy/skills/scc-lowcost-regress/scripts/).
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$SCRIPT_DIR"
while [ "$REPO_ROOT" != "/" ]; do
  if [ -f "$REPO_ROOT/go.mod" ]; then
    break
  fi
  REPO_ROOT="$(cd "$REPO_ROOT/.." && pwd)"
done
if [ ! -f "$REPO_ROOT/go.mod" ]; then
  echo "cannot find repo root (go.mod) from $SCRIPT_DIR" >&2
  exit 1
fi

# Cache layout — binary cache and log dir are DELIBERATELY different scopes.
#
# Observed 2026-10-11: parallel agents on one worktree shared
# /tmp/scc-regress, so a later run overwrote an earlier one's log BEFORE that
# agent read it — the first-finisher lost its own evidence (gap006-close lost
# a T2 count and had to re-run a 47-minute suite).
#
# Fixing it with a per-PID key was tried and REJECTED: it also re-isolates the
# `scc` binary, and rebuilding `scc` per run is the exact cost this script
# exists to eliminate. Worse, on a shared worktree a build failure from ONE
# agent's half-finished code (`go build` walks all packages) aborts everyone:
# observed `analytics_artifacts.go: too many arguments in call to
# analytics.GenerateSQL` — an untracked file belonging to another agent —
# killing a 47-minute run one second in.
#
# So: BIN_DIR is shared (per repo+uid) and build failures are non-fatal when a
# previously built binary exists; LOG_DIR is per-process so logs never collide.
#   SCC_CACHE=<dir>   override both (isolation worktrees use this)
#   SCC_LOG_DIR=<dir> override just the log dir
BIN_DIR="${SCC_CACHE:-/tmp/scc-regress/$(basename "$REPO_ROOT")-$(id -u)}"
LOG_DIR="${SCC_LOG_DIR:-$BIN_DIR/log-$$}"
mkdir -p "$BIN_DIR" "$LOG_DIR"
SCC_BIN="$BIN_DIR/scc"

# Kept as aliases so every existing call site below keeps working.
CACHE="$LOG_DIR"

DEFAULT_PKGS="internal/bir internal/pass internal/pattern internal/diagnostic internal/compile internal/conformance"

cd "$REPO_ROOT" || { echo "cannot cd to $REPO_ROOT" >&2; exit 1; }

pass=0
fail=0

build_scc() {
  mkdir -p "$BIN_DIR" "$LOG_DIR"
  local blog="$LOG_DIR/build.log"
  if go build -o "$SCC_BIN" ./cmd/scc 2>"$blog"; then
    echo "  [build] scc -> $SCC_BIN (reused if sources unchanged)"
  elif [ -x "$SCC_BIN" ]; then
    # Non-fatal: on a shared worktree `go build ./cmd/scc` type-checks every
    # package, so ANOTHER agent's uncommitted half-finished file can fail the
    # build and kill a run that has nothing to do with it. Fall back to the
    # previously built binary and say so loudly — silently reusing it is how
    # this project produced "can't use X as field name" phantom failures.
    echo "  [build] WARNING: build failed (see $blog); reusing existing $SCC_BIN" >&2
    echo "  [build] WARNING: if results look impossible, check for another" >&2
    echo "  [build] WARNING: agent's uncommitted changes in this worktree." >&2
    tail -5 "$blog" >&2
  else
    echo "  [build] FAILED — see $blog" >&2
    tail -20 "$blog" >&2
    exit 1
  fi
}

changed_pkgs() {
  # Map changed .go files -> unique ./internal/<pkg> dirs.
  git diff --name-only HEAD -- '*.go' 2>/dev/null \
    | sed -E 's#^(internal/[^/]+)/.*#\1#' \
    | grep '^internal/' \
    | sort -u \
    | sed 's#^#./#'
}

run_one_pkg() {
  local pkg="$1"
  # ⚠️ `./...` is a package PATTERN, not a package name. Passing it to
  # run_one_pkg made `go test ./...` report "no test files" for the literal
  # path, which was then printed as SKIP with exit 0 — a false green that hid
  # the entire full-repo regression. cmd_test now routes patterns to
  # run_all_pkgs before reaching here.
  case "$pkg" in
    ./\.\.\.|...|\*)
      printf '  FAIL  %s  (pattern must go through run_all_pkgs)\n' "$pkg"
      fail=$((fail+1))
      return 1
      ;;
  esac
  local safe="${pkg//\//_}"
  local log="$CACHE/test${safe}.log"
  go test -count=1 "$pkg" >"$log" 2>&1
  local rc=$?
  if [ $rc -eq 0 ]; then
    if grep -q "no test files" "$log"; then
      printf '  SKIP  %s (no test files)\n' "$pkg"
    else
      printf '  PASS  %s\n' "$pkg"
      pass=$((pass+1))
    fi
  else
    printf '  FAIL  %s  (log: %s)\n' "$pkg" "$log"
    grep -E "^(--- FAIL|FAIL|panic|    )" "$log" | head -30
    fail=$((fail+1))
  fi
  return $rc
}

# Full-repo regression. `go test ./...` in one pass; a FAIL anywhere turns the
# whole run red. The package count is printed because a pass count of 0 means
# the pattern never expanded — the exact failure this function exists to catch.
run_all_pkgs() {
  local log="$CACHE/test-all.log"
  echo "  [test] running full repo (./...) ..."
  go test -count=1 ./... >"$log" 2>&1
  local rc=$?
  local nok nfail
  nok=$(grep -c '^ok ' "$log")
  nfail=$(grep -c '^FAIL' "$log")
  if [ $rc -eq 0 ] && [ "$nok" -gt 0 ]; then
    printf '  PASS  ./... (%s packages ok, 0 FAIL)\n' "$nok"
    pass=$((pass+nok))
  else
    if [ "$nok" -eq 0 ] && [ "$nfail" -eq 0 ]; then
      printf '  FAIL  ./...  (0 packages reported — pattern did not expand; log: %s)\n' "$log"
    else
      printf '  FAIL  ./...  (%s ok, %s FAIL; log: %s)\n' "$nok" "$nfail" "$log"
    fi
    grep -E "^(--- FAIL|FAIL|panic)" "$log" | head -30
    fail=$((fail+1))
  fi
  return $rc
}

cmd_test() {
  local runflag=()
  local pkgs=()
  while [ $# -gt 0 ]; do
    case "$1" in
      -r) runflag=(-run "$2"); shift 2 ;;
      *)  pkgs+=("$1"); shift ;;
    esac
  done

  if [ ${#runflag[@]} -gt 0 ]; then
    # Targeted test search across all internal packages (one compile pass).
    local log="$CACHE/test-run.log"
    echo "  [test -r ${runflag[1]}] scanning ./internal/..."
    go test -count=1 "${runflag[@]}" ./internal/... >"$log" 2>&1
    local rc=$?
    if [ $rc -eq 0 ]; then
      printf '  PASS  -run %s\n' "${runflag[1]}"
    else
      printf '  FAIL  -run %s  (log: %s)\n' "${runflag[1]}" "$log"
      grep -E "^(--- FAIL|FAIL|panic|    )" "$log" | head -40
    fi
    return $rc
  fi

  if [ ${#pkgs[@]} -eq 0 ]; then
    pkgs=()
    while IFS= read -r line; do
      [ -n "$line" ] && pkgs+=("$line")
    done < <(changed_pkgs)
    if [ ${#pkgs[@]} -eq 0 ]; then
      echo "  no changed packages detected (git diff); using default set:"
      echo "    $DEFAULT_PKGS"
      pkgs=($DEFAULT_PKGS)
    else
      echo "  changed packages:"
      printf '    %s\n' "${pkgs[@]}"
    fi
  fi

  # Normalize every package to a module-relative "./..." path. A bare
  # "internal/compile" is mis-resolved by Go as the std-lib `internal`
  # package ("not in std"); the "./" prefix makes it module-relative.
  # ⚠️ Pattern paths already carry the "./" prefix, and prefixing "./..."
  # again yields the invalid "././..." which Go rejects with "no test files" —
  # that produced a false-green SKIP. Patterns are routed to run_all_pkgs.
  local norm=()
  local has_pattern=0
  for p in "${pkgs[@]}"; do
    if [[ "$p" == "./..." || "$p" == "..." || "$p" == "./internal/..." || "$p" == "internal/..." ]]; then
      has_pattern=1
      continue
    fi
    [[ "$p" == ./* ]] || p="./$p"
    norm+=("$p")
  done
  if [ ${#norm[@]} -gt 0 ]; then
    pkgs=("${norm[@]}")
  else
    pkgs=()
  fi

  local overall=0
  if [ "$has_pattern" -eq 1 ]; then
    run_all_pkgs || overall=1
  fi

  if [ ${#pkgs[@]} -eq 0 ]; then
    [ "$has_pattern" -eq 1 ] && return $overall
    echo "  FAIL  no package arguments and no default set" >&2
    return 1
  fi

  echo "  [test] running ${#pkgs[@]} package(s) with -count=1 ..."
  for p in "${pkgs[@]}"; do
    run_one_pkg "$p" || overall=1
  done
  return $overall
}

cmd_conformance() {
  build_scc
  local exts=("$@")
  local args=(conformance --level all)
  for e in "${exts[@]:-}"; do
    [ -n "$e" ] && args+=(--extension "$e")
  done
  local label="${exts[*]:-(all extensions)}"
  local log="$CACHE/conformance.log"
  echo "  [conformance] $label ..."
  "$SCC_BIN" "${args[@]}" >"$log" 2>&1
  local rc=$?
  if [ $rc -eq 0 ]; then
    printf '  PASS  conformance %s\n' "$label"
    pass=$((pass+1))
  else
    printf '  FAIL  conformance %s  (log: %s)\n' "$label" "$log"
    grep -E "mismatch|drift|failed|error|cannot|✗|FAIL|panic" "$log" | head -40
    echo "        full log: $log"
    fail=$((fail+1))
  fi
  return $rc
}

cmd_regen() {
  local what="${1:-all}"
  local envs=()
  case "$what" in
    v2ir)         envs=(S3A3_REGEN_V2IR=1) ;;
    contract)     envs=(S3A0_REGEN_CONTRACT=1) ;;
    masterdetail) envs=(UPDATE_GOLDEN=1) ;;
    all)          envs=(S3A3_REGEN_V2IR=1 S3A0_REGEN_CONTRACT=1 UPDATE_GOLDEN=1) ;;
    *) echo "unknown regen target: $what (use v2ir|contract|masterdetail|all)" >&2; exit 2 ;;
  esac
  echo "  [regen $what] env: ${envs[*]}"
  echo "  running go test (golden write pass) ..."
  env "${envs[@]}" go test -count=1 ./internal/compile/... >"$CACHE/regen.log" 2>&1
  local rc=$?
  if [ $rc -ne 0 ]; then
    echo "  [regen] test pass reported failures — review $CACHE/regen.log"
  fi
  echo "  regenerated goldens (git diff --stat):"
  git --no-pager diff --stat -- '**/testdata/**' '**/goldens/**' 'conformance/**/expected/**' 'internal/**/*_test.go'
  echo "  -> review the diff, then 'git add' only the intended golden changes."
  return $rc
}

cmd_all() {
  build_scc
  echo "=== 1/3 changed-package tests ==="
  cmd_test
  echo "=== 2/3 full conformance ==="
  cmd_conformance
  echo "=== summary ==="
  echo "  packages passing run: $pass   failing: $fail"
  if [ $fail -gt 0 ]; then
    echo "  NOTE: package FAIL counts above; conformance status printed inline."
  fi
}

usage() {
  cat <<'EOF'
regress.sh — low-cost go test + golden regression toolkit (scc-lowcost-regress skill)

USAGE:
  ./regress.sh build                              build scc binary once
  ./regress.sh test                               test only CHANGED packages (git diff)
  ./regress.sh test ./internal/bir ./internal/pass   test specific packages
  ./regress.sh test -r TestActions                run one test across all packages
  ./regress.sh conformance                        run full conformance (all extensions)
  ./regress.sh conformance service.x6 wire.x6     run only those extensions
  ./regress.sh regen all                          regenerate ALL file-based goldens (one pass)
  ./regress.sh regen v2ir|contract|masterdetail   regenerate one golden type
  ./regress.sh all                                build + test changed + conformance all

All go test / conformance output is written to /tmp/scc-regress/*.log; this
script prints only a one-line per-package result + failures, so the LLM agent
reads the summary instead of megabytes of raw logs.
EOF
}

case "${1:-help}" in
  build)       build_scc ;;
  test)        shift; cmd_test "$@" ;;
  conformance) shift; cmd_conformance "$@" ;;
  regen)       shift; cmd_regen "$@" ;;
  all)         cmd_all ;;
  help|-h|--help) usage ;;
  *) echo "unknown command: $1" >&2; usage; exit 2 ;;
esac
