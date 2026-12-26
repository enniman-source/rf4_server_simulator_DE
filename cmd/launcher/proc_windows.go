package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
	_ "modernc.org/sqlite"
)

const createNoWindowFlag = 0x08000000

type LauncherPrefs struct {
	RF4ExePath string `json:"rf4_exe_path"`
}

type ServiceStatus struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Running bool   `json:"running"`
	Ready   bool   `json:"ready"`
	Port    int    `json:"port"`
}

type BackupEntry struct {
	Name      string  `json:"name"`
	SizeMB    float64 `json:"size_mb"`
	CreatedAt string  `json:"created_at"`
}

type SystemStatus struct {
	Overall       string          `json:"overall"` // online, partial, offline, starting, stopping
	Busy          bool            `json:"busy"`
	ActionMessage string          `json:"action_message"`
	LastError     string          `json:"last_error"`
	Services      []ServiceStatus `json:"services"`
	HostsMode     string          `json:"hosts_mode"` // local, official, unknown
	HostsDetail   string          `json:"hosts_detail"`
	AdminURL      string          `json:"admin_url"`
	RF4ExePath    string          `json:"rf4_exe_path"`
	RF4ExeExists  bool            `json:"rf4_exe_exists"`
	BinsReady     bool            `json:"bins_ready"`
	MissingBins   []string        `json:"missing_bins"`
	DBExists      bool            `json:"db_exists"`
	DBSizeMB      float64         `json:"db_size_mb"`
	DBVersion     int             `json:"db_version"`
	Backups       []BackupEntry   `json:"backups"`
	RepoRoot      string          `json:"repo_root"`
	ServerTime    string          `json:"server_time"`
}

type serverPorts struct {
	GatewayObs int
	GameObs    int
	AdminObs   int
	AdminURL   string
}

type Manager struct {
	root       string
	configPath string
	dbPath     string
	prefsPath  string
	ports      serverPorts
	httpClient *http.Client

	mu             sync.Mutex
	busy           bool
	busyKind       string // starting, stopping, hosts
	actionMessage  string
	lastError      string
	adminUnlocked  bool
	eventsUnlocked bool
}

func NewManager() (*Manager, error) {
	root, err := detectRepoRoot()
	if err != nil {
		return nil, err
	}
	cfgPath := filepath.Join(root, "config.yaml")
	ports := loadServerPorts(cfgPath)
	m := &Manager{
		root:       root,
		configPath: cfgPath,
		dbPath:     filepath.Join(root, "data", "rf4server.db"),
		prefsPath:  filepath.Join(root, "data", "launcher_prefs.json"),
		ports:      ports,
		httpClient: &http.Client{Timeout: 500 * time.Millisecond},
	}
	return m, nil
}

func detectRepoRoot() (string, error) {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir)))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd, filepath.Dir(cwd), filepath.Dir(filepath.Dir(cwd)))
	}
	seen := map[string]bool{}
	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil || seen[abs] {
			continue
		}
		seen[abs] = true
		if fileExists(filepath.Join(abs, "config.yaml")) ||
			fileExists(filepath.Join(abs, "config.example.yaml")) ||
			fileExists(filepath.Join(abs, "bin", "gameserver.exe")) {
			return abs, nil
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return cwd, nil
}

