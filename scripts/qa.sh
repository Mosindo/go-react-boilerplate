#!/usr/bin/env bash
# Full local quality gate: formatting, vet, unit + integration tests, builds,
# typecheck, lint and frontend tests. Integration tests need a disposable
# database in DATABASE_URL_TEST (they truncate it); they are skipped otherwise.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "==> API"
cd "$ROOT/services/api"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  echo "gofmt needed:"; echo "$unformatted"; exit 1
fi
go vet ./...
go test ./...
go build ./cmd/api ./cmd/seed

echo "==> Mobile"
cd "$ROOT/apps/mobile"
npm ci --no-audit --no-fund
npx tsc --noEmit
npx eslint .
npx jest --ci

echo "QA OK"
