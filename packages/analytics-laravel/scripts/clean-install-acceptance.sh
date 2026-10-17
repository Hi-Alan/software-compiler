#!/usr/bin/env bash
# S7b clean-directory install acceptance (packages/analytics-laravel/scripts/clean-install-acceptance.sh)
#
# Proves the package stands alone: a fresh directory holding ONLY the two
# packages' sources plus the committed artifacts as DATA (never the repo's
# source tree, never a pre-installed vendor/) installs, boots, and serves both
# endpoints through the router.
#
# The artifacts are copied at their repo-relative layout so the tests' env
# override (ANALYTICS_ARTIFACTS_DIR) and the seed fixture's derivation
# (gen_results.py four levels above the artifacts dir) both resolve inside the
# clean directory — the acceptance never reaches back into the repo.
#
# What runs here:
#   1. composer install from the committed composer.lock (fresh vendor/)
#   2. the full PHPUnit suite — its endpoint tests (RunEndpointTest,
#      CatalogEndpointTest, PrefixConfigurationTest) drive the real HTTP kernel
#      through the router, so "boot and serve catalog/run" is exercised, not
#      asserted by inspection
#   3. the endpoint tests again with --testdox, so the acceptance log shows the
#      router-level executions by name
#
# Requirements: docker (the acceptance PHP image). No host PHP/composer.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PKG="$(dirname "$SCRIPT_DIR")"
REPO="$(dirname "$(dirname "$PKG")")"
PHP_IMAGE="scc-acceptance-php:8.4"

CLEAN="$(mktemp -d)"
trap 'rm -rf "$CLEAN"' EXIT

echo "== staging a clean directory (sources + committed artifacts, no vendor)"
mkdir -p "$CLEAN/packages" "$CLEAN/conformance/extensions" "$CLEAN/internal/conformance/testdata/agui-e2e"

# The two packages' sources — vendor/, caches and local scratch excluded.
for pkg in analytics-laravel sra-laravel; do
  mkdir -p "$CLEAN/packages/$pkg"
  (cd "$REPO/packages/$pkg" && tar cf - \
    --exclude='./vendor' --exclude='./.phpunit.cache' \
    src tests config routes.php bin scripts composer.json composer.lock phpunit.xml .gitignore 2>/dev/null \
    || true) | (cd "$CLEAN/packages/$pkg" && tar xf -)
done

# The committed artifacts as data, at the layout the tests expect.
cp -R "$REPO/conformance/extensions/analytics.x6" "$CLEAN/conformance/extensions/analytics.x6"
cp "$REPO/internal/conformance/testdata/agui-e2e/gen_results.py" \
   "$CLEAN/internal/conformance/testdata/agui-e2e/gen_results.py"
cp "$REPO/internal/conformance/testdata/agui-e2e/results.json" \
   "$CLEAN/internal/conformance/testdata/agui-e2e/results.json"

test -f "$CLEAN/packages/analytics-laravel/src/AnalyticsServiceProvider.php" || {
  echo "FAIL: staged package is missing its provider"; exit 1; }
test -d "$CLEAN/packages/sra-laravel/src" || { echo "FAIL: sra-laravel sources missing"; exit 1; }
test -f "$CLEAN/packages/analytics-laravel/composer.lock" || {
  echo "FAIL: composer.lock missing (the install must be reproducible)"; exit 1; }
test -f "$CLEAN/conformance/extensions/analytics.x6/expected/analytics.json" || {
  echo "FAIL: artifacts missing"; exit 1; }
echo "staged: $(find "$CLEAN" -type f | wc -l | tr -d ' ') files; vendor/ present before install: $([ -d "$CLEAN/packages/analytics-laravel/vendor" ] && echo yes || echo no)"

echo "== composer install (from the committed lock, fresh vendor/)"
docker run --rm --pull=never --user "$(id -u):$(id -g)" \
  -v "$CLEAN:/clean" -w /clean/packages/analytics-laravel -e HOME=/tmp "$PHP_IMAGE" \
  composer install --no-interaction --no-progress 2>&1 | tail -4

echo "== running the full suite in the clean directory"
docker run --rm --pull=never --user "$(id -u):$(id -g)" \
  -v "$CLEAN:/clean" -w /clean/packages/analytics-laravel \
  -e HOME=/tmp \
  -e ANALYTICS_ARTIFACTS_DIR=/clean/conformance/extensions/analytics.x6/expected \
  "$PHP_IMAGE" vendor/bin/phpunit --no-coverage 2>&1 | tail -4

echo "== router-level executions (testdox), against the clean directory's own artifacts"
docker run --rm --pull=never --user "$(id -u):$(id -g)" \
  -v "$CLEAN:/clean" -w /clean/packages/analytics-laravel \
  -e HOME=/tmp \
  -e ANALYTICS_ARTIFACTS_DIR=/clean/conformance/extensions/analytics.x6/expected \
  "$PHP_IMAGE" vendor/bin/phpunit --no-coverage --testdox \
  --filter 'RunEndpointTest|CatalogEndpointTest|PrefixConfigurationTest' 2>&1 | tail -20

echo "PASS: clean-directory install acceptance"