func fileExists(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func loadServerPorts(cfgPath string) serverPorts {
	p := serverPorts{
		GatewayObs: 9501,
		GameObs:    9502,
		AdminObs:   9503,
		AdminURL:   "http://127.0.0.1:8080/",
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return p
	}
	var doc struct {
		Gateway struct {
			ObsAddr string `yaml:"obs_addr"`
		} `yaml:"gateway"`
		Game struct {
			ObsAddr string `yaml:"obs_addr"`
		} `yaml:"game"`
		Admin struct {
			HTTPAddr string `yaml:"http_addr"`
			ObsAddr  string `yaml:"obs_addr"`
		} `yaml:"admin"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return p
	}
	if port := parsePort(doc.Gateway.ObsAddr); port > 0 {
		p.GatewayObs = port
	}
	if port := parsePort(doc.Game.ObsAddr); port > 0 {
		p.GameObs = port
	}
	if port := parsePort(doc.Admin.ObsAddr); port > 0 {
		p.AdminObs = port
	}
	if addr := strings.TrimSpace(doc.Admin.HTTPAddr); addr != "" {
		if strings.HasPrefix(addr, ":") {
			p.AdminURL = "http://127.0.0.1" + addr + "/"
		} else if strings.HasPrefix(addr, "0.0.0.0:") {
			p.AdminURL = "http://127.0.0.1:" + strings.TrimPrefix(addr, "0.0.0.0:") + "/"
		} else if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
			p.AdminURL = strings.TrimRight(addr, "/") + "/"
		} else {
			p.AdminURL = "http://" + addr + "/"
		}
	}
	return p
}

var portRe = regexp.MustCompile(`:(\d+)$`)

func parsePort(addr string) int {
	m := portRe.FindStringSubmatch(strings.TrimSpace(addr))
	if len(m) != 2 {
		return 0
	}
	var v int
	fmt.Sscanf(m[1], "%d", &v)
	return v
}

func (m *Manager) LoadPrefs() LauncherPrefs {
	var prefs LauncherPrefs
	if raw, err := os.ReadFile(m.prefsPath); err == nil {
		_ = json.Unmarshal(raw, &prefs)
	}
	if prefs.RF4ExePath == "" {
		prefs.RF4ExePath = autoDetectRF4Exe()
	}
	return prefs
}

func (m *Manager) SavePrefs(prefs LauncherPrefs) error {
	prefs.RF4ExePath = strings.TrimSpace(prefs.RF4ExePath)
	if err := os.MkdirAll(filepath.Dir(m.prefsPath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.prefsPath, raw, 0o644)
}

func autoDetectRF4Exe() string {
	if env := strings.TrimSpace(os.Getenv("RF4_EXE")); env != "" && fileExists(env) {
		return env
	}
	candidates := []string{
		`C:\Games\RF4_EN\Game\rf4_x64.exe`,
		`C:\Games\RF4_DE\Game\rf4_x64.exe`,
		`C:\Games\RF4\Game\rf4_x64.exe`,
		`D:\Games\RF4_EN\Game\rf4_x64.exe`,
		`D:\Games\RF4_DE\Game\rf4_x64.exe`,
		`C:\Program Files (x86)\Steam\steamapps\common\Russian Fishing 4\Game\rf4_x64.exe`,
		`D:\SteamLibrary\steamapps\common\Russian Fishing 4\Game\rf4_x64.exe`,
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}
	return `C:\Games\RF4_EN\Game\rf4_x64.exe`
}

func (m *Manager) checkReady(port int) bool {
	url := fmt.Sprintf("http://127.0.0.1:%d/readyz", port)
	resp, err := m.httpClient.Get(url)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func runningProcesses() map[string]bool {
	out := map[string]bool{}
	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
	b, err := cmd.Output()
	if err != nil {
		return out
	}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, `"`) {
			continue
		}
		end := strings.Index(line[1:], `"`)
		if end <= 0 {
			continue
		}
		name := strings.ToLower(line[1 : 1+end])
		out[name] = true
	}
	return out
}

func detectHostsMode() (mode, detail string) {
	sysRoot := os.Getenv("SystemRoot")
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	hostsPath := filepath.Join(sysRoot, "System32", "drivers", "etc", "hosts")
	raw, err := os.ReadFile(hostsPath)
	if err != nil {
		return "unknown", "hosts-Datei konnte nicht gelesen werden"
	}
	re := regexp.MustCompile(`(?i)^\s*127\.0\.0\.1\s+api\.rf4game\.(ru|com)\b`)
	activeLines := []string{}
	for _, ln := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if re.MatchString(t) {
			activeLines = append(activeLines, t)
		}
	}
	if len(activeLines) > 0 {
		return "local", "api.rf4game.ru -> 127.0.0.1 (Lokal-Server aktiv)"
	}
	return "official", "Offizielle RF4-Server (hosts sauber)"
}

