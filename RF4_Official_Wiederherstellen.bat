@echo off
chcp 65001 >nul
cd /d "%~dp0"

net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Fordere Administratorrechte an...
    powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
    exit /b
)

echo [1/3] Beende lokale RF4-Serverprozesse (admin, gateway, gameserver)...
taskkill /F /IM admin.exe /T >nul 2>&1
taskkill /F /IM gateway.exe /T >nul 2>&1
taskkill /F /IM gameserver.exe /T >nul 2>&1
timeout /t 1 /nobreak >nul

echo [2/3] Schalte Windows hosts zurueck auf offizielle RF4-Server...
powershell -NoProfile -ExecutionPolicy Bypass -File "tools\hosts.ps1" official
ipconfig /flushdns >nul

echo [3/3] Pruefe laufende Serverprozesse...
powershell -NoProfile -Command "$p = Get-Process admin,gateway,gameserver -ErrorAction SilentlyContinue; if ($p) { Write-Host '[WARNUNG] Noch laufende Prozesse:' ($p.Name -join ', ') -ForegroundColor Red } else { Write-Host '[OK] Alle lokalen RF4-Serverprozesse sind beendet.' -ForegroundColor Green }"

echo.
echo Fertig! Du kannst jetzt ganz normal ueber den offiziellen RF4-Launcher online spielen.
pause
