package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"rf4server/internal/i18n"
)

const (
	spotUnlockCost       = 10
	initialWelcomePoints = 20
	adminHashTunableKey  = "launcher_admin_pass_hash"
)

// buildAdminPassHash may optionally be injected at release build time via:
// -ldflags "-X main.buildAdminPassHash=sha256:<hex>"
// It is intentionally empty in public source code so no secret ever lives in Git.
var buildAdminPassHash = ""

type PointLedgerEntry struct {
	ID      int64  `json:"id"`
	Delta   int    `json:"delta"`
	Reason  string `json:"reason"`
	TimeStr string `json:"time_str"`
}

type PointsState struct {
	UID            int64              `json:"uid"`
	PlayerName     string             `json:"player_name"`
	Balance        int                `json:"balance"`
	SpotUnlockCost int                `json:"spot_unlock_cost"`
	AdminUnlocked  bool               `json:"admin_unlocked"`
	NewlyEarned    int                `json:"newly_earned"`
	UnlockedCount  int                `json:"unlocked_count"`
	Ledger         []PointLedgerEntry `json:"ledger"`
}

type AdminAuthStatus struct {
	Unlocked      bool `json:"unlocked"`
	Configured    bool `json:"configured"`
	UsesBuildHash bool `json:"uses_build_hash"`
}

type ShopBundle struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Cost        int    `json:"cost"`
	Icon        string `json:"icon"`
}

type ShopItemOption struct {
	ItemID     string `json:"item_id"`
	NameDE     string `json:"name_de"`
	Kind       string `json:"kind"`
	CostPoints int    `json:"cost_points"`
}

func defaultShopBundles() []ShopBundle {
	return []ShopBundle{
		{ID: "silver_250", Title: "+250 Silber", Description: "Kleiner Silber-Zuschuss direkt aufs Konto", Cost: 25, Icon: "🪙"},
		{ID: "silver_1000", Title: "+1.000 Silber", Description: "Großer Silber-Bonus für neue Ausrüstung", Cost: 80, Icon: "💰"},
		{ID: "premium_1d", Title: "+1 Tag Premium", Description: "Doppelte EP & Bonus-Skillchance für 24 Stunden", Cost: 45, Icon: "⭐"},
		{ID: "premium_3d", Title: "+3 Tage Premium", Description: "Drei Tage Premium-Bonus am Stück", Cost: 110, Icon: "🌟"},
		{ID: "gift_bag", Title: "Überraschungs-Geschenktasche", Description: "Eine klassische RF4-Geschenktasche direkt ins Inventar", Cost: 60, Icon: "🎁"},
	}
}

func pointsForGrade(grade int) int {
	switch {
	case grade >= 4:
		return 25
	case grade == 3:
		return 10
	case grade == 2:
		return 2
	default:
		return 1
	}
}

func ensurePointsSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS launcher_points (
			uid                   INTEGER PRIMARY KEY,
			balance               INTEGER NOT NULL DEFAULT 0,
			last_counted_catch_id INTEGER NOT NULL DEFAULT 0,
			updated_ts            REAL    NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS launcher_point_ledger (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			uid        INTEGER NOT NULL,
			delta      INTEGER NOT NULL,
			reason     TEXT    NOT NULL,
			created_ts REAL    NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_launcher_point_ledger_uid_id
			ON launcher_point_ledger(uid, id DESC);
		CREATE TABLE IF NOT EXISTS launcher_spot_unlocks (
			uid         INTEGER NOT NULL,
			loc         TEXT    NOT NULL,
			fish_key    TEXT    NOT NULL,
			period      INTEGER NOT NULL,
			unlocked_ts REAL    NOT NULL DEFAULT 0,
			PRIMARY KEY(uid, loc, fish_key, period)
		);
	`)
	return err
}

func (m *Manager) IsAdminUnlocked() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.adminUnlocked
}

func (m *Manager) setAdminUnlocked(v bool) {
	m.mu.Lock()
	m.adminUnlocked = v
	m.mu.Unlock()
}

func hashAdminPass(saltHex, pass string) string {
	sum := sha256.Sum256([]byte(saltHex + ":" + pass))
	return saltHex + "$" + hex.EncodeToString(sum[:])
}

func verifyAdminPass(stored, pass string) bool {
	stored = strings.TrimSpace(stored)
	if stored == "" || pass == "" {
		return false
	}
	if strings.HasPrefix(stored, "sha256:") {
		want := strings.TrimPrefix(stored, "sha256:")
		sum := sha256.Sum256([]byte(pass))
		got := hex.EncodeToString(sum[:])
		return subtle.ConstantTimeCompare([]byte(strings.ToLower(want)), []byte(got)) == 1
	}
	parts := strings.SplitN(stored, "$", 2)
	if len(parts) != 2 {
		return false
	}
	got := hashAdminPass(parts[0], pass)
	return subtle.ConstantTimeCompare([]byte(stored), []byte(got)) == 1
}

func (m *Manager) loadStoredAdminHash() (string, error) {
	if !fileExists(m.dbPath) {
		return "", nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return "", err
	}
	defer db.Close()
	var val string
	err = db.QueryRow(`SELECT value FROM tunables WHERE key = ?`, adminHashTunableKey).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return strings.TrimSpace(val), err
}

func (m *Manager) GetAdminAuthStatus() AdminAuthStatus {
	st := AdminAuthStatus{
		Unlocked:      m.IsAdminUnlocked(),
		UsesBuildHash: strings.TrimSpace(buildAdminPassHash) != "",
	}
	if st.UsesBuildHash {
		st.Configured = true
		return st
	}
	if h, err := m.loadStoredAdminHash(); err == nil && h != "" {
		st.Configured = true
	}
	return st
}

func (m *Manager) SetupAdminPassword(pass string) (AdminAuthStatus, error) {
	pass = strings.TrimSpace(pass)
	if len(pass) < 4 {
		return m.GetAdminAuthStatus(), errors.New("Admin-Passwort muss mindestens 4 Zeichen lang sein")
	}
	if strings.TrimSpace(buildAdminPassHash) != "" {
		return m.GetAdminAuthStatus(), errors.New("Dieses Release verwendet bereits ein festes Admin-Passwort")
	}
	existing, err := m.loadStoredAdminHash()
	if err != nil {
		return m.GetAdminAuthStatus(), err
	}
	if existing != "" {
		return m.GetAdminAuthStatus(), errors.New("Admin-Passwort ist bereits eingerichtet (bitte einloggen)")
	}
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return m.GetAdminAuthStatus(), err
	}
	hashed := hashAdminPass(hex.EncodeToString(salt[:]), pass)

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return m.GetAdminAuthStatus(), err
	}
	defer db.Close()
	nowTs := float64(time.Now().Unix())
	_, err = db.Exec(`
		INSERT INTO tunables(key, value, updated_by, updated_ts)
		VALUES (?, ?, 'launcher_admin', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_by = excluded.updated_by, updated_ts = excluded.updated_ts
	`, adminHashTunableKey, hashed, nowTs)
	if err != nil {
		return m.GetAdminAuthStatus(), err
	}
	m.setAdminUnlocked(true)
	return m.GetAdminAuthStatus(), nil
}

func (m *Manager) LoginAdmin(pass string) (AdminAuthStatus, error) {
	pass = strings.TrimSpace(pass)
	if pass == "" {
		return m.GetAdminAuthStatus(), errors.New("Bitte Admin-Passwort eingeben")
	}
	if bh := strings.TrimSpace(buildAdminPassHash); bh != "" {
		if !verifyAdminPass(bh, pass) {
			return m.GetAdminAuthStatus(), errors.New("Falsches Admin-Passwort")
		}
		m.setAdminUnlocked(true)
		return m.GetAdminAuthStatus(), nil
	}
	stored, err := m.loadStoredAdminHash()
	if err != nil {
		return m.GetAdminAuthStatus(), err
	}
	if stored == "" {
		return m.GetAdminAuthStatus(), errors.New("Noch kein Admin-Passwort eingerichtet")
	}
	if !verifyAdminPass(stored, pass) {
		return m.GetAdminAuthStatus(), errors.New("Falsches Admin-Passwort")
	}
	m.setAdminUnlocked(true)
	return m.GetAdminAuthStatus(), nil
}

func (m *Manager) LogoutAdmin() AdminAuthStatus {
	m.setAdminUnlocked(false)
	return m.GetAdminAuthStatus()
}

func resolvePrimaryUID(db *sql.DB, requestedUID int64) (int64, string) {
	if requestedUID > 0 {
		var name string
		_ = db.QueryRow(`SELECT COALESCE(name,'') FROM profile WHERE uid = ?`, requestedUID).Scan(&name)
		return requestedUID, name
	}
	var uid int64
	var name string
	if err := db.QueryRow(`SELECT uid, COALESCE(name,'') FROM profile ORDER BY uid ASC LIMIT 1`).Scan(&uid, &name); err == nil && uid > 0 {
		return uid, name
	}
	return 1001001, "Angler"
}

// SyncAndGetPoints credits any newly caught fish from catch_log and returns the player's current PointsState.
func (m *Manager) SyncAndGetPoints(requestedUID int64) (PointsState, error) {
	out := PointsState{
		SpotUnlockCost: spotUnlockCost,
		AdminUnlocked:  m.IsAdminUnlocked(),
		Ledger:         []PointLedgerEntry{},
	}
	if !fileExists(m.dbPath) {
		return out, nil
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return out, err
	}
	defer db.Close()

	if err := ensurePointsSchema(db); err != nil {
		return out, err
	}

	uid, pname := resolvePrimaryUID(db, requestedUID)
	out.UID = uid
	out.PlayerName = pname
	nowTs := float64(time.Now().Unix())

	tx, err := db.Begin()
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	var balance int
	var lastID int64
	err = tx.QueryRow(`SELECT balance, last_counted_catch_id FROM launcher_points WHERE uid = ?`, uid).Scan(&balance, &lastID)
	if errors.Is(err, sql.ErrNoRows) {
		var maxID int64
		_ = tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM catch_log`).Scan(&maxID)
		balance = initialWelcomePoints
		lastID = maxID
		if _, err := tx.Exec(`
			INSERT INTO launcher_points(uid, balance, last_counted_catch_id, updated_ts)
			VALUES (?, ?, ?, ?)
		`, uid, balance, lastID, nowTs); err != nil {
			return out, err
		}
		if _, err := tx.Exec(`
			INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts)
			VALUES (?, ?, ?, ?)
		`, uid, initialWelcomePoints, "Willkommens-Startguthaben (Angelpunkte)", nowTs); err != nil {
			return out, err
		}
	} else if err != nil {
		return out, err
	}

	// Count any new catches since last_counted_catch_id.
	rows, err := tx.Query(`
		SELECT id, COALESCE(fish_key,''), COALESCE(grade,1), COALESCE(weight_g,0)
		FROM catch_log
		WHERE id > ? AND (uid = ? OR uid = 0)
		ORDER BY id ASC
	`, lastID, uid)
	if err != nil {
		return out, err
	}
	type newCatch struct {
		id      int64
		fishKey string
		grade   int
		weightG int
	}
	var caught []newCatch
	for rows.Next() {
		var nc newCatch
		if err := rows.Scan(&nc.id, &nc.fishKey, &nc.grade, &nc.weightG); err == nil {
			caught = append(caught, nc)
		}
	}
	rows.Close()

	earned := 0
	if len(caught) > 0 {
		newMaxID := lastID
		normalCount := 0
		normalPts := 0
		for _, nc := range caught {
			pts := pointsForGrade(nc.grade)
			earned += pts
			if nc.id > newMaxID {
				newMaxID = nc.id
			}
			if len(caught) <= 12 || nc.grade >= 3 {
				reason := fmt.Sprintf("Fang: %s (%s · %s)", fishNameDE(nc.fishKey), formatWeight(nc.weightG), gradeLabelDE(nc.grade))
				if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`, uid, pts, reason, nowTs); err != nil {
					return out, err
				}
			} else {
				normalCount++
				normalPts += pts
			}
		}
		if normalCount > 0 {
			reason := fmt.Sprintf("%d neue Fänge gutgeschrieben", normalCount)
			if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`, uid, normalPts, reason, nowTs); err != nil {
				return out, err
			}
		}
		balance += earned
		lastID = newMaxID
		if _, err := tx.Exec(`
			UPDATE launcher_points SET balance = ?, last_counted_catch_id = ?, updated_ts = ?
			WHERE uid = ?
		`, balance, lastID, nowTs, uid); err != nil {
			return out, err
		}
	}

	if err := tx.Commit(); err != nil {
		return out, err
	}

	out.Balance = balance
	out.NewlyEarned = earned

	period := time.Now().Unix() / spotRotationPeriodSec
	_ = db.QueryRow(`SELECT COUNT(*) FROM launcher_spot_unlocks WHERE uid = ? AND period = ?`, uid, period).Scan(&out.UnlockedCount)

	if lRows, err := db.Query(`
		SELECT id, delta, reason, created_ts
		FROM launcher_point_ledger
		WHERE uid = ?
		ORDER BY id DESC
		LIMIT 25
	`, uid); err == nil {
		defer lRows.Close()
		for lRows.Next() {
			var e PointLedgerEntry
			var ts float64
			if err := lRows.Scan(&e.ID, &e.Delta, &e.Reason, &ts); err == nil {
				e.TimeStr = time.Unix(int64(ts), 0).Format("02.01. 15:04")
				out.Ledger = append(out.Ledger, e)
			}
		}
	}
	return out, nil
}