func (m *Manager) Status() SystemStatus {
	procs := runningProcesses()
	gsReady := m.checkReady(m.ports.GameObs)
	gwReady := m.checkReady(m.ports.GatewayObs)
	admReady := m.checkReady(m.ports.AdminObs)

	services := []ServiceStatus{
		{Name: "gameserver", Label: "Gameserver", Running: procs["gameserver.exe"] || gsReady, Ready: gsReady, Port: m.ports.GameObs},
		{Name: "gateway", Label: "Gateway (Login & Spiel)", Running: procs["gateway.exe"] || gwReady, Ready: gwReady, Port: m.ports.GatewayObs},
		{Name: "admin", Label: "Admin-Konsole", Running: procs["admin.exe"] || admReady, Ready: admReady, Port: m.ports.AdminObs},
	}

	readyCount := 0
	runningCount := 0
	for _, s := range services {
		if s.Ready {
			readyCount++
		}
		if s.Running {
			runningCount++
		}
	}

	m.mu.Lock()
	busy := m.busy
	busyKind := m.busyKind
	actionMsg := m.actionMessage
	lastErr := m.lastError
	m.mu.Unlock()

	overall := "offline"
	switch {
	case busy && busyKind == "starting":
		overall = "starting"
	case busy && busyKind == "stopping":
		overall = "stopping"
	case readyCount == len(services):
		overall = "online"
	case runningCount > 0 || readyCount > 0:
		overall = "partial"
	}

	hostsMode, hostsDetail := detectHostsMode()
	prefs := m.LoadPrefs()

	missingBins := []string{}
	for _, b := range []string{"seed.exe", "gameserver.exe", "gateway.exe", "admin.exe"} {
		if !fileExists(filepath.Join(m.root, "bin", b)) {
			missingBins = append(missingBins, b)
		}
	}

	dbExists := false
	var dbSizeMB float64
	if st, err := os.Stat(m.dbPath); err == nil && !st.IsDir() {
		dbExists = true
		dbSizeMB = float64(st.Size()) / (1024.0 * 1024.0)
	}

	return SystemStatus{
		Overall:       overall,
		Busy:          busy,
		ActionMessage: actionMsg,
		LastError:     lastErr,
		Services:      services,
		HostsMode:     hostsMode,
		HostsDetail:   hostsDetail,
		AdminURL:      m.ports.AdminURL,
		RF4ExePath:    prefs.RF4ExePath,
		RF4ExeExists:  fileExists(prefs.RF4ExePath),
		BinsReady:     len(missingBins) == 0,
		MissingBins:   missingBins,
		DBExists:      dbExists,
		DBSizeMB:      round2(dbSizeMB),
		DBVersion:     m.readDBVersion(),
		Backups:       m.ListBackups(),
		RepoRoot:      m.root,
		ServerTime:    time.Now().Format("15:04:05"),
	}
}

func (m *Manager) readDBVersion() int {
	if !fileExists(m.dbPath) {
		return 0
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return 0
	}
	defer db.Close()
	var v int
	_ = db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&v)
	return v
}

func (m *Manager) setProgress(msg string) {
	m.mu.Lock()
	m.actionMessage = msg
	m.mu.Unlock()
}

func (m *Manager) failBusy(err error) {
	m.mu.Lock()
	m.busy = false
	m.busyKind = ""
	if err != nil {
		m.lastError = err.Error()
		m.actionMessage = ""
	}
	m.mu.Unlock()
}

func (m *Manager) doneBusy(msg string) {
	m.mu.Lock()
	m.busy = false
	m.busyKind = ""
	m.lastError = ""
	m.actionMessage = msg
	m.mu.Unlock()
}

// StartServer starts seed -> gameserver -> gateway -> admin asynchronously.
func (m *Manager) StartServer() error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return errors.New("Eine andere Aktion läuft bereits")
	}
	m.busy = true
	m.busyKind = "starting"
	m.lastError = ""
	m.actionMessage = "Prüfe Konfiguration & Binaries..."
	m.mu.Unlock()

	go func() {
		if err := m.runStartSequence(); err != nil {
			m.failBusy(err)
			return
		}
		m.doneBusy("Alle Server-Dienste laufen stabil!")
	}()
	return nil
}

