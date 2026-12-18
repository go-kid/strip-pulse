param(
    [string]$Version = "0.1.0-dev",
    [string]$Go = "go"
)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Push-Location $root
try {
    $env:GOTOOLCHAIN = "auto"
    $ldflags = "-H=windowsgui -s -w -X main.version=$Version"
    & $Go build -trimpath -tags mygo_noinspector -ldflags $ldflags -o (Join-Path $root "bin\strip-pulse.exe") ./cmd/strip-pulse
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & $Go test ./... -count=1
    exit $LASTEXITCODE
} finally { Pop-Location }
