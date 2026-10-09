#!/usr/bin/env bash
#
# Drive the write-path field-authorization acceptance for BOTH laravel targets
# and report one verdict.
#
# Both targets are non-negotiable here: each renders its own Form Request from
# its own overlay registry, so `prohibited` being registered on one says nothing
# about the other. A target that never received the constraint fragment would
# fail the compile loudly — but a target that received a fragment with the wrong
# body would emit a rule that accepts everything while every compiler-side
# assertion stayed green.
#
# Usage: scripts/write-path-run.sh [scc-binary]
#   scc-binary defaults to building cmd/scc into a temp path.
#
# Exit codes: 0 both targets behaved as declared, 1 a target did not,
#             2 the environment could not run the acceptance.

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

SCC="${1:-}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

if [ -z "$SCC" ]; then
    SCC="$WORK/scc"
    echo "── building scc"
    go build -o "$SCC" ./cmd/scc || { echo "error: build failed" >&2; exit 2; }
fi

if ! command -v docker >/dev/null 2>&1; then
    echo "error: docker is required (the generated app needs a PHP 8.4 runtime)" >&2
    exit 2
fi

IMAGE="${SCC_ACCEPTANCE_PHP_IMAGE:-scc-acceptance-php:8.4}"
if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "── building $IMAGE"
    docker build -t "$IMAGE" -f scripts/Dockerfile.acceptance . >/dev/null || {
        echo "error: acceptance image build failed" >&2; exit 2; }
fi

# Declared expectations, per target. A target absent from this list is not
# "unverified but probably fine", it is a gap the caller can see.
TARGETS=(
    "laravel:vue-tdesign"
    "laravel-cap:vue-cap"
)

rc=0
declare -a RESULTS=()

for pair in "${TARGETS[@]}"; do
    backend="${pair%%:*}"
    frontend="${pair##*:}"
    label="$backend"
    port=$(( 8941 + RANDOM % 50 ))

    echo
    echo "════════════════════════════════════════════════════════════════"
    echo " target: $backend"
    echo "════════════════════════════════════════════════════════════════"

    out="$WORK/$backend"
    if ! "$SCC" compile scripts/fixtures/write-path -o "$out" \
            --backend "$backend" --frontend "$frontend"; then
        echo "error: $backend failed to compile" >&2
        RESULTS+=("$backend: COMPILE FAILED")
        rc=1
        continue
    fi

    if docker run --rm --pull=never \
        -v "$ROOT:/wt:ro" \
        -v "$out/backend:/src:ro" \
        -v "$ROOT/scripts:/harness:ro" \
        -e WP_LABEL="$label" \
        -e WP_PORT="$port" \
        "$IMAGE" sh /harness/write-path-acceptance.sh /src /wt/packages/sra-laravel "$label"
    then
        RESULTS+=("$backend: PASS")
    else
        RESULTS+=("$backend: FAIL")
        rc=1
    fi
done

echo
echo "════════════════════════════════════════════════════════════════"
echo " write-path acceptance — summary"
echo "════════════════════════════════════════════════════════════════"
for line in "${RESULTS[@]}"; do
    echo "   $line"
done
echo

exit $rc