$ErrorActionPreference = "Stop"

$AppName = "coding-merchant"
$CliName = "cm-cli"
$BuildId = "20261203"
$Channel = "Canary"
$OutDir  = "dist"

$Platforms = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; Ext = ".exe" },
    @{ GOOS = "windows"; GOARCH = "arm64"; Ext = ".exe" },
    @{ GOOS = "linux";   GOARCH = "amd64"; Ext = "" },
    @{ GOOS = "linux";   GOARCH = "arm64"; Ext = "" }
)

if (Test-Path $OutDir) {
    Remove-Item -Recurse -Force $OutDir
}
New-Item -ItemType Directory -Path $OutDir | Out-Null

Write-Host "==================================================" -ForegroundColor Cyan
Write-Host " Coding Merchant ($Channel · Build $BuildId)" -ForegroundColor Cyan
Write-Host " Zero-CGO Cross-Platform Build" -ForegroundColor Cyan
Write-Host "==================================================" -ForegroundColor Cyan

foreach ($p in $Platforms) {
    $TargetDir = Join-Path $OutDir "$($p.GOOS)_$($p.GOARCH)"
    New-Item -ItemType Directory -Path $TargetDir | Out-Null

    Write-Host "[BUILD] $($p.GOOS)/$($p.GOARCH) -> $TargetDir" -ForegroundColor Green

    $env:CGO_ENABLED = "0"
    $env:GOOS        = $p.GOOS
    $env:GOARCH      = $p.GOARCH

    $ServerOut = Join-Path $TargetDir "$AppName$($p.Ext)"
    $CliOut    = Join-Path $TargetDir "$CliName$($p.Ext)"

    & go build -trimpath -ldflags="-s -w" -o $ServerOut ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw "Failed building server for $($p.GOOS)/$($p.GOARCH)" }

    & go build -trimpath -ldflags="-s -w" -o $CliOut ./cmd/cli
    if ($LASTEXITCODE -ne 0) { throw "Failed building cli for $($p.GOOS)/$($p.GOARCH)" }
}

Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "[DONE] All 4 target platforms built successfully under .\$OutDir\" -ForegroundColor Cyan
