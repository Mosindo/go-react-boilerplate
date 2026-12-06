# Windows equivalent of scripts/qa.sh.
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

function Step([string]$name, [scriptblock]$action) {
  Write-Host "`n==> $name" -ForegroundColor Yellow
  & $action
  if ($LASTEXITCODE -ne 0) { throw "$name failed" }
}

Push-Location (Join-Path $root "services/api")
try {
  Step "API: gofmt" { $files = gofmt -l .; if ($files) { Write-Host $files; exit 1 } }
  Step "API: go vet" { go vet ./... }
  Step "API: go test" { go test ./... }
  Step "API: go build" { go build -o $env:TEMP\lueur-api.exe ./cmd/api }
}
finally { Pop-Location }

Push-Location (Join-Path $root "apps/mobile")
try {
  Step "Mobile: typecheck" { npx tsc --noEmit }
  Step "Mobile: lint" { npx eslint . }
  Step "Mobile: format" { npx prettier --check . }
  Step "Mobile: unit tests" { npx jest --ci }
}
finally { Pop-Location }

Write-Host "`nAll checks passed." -ForegroundColor Green
