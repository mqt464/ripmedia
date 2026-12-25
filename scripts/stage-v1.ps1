# Stage a trusted local v2 build for the original Windows .cmd installer.
param([string]$Root=(Join-Path $env:LOCALAPPDATA 'ripmedia'),
      [string]$Directory=(Join-Path $PSScriptRoot '..\artifacts'))
$ErrorActionPreference='Stop'
$Root=(Resolve-Path -LiteralPath $Root).Path
$bin=Join-Path $Root 'bin'
$cmd=Join-Path $bin 'ripmedia.cmd'
$launcher=Join-Path $bin 'ripmedia.exe'
$current=Join-Path $bin 'current.txt'
$pending=Join-Path $bin 'pending.txt'
foreach($path in $launcher,$current,$pending){
 if(Test-Path -LiteralPath $path){throw "Existing launcher state at $path. Nothing changed."}
}
$line=(Get-Content -LiteralPath $cmd -TotalCount 2)[1]
if($line -notmatch '^"([^"]+)" %\*$'){throw 'Unrecognised v1 launcher'}
$old=(Resolve-Path -LiteralPath $Matches[1]).Path
if((Split-Path (Split-Path $old -Parent) -Parent) -ne (Join-Path $Root 'versions') -or (Split-Path $old -Leaf) -ne 'ripmedia.exe'){throw 'Unexpected v1 location'}
$zip=Join-Path $Directory 'ripmedia-win-x64.zip'
$hash=(Get-FileHash -LiteralPath $zip).Hash.ToLowerInvariant()
if((Get-Content -LiteralPath (Join-Path $Directory 'SHA256SUMS')) -notcontains "$hash  ripmedia-win-x64.zip"){throw 'Bundle checksum mismatch'}
$target=Join-Path $Root "versions\v2-local-$($hash.Substring(0,12))"
if(Test-Path -LiteralPath $target){throw "Already staged $target"}
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::ExtractToDirectory($zip,$target)
$next=Join-Path $target 'ripmedia.exe'
& $next doctor
if($LASTEXITCODE){throw 'v2 did not pass its health check'}
[IO.File]::WriteAllText($current,$old)
[IO.File]::WriteAllText($pending,$next)
Copy-Item -LiteralPath (Join-Path $target 'ripmedia-launcher.exe') -Destination $launcher
Write-Output 'v1 is still active. Run ripmedia update to activate v2.'
