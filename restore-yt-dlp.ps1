# Restore the tested Windows x64 downloader beside the local Go build.
$ErrorActionPreference = 'Stop'
$version = '2026.12.12'
$sha256 = '4ECF269CF8D492DF9A1E5C8B52658A2B531BB18CB7739045229707FA3D8C76B6'
$directory = Join-Path $PSScriptRoot 'artifacts'
New-Item -ItemType Directory -Path $directory -Force | Out-Null
$target = Join-Path $directory 'yt-dlp.exe'
if ((Test-Path -LiteralPath $target) -and (Get-FileHash -LiteralPath $target).Hash -eq $sha256) {
    Write-Output "yt-dlp $version verified"
    return
}
$temp = Join-Path $directory ([IO.Path]::GetRandomFileName())
try {
    Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/yt-dlp/yt-dlp/releases/download/$version/yt-dlp.exe" -OutFile $temp
    if ((Get-FileHash -LiteralPath $temp).Hash -ne $sha256) { throw 'yt-dlp checksum mismatch' }
    Move-Item -LiteralPath $temp -Destination $target -Force
} finally {
    if (Test-Path -LiteralPath $temp) { Remove-Item -LiteralPath $temp }
}
