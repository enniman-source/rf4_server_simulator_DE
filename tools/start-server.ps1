# 一键启动服务端：按依赖顺序直跑 seed → gameserver → gateway → admin。
#
# 本脚本不依赖 RF4HUB launcher，默认在当前控制台窗口内启动并守护各进程
# （日志仍写入 logs/），全部就绪后自动打开默认浏览器访问管理后台。
#
# 此脚本仅供源码开发者使用，玩家请从 RF4 Hub 启动。
#
# 用法：
#   powershell -NoProfile -ExecutionPolicy Bypass -File tools/start-server.ps1
#   可选参数：
#     -ConfigPath       配置文件（默认 config.yaml）
#     -BinDir           二进制目录（默认 bin）
#     -NoSeed           跳过初始化（库里已有数据、只想快点起服务时用）
#     -Build            先跑 build.ps1 再启动
#     -NoBrowser        启动后不自动打开管理后台页面
#     -LAN              自动尝试为本机防火墙添加局域网内网入站放行规则（需管理员权限）
#     -SeparateWindows  为每个服务单独开控制台窗口（默认全部在当前窗口内运行）
#     -NoWindow         兼容旧参数（当前默认已不开新窗口）
#     -OpenAdmin        兼容旧参数（当前默认已自动打开管理后台）
#
# Ctrl+C 或关闭本窗口会按「admin → gateway → gameserver」的逆序优雅关闭全部子进程。
param(
    [string]$ConfigPath = 'config.yaml',
    [string]$BinDir = 'bin',
    [switch]$NoSeed,
    [switch]$Build,
    [switch]$NoWindow,
    [switch]$OpenAdmin,
    [switch]$NoBrowser,
    [switch]$LAN,
    [switch]$SeparateWindows
)

$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root

function Write-Step([string]$text) {
    Write-Host ''
    Write-Host "== $text ==" -ForegroundColor Cyan
}
function Write-OK([string]$text) { Write-Host "   $text" -ForegroundColor Green }
function Write-Warn([string]$text) { Write-Host "   $text" -ForegroundColor Yellow }
function Fail([string]$text) {
    Write-Host ''
    Write-Host "[FEHLER] $text" -ForegroundColor Red
    exit 1
}

# ---- 0. Umgebungsprüfung ----
Write-Step 'Prüfe Umgebung'

$configFull = if ([IO.Path]::IsPathRooted($ConfigPath)) { $ConfigPath } else { Join-Path $root $ConfigPath }
if (-not (Test-Path -LiteralPath $configFull)) {
    $example = Join-Path $root 'config.example.yaml'
    if (Test-Path -LiteralPath $example) {
        Write-Warn "$ConfigPath nicht gefunden, kopiere config.example.yaml"
        Copy-Item -LiteralPath $example -Destination $configFull -Force
        Write-Warn 'config.yaml erstellt; bitte psk / jwt_secret / password vor LAN-Betrieb ändern.'
    } else {
        Fail "Konfigurationsdatei nicht gefunden: $configFull (und keine config.example.yaml vorhanden)."
    }
}
Write-OK "Konfiguration: $configFull"

# 读配置里的监听地址，用来做就绪探测（只做极简解析，避免引入 YAML 依赖）。
function Read-ConfigValues([string]$path) {
    $vals = @{}
    $section = ''
    foreach ($line in (Get-Content -LiteralPath $path -Encoding UTF8)) {
        if ($line -match '^([A-Za-z0-9_]+):') {
            $section = $matches[1]
            continue
        }
        if ($line -match '^\s+([A-Za-z0-9_]+):\s*(.*)$') {
            $key = $matches[1]
            $value = $matches[2].Trim()
            # 去掉行内注释与引号。
            $value = ($value -replace '\s+#.*$', '').Trim()
            if ($value -match "^'(.*)'$" -or $value -match '^"(.*)"$') { $value = $matches[1] }
            $vals["$section.$key"] = $value
        }
    }
    return $vals
}
$cfg = Read-ConfigValues $configFull

