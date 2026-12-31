@echo off
setlocal
set "APP=%ProgramFiles%\Ammar-net\Ammar-net.exe"
if defined ProgramW6432 set "APP=%ProgramW6432%\Ammar-net\Ammar-net.exe"
if not exist "%APP%" (
 echo Install Ammar-net first.
 pause
 exit /b 1
)
:again
cls
"%APP%" version
echo.
echo === Tray process in this session and Windows task ===
powershell.exe -NoProfile -Command "$proc=Get-Process -Name Ammar-net-tray -ErrorAction SilentlyContinue | Where-Object SessionId -eq (Get-Process -Id $PID).SessionId; if ($proc) {Write-Host 'Tray is RUNNING'} else {Write-Host 'Tray is NOT running'}; try {$t=Get-ScheduledTask -TaskName 'Ammar-net' -TaskPath '\' -ErrorAction Stop; $i=$t | Get-ScheduledTaskInfo -ErrorAction Stop; Write-Host 'Task state' $t.State; Write-Host 'Last launch' $i.LastRunTime; Write-Host 'Last result' ('0x{0:X}' -f $i.LastTaskResult); Write-Host '0x41301 means the task is running.'} catch {Write-Host 'Cannot read task. Run this check as administrator or rerun setup with Start at Sign-In selected.'}"
echo.
echo === Merging ===
"%APP%" status
echo.
echo === Detected adapters ===
"%APP%" list
echo.
choice /C RQ /N /M "R to refresh, Q to close "
if errorlevel 2 exit /b
goto again