func (m *Manager) UnlockedSpotsMap(requestedUID int64, now time.Time) map[string]bool {
	unlocked := map[string]bool{}
	if !fileExists(m.dbPath) {
		return unlocked
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return unlocked
	}
	defer db.Close()

	uid, _ := resolvePrimaryUID(db, requestedUID)
	if now.IsZero() {
		now = time.Now()
	}
	period := now.Unix() / spotRotationPeriodSec
	rows, err := db.Query(`SELECT loc, fish_key FROM launcher_spot_unlocks WHERE uid = ? AND period = ?`, uid, period)
	if err != nil {
		return unlocked
	}
	defer rows.Close()
	for rows.Next() {
		var loc, fk string
		if err := rows.Scan(&loc, &fk); err == nil {
			unlocked[loc+"|"+fk] = true
		}
	}
	return unlocked
}

func (m *Manager) UnlockSpot(requestedUID int64, loc, fishKey string, now time.Time) (PointsState, error) {
	loc = strings.TrimSpace(loc)
	fishKey = strings.TrimSpace(fishKey)
	if loc == "" || fishKey == "" {
		return PointsState{}, errors.New("Gewässer und Fischart erforderlich")
	}
	if now.IsZero() {
		now = time.Now()
	}
	// First sync latest catches so player never misses freshly earned points.
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, err
	}
	if m.IsAdminUnlocked() {
		return st, nil
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, err
	}
	defer db.Close()

	period := now.Unix() / spotRotationPeriodSec
	var already int
	_ = db.QueryRow(`SELECT COUNT(*) FROM launcher_spot_unlocks WHERE uid = ? AND loc = ? AND fish_key = ? AND period = ?`,
		st.UID, loc, fishKey, period).Scan(&already)
	if already > 0 {
		return st, nil
	}

	tx, err := db.Begin()
	if err != nil {
		return st, err
	}
	defer tx.Rollback()

	var bal int
	if err := tx.QueryRow(`SELECT balance FROM launcher_points WHERE uid = ?`, st.UID).Scan(&bal); err != nil {
		return st, err
	}
	if bal < spotUnlockCost {
		return st, fmt.Errorf("Nicht genug Angelpunkte (%d Pkt. vorhanden, benötigt: %d Pkt.) — geh ein paar Fische fangen!", bal, spotUnlockCost)
	}
	nowTs := float64(now.Unix())
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance - ?, updated_ts = ? WHERE uid = ?`,
		spotUnlockCost, nowTs, st.UID); err != nil {
		return st, err
	}
	if _, err := tx.Exec(`
		INSERT OR IGNORE INTO launcher_spot_unlocks(uid, loc, fish_key, period, unlocked_ts)
		VALUES (?, ?, ?, ?, ?)
	`, st.UID, loc, fishKey, period, nowTs); err != nil {
		return st, err
	}
	waterName := loc
	if w, ok := waterByLoc[loc]; ok {
		waterName = w.NameDE
	}
	reason := fmt.Sprintf("Spot aufgedeckt: %s · %s (5h aktiv)", waterName, fishNameDE(fishKey))
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, -spotUnlockCost, reason, nowTs); err != nil {
		return st, err
	}
	if err := tx.Commit(); err != nil {
		return st, err
	}
	return m.SyncAndGetPoints(st.UID)
}

func (m *Manager) AdminAdjustPoints(requestedUID int64, delta int, reason string) (PointsState, error) {
	if !m.IsAdminUnlocked() {
		return PointsState{}, errors.New("Admin-Login erforderlich")
	}
	if delta == 0 {
		return m.SyncAndGetPoints(requestedUID)
	}
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		if delta > 0 {
			reason = "Admin-Gutschrift"
		} else {
			reason = "Admin-Abzug"
		}
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, err
	}
	defer db.Close()
	nowTs := float64(time.Now().Unix())
	tx, err := db.Begin()
	if err != nil {
		return st, err
	}
	defer tx.Rollback()

	newBal := st.Balance + delta
	if newBal < 0 {
		newBal = 0
	}
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = ?, updated_ts = ? WHERE uid = ?`, newBal, nowTs, st.UID); err != nil {
		return st, err
	}
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, delta, reason, nowTs); err != nil {
		return st, err
	}
	if err := tx.Commit(); err != nil {
		return st, err
	}
	return m.SyncAndGetPoints(st.UID)
}

