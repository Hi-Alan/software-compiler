#!/usr/bin/env bash
# S3a existing document-flow slice: two v2 backends, real generated PHP HTTP
# tests. Runtime/tool absence fails; this script never reports a skipped pass.
set -euo pipefail
cd "$(dirname "$0")/.."
image="${SC_DF_PHP_IMAGE:-scc-acceptance-php:8.4}"
work=$(mktemp -d /tmp/scc-document-flow.XXXXXX)
printf 'document-flow evidence: %s\n' "$work"
docker image inspect "$image" >/dev/null
go build -o "$work/scc" ./cmd/scc
for target in laravel laravel-cap; do
  frontend=vue-tdesign
  if [ "$target" = laravel-cap ]; then frontend=vue-cap; fi
  "$work/scc" compile examples/led-erp-full --pipeline v2 --backend "$target" --frontend "$frontend" -o "$work/$target"
  backend="$work/$target/backend"
  cp internal/compile/testdata/v2documentflow/GeneratedDocumentFlowTest.php "$backend/tests/Feature/GeneratedDocumentFlowTest.php"
  docker run --rm --pull=never -v "$backend:/app" -w /app "$image" bash -lc '
    set -e
    composer install --no-interaction --prefer-dist --no-progress
    cp .env.example .env
    php artisan key:generate --force
    php artisan test --filter GeneratedDocumentFlowTest
  ' >"$work/$target.log" 2>&1 || { cat "$work/$target.log"; exit 1; }
  tail -n 9 "$work/$target.log"
done
