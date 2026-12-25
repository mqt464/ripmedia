param([string]$Directory=(Join-Path $PSScriptRoot '..\artifacts'))
$ErrorActionPreference='Stop'
$Directory=(Resolve-Path -LiteralPath $Directory).Path
$files=@('ripmedia.exe','ripmedia-launcher.exe','yt-dlp.exe','ffmpeg.exe','ffprobe.exe','gallery-dl.exe')|ForEach-Object {Join-Path $Directory $_}
$files+=@("$PSScriptRoot\..\LICENSE","$PSScriptRoot\..\THIRD_PARTY_NOTICES.md")
$zip=Join-Path $Directory 'ripmedia-win-x64.zip'
Compress-Archive -LiteralPath $files -DestinationPath $zip -CompressionLevel Fastest -Force
$hash=(Get-FileHash -LiteralPath $zip).Hash.ToLowerInvariant()
"$hash  ripmedia-win-x64.zip"|Set-Content -LiteralPath (Join-Path $Directory 'SHA256SUMS') -Encoding ascii
