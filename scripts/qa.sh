#!/usr/bin/env bash
# Runs every local quality gate. Integration tests need DATABASE_URL_TEST
# (they are skipped otherwise). Set API_URL to also run the API smoke test
# against a running API.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"

step() { printf '\n\033[1m==> %s\033[0m\n' "$1"; }

step "API: gofmt"
cd "$root/services/api"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then echo "$unformatted"; exit 1; fi
step "API: go vet"
go vet ./...
step "API: tests"
go test -count=1 ./...
step "API: build"
go build -o /dev/null ./cmd/api
go build -o /dev/null ./cmd/seed

cd "$root/apps/mobile"
step "Mobile: typecheck"
npm run --silent typecheck
step "Mobile: lint"
npm run --silent lint
step "Mobile: format"
npm run --silent format:check
step "Mobile: unit tests"
npm test --silent

if [ -n "${API_URL:-}" ]; then
  step "API smoke test against $API_URL"
  npm run --silent e2e:smoke
fi

printf '\n\033[32mAll checks passed.\033[0m\n'
