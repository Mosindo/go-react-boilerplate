# Full local quality gate for Windows (PowerShell). Mirrors scripts/qa.sh.
#   $env:DATABASE_URL_TEST  Postgres for Go integration tests (optional)
#   -ApiBaseUrl             running API for the API smoke test (optional)
param(
  [string]$ApiBaseUrl = ""
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot

function Invoke-Step([string]$Name, [scriptblock]$Action) {
  Write-Host "== $Name ==" -ForegroundColor Cyan
  & $Action
  if ($LASTEXITCODE -ne 0) { throw "$Name failed with exit code $LASTEXITCODE" }
}

Push-Location (Join-Path $repoRoot "services/api")
try {
  $unformatted = gofmt -l .
  if ($unformatted) { throw "gofmt needed:`n$unformatted" }
  Invoke-Step "go vet" { go vet ./... }
  Invoke-Step "go test" { go test -count=1 ./... }
  Invoke-Step "go build" { go build -o NUL ./cmd/api }
}
finally { Pop-Location }

Push-Location (Join-Path $repoRoot "apps/mobile")
try {
  Invoke-Step "typecheck" { npm run typecheck }
  Invoke-Step "lint" { npm run lint }
  Invoke-Step "unit tests" { npm test -- --ci }
  if ($ApiBaseUrl) {
    $env:E2E_API_URL = $ApiBaseUrl
    Invoke-Step "API end-to-end" { npm run e2e:api }
  }
}
finally { Pop-Location }

Write-Host "QA OK" -ForegroundColor Green
