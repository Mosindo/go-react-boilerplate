#!/usr/bin/env bash
# Full quality gate: backend format/vet/tests/build, mobile typecheck/lint/
# format/tests, then the API smoke test when an API is reachable.
#   ./scripts/qa.sh                 # uses http://localhost:18080 for the smoke test
#   E2E_API_URL=http://host:port ./scripts/qa.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
API_URL="${E2E_API_URL:-http://localhost:18080}"

step() { printf '\n\033[1;35m> %s\033[0m\n' "$1"; }

step "Backend: gofmt"
cd "$ROOT/services/api"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then echo "Unformatted Go files:"; echo "$unformatted"; exit 1; fi

step "Backend: go vet"
go vet ./...

step "Backend: go test (integration tests need DATABASE_URL)"
go test ./...

step "Backend: go build"
go build -o /dev/null ./cmd/api
go build -o /dev/null ./cmd/seed

cd "$ROOT/apps/mobile"
step "Mobile: typecheck";  npx tsc --noEmit
step "Mobile: lint";       npx eslint . --max-warnings=0
step "Mobile: format";     npx prettier --check .
step "Mobile: unit tests"; npx jest

if curl -fsS "$API_URL/health" >/dev/null 2>&1; then
  step "API smoke test against $API_URL"
  E2E_API_URL="$API_URL" node scripts/e2e-smoke.js
else
  printf '\n(skipped API smoke test: %s/health is not reachable)\n' "$API_URL"
fi

printf '\n\033[1;32mQA passed\033[0m\n'
