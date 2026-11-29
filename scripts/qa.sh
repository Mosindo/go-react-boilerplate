#!/usr/bin/env bash
# Full local quality gate (Linux/macOS). Mirrors CI.
#   DATABASE_URL_TEST  Postgres for Go integration tests (optional: skipped if unset)
#   E2E_API_URL        running API for the API smoke test (optional)
set -euo pipefail
cd "$(dirname "$0")/.."

echo "== Backend =="
(
  cd services/api
  unformatted="$(gofmt -l .)"
  if [ -n "$unformatted" ]; then echo "gofmt needed:"; echo "$unformatted"; exit 1; fi
  go vet ./...
  go test -count=1 ./...
  go build -o /dev/null ./cmd/api
  go build -o /dev/null ./cmd/seed
)

echo "== Mobile =="
(
  cd apps/mobile
  npm run typecheck
  npm run lint
  npm test -- --ci
)

if [ -n "${E2E_API_URL:-}" ]; then
  echo "== API end-to-end =="
  (cd apps/mobile && npm run e2e:api)
fi

echo "QA OK"
