---
name: scc-lowcost-regress
description: Low-cost `go test` + golden regression toolkit for the integrate-sc-mini / software-compiler project. This skill should be used when working in that repo and running Go tests, golden-file regeneration, or `scc conformance` — especially inside an agentic/LLM loop where full `go test ./...` output and repeated `scc` rebuilds silently burn large amounts of context and credits. Trigger phrases include "run the tests", "regenerate goldens", "check conformance", "low-cost regression", or any task touching internal/bir, internal/pass, internal/compile, internal/capir, internal/diagnostic, or conformance/extensions.
agent_created: true
---

# scc-lowcost-regress

## Overview

A self-contained toolkit that runs the integrate-sc-mini Go test suite, regenerates
golden files, and executes `scc conformance` **without** the three behaviors that
drove two prior agentic sessions to burn ~2100 credits each: repeated full `scc`
rebuilds, multi-megabyte `go test` logs dumped into context, and manual `sed` +
rerun golden loops.

## When to use

- Running Go tests in integrate-sc-mini (especially `internal/bir`, `internal/pass`,
  `internal/compile`, `internal/capir`, `internal/diagnostic`, `internal/pattern`,
  `internal/conformance`).
- Regenerating golden files after changing the compiler, contract, or masterdetail logic.
- Running `scc conformance` (any `conformance/extensions/*` work).
- Any agentic debugging loop where test/conformance output would otherwise flood the
  LLM context.

## How to use the bundled script

The toolkit lives at `scripts/regress.sh` (inside this skill). It auto-locates the
repo root by walking up to `go.mod`, so it works from any cwd. Invoke it directly:

```bash
# Build the scc binary ONCE; reuse it for every conformance run (no repeat rebuilds).
scripts/regress.sh build

# Test only the packages touched by `git diff` (cheapest, default for iterative work).
scripts/regress.sh test

# Test specific packages.
scripts/regress.sh test ./internal/bir ./internal/pass

# Run a single test name across all internal packages (smoke after a shared change).
scripts/regress.sh test -r TestActions

# Conformance — run ONLY the extension you are editing, not the full suite.
scripts/regress.sh conformance service.x6
scripts/regress.sh conformance              # full suite (final verification only)

# Regenerate file-based goldens in ONE pass, then review with git diff.
scripts/regress.sh regen all                # v2ir + contract + masterdetail
scripts/regress.sh regen v2ir               # just v2 IR goldens

# One-shot: build + changed-package tests + full conformance.
scripts/regress.sh all
```

All `go test` / `scc conformance` output is written to `/tmp/scc-regress/*.log`. The
script prints only a one-line per-package result plus any failures, so read the
summary — never paste raw logs back into context.

## Golden-file rules (do not skip)

- **File-based goldens** (`internal/compile/testdata/**`, contract, masterdetail) are
  refreshed by the `regen` command via env vars `S3A3_REGEN_V2IR=1`,
  `S3A0_REGEN_CONTRACT=1`, `UPDATE_GOLDEN=1`. After `regen`, inspect `git diff` and
  `git add` only the intended changes.
- **Conformance extension goldens** (`conformance/extensions/*/expected/*.yaml`) have
  **no** env switch. To refresh: run `conformance <ext>`, read the diff from the FAIL
  output, copy the actual `scc` output into the matching `expected/*.yaml`, then
  `git diff` to confirm.

## Reference

For the full cost-model breakdown, golden-type table, conformance flag details, and
known pitfalls (e.g. bare `internal/...` paths fail with `not in std`), read
`references/golden-conformance.md` before doing non-trivial regression work.
