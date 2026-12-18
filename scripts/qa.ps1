# Full quality gate for Windows/PowerShell (same steps as scripts/qa.sh).
#   powershell -ExecutionPolicy Bypass -File .\scripts\qa.ps1 -ApiBaseUrl http://localhost:18080
param([string]$ApiBaseUrl = "http://localhost:18080")

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

function Step([string]$name, [scriptblock]$action) {
  Write-Host "`n> $name" -ForegroundColor Magenta
  & $action
  if ($LASTEXITCODE -ne 0) { throw "$name failed (exit code $LASTEXITCODE)" }
}

Push-Location (Join-Path $root "services/api")
try {
  Step "Backend: gofmt" { $files = gofmt -l .; if ($files) { Write-Host $files; throw "Unformatted Go files" } }
  Step "Backend: go vet" { go vet ./... }
  Step "Backend: go test" { go test ./... }
  Step "Backend: go build" { go build -o "$env:TEMP/lueur-api.exe" ./cmd/api; go build -o "$env:TEMP/lueur-seed.exe" ./cmd/seed }
} finally { Pop-Location }

Push-Location (Join-Path $root "apps/mobile")
try {
  Step "Mobile: typecheck" { npx tsc --noEmit }
  Step "Mobile: lint" { npx eslint . --max-warnings=0 }
  Step "Mobile: format" { npx prettier --check . }
  Step "Mobile: unit tests" { npx jest }
  $healthy = $false
  try { $healthy = (Invoke-WebRequest -UseBasicParsing "$ApiBaseUrl/health" -TimeoutSec 3).StatusCode -eq 200 } catch { $healthy = $false }
  if ($healthy) {
    $env:E2E_API_URL = $ApiBaseUrl
    Step "API smoke test" { node scripts/e2e-smoke.js }
  } else {
    Write-Host "(skipped API smoke test: $ApiBaseUrl/health is not reachable)"
  }
} finally { Pop-Location }

Write-Host "`nQA passed" -ForegroundColor Green