func (m *Manager) loadItemPointPrices() map[string]int {
	prices := map[string]int{}
	staticPath := filepath.Join(m.root, "server_data", "static.sqlite3")
	if !fileExists(staticPath) {
		return prices
	}
	db, err := openReadOnlyDB(staticPath)
	if err != nil {
		return prices
	}
	defer db.Close()

	rows, err := db.Query(`SELECT item_id, COALESCE(silver, 0), COALESCE(gold, 0) FROM item_price`)
	if err != nil {
		return prices
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var silver, gold float64
		if err := rows.Scan(&id, &silver, &gold); err == nil {
			prices[id] = computeItemPointCost(silver, gold)
		}
	}
	return prices
}

func computeItemPointCost(silverCents, goldCents float64) int {
	// static.sqlite3 item_price stores silver/gold in cents (100 = 1.00).
	s := silverCents / 100.0
	g := goldCents / 100.0
	if s > 0 {
		switch {
		case s < 30:
			return 15
		case s < 150:
			return 25
		case s < 600:
			return 45
		case s < 2500:
			return 90
		case s < 8000:
			return 160
		case s < 20000:
			return 260
		default:
			return 400
		}
	}
	if g > 0 {
		pts := int(math.Round(g * 12))
		if pts < 25 {
			pts = 25
		}
		if pts > 500 {
			pts = 500
		}
		return pts
	}
	return 60
}

