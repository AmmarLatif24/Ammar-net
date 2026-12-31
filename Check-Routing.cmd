@echo off
:refresh
cls
"%ProgramFiles%\Ammar-net\Ammar-net.exe" status
echo.
choice /C RQ /N /M "R to refresh, Q to close "
if errorlevel 2 exit /b
goto refresh
