#!/usr/bin/env bash
# Full local quality gate: backend format/vet/tests/build + mobile typecheck/lint/format/tests.
# Integration tests run when DATABASE_URL_TEST points to a disposable PostgreSQL database.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"

step() { printf '\n\033[1;33m==> %s\033[0m\n' "$1"; }

step "API: gofmt"
cd "$root/services/api"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then echo "gofmt needed:"; echo "$unformatted"; exit 1; fi

step "API: go vet"
go vet ./...

step "API: go test${DATABASE_URL_TEST:+ (with integration tests)}"
go test ./...

step "API: go build"
go build -o /dev/null ./cmd/api
go build -o /dev/null ./cmd/seed

cd "$root/apps/mobile"
step "Mobile: typecheck"
npx tsc --noEmit
step "Mobile: lint"
npx eslint .
step "Mobile: format"
npx prettier --check .
step "Mobile: unit tests"
npx jest --ci

printf '\n\033[1;32mAll checks passed.\033[0m\n'