func (m *Manager) runStartSequence() error {
	if !fileExists(m.configPath) {
		example := filepath.Join(m.root, "config.example.yaml")
		if fileExists(example) {
			if err := copyFile(example, m.configPath); err != nil {
				return fmt.Errorf("config.yaml konnte nicht erstellt werden: %w", err)
			}
		} else {
			return errors.New("config.yaml fehlt im Projektordner")
		}
	}
	for _, d := range []string{"logs", "data", "certs"} {
		_ = os.MkdirAll(filepath.Join(m.root, d), 0o755)
	}
	for _, name := range []string{"seed.exe", "gameserver.exe", "gateway.exe", "admin.exe"} {
		if !fileExists(filepath.Join(m.root, "bin", name)) {
			return fmt.Errorf("bin/%s fehlt — bitte zuerst build.ps1 ausführen", name)
		}
	}

	// If all 3 services are already ready, nothing to do.
	if m.checkReady(m.ports.GameObs) && m.checkReady(m.ports.GatewayObs) && m.checkReady(m.ports.AdminObs) {
		return nil
	}

	// Only run seed if gameserver is not yet running (avoids write contention).
	if !m.checkReady(m.ports.GameObs) {
		m.setProgress("Initialisiere Datenbank (seed.exe)...")
		seedCmd := exec.Command(filepath.Join(m.root, "bin", "seed.exe"), "-config", m.configPath)
		seedCmd.Dir = m.root
		seedCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
		if out, err := seedCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("seed.exe fehlgeschlagen: %v (%s)", err, strings.TrimSpace(string(out)))
		}
	}

	steps := []struct {
		name  string
		label string
		port  int
	}{
		{"gameserver", "Gameserver", m.ports.GameObs},
		{"gateway", "Gateway", m.ports.GatewayObs},
		{"admin", "Admin-Konsole", m.ports.AdminObs},
	}

	for _, st := range steps {
		if m.checkReady(st.port) {
			continue
		}
		m.setProgress(fmt.Sprintf("Starte %s...", st.label))
		if err := m.startDetachedService(st.name); err != nil {
			return err
		}
		if !m.waitReady(st.port, 30*time.Second) {
			return fmt.Errorf("%s wurde innerhalb von 30s nicht bereit (Port %d) — bitte Logs prüfen", st.label, st.port)
		}
	}
	return nil
}

