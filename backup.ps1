$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
go run . backup
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