# ":9502" / "127.0.0.1:9502" → 9502
function Port-Of([string]$addr, [int]$fallback) {
    if ($addr -match ':(\d+)$') { return [int]$matches[1] }
    return $fallback
}
$gwObsPort = Port-Of $cfg['gateway.obs_addr'] 9501
$gsObsPort = Port-Of $cfg['game.obs_addr'] 9502
$admObsPort = Port-Of $cfg['admin.obs_addr'] 9503
$tunnelAddr = $cfg['game.tunnel.addr']
if (-not $tunnelAddr) { $tunnelAddr = $cfg['gateway.tunnel.addr'] }
$tunnelPort = Port-Of $tunnelAddr 9401
$adminHTTP = $cfg['admin.http_addr']
if (-not $adminHTTP) { $adminHTTP = '127.0.0.1:8080' }
$adminPort = Port-Of $adminHTTP 8080
$loginAddr = $cfg['gateway.login_addr']
if (-not $loginAddr) { $loginAddr = ':443' }
$loginPort = Port-Of $loginAddr 443
$realtimeAddr = $cfg['gateway.realtime_addr']
if (-not $realtimeAddr) { $realtimeAddr = ':9341' }
$realtimePort = Port-Of $realtimeAddr 9341

function Get-LocalLANIPs {
    $candidates = @()
    try {
        $ifaces = [System.Net.NetworkInformation.NetworkInterface]::GetAllNetworkInterfaces()
        foreach ($iface in $ifaces) {
            if ($iface.OperationalStatus -ne [System.Net.NetworkInformation.OperationalStatus]::Up) { continue }
            if ($iface.NetworkInterfaceType -eq [System.Net.NetworkInformation.NetworkInterfaceType]::Loopback -or
                $iface.NetworkInterfaceType -eq [System.Net.NetworkInformation.NetworkInterfaceType]::Tunnel) { continue }
            foreach ($ua in $iface.GetIPProperties().UnicastAddresses) {
                $ip = $ua.Address
                if ($ip.AddressFamily -ne [System.Net.Sockets.AddressFamily]::InterNetwork) { continue }
                $b = $ip.GetAddressBytes()
                $rank = -1
                if ($b[0] -eq 192 -and $b[1] -eq 168) { $rank = 0 }
                elseif ($b[0] -eq 10) { $rank = 1 }
                elseif ($b[0] -eq 172 -and $b[1] -ge 16 -and $b[1] -le 31) { $rank = 2 }
                if ($rank -ge 0) {
                    $candidates += [pscustomobject]@{ Rank = $rank; IP = $ip.ToString() }
                }
            }
        }
    } catch { }
    return @($candidates | Sort-Object Rank, IP -Unique | ForEach-Object { $_.IP })
}

function Ensure-LANFirewallRules([int]$loginPort, [int]$realtimePort) {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = [Security.Principal.WindowsPrincipal]$identity
    if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
        Write-Warn "Keine Administratorrechte – Firewall-Regeln wurden nicht automatisch angelegt. Für LAN-Zugriff einmal als Administrator starten."
        return
    }
    $rules = @(
        @{ Name = 'RF4-Gateway-Login-LAN'; Port = $loginPort; Display = 'RF4 Server HTTPS Login (LAN)' },
        @{ Name = 'RF4-Gateway-Realtime-LAN'; Port = $realtimePort; Display = 'RF4 Server Realtime (LAN)' }
    )
    foreach ($rule in $rules) {
        try {
            $existing = Get-NetFirewallRule -Name $rule.Name -ErrorAction SilentlyContinue
            if ($null -eq $existing) {
                New-NetFirewallRule -Name $rule.Name -DisplayName $rule.Display -Direction Inbound -Action Allow -Protocol TCP -LocalPort $rule.Port -RemoteAddress LocalSubnet -Profile Private,Domain | Out-Null
                Write-OK "LAN-Firewall-Regel hinzugefügt: $($rule.Name) (TCP $($rule.Port), nur LocalSubnet)"
            } else {
                Write-OK "LAN-Firewall-Regel bereits vorhanden: $($rule.Name) (TCP $($rule.Port))"
            }
        } catch {
            Write-Warn "Firewall-Regel $($rule.Name) fehlgeschlagen: $($_.Exception.Message)"
        }
    }
}

Write-OK "Status-Ports: gateway=$gwObsPort gameserver=$gsObsPort admin=$admObsPort"

$busy = @()
foreach ($p in @($gwObsPort, $gsObsPort, $admObsPort, $tunnelPort, $adminPort)) {
    $conn = Get-NetTCPConnection -LocalPort $p -State Listen -ErrorAction SilentlyContinue
    if ($conn) { $busy += "$p (PID $($conn[0].OwningProcess))" }
}
if ($busy.Count -gt 0) {
    Fail ("Folgende Ports sind bereits belegt – bitte zuerst beenden:`n  " + ($busy -join "`n  "))
}
Write-OK 'Ports frei'