func (m *Manager) SearchPointShopItems(query string, limit int) ([]ShopItemOption, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if len(q) < 2 {
		return []ShopItemOption{}, nil
	}
	if limit <= 0 || limit > 30 {
		limit = 20
	}
	if !fileExists(m.dbPath) {
		return []ShopItemOption{}, nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	deNames := i18n.ItemNames("de")
	enNames := i18n.ItemNames("en")
	priceMap := m.loadItemPointPrices()

	rows, err := db.Query(`SELECT item_id, COALESCE(kind, '') FROM item_def ORDER BY item_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []ShopItemOption{}
	for rows.Next() {
		var id, kind string
		if err := rows.Scan(&id, &kind); err != nil {
			continue
		}
		name := rewardItemLabelDE(id)
		if name == id {
			if n := strings.TrimSpace(deNames[id]); n != "" && !containsCJK(n) {
				name = n
			} else if n := strings.TrimSpace(enNames[id]); n != "" && !containsCJK(n) {
				name = n
			}
		}
		hay := strings.ToLower(id + " " + name + " " + enNames[id] + " " + kind)
		if strings.Contains(hay, q) {
			cost := priceMap[id]
			if cost <= 0 {
				cost = 60
			}
			matches = append(matches, ShopItemOption{
				ItemID:     id,
				NameDE:     name,
				Kind:       kind,
				CostPoints: cost,
			})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		pi := strings.HasPrefix(strings.ToLower(matches[i].NameDE), q) || strings.HasPrefix(strings.ToLower(matches[i].ItemID), q)
		pj := strings.HasPrefix(strings.ToLower(matches[j].NameDE), q) || strings.HasPrefix(strings.ToLower(matches[j].ItemID), q)
		if pi != pj {
			return pi
		}
		return matches[i].NameDE < matches[j].NameDE
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func (m *Manager) RedeemShopBundle(requestedUID int64, bundleID string) (PointsState, string, error) {
	var target *ShopBundle
	for _, b := range defaultShopBundles() {
		if b.ID == bundleID {
			cp := b
			target = &cp
			break
		}
	}
	if target == nil {
		return PointsState{}, "", errors.New("Unbekanntes Belohnungs-Paket")
	}
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, "", err
	}
	if st.Balance < target.Cost {
		return st, "", fmt.Errorf("Nicht genug Angelpunkte (%d vorhanden, benötigt: %d Pkt.)", st.Balance, target.Cost)
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	nowTs := float64(time.Now().Unix())
	tx, err := db.Begin()
	if err != nil {
		return st, "", err
	}
	defer tx.Rollback()

	var curBal int
	if err := tx.QueryRow(`SELECT balance FROM launcher_points WHERE uid = ?`, st.UID).Scan(&curBal); err != nil {
		return st, "", err
	}
	if curBal < target.Cost {
		return st, "", fmt.Errorf("Nicht genug Angelpunkte (%d vorhanden, benötigt: %d Pkt.)", curBal, target.Cost)
	}
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance - ?, updated_ts = ? WHERE uid = ?`,
		target.Cost, nowTs, st.UID); err != nil {
		return st, "", err
	}
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, -target.Cost, "Punkte-Shop: "+target.Title, nowTs); err != nil {
		return st, "", err
	}

	msg := ""
	switch target.ID {
	case "silver_250", "silver_1000":
		cents := int64(25000)
		if target.ID == "silver_1000" {
			cents = 100000
		}
		if _, err := tx.Exec(`UPDATE profile SET silver = silver + ?, updated_ts = ? WHERE uid = ?`, cents, nowTs, st.UID); err != nil {
			return st, "", err
		}
		payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": st.UID})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		msg = target.Title + " gutgeschrieben!"
	case "premium_1d", "premium_3d":
		addSec := int64(86400)
		if target.ID == "premium_3d" {
			addSec = 3 * 86400
		}
		var curType, curExp int64
		_ = tx.QueryRow(`SELECT COALESCE(membership,0), COALESCE(membership_exp,0) FROM profile WHERE uid = ?`, st.UID).Scan(&curType, &curExp)
		if curType == 2 {
			return st, "", errors.New("Du hast bereits Dauerhaft Premium aktiv")
		}
		base := time.Now().Unix()
		if curExp > base {
			base = curExp
		}
		if _, err := tx.Exec(`UPDATE profile SET membership = 1, membership_exp = ?, updated_ts = ? WHERE uid = ?`,
			base+addSec, nowTs, st.UID); err != nil {
			return st, "", err
		}
		payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": st.UID})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		msg = target.Title + " aktiviert!"
	case "gift_bag":
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": st.UID, "item_id": "gift_bag_1", "qty": 1})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		msg = "Überraschungs-Geschenktasche ins Inventar gesendet!"
	}

	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.SyncAndGetPoints(st.UID)
	return nextSt, msg, nil
}

