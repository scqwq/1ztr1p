$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$serverDir = Resolve-Path (Join-Path $scriptDir "..")

Push-Location $serverDir
try {
    go run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go -o docs/swagger --parseInternal --parseDependency
} finally {
    Pop-Location
}