# ---- 1. Build ----
$binFull = if ([IO.Path]::IsPathRooted($BinDir)) { $BinDir } else { Join-Path $root $BinDir }
$needBuild = $Build.IsPresent
foreach ($name in @('gateway', 'gameserver', 'admin', 'seed')) {
    if (-not (Test-Path -LiteralPath (Join-Path $binFull "$name.exe"))) { $needBuild = $true }
}
if ($needBuild) {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        Fail 'Server-Binaries fehlen und go wurde nicht gefunden. Bitte Go 1.27.3+ installieren.'
    }
    Write-OK "Go: $((& go version))"
    Write-Step 'Kompiliere Server (bin/)'
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $root 'build.ps1')
    if ($LASTEXITCODE -ne 0) { Fail "build.ps1 fehlgeschlagen (exit $LASTEXITCODE)" }
    Write-OK 'Build abgeschlossen'
} else {
    Write-OK 'Nutze vorhandene bin/ (mit -Build neu kompilieren)'
}

$exes = @{}
foreach ($name in @('gateway', 'gameserver', 'admin', 'seed')) {
    $p = Join-Path $binFull "$name.exe"
    if (-not (Test-Path -LiteralPath $p)) { Fail "$p fehlt – bitte zuerst mit -Build starten oder build.ps1 ausführen." }
    $exes[$name] = $p
}

# ---- 2. Verzeichnisse ----
$logDir = Join-Path $root 'logs'
New-Item -ItemType Directory -Force -Path $logDir | Out-Null
$dataDir = Join-Path $root 'data'
New-Item -ItemType Directory -Force -Path $dataDir | Out-Null
$certDir = Join-Path $root 'certs'
New-Item -ItemType Directory -Force -Path $certDir | Out-Null

# ---- 3. Datenbank initialisieren ----
if (-not $NoSeed) {
    Write-Step 'Initialisiere Datenbank (idempotent)'
    & $exes['seed'] -config $configFull
    if ($LASTEXITCODE -ne 0) { Fail "seed fehlgeschlagen (exit $LASTEXITCODE)" }
    Write-OK 'seed abgeschlossen'
} else {
    Write-OK 'Überspringe seed (-NoSeed)'
}

# ---- 4. 按序拉起进程 ----
$started = [System.Collections.Generic.List[object]]::new()

function Start-Service-Proc([string]$name, [string]$exe, [string]$logName) {
    $outLog = Join-Path $logDir "$logName.log"
    $errLog = Join-Path $logDir "$logName.err.log"
    $args = @('-config', $configFull)
    if ($SeparateWindows -and -not $NoWindow) {
        # 可选：独立控制台窗口，关掉窗口等于杀掉该进程。
        $proc = Start-Process -FilePath $exe -ArgumentList $args -PassThru `
            -RedirectStandardOutput $outLog -RedirectStandardError $errLog
    } else {
        # 默认在当前控制台内运行：不开额外子窗口，日志写入 logs/。
        $proc = Start-Process -FilePath $exe -ArgumentList $args -PassThru -NoNewWindow `
            -RedirectStandardOutput $outLog -RedirectStandardError $errLog
    }
    $started.Add([pscustomobject]@{ Name = $name; Proc = $proc; OutLog = $outLog; ErrLog = $errLog })
    return $proc
}

function Wait-Ready([string]$name, [int]$port, [int]$timeoutSec = 30) {
    $deadline = (Get-Date).AddSeconds($timeoutSec)
    $url = "http://127.0.0.1:$port/readyz"
    while ((Get-Date) -lt $deadline) {
        $entry = $started | Where-Object { $_.Name -eq $name }
        if ($entry -and $entry.Proc.HasExited) {
            $tail = ''
            if (Test-Path $entry.ErrLog) {
                $tail = (Get-Content $entry.ErrLog -Tail 20 -ErrorAction SilentlyContinue) -join "`n"
            }
            if (-not $tail -and (Test-Path $entry.OutLog)) {
                $tail = (Get-Content $entry.OutLog -Tail 20 -ErrorAction SilentlyContinue) -join "`n"
            }
            Fail "$name wurde nach dem Start unerwartet beendet (exit $($entry.Proc.ExitCode)). Log:`n$tail"
        }
        try {
            $r = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 2 -ErrorAction Stop
            if ([int]$r.StatusCode -eq 200) { return $true }
        } catch { }
        Start-Sleep -Milliseconds 300
    }
    return $false
}

