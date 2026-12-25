# Baut ein blitzsauberes, spielbereites Release-ZIP fuer GitHub Releases
# (OHNE persoenliche Spielstaende, OHNE Zertifikate, OHNE config.yaml, OHNE ref/).
#
# Aufruf:
#   powershell -NoProfile -ExecutionPolicy Bypass -File tools\build-release-de.ps1 -Version v1.0
param(
    [string]$Version = 'v1.0'
)

$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root

$distDir = Join-Path $root 'dist'
$stageName = "RF4_Lokal_DE_$Version"
$stageDir = Join-Path $distDir $stageName
$zipPath = Join-Path $distDir "$stageName.zip"

if (Test-Path $stageDir) { Remove-Item -Recurse -Force $stageDir }
if (Test-Path $zipPath) { Remove-Item -Force $zipPath }
New-Item -ItemType Directory -Force -Path (Join-Path $stageDir 'bin') | Out-Null

Write-Host "== [1/4] Kompiliere Server-Binaries & RF4_Launcher.exe direkt in den Release-Ordner ==" -ForegroundColor Cyan
go build -o (Join-Path $stageDir 'bin\seed.exe') ./cmd/seed
if ($LASTEXITCODE -ne 0) { throw "seed build failed" }
go build -o (Join-Path $stageDir 'bin\gameserver.exe') ./cmd/gameserver
if ($LASTEXITCODE -ne 0) { throw "gameserver build failed" }
go build -o (Join-Path $stageDir 'bin\gateway.exe') ./cmd/gateway
if ($LASTEXITCODE -ne 0) { throw "gateway build failed" }
go build -o (Join-Path $stageDir 'bin\admin.exe') ./cmd/admin
if ($LASTEXITCODE -ne 0) { throw "admin build failed" }
go build -ldflags "-H=windowsgui" -o (Join-Path $stageDir 'RF4_Launcher.exe') ./cmd/launcher
if ($LASTEXITCODE -ne 0) { throw "launcher build failed" }

Write-Host "== [2/4] Kopiere Konfigurations-, Script- & Preset-Dateien ==" -ForegroundColor Cyan
Copy-Item 'config.example.yaml' $stageDir
Copy-Item 'LICENSE' $stageDir
Copy-Item 'README.md' $stageDir
Copy-Item 'README.en.md' $stageDir
foreach ($bat in @('RF4_Lokal_Starten.bat', 'RF4_Lokal_Stoppen.bat', 'RF4_Official_Wiederherstellen.bat')) {
    if (Test-Path $bat) { Copy-Item $bat $stageDir }
}

# tools/ (nur hosts.ps1 & start-server.ps1)
New-Item -ItemType Directory -Force -Path (Join-Path $stageDir 'tools') | Out-Null
Copy-Item 'tools\hosts.ps1','tools\start-server.ps1' (Join-Path $stageDir 'tools')

# Event-Belohnungs-Presets (fuer den Launcher)
$presetDst = Join-Path $stageDir 'internal\admin\web\event-reward-presets'
New-Item -ItemType Directory -Force -Path $presetDst | Out-Null
Copy-Item 'internal\admin\web\event-reward-presets\*.json' $presetDst

# Statische Server-Daten (KEINE persoenliche rf4server.db!)
if (Test-Path 'server_data') {
    Copy-Item -Recurse 'server_data' (Join-Path $stageDir 'server_data')
}

# Leere Arbeitsordner anlegen
New-Item -ItemType Directory -Force -Path (Join-Path $stageDir 'data') | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $stageDir 'logs') | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $stageDir 'certs') | Out-Null

Write-Host "== [3/4] Sicherheits-Check (keine privaten Daten im ZIP) ==" -ForegroundColor Cyan
$forbidden = Get-ChildItem -Path $stageDir -Recurse -File | Where-Object {
    $_.Name -match '\.db$|\.crt$|\.key$|^config\.yaml$|\.log$' -and $_.DirectoryName -notmatch 'server_data'
}
if ($forbidden) {
    throw ("ABBRUCH: Verbotene private Dateien im Stage-Ordner gefunden: " + ($forbidden.FullName -join ', '))
}
Write-Host "   Sicherheits-Check OK (kein Spielstand, keine Zertifikate, kein ref/)." -ForegroundColor Green

Write-Host "== [4/4] Erstelle ZIP-Archiv ==" -ForegroundColor Cyan
Compress-Archive -Path "$stageDir\*" -DestinationPath $zipPath -CompressionLevel Optimal
$sizeMB = [math]::Round((Get-Item $zipPath).Length / 1MB, 2)
Write-Host ""
Write-Host "FERTIG! Release-ZIP erstellt: $zipPath ($sizeMB MB)" -ForegroundColor Green
