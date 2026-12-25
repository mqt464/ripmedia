$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $go = if (Test-Path -LiteralPath './artifacts/go/bin/go.exe') { './artifacts/go/bin/go.exe' } else { 'go' }
    $version = if ($env:GITHUB_REF_NAME -match '^v(2\.\d+\.\d+)$') { $Matches[1] } else { '2.0.0' }
    & $go build -trimpath -ldflags "-s -w -X main.version=$version" -o artifacts/ripmedia.exe .
    if ($LASTEXITCODE) { throw 'Go build failed' }
    & $go build -trimpath -ldflags "-s -w" -o artifacts/ripmedia-launcher.exe ./cmd/launcher
    if ($LASTEXITCODE) { throw 'Launcher build failed' }
} finally {
    Pop-Location
}