try {
    Write-Step 'Starte gameserver'
    $gs = Start-Service-Proc 'gameserver' $exes['gameserver'] 'gameserver'
    if (-not (Wait-Ready 'gameserver' $gsObsPort)) {
        Fail "gameserver war nach 30 Sekunden nicht bereit (Port $gsObsPort/readyz). Log: $logDir\gameserver.log"
    }
    Write-OK "gameserver bereit (PID $($gs.Id))"

    Write-Step 'Starte gateway'
    $gw = Start-Service-Proc 'gateway' $exes['gateway'] 'gateway'
    if (-not (Wait-Ready 'gateway' $gwObsPort)) {
        Fail "gateway war nach 30 Sekunden nicht bereit (Port $gwObsPort/readyz). Log: $logDir\gateway.log"
    }
    Write-OK "gateway bereit (PID $($gw.Id))"

    Write-Step 'Starte admin (Admin-Konsole)'
    $adm = Start-Service-Proc 'admin' $exes['admin'] 'admin'
    if (-not (Wait-Ready 'admin' $admObsPort)) {
        Fail "admin war nach 30 Sekunden nicht bereit (Port $admObsPort/readyz). Log: $logDir\admin.log"
    }
    Write-OK "admin bereit (PID $($adm.Id))"

    if ($LAN) {
        Ensure-LANFirewallRules -loginPort $loginPort -realtimePort $realtimePort
    }
    $lanIPs = @(Get-LocalLANIPs)
    if ($adminHTTP -match '^(?::|0\.0\.0\.0:|\[::\]:)(\d+)$') {
        $adminURL = "http://127.0.0.1:$($matches[1])/"
    } else {
        $adminURL = "http://$adminHTTP/"
    }
    Write-Step 'Alle Dienste bereit'
    Write-Host ''
    Write-Host "  Admin-Konsole  $adminURL" -ForegroundColor White
    Write-Host "  Lokal          127.0.0.1:$loginPort" -ForegroundColor White
    if ($lanIPs.Count -gt 0) {
        $lanExtra = ''
        if ($lanIPs.Count -gt 1) { $lanExtra = " (weitere LAN-IPs: " + (($lanIPs | Select-Object -Skip 1) -join ', ') + ')' }
        Write-Host "  LAN            $($lanIPs[0]):$loginPort$lanExtra" -ForegroundColor Cyan
        Write-Host "  Portal         https://127.0.0.1:$loginPort/portal/  |  https://$($lanIPs[0]):$loginPort/portal/" -ForegroundColor Gray
    } else {
        Write-Host "  LAN            Keine lokale IPv4 erkannt (nur Lokalbetrieb)" -ForegroundColor Yellow
        Write-Host "  Portal         https://127.0.0.1:$loginPort/portal/" -ForegroundColor Gray
    }
    Write-Host "  Realtime-Port  TCP $realtimePort" -ForegroundColor Gray
    if ($loginAddr -match '^127\.0\.0\.1:' -or $realtimeAddr -match '^127\.0\.0\.1:') {
        Write-Warn "config.yaml bindet nur an 127.0.0.1; für LAN-Zugriff login_addr/realtime_addr auf :$loginPort / :$realtimePort lassen."
    }
    Write-Host ''
    Write-Host "  Logs           $logDir" -ForegroundColor Gray
    Write-Host "  Prozesse       gameserver=$($gs.Id)  gateway=$($gw.Id)  admin=$($adm.Id)" -ForegroundColor Gray
    Write-Host ''
    Write-Host '  Strg+C drücken oder Fenster schließen, um alle Dienste sauber zu beenden.' -ForegroundColor Yellow

    if (-not $NoBrowser) {
        Write-OK "Öffne Browser: $adminURL"
        try {
            Start-Process $adminURL
        } catch {
            Write-Warn "Browser konnte nicht geöffnet werden – bitte manuell öffnen: $adminURL ($($_.Exception.Message))"
        }
    }

    while ($true) {
        foreach ($e in @($started)) {
            if ($e.Proc.HasExited) {
                Write-Host ''
                Write-Warn "$($e.Name) wurde beendet (exit $($e.Proc.ExitCode)), stoppe restliche Dienste"
                throw "__STOP_ALL__"
            }
        }
        Start-Sleep -Milliseconds 800
    }
} catch {
    if ($_.Exception.Message -ne '__STOP_ALL__') { throw }
} finally {
    if ($started.Count -gt 0) {
        Write-Step 'Stoppe Dienste'
        $reverse = @($started)
        [array]::Reverse($reverse)
        foreach ($e in $reverse) {
            if (-not $e.Proc.HasExited) {
                Write-Host "   Stoppe $($e.Name) (PID $($e.Proc.Id))..."
                try { Stop-Process -Id $e.Proc.Id -Force -ErrorAction Stop } catch { }
                try { $e.Proc.WaitForExit(5000) | Out-Null } catch { }
            }
        }
        Write-OK 'Alle Dienste gestoppt'
    }
}