func (m *Manager) RedeemShopItem(requestedUID int64, itemID string, qty int64) (PointsState, string, error) {
	itemID = strings.TrimSpace(itemID)
	if itemID == "" {
		return PointsState{}, "", errors.New("Item-ID erforderlich")
	}
	if qty < 1 {
		qty = 1
	}
	if qty > 20 {
		qty = 20
	}
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, "", err
	}
	priceMap := m.loadItemPointPrices()
	unitCost := priceMap[itemID]
	if unitCost <= 0 {
		unitCost = 60
	}
	totalCost := unitCost * int(qty)
	if st.Balance < totalCost {
		return st, "", fmt.Errorf("Nicht genug Angelpunkte (%d vorhanden, benötigt: %d Pkt.)", st.Balance, totalCost)
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	var exists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM item_def WHERE item_id = ?`, itemID).Scan(&exists); err != nil || exists == 0 {
		return st, "", fmt.Errorf("Item '%s' existiert nicht im Katalog", itemID)
	}

	nowTs := float64(time.Now().Unix())
	tx, err := db.Begin()
	if err != nil {
		return st, "", err
	}
	defer tx.Rollback()

	var curBal int
	if err := tx.QueryRow(`SELECT balance FROM launcher_points WHERE uid = ?`, st.UID).Scan(&curBal); err != nil {
		return st, "", err
	}
	if curBal < totalCost {
		return st, "", fmt.Errorf("Nicht genug Angelpunkte (%d vorhanden, benötigt: %d Pkt.)", curBal, totalCost)
	}
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance - ?, updated_ts = ? WHERE uid = ?`,
		totalCost, nowTs, st.UID); err != nil {
		return st, "", err
	}
	itemLabel := rewardItemLabelDE(itemID)
	reason := fmt.Sprintf("Punkte-Shop: %dx %s", qty, itemLabel)
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, -totalCost, reason, nowTs); err != nil {
		return st, "", err
	}
	payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": st.UID, "item_id": itemID, "qty": qty})
	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
		return st, "", err
	}
	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.SyncAndGetPoints(st.UID)
	return nextSt, fmt.Sprintf("%dx %s ins Inventar gesendet!", qty, itemLabel), nil
}
