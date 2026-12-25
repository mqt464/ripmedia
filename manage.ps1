$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
function Get-ReleaseHash([string]$Path) {
 $sha=[Security.Cryptography.SHA256]::Create()
 $stream=[IO.File]::OpenRead($Path)
 try { return [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-','') }
 finally { $stream.Dispose(); $sha.Dispose() }
}
$bin=$env:RM_BIN
$root=Join-Path $env:LOCALAPPDATA 'ripmedia-v2'
$action=$env:RM_ACTION
if ($action -eq 'uninstall') {
 if ($bin -ne (Join-Path $root 'bin') -or !(Test-Path -LiteralPath "$bin\.installed")) { throw 'Only an installed copy can uninstall itself.' }
 if((Get-Content -LiteralPath "$bin\.installed") -eq 'v2'){
 $path=[Environment]::GetEnvironmentVariable('Path','User')
 [Environment]::SetEnvironmentVariable('Path',(($path -split ';' | Where-Object {$_ -ne $bin}) -join ';'),'User')
 }
 foreach($file in 'ffmpeg.exe','ffprobe.exe','yt-dlp.exe','gallery-dl.exe','.installed'){
  $target=Join-Path $bin $file
  if(Test-Path -LiteralPath $target){Remove-Item -LiteralPath $target -Force}
 }

 Start-Process -WindowStyle Hidden -FilePath "$PSHOME\powershell.exe" -ArgumentList '-NoProfile -Command "Wait-Process -Id $env:RM_PARENT -ErrorAction SilentlyContinue; Remove-Item -LiteralPath (Join-Path $env:RM_BIN ''ripmedia.exe'') -Force"'
 Write-Output 'Removed ripmedia from PATH. Settings and downloads were kept.'
 return
}
New-Item -ItemType Directory -Force -Path $env:RM_STATE | Out-Null
$cache=Join-Path $env:RM_STATE 'updates.txt'
for($attempt=0;$attempt -lt 30;$attempt++){
 try{$lock=[IO.File]::Open((Join-Path $env:RM_STATE 'update.lock'),'OpenOrCreate','Write','None');break}
 catch{if($action -eq 'check'){return};if($attempt -eq 29){throw 'Another update is in progress'};Start-Sleep -Milliseconds 500}
}
$stage=Join-Path $bin ([guid]::NewGuid().ToString('N'))
try {
$components=@(
 @('ripmedia','mqt464/ripmedia','ripmedia.exe'),
 @('yt-dlp','yt-dlp/yt-dlp','yt-dlp.exe'),
 @('ffmpeg','GyanD/codexffmpeg','ffmpeg-*-essentials_build.zip'),
 @('gallery-dl','gdl-org/builds','gallery-dl_windows.exe')
)
$pending=@()
$errors=@()
foreach($entry in $components){
 $name,$repo,$pattern=$entry
 $target=Join-Path $bin "$name.exe"
 try {
 $release=Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest" -TimeoutSec 20
 $asset=$release.assets | Where-Object name -like $pattern | Select-Object -First 1
 if(!$asset){if($name -eq 'ripmedia'){continue};throw "No Windows release for $name"}
 if($asset.digest -notmatch '^sha256:[a-f0-9]{64}$'){throw "Missing SHA256 for $name"}
 $hash=$asset.digest.Substring(7)
 if($name -eq 'ripmedia'){
 if([version]$release.tag_name.TrimStart('v') -le [version]$env:RM_VERSION){continue}
 }elseif(Test-Path -LiteralPath $target){
 if($name -eq 'ffmpeg'){
 if((Test-Path -LiteralPath "$bin\ffprobe.exe") -and ((& $target -version | Select-Object -First 1) -like "ffmpeg version $($release.tag_name)*")){continue}
 }elseif((Get-ReleaseHash $target) -eq $hash){continue}
 }
 if($action -eq 'check'){if(Test-Path -LiteralPath $target){$pending+=$name};continue}
 Write-Output "  Installing $name $($release.tag_name)"
 New-Item -ItemType Directory -Force -Path $stage | Out-Null
 $file=Join-Path $stage "$name.exe"
 if($name -eq 'ffmpeg'){$file=Join-Path $stage 'ffmpeg.zip'}
 Invoke-WebRequest -UseBasicParsing $asset.browser_download_url -OutFile $file -TimeoutSec 300
 if((Get-ReleaseHash $file) -ne $hash){throw "Checksum mismatch for $name"}
 $names=@($name)
 if($name -eq 'ffmpeg'){
 Add-Type -AssemblyName System.IO.Compression.FileSystem
 $zip=[IO.Compression.ZipFile]::OpenRead($file)
 try{
 $names=@('ffmpeg','ffprobe')
 foreach($n in $names){
 $member=$zip.Entries|Where-Object FullName -like "*/bin/$n.exe"|Select-Object -First 1
 [IO.Compression.ZipFileExtensions]::ExtractToFile($member,"$stage\$n.exe")
 }
 }finally{$zip.Dispose()}
 }
 $replaced=@()
 try{
 foreach($n in $names){
 $next="$stage\$n.exe"
 $flag=if($n -like 'ff*'){'-version'}else{'--version'}
 & $next $flag | Out-Null
 if($LASTEXITCODE){throw "$n failed its version check"}
 if(Test-Path -LiteralPath "$bin\$n.exe"){Move-Item -LiteralPath "$bin\$n.exe" -Destination "$stage\$n.old"}
 $replaced+=$n
 Move-Item -LiteralPath $next -Destination "$bin\$n.exe"
 }
 foreach($n in $replaced){
 if(Test-Path -LiteralPath "$stage\$n.old"){Remove-Item -LiteralPath "$stage\$n.old" -ErrorAction SilentlyContinue}
 }
 }catch{
 foreach($n in $replaced){
 if(Test-Path -LiteralPath "$bin\$n.exe"){Remove-Item -LiteralPath "$bin\$n.exe"}
 if(Test-Path -LiteralPath "$stage\$n.old"){Move-Item -LiteralPath "$stage\$n.old" -Destination "$bin\$n.exe"}
 }
 throw
 }
 }catch{
 if($name -eq 'ripmedia' -and $_.Exception.Response.StatusCode -eq 404){if($action -eq 'update'){Write-Warning 'No accessible ripmedia release.'};continue}
 $errors+="$name $($_.Exception.Message)"
 }
}
if(!$errors.Count){
 [IO.File]::WriteAllText($cache,($pending -join ', '))
 if($action -eq 'update'){Write-Output '  Update check complete'}
}else{throw ($errors -join '; ')}
}finally{
 $lock.Dispose()
 if((Split-Path $stage -Parent) -eq $bin -and (Test-Path -LiteralPath $stage)){
 Get-ChildItem -LiteralPath $stage -File | Where-Object Extension -ne '.old' | Remove-Item -Force
 if(!(Get-ChildItem -LiteralPath $stage)){Remove-Item -LiteralPath $stage}
 }
}
