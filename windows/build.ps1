$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
$env:GOARCH = 'amd64'
$env:GOOS = 'windows'
$env:CGO_ENABLED = '0'
New-Item -Force -ItemType Directory windows\payload | Out-Null
go build -buildvcs=false -trimpath -ldflags '-s -w -X main.version=1.8.1' -o windows\payload\Ammar-net.exe ./cmd/Ammar-net
if ($LASTEXITCODE) { throw 'CLI build failed' }
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui -X main.defaultCmd=tray -X main.version=1.8.1' -o windows\payload\Ammar-net-tray.exe ./cmd/Ammar-net
if ($LASTEXITCODE) { throw 'Tray build failed' }
& ./windows/fetch-wintun.ps1 -OutDir windows\payload
makensis windows\setup.nsi
if ($LASTEXITCODE) { throw 'Installer build failed' }
