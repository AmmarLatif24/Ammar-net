@echo off
setlocal
if not exist "%~dp0Ammar-net-Setup-x64.exe" (
  echo Extract the Windows package before running this file.
  exit /b 1
)
start "" /wait "%~dp0Ammar-net-Setup-x64.exe" /S
if errorlevel 1 exit /b %errorlevel%
echo Installed Ammar-net with Start at Sign-In. Check the system tray.
