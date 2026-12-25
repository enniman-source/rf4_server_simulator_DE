@echo off
chcp 65001 >nul
cd /d "%~dp0"

REM Pfad zur rf4_x64.exe (bei Bedarf einfach hier anpassen):
if not defined RF4_EXE (
    if exist "C:\Games\RF4_EN\Game\rf4_x64.exe" set "RF4_EXE=C:\Games\RF4_EN\Game\rf4_x64.exe"
)
if not defined RF4_EXE (
    if exist "C:\Games\RF4_DE\Game\rf4_x64.exe" set "RF4_EXE=C:\Games\RF4_DE\Game\rf4_x64.exe"
)
if not defined RF4_EXE (
    if exist "C:\Program Files (x86)\Steam\steamapps\common\Russian Fishing 4\Game\rf4_x64.exe" set "RF4_EXE=C:\Program Files (x86)\Steam\steamapps\common\Russian Fishing 4\Game\rf4_x64.exe"
)

net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Fordere Administratorrechte an...
    powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
    exit /b
)

echo [1/4] Schalte Windows hosts auf lokalen Server (127.0.0.1)...
powershell -NoProfile -ExecutionPolicy Bypass -File "tools\hosts.ps1" local

echo [2/4] Installiere Server-Zertifikat aus certs\...
for %%f in ("certs\*.crt") do (
    certutil -addstore -f "Root" "%%f" >nul
)

echo [3/4] Starte lokalen RF4-Server im eigenen Fenster...
start "RF4 Server" cmd /k "powershell -NoProfile -ExecutionPolicy Bypass -File tools\start-server.ps1"

echo Warte 5 Sekunden, bis Gateway und Admin bereit sind...
timeout /t 5 /nobreak >nul

echo [4/4] Starte RF4 Client (4.0.25034) mit -region DE...
if exist "%RF4_EXE%" (
    for %%I in ("%RF4_EXE%") do start "" /d "%%~dpI" "%%~nxI" -region DE
) else (
    echo [HINWEIS] rf4_x64.exe wurde automatisch nicht gefunden!
    echo Bitte oeffne RF4_Lokal_Starten.bat im Editor und setze deinen Pfad zu rf4_x64.exe,
    echo oder starte rf4_x64.exe manuell mit dem Parameter: -region DE
    pause
)
