# Exercise updater rollback without contacting GitHub or replacing installed binaries.
$ErrorActionPreference='Stop'
$env:RM_ACTION='update'
$env:RM_VERSION='2.0.0'
$env:RM_BIN=Join-Path $env:TEMP ([guid]::NewGuid().ToString())
$env:RM_STATE=$env:RM_BIN
$base=$env:RM_BIN
New-Item -ItemType Directory -Path "$base\pkg\bin" | Out-Null
foreach($n in 'ffmpeg','ffprobe','yt-dlp','gallery-dl'){
 Copy-Item "$env:SystemRoot\System32\whoami.exe" "$base\$n.exe"
}
$initial=(Get-FileHash "$base\ffmpeg.exe").Hash
Set-Content "$base\fixture.go" "package main`nfunc main(){}" -Encoding ascii
$go=if(Test-Path "$PSScriptRoot\..\artifacts\go\bin\go.exe"){"$PSScriptRoot\..\artifacts\go\bin\go.exe"}else{'go'}
& $go build -o "$base\new.exe" "$base\fixture.go"
if($LASTEXITCODE){throw 'fixture build failed'}
Add-Type -AssemblyName System.IO.Compression.FileSystem
$archive=[IO.Compression.ZipFile]::Open("$base\fixture.zip",'Create')
try{
 [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive,"$base\new.exe",'pkg/bin/ffmpeg.exe')|Out-Null
 [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive,"$base\ffprobe.exe",'pkg/bin/ffprobe.exe')|Out-Null
}finally{$archive.Dispose()}
function Invoke-RestMethod {
 param($Uri,$TimeoutSec)
 $name='ripmedia.exe'
 if($Uri -like '*/yt-dlp/*'){$name='yt-dlp.exe'}
 if($Uri -like '*/gdl-org/*'){$name='gallery-dl_windows.exe'}
 $hash=$initial
 if($Uri -like '*/GyanD/*'){
  $name='ffmpeg-99-essentials_build.zip'
  $hash=(Get-FileHash "$base\fixture.zip").Hash
 }
 return @{tag_name='2.0.0';assets=@(@{name=$name;digest="sha256:$hash";browser_download_url='fixture'})}
}
function Invoke-WebRequest {
 param($Uri,$OutFile,$TimeoutSec,[switch]$UseBasicParsing)
 Copy-Item "$base\fixture.zip" $OutFile
}
$blocked=$false
try{& "$PSScriptRoot\..\manage.ps1"}catch{Write-Output $_.Exception.Message;$blocked=$_.Exception.Message -like '*failed its version check*'}
if(!$blocked -or (Get-FileHash "$base\ffmpeg.exe").Hash -ne $initial){throw 'Rollback failed'}
Write-Output 'Verified rollback after FFprobe failed its version check'
foreach($file in 'ffmpeg.exe','ffprobe.exe','yt-dlp.exe','gallery-dl.exe','fixture.go','fixture.zip','new.exe','update.lock'){Remove-Item -LiteralPath (Join-Path $base $file)}
Remove-Item -LiteralPath "$base\pkg\bin"
Remove-Item -LiteralPath "$base\pkg"
Remove-Item -LiteralPath $base
# The intentionally broken probe leaves a nonzero native exit code in PowerShell.
exit 0
