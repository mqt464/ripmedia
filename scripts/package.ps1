param([string]$Directory=(Join-Path $PSScriptRoot '..\artifacts'))
$ErrorActionPreference='Stop'
$Directory=(Resolve-Path -LiteralPath $Directory).Path
$files=@('ripmedia.exe','ripmedia-launcher.exe','yt-dlp.exe','ffmpeg.exe','ffprobe.exe','gallery-dl.exe')|ForEach-Object {Join-Path $Directory $_}
$files+=@("$PSScriptRoot\..\LICENSE","$PSScriptRoot\..\THIRD_PARTY_NOTICES.md")
$zip=Join-Path $Directory 'ripmedia-win-x64.zip'
Compress-Archive -LiteralPath $files -DestinationPath $zip -CompressionLevel Fastest -Force
@('ripmedia.exe','ripmedia-win-x64.zip') | ForEach-Object {
 $hash=(Get-FileHash -LiteralPath (Join-Path $Directory $_)).Hash.ToLowerInvariant()
 "$hash  $_"
} | Set-Content -LiteralPath (Join-Path $Directory 'SHA256SUMS') -Encoding ascii
