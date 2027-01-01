# Run the Go API on the Windows host. Postgres, Redis, and Silo stay in Docker.

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot "load-dotenv.ps1")

Import-SneakVaultDotEnv -Path (Join-Path $repoRoot ".env")

# Host processes must reach published Docker ports, even if .env still has Compose DNS.
$env:POSTGRES_HOST = "localhost"
$env:REDIS_HOST = "localhost"
$env:MINIO_ENDPOINT = "localhost:9000"
$pgUser = $env:POSTGRES_USER
$pgPassword = $env:POSTGRES_PASSWORD
$pgPort = if ($env:POSTGRES_PORT) { $env:POSTGRES_PORT } else { "5433" }
$pgDb = $env:POSTGRES_DB
$pgSsl = if ($env:POSTGRES_SSLMODE) { $env:POSTGRES_SSLMODE } else { "disable" }
$env:DATABASE_URL = "postgres://${pgUser}:${pgPassword}@localhost:${pgPort}/${pgDb}?sslmode=${pgSsl}"
$env:MIGRATIONS_PATH = "migrations"
$env:CGO_ENABLED = "0"

$goBin = Join-Path $env:USERPROFILE "go\bin"
if (Test-Path -LiteralPath $goBin) {
    $env:Path = "$goBin;$env:Path"
}

Set-Location (Join-Path $repoRoot "backend")

$air = Get-Command air -ErrorAction SilentlyContinue
if ($air) {
    Write-Host "[backend] starting Air on http://localhost:8080"
    & air -c .air.windows.toml
    exit $LASTEXITCODE
}

Write-Host "[backend] Air not found; starting go run ./cmd/api on http://localhost:8080"
Write-Host "[backend] install Air once with: go install github.com/air-verse/air@v1.61.7"
& go run ./cmd/api
exit $LASTEXITCODE
