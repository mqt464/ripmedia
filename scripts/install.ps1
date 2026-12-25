param([string]$LocalBuild,[switch]$SessionOnly)
$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
$bin=Join-Path $env:LOCALAPPDATA 'ripmedia-v2\bin'
New-Item -ItemType Directory -Force -Path $bin|Out-Null
$exe=Join-Path $bin 'ripmedia.exe'
$marker=Join-Path $bin '.installed'
if(Test-Path -LiteralPath $exe){
 if(!(Test-Path -LiteralPath $marker)){throw 'An unmanaged ripmedia.exe already exists here.'}
 & $exe update
 if($LASTEXITCODE){throw 'Update failed'}
}else{
 $tmp=Join-Path $bin ([guid]::NewGuid().ToString('N')+'.exe')
 try{
 if($LocalBuild){
 Copy-Item -LiteralPath $LocalBuild -Destination $tmp
 }else{
 $release=Invoke-RestMethod 'https://api.github.com/repos/mqt464/ripmedia/releases/latest'
 $asset=$release.assets|Where-Object name -eq 'ripmedia.exe'|Select-Object -First 1
 if(!$asset -or $asset.digest -notmatch '^sha256:[0-9a-f]{64}$'){throw 'No verifiable v2 release is available.'}
 Invoke-WebRequest -UseBasicParsing $asset.browser_download_url -OutFile $tmp
 if("sha256:$((Get-FileHash -LiteralPath $tmp).Hash)" -ne $asset.digest){throw 'ripmedia checksum mismatch'}
 }
 & $tmp version
 if($LASTEXITCODE){throw 'The downloaded build failed its version check'}
 Move-Item -LiteralPath $tmp -Destination $exe
 Set-Content -LiteralPath $marker -Value 'v2'
 & $exe update
 if($LASTEXITCODE){throw 'Dependency setup failed. Rerun the installer to retry.'}
 }finally{if(Test-Path -LiteralPath $tmp){Remove-Item -LiteralPath $tmp}}
}
if($SessionOnly){Set-Content -LiteralPath $marker -Value 'session'}
if(!$SessionOnly){
 Set-Content -LiteralPath $marker -Value 'v2'
 $userPath=[Environment]::GetEnvironmentVariable('Path','User')
 $parts=@($bin)+@($userPath -split ';'|Where-Object {$_ -and $_ -ne $bin})
 [Environment]::SetEnvironmentVariable('Path',($parts -join ';'),'User')
}
$env:Path=(@($bin)+@($env:Path -split ';'|Where-Object {$_ -and $_ -ne $bin})) -join ';'
Write-Output "Installed $exe"
