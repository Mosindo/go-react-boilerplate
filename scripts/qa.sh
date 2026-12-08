#!/usr/bin/env bash
# Full local quality gate. Usage:
#   scripts/qa.sh                      # static checks + unit tests
#   DATABASE_URL_TEST=postgres://... scripts/qa.sh   # + API integration tests
#   E2E_API_URL=http://localhost:18080 scripts/qa.sh # + API smoke test against a running API
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

step() { printf '\n\033[1;35m==> %s\033[0m\n' "$1"; }

step "API: gofmt"
cd "$ROOT/services/api"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then echo "gofmt needed:"; echo "$unformatted"; exit 1; fi

step "API: go vet"
go vet ./...

step "API: go test (integration tests run when DATABASE_URL_TEST is set)"
go test -count=1 ./...

step "API: build"
go build -o /dev/null ./cmd/api
go build -o /dev/null ./cmd/seed

cd "$ROOT/apps/mobile"
step "Mobile: typecheck"
npx tsc --noEmit
step "Mobile: lint"
npx eslint . --max-warnings 0
step "Mobile: format"
npx prettier --check .
step "Mobile: unit tests"
npx jest --ci

if [ -n "${E2E_API_URL:-}" ]; then
  step "API smoke test against $E2E_API_URL"
  node scripts/e2e-smoke.js
fi

printf '\n\033[1;32mAll checks passed.\033[0m\n'
