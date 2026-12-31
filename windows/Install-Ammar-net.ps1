$ErrorActionPreference = 'Stop'
$setup = Join-Path $PSScriptRoot 'Ammar-net-Setup-x64.exe'
if (-not (Test-Path -LiteralPath $setup)) { throw 'Extract the Windows package first and keep the setup EXE beside this script.' }
$p = Start-Process -FilePath $setup -Verb RunAs -ArgumentList '/S' -Wait -PassThru
if ($p.ExitCode -ne 0) { throw "Installation stopped with exit code $($p.ExitCode)." }
Write-Host 'Installed Ammar-net with Start at Sign-In. Check the system tray.'