func (m *Manager) startDetachedService(name string) error {
	logDir := filepath.Join(m.root, "logs")
	outFile, err := os.OpenFile(filepath.Join(logDir, name+".log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("Logdatei %s.log konnte nicht geöffnet werden: %w", name, err)
	}
	errFile, err := os.OpenFile(filepath.Join(logDir, name+".err.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		_ = outFile.Close()
		return fmt.Errorf("Logdatei %s.err.log konnte nicht geöffnet werden: %w", name, err)
	}

	cmd := exec.Command(filepath.Join(m.root, "bin", name+".exe"), "-config", m.configPath)
	cmd.Dir = m.root
	cmd.Stdout = outFile
	cmd.Stderr = errFile
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowFlag | syscall.CREATE_NEW_PROCESS_GROUP,
	}
	if err := cmd.Start(); err != nil {
		_ = outFile.Close()
		_ = errFile.Close()
		return fmt.Errorf("%s.exe Start fehlgeschlagen: %w", name, err)
	}
	// Close parent handles after child inherited them; monitor exit in background.
	_ = outFile.Close()
	_ = errFile.Close()
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func (m *Manager) waitReady(port int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if m.checkReady(port) {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

// StopServer reliably terminates admin, gateway, and gameserver in reverse order.
func (m *Manager) StopServer() error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return errors.New("Eine andere Aktion läuft bereits")
	}
	m.busy = true
	m.busyKind = "stopping"
	m.lastError = ""
	m.actionMessage = "Stoppe lokale RF4-Serverprozesse..."
	m.mu.Unlock()

	go func() {
		for _, exe := range []string{"admin.exe", "gateway.exe", "gameserver.exe"} {
			killImage(exe)
		}
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			procs := runningProcesses()
			if !procs["admin.exe"] && !procs["gateway.exe"] && !procs["gameserver.exe"] {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		m.doneBusy("Alle lokalen Serverprozesse wurden sauber gestoppt.")
	}()
	return nil
}

func killImage(imageName string) {
	cmd := exec.Command("taskkill", "/F", "/IM", imageName, "/T")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
	_ = cmd.Run()
}

// SwitchHosts switches between "local" (127.0.0.1 + certs) and "official" (clean hosts + flushdns).
func (m *Manager) SwitchHosts(mode string, stopServerToo bool) error {
	if mode != "local" && mode != "official" {
		return errors.New("Ungültiger Modus (erwartet: local oder official)")
	}
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return errors.New("Eine andere Aktion läuft bereits")
	}
	m.busy = true
	m.busyKind = "hosts"
	m.lastError = ""
	if mode == "local" {
		m.actionMessage = "Schalte Windows hosts auf Lokal-Modus & installiere Zertifikat..."
	} else {
		m.actionMessage = "Stelle offizielle RF4-Server wieder her..."
	}
	m.mu.Unlock()

	go func() {
		if mode == "official" && stopServerToo {
			for _, exe := range []string{"admin.exe", "gateway.exe", "gameserver.exe"} {
				killImage(exe)
			}
		}
		hostsScript := filepath.Join(m.root, "tools", "hosts.ps1")
		if !fileExists(hostsScript) {
			m.failBusy(errors.New("tools/hosts.ps1 nicht gefunden"))
			return
		}
		var psInner string
		if mode == "local" {
			certDir := filepath.Join(m.root, "certs")
			psInner = fmt.Sprintf(
				`& '%s' local; Get-ChildItem -Path '%s' -Filter '*.crt' -ErrorAction SilentlyContinue | ForEach-Object { certutil -addstore -f Root $_.FullName | Out-Null }; ipconfig /flushdns | Out-Null`,
				escapePS(hostsScript), escapePS(certDir),
			)
		} else {
			psInner = fmt.Sprintf(
				`& '%s' official; ipconfig /flushdns | Out-Null`,
				escapePS(hostsScript),
			)
		}

		// Try running directly first if already elevated; otherwise prompt UAC via Start-Process -Verb RunAs.
		if isProcessElevated() {
			cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", psInner)
			cmd.Dir = m.root
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
			if out, err := cmd.CombinedOutput(); err != nil {
				m.failBusy(fmt.Errorf("hosts-Umschaltung fehlgeschlagen: %v (%s)", err, strings.TrimSpace(string(out))))
				return
			}
		} else {
			wrapper := fmt.Sprintf(
				`Start-Process -FilePath 'powershell.exe' -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-Command','%s' -Verb RunAs -Wait -WindowStyle Hidden`,
				escapePS(psInner),
			)
			cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", wrapper)
			cmd.Dir = m.root
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
			if out, err := cmd.CombinedOutput(); err != nil {
				m.failBusy(fmt.Errorf("Administratorrechte wurden abgelehnt oder fehlgeschlagen: %v (%s)", err, strings.TrimSpace(string(out))))
				return
			}
		}

		newMode, _ := detectHostsMode()
		if newMode != mode {
			m.failBusy(fmt.Errorf("hosts-Status wurde nicht auf '%s' geändert (aktuell: '%s')", mode, newMode))
			return
		}
		if mode == "local" {
			m.doneBusy("Lokal-Modus aktiv (hosts + Zertifikat eingerichtet).")
		} else {
			m.doneBusy("Offizieller Online-Modus aktiv — hosts sauber & DNS geleert!")
		}
	}()
	return nil
}

func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func isProcessElevated() bool {
	cmd := exec.Command("net", "session")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
	return cmd.Run() == nil
}

// LaunchGame starts rf4_x64.exe -region DE in its game directory.
func (m *Manager) LaunchGame(overridePath string) error {
	p := strings.TrimSpace(overridePath)
	if p == "" {
		p = m.LoadPrefs().RF4ExePath
	}
	if !fileExists(p) {
		return fmt.Errorf("rf4_x64.exe nicht gefunden unter: %s — bitte Pfad in den Einstellungen prüfen", p)
	}
	cmd := exec.Command(p, "-region", "DE")
	cmd.Dir = filepath.Dir(p)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("RF4 Client konnte nicht gestartet werden: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenURL opens a URL in the user's default browser (used on-demand for Admin Console).
func OpenURL(url string) error {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}
	return cmd.Start()
}

// OpenAppWindow opens the launcher UI as a standalone frameless desktop app window using Edge/Chrome --app.
func OpenAppWindow(url, dataDir string) error {
	profileDir := filepath.Join(dataDir, "launcher_webview")
	_ = os.MkdirAll(profileDir, 0o755)
	args := []string{
		"--app=" + url,
		"--window-size=1320,860",
		"--user-data-dir=" + profileDir,
		"--no-first-run",
		"--no-default-browser-check",
	}
	for _, exe := range detectChromiumBrowsers() {
		cmd := exec.Command(exe, args...)
		if err := cmd.Start(); err == nil {
			go func() { _ = cmd.Wait() }()
			return nil
		}
	}
	return OpenURL(url)
}

func detectChromiumBrowsers() []string {
	pf86 := os.Getenv("ProgramFiles(x86)")
	pf := os.Getenv("ProgramFiles")
	localApp := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(localApp, "Google", "Chrome", "Application", "chrome.exe"),
	}
	out := []string{}
	for _, c := range candidates {
		if fileExists(c) {
			out = append(out, c)
		}
	}
	return out
}

// BackupDB creates a safe hot backup of data/rf4server.db in data/backups/.
func (m *Manager) BackupDB() (BackupEntry, error) {
	if !fileExists(m.dbPath) {
		return BackupEntry{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	backupDir := filepath.Join(m.root, "data", "backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return BackupEntry{}, err
	}
	name := fmt.Sprintf("rf4server_%s.db", time.Now().Format("2006-01-02_15-04-05"))
	dst := filepath.Join(backupDir, name)

	// Prefer SQLite VACUUM INTO for a consistent hot backup even while server is live.
	if err := vacuumBackup(m.dbPath, dst); err != nil {
		// Fallback to direct file copy if VACUUM INTO is unavailable.
		if copyErr := copyFile(m.dbPath, dst); copyErr != nil {
			return BackupEntry{}, fmt.Errorf("Backup fehlgeschlagen: %v (Fallback: %v)", err, copyErr)
		}
	}
	st, err := os.Stat(dst)
	if err != nil {
		return BackupEntry{}, err
	}
	return BackupEntry{
		Name:      name,
		SizeMB:    round2(float64(st.Size()) / (1024.0 * 1024.0)),
		CreatedAt: st.ModTime().Format("02.01.2006 15:04:05"),
	}, nil
}

func vacuumBackup(srcPath, dstPath string) error {
	db, err := openReadOnlyDB(srcPath)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	escaped := strings.ReplaceAll(filepath.ToSlash(dstPath), "'", "''")
	_, err = db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped))
	return err
}

func (m *Manager) ListBackups() []BackupEntry {
	backupDir := filepath.Join(m.root, "data", "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return []BackupEntry{}
	}
	out := make([]BackupEntry, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".db") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupEntry{
			Name:      e.Name(),
			SizeMB:    round2(float64(info.Size()) / (1024.0 * 1024.0)),
			CreatedAt: info.ModTime().Format("02.01.2006 15:04:05"),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

func (m *Manager) TailLog(service string, maxLines int) (string, error) {
	switch service {
	case "gameserver", "gateway", "admin":
	default:
		return "", errors.New("Unbekannter Log-Dienst")
	}
	if maxLines <= 0 || maxLines > 500 {
		maxLines = 100
	}
	var parts []string
	for _, suffix := range []string{".log", ".err.log"} {
		p := filepath.Join(m.root, "logs", service+suffix)
		lines := readTailLines(p, maxLines)
		if len(lines) > 0 {
			if suffix == ".err.log" {
				parts = append(parts, "=== STDERR ("+service+".err.log) ===")
			}
			parts = append(parts, strings.Join(lines, "\n"))
		}
	}
	if len(parts) == 0 {
		return "(Noch keine Log-Einträge vorhanden)", nil
	}
	return strings.Join(parts, "\n\n"), nil
}

func readTailLines(path string, maxLines int) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	lines := []string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func openReadOnlyDB(dbPath string) (*sql.DB, error) {
	dsn := "file:" + filepath.ToSlash(dbPath) + "?mode=ro&_pragma=busy_timeout(3000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100.0
}
