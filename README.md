# ripmedia v2

Windows x64 media downloader. By default ripmedia keeps the best available source streams and merges them without re-encoding. Use only URLs you have permission to download.

## Install on Windows

Run this in PowerShell to install ripmedia and its tools for your Windows account.

```powershell
irm https://raw.githubusercontent.com/mqt464/ripmedia/main/scripts/install.ps1 | iex
```

If you already have v1.0.4, run `ripmedia update` and then `ripmedia version`.

## Run from this checkout

Run these commands in PowerShell with Go 1.23 or newer. The build script also accepts a local Go installation under artifacts/go.

```powershell
.\build.ps1
.\artifacts\ripmedia.exe update
.\artifacts\ripmedia.exe doctor
.\artifacts\ripmedia.exe demo
```

Install the local build for the current Windows user with one command after building.

```powershell
.\scripts\install.ps1 -LocalBuild .\artifacts\ripmedia.exe
```

Running the installer without arguments downloads the latest release and checks its SHA256 against the GitHub release asset digest. It installs under %LOCALAPPDATA%\ripmedia-v2\bin and prepends that directory to the user PATH. An older installation stays in place. Use Get-Command ripmedia -All to check which copy PowerShell selects. Use ripmedia uninstall to remove the installed tools and PATH entry. It keeps settings, resumable files and downloaded media.

## Upgrading from v1.0.4

Run `ripmedia update`, then `ripmedia version`. The v1 updater needs a public latest release containing ripmedia-win-x64.zip and SHA256SUMS. A private repository or a prerelease alone cannot serve the installed v1 updater.

For a private checkout with the original ripmedia.cmd launcher, build v2, run its update command to restore the tools, then run `./scripts/package.ps1` and `./scripts/stage-v1.ps1` once. This stages the local bundle alongside v1. The next `ripmedia update` runs a health check and switches the launcher. The original ripmedia.cmd still runs v1 directly.

V2 respects the v1 download directory and NoColor preference if no v2 configuration exists. It keeps the original settings untouched. Choose a browser again with `ripmedia cookies` if needed. V2 defaults to source format.

## Download

```powershell
ripmedia "<url>"
ripmedia "<url>" --audio
ripmedia "<url>" --mp3
ripmedia "<url>" --mp4 --quality 1080 --chapters
ripmedia "<url>" --thumbnail
ripmedia "<url>" --formats
ripmedia "<url>" --info
ripmedia "<url>" --no-playlist -o "D:\Media"
ripmedia "<url>" --images
```

Quote URLs that contain PowerShell operators. Pass multiple URLs to process them in sequence. Use --help for available conversions. Converting to a lossless format cannot restore missing detail.

Individual downloads, including social posts with multiple attachments, save directly into Downloads (or the folder selected with -o). YouTube playlists and SoundCloud collections save into a subfolder named after the playlist or collection.

* YouTube supports a maximum video height, optional chapters, thumbnails, format inspection and playlists. If available, ripmedia enables Node for yt-dlp. Some formats require a supported JavaScript runtime or an authorised session.
* SoundCloud uses numbered collection folders and requests artist, track, album and cover metadata where the source and output container support them.
* TikTok prefers playback streams when available. An embedded watermark may remain. Use a /photo/ URL or --images for slideshows.
* Instagram and X use gallery-dl for posts with multiple attachments. X animated GIF attachments are converted from the supplied MP4 to looping GIFs by default; regular videos keep their source format. Use --images for images, including X animations. Audio and format overrides use yt-dlp and apply to supported video posts; use --mp4 to keep an X animation as video.
* Other sites use yt-dlp. Site changes, private content and regional limits can affect availability.

The terminal shows a playlist preview when flat metadata is available. Very long lists scroll. Progress goes to stderr and redirected stdout receives file paths. Set NO_COLOR to disable colour.

## Reliability and privacy

Use Ctrl+C to stop. Repeat the same command to resume yt-dlp partial files when the server supports byte ranges. Some streaming sources must restart. ripmedia asks yt-dlp to retry temporary failures and reject missing fragments. FFprobe checks for a readable media stream before ripmedia reports a saved download. This is a structural check, not an end-to-end decode.

Settings and download state live under %APPDATA%\ripmedia-v2. The downloads folder contains resumable working files and receipts for single downloads. Receipts store the final path, size and modification time. Delete the corresponding receipt to recheck a changed source. Existing files are protected from overwrite. Playlists are rechecked for new items.

```powershell
ripmedia config
ripmedia cookies list
ripmedia cookies
ripmedia cookies status
ripmedia "<url>" --no-cookies
ripmedia cookies clear
```

Run ripmedia config to open %APPDATA%\ripmedia-v2\config.json in your default JSON editor. The first run creates the file or migrates your previous settings.json. Save your edits before running the next command.

Run ripmedia demo cookies to try the picker with sample profiles. Use Up and Down to move, Enter to review a profile, then Right and Enter to allow access. Esc goes back or cancels. Choose Disconnect to forget the profile. Narrow terminals and redirected input use the numbered prompt.

Cookie access is off by default. Selecting a profile and typing yes authorises the download tools to use that profile on subsequent requests. ripmedia saves the profile reference only. Windows or the browser may prevent access. Use the custom option for unrecognised profile directories.

## Updates and development

After a daily background check, commands display cached notices. Change checks and notifications separately with ripmedia config. The offline demo skips checks. Run ripmedia update to fetch available Windows releases of ripmedia, yt-dlp, FFmpeg with FFprobe, and gallery-dl. The updater manages executables beside ripmedia. Keep unrelated tools outside that directory. System PATH copies are left alone. Each component is checked against its release digest before installation. FFmpeg and FFprobe are replaced as a pair. Updates require network access to GitHub.

Run go test ./... and go vet ./... with the tools available. scripts/test-update.ps1 exercises a failed upgrade using a local release fixture. The Windows workflow tests builds on pushes and pull requests. Pushing a v2.x.y tag publishes the executable after tests pass.

GPL-3.0-only. See LICENSE and THIRD_PARTY_NOTICES.md.
