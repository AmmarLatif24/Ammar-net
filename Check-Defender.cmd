@echo off
setlocal
echo Ammar-net - local Microsoft Defender history
echo Read only. No security settings will be changed.
echo.
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -Command "$ErrorActionPreference='Stop'; try { $events=@(Get-MpThreatDetection | Where-Object {($_.Resources -join ' ') -match 'Ammar-net|Check-Merge[.]exe|wintun[.]dll'} | Sort-Object InitialDetectionTime -Descending | Select-Object -First 10); if (!$events.Count) {Write-Host 'No matching Defender records found. This does not establish file safety or rule out SmartScreen.'; exit}; $names=@{}; Get-MpThreat -ErrorAction SilentlyContinue | ForEach-Object {$names[[string]$_.ThreatID]=$_.ThreatName}; foreach ($event in $events) { $files=@($event.Resources | ForEach-Object {($_ -split '[\\/]')[-1]} | Where-Object {$_ -match 'Ammar-net|Check-Merge[.]exe|wintun[.]dll'} | Select-Object -Unique); [pscustomobject]@{Detected=$event.InitialDetectionTime;Name=$names[[string]$event.ThreatID];ThreatID=$event.ThreatID;Files=($files -join ', ')} | Format-List } }catch{ Write-Host 'Could not read Defender records. Check Windows Security - Protection history.' }"
echo.
echo If Windows blocked a file, keep protection on. Do not restore or allow it.
pause
