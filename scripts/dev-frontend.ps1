# Run Next.js on the Windows host. The API is expected at localhost:8080.

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot "load-dotenv.ps1")

Import-SneakVaultDotEnv -Path (Join-Path $repoRoot ".env")

$env:API_INTERNAL_BASE_URL = "http://localhost:8080/api/v1"
$env:SILO_INTERNAL_ORIGIN = "http://localhost:9000"
if ([string]::IsNullOrEmpty($env:NEXT_PUBLIC_API_BASE_URL)) {
    $env:NEXT_PUBLIC_API_BASE_URL = "http://localhost:8080/api/v1"
}
if ([string]::IsNullOrEmpty($env:NEXT_PUBLIC_SITE_URL)) {
    $env:NEXT_PUBLIC_SITE_URL = "http://localhost:3000"
}

Set-Location (Join-Path $repoRoot "frontend")

if (-not (Test-Path -LiteralPath "node_modules")) {
    Write-Host "[frontend] node_modules missing; running npm ci"
    npm ci
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
}

Write-Host "[frontend] starting Next.js on http://localhost:3000"
npm run dev
exit $LASTEXITCODE
