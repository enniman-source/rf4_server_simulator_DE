package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/binary"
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
		{ID: "silver_1000", Title: "+1.000 Silber", Description: "Direkt +1.000 Silber aufs Konto", Cost: 50, Icon: "🪙"},
		{ID: "gold_100", Title: "+100 Gold", Description: "1 Punkt = 1 Gold, direkt +100 Gold aufs Konto", Cost: 100, Icon: "💰"},
		{ID: "premium_30d", Title: "+1 Monat Premium (30 Tage)", Description: "30 Tage Premium-Bonus zum Zusammensparen", Cost: 1000, Icon: "👑"},
		{ID: "event_mystery_box", Title: "Event-Überraschungsgeschenk", Description: "Zufälliger Preis aus allen Weihnachts- & Jubiläums-Events (Boxen, Sets, Köder, Zubehör, Ruten & Rollen)", Cost: 60, Icon: "🎁"},
	}
}

type mysteryReward struct {
	ItemID  string
	LabelDE string
	IsGrand bool
}

var eventMysteryBoxesPool = []mysteryReward{
	{ItemID: "spinner_box_ny25", LabelDE: "Belaja Spinner-Box (Neujahr 2025)"},
	{ItemID: "spinner_box_ny26", LabelDE: "Elk Lake Kunstköder-Box (Neujahr 2026)"},
	{ItemID: "lure_box_ny25", LabelDE: "Kunstköder-Box (Neujahr 2025)"},
	{ItemID: "lure_box_ny26", LabelDE: "Kuori Kunstköder-Box (Neujahr 2026)"},
	{ItemID: "jig_box_ny25", LabelDE: "Rage Jig-Set Box (Neujahr 2025)"},
	{ItemID: "spl_box_ny25", LabelDE: "Gummifisch-Set Box (Neujahr 2025)"},
	{ItemID: "hm_spoon_box", LabelDE: "Handgefertigte Blinker-Box (7 Jahre)"},
	{ItemID: "hm_spoon_box_8", LabelDE: "Handgefertigte Blinker-Box (8 Jahre)"},
	{ItemID: "hm_spoon_box_g", LabelDE: "Handgefertigte Blinker-Box (9 Jahre)"},
	{ItemID: "hook_box_ny25", LabelDE: "Happy Hook CL-13 Haken-Box"},
	{ItemID: "float_set_ny25", LabelDE: "Festive Lamp Posen-Set (Neujahr 2025)"},
	{ItemID: "waggler_boxny5", LabelDE: "Waggler-Box (Neujahr 2025)"},
	{ItemID: "hvz_waggler_box", LabelDE: "Waggler-Box (7 Jahre)"},
	{ItemID: "waggler_box_8", LabelDE: "Waggler-Box (8 Jahre)"},
	{ItemID: "waggler_box_g", LabelDE: "Waggler-Box (9 Jahre)"},
	{ItemID: "hvz_feeder_bell_box", LabelDE: "Feeder-Glöckchen-Box (7 Jahre)"},
	{ItemID: "hvz_feeder_bell_box_8", LabelDE: "Feeder-Glöckchen-Box (8 Jahre)"},
	{ItemID: "hvz_feeder_bell_box_g", LabelDE: "Feeder-Glöckchen-Box (9 Jahre)"},
	{ItemID: "pom_mono_box", LabelDE: "Pomor Angelschnur-Box (7 Jahre)"},
	{ItemID: "pom_mono_box_8", LabelDE: "Pomor Klassik-Schnur-Box (8 Jahre)"},
	{ItemID: "pom_mono_box_g", LabelDE: "Pomor Schnur-Set (9 Jahre)"},
	{ItemID: "fluoro_nys_pack", LabelDE: "Fluorocarbon-Set (Neujahr)"},
	{ItemID: "fluoro_nys_pack25", LabelDE: "Fluorocarbon-Set (Neujahr 2025)"},
	{ItemID: "hotbev_set_ny25", LabelDE: "Thermoskannen-Set (Neujahr 2025)"},
	{ItemID: "AV_shamp1_pack_6g", LabelDE: "Novopokrovskoe Champagner-Box (7 Jahre)"},
	{ItemID: "AV_shamp1_pack_6_8", LabelDE: "Novopokrovskoe Champagner-Box (8 Jahre)"},
	{ItemID: "pm_medovuha_pack_6g", LabelDE: "Honigwein-Box (7 Jahre)"},
	{ItemID: "pm_medovuha_pack_6g_8", LabelDE: "Honigwein-Box (8 Jahre)"},
	{ItemID: "pm_medovuha_alcfree_pack6g", LabelDE: "Honigwein-Box Alkoholfrei (9 Jahre)"},
	{ItemID: "rd_red_vine_box", LabelDE: "Kuban Rotwein-Box (7 Jahre)"},
	{ItemID: "rd_red_vine_box_8", LabelDE: "Kuban Rotwein-Box (8 Jahre)"},
	{ItemID: "kvarta_pack6_g", LabelDE: "Kvarta Kwas-Box (9 Jahre)"},
	{ItemID: "lr_dr_pack_6g", LabelDE: "Lesorub Kwas-Box (9 Jahre)"},
	{ItemID: "lim_ny_pack_6", LabelDE: "Neujahrs-Limonade 6er-Box"},
	{ItemID: "lim_ny25_pack_6", LabelDE: "Neujahrs-Limonade 6er-Box (2025)"},
	{ItemID: "var_hny_box", LabelDE: "Kyozh Johannisbeer-Box (Neujahr)"},
	{ItemID: "var_hny25_box", LabelDE: "Kyozh Johannisbeer-Box (2025)"},
	{ItemID: "var_hny26_box", LabelDE: "Kyozh Johannisbeer-Box (2026)"},
	{ItemID: "pb_m_choc_pack10g", LabelDE: "Metropolia Milchschokolade-Box (7 Jahre)"},
	{ItemID: "pb_d_choc_pack10g", LabelDE: "Metropolia Zartbitter-Box (7 Jahre)"},
	{ItemID: "pb_m_choc_pack1025", LabelDE: "Metropolia Milchschokolade-Box (2025)"},
	{ItemID: "pb_d_choc_pack1025", LabelDE: "Metropolia Zartbitter-Box (2025)"},
	{ItemID: "pb_m_choc_pack1026", LabelDE: "Metropolia Milchschokolade-Box (2026)"},
	{ItemID: "pb_d_choc_pack1026", LabelDE: "Metropolia Zartbitter-Box (2026)"},
	{ItemID: "rot_porto_pack_6", LabelDE: "Chepraga Portwein-Box"},
	{ItemID: "goldimp_12pack_g", LabelDE: "Goldenes Imperium 12er-Box (9 Jahre)"},
}

var eventMysteryExtrasPool = []mysteryReward{
	{ItemID: "camp_lamp_03g", LabelDE: "Jubiläums-Campinglaterne (7 Jahre)"},
	{ItemID: "camp_lamp_03_8", LabelDE: "Jubiläums-Campinglaterne (8 Jahre)"},
	{ItemID: "camp_lamp_ny25", LabelDE: "Neujahrs-Campinglaterne 2025"},
	{ItemID: "camp_lamp_ny26", LabelDE: "Neujahrs-Laterne 2026"},
	{ItemID: "f_chair_ny25", LabelDE: "Festlicher Angelstuhl (Neujahr 2025)"},
	{ItemID: "shovel_ny25", LabelDE: "Neujahrs-Schaufel 2025"},
	{ItemID: "sweater_ny_2026", LabelDE: "Neujahrs-Pullover 2026"},
	{ItemID: "ny_mitts", LabelDE: "Winter-Fäustlinge"},
	{ItemID: "ny_fboots", LabelDE: "Winter-Angelstiefel"},
	{ItemID: "big_coffee_can25", LabelDE: "Große Kaffee-Dose (Neujahr 2025)"},
	{ItemID: "big_coffee_can26", LabelDE: "Große Kaffee-Dose (Neujahr 2026)"},
	{ItemID: "big_coffee_can_g", LabelDE: "Große Kaffee-Dose (9 Jahre)"},
	{ItemID: "ab_tea_can_g", LabelDE: "Frühstückstee-Dose (9 Jahre)"},
	{ItemID: "rd_ice_vine25", LabelDE: "Kuban Eiswein 2025"},
	{ItemID: "rd_ice_vine26", LabelDE: "Kuban Eiswein 2026"},
	{ItemID: "barrel_honey", LabelDE: "Fass gereifter Honig"},
}

var eventMysteryGrandPool = []mysteryReward{
	{ItemID: "spinreel_pelengas_2017", LabelDE: "Vintage-Rolle Pelengas 2017", IsGrand: true},
	{ItemID: "spinreel_pelengas_2025", LabelDE: "Vintage-Rolle Pelengas 2025", IsGrand: true},
	{ItemID: "spinreel_pelengas_2026", LabelDE: "Vintage-Rolle Pelengas 2026", IsGrand: true},
	{ItemID: "bcr_6049", LabelDE: "Event-Rolle Minister CS 60 NY26", IsGrand: true},
	{ItemID: "bcr_5048_nye", LabelDE: "Event-Rolle Neujahr (bcr_5048_nye)", IsGrand: true},
	{ItemID: "spin_6020", LabelDE: "Jubiläums-Stationärrolle (7 Jahre)", IsGrand: true},
	{ItemID: "spin_5150_S8", LabelDE: "Jubiläums-Stationärrolle (8 Jahre)", IsGrand: true},
	{ItemID: "spin_6115_g", LabelDE: "Jubiläums-Stationärrolle (9 Jahre)", IsGrand: true},
	{ItemID: "spin_5995", LabelDE: "Event-Stationärrolle (spin_5995)", IsGrand: true},
	{ItemID: "bcr_5996", LabelDE: "Event-Baitcastrolle (bcr_5996)", IsGrand: true},
	{ItemID: "conv_5994", LabelDE: "Event-Multirolle (conv_5994)", IsGrand: true},
	{ItemID: "spin_10121_SM70L_ny25", LabelDE: "Event-Spinnrute Winter Tale SM70L (2025)", IsGrand: true},
	{ItemID: "spin_10121_SM70L_ny26", LabelDE: "Event-Spinnrute Winter Tale SM70L (2026)", IsGrand: true},
	{ItemID: "cast_10148_CF77XH_NY26", LabelDE: "Event-Castingrute Versa NY26", IsGrand: true},
	{ItemID: "cast_10159_F70HH_nye", LabelDE: "Event-Castingrute Neujahr", IsGrand: true},
	{ItemID: "tele_10174_8g", LabelDE: "Jubiläums-Stipprute 8 m (7 Jahre)", IsGrand: true},
	{ItemID: "tele_10175_5_8", LabelDE: "Jubiläums-Stipprute (8 Jahre)", IsGrand: true},
	{ItemID: "tele_10175_5_9", LabelDE: "Jubiläums-Stipprute (9 Jahre)", IsGrand: true},
	{ItemID: "spin_10252_SF70L", LabelDE: "Jubiläums-Spinnrute SF70L", IsGrand: true},
	{ItemID: "spin_10252_M66UL", LabelDE: "Jubiläums-UL-Spinnrute M66UL", IsGrand: true},
	{ItemID: "spin_10252_M70ML", LabelDE: "Jubiläums-Spinnrute M70ML", IsGrand: true},
	{ItemID: "tele_10254_26", LabelDE: "Neujahrs-Stipprute 2026", IsGrand: true},
}

func cryptoRandIntn(n int) int {
	if n <= 1 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return int(time.Now().UnixNano() % int64(n))
	}
	return int(binary.LittleEndian.Uint64(b[:]) % uint64(n))
}

func rollEventMysteryReward() mysteryReward {
	// 65% Event Boxes & Sets, 15% Event Gear/Drinks, 20% Grand Prize Event Rods & Reels.
	roll := cryptoRandIntn(100)
	switch {
	case roll < 65:
		return eventMysteryBoxesPool[cryptoRandIntn(len(eventMysteryBoxesPool))]
	case roll < 80:
		return eventMysteryExtrasPool[cryptoRandIntn(len(eventMysteryExtrasPool))]
	default:
		return eventMysteryGrandPool[cryptoRandIntn(len(eventMysteryGrandPool))]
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
		case s < 50:
			return 10
		case s < 200:
			return 18
		case s < 800:
			return 35
		case s < 3000:
			return 70
		case s < 10000:
			return 120
		case s < 25000:
			return 200
		default:
			return 300
		}
	}
	if g > 0 {
		pts := int(math.Round(g * 8))
		if pts < 15 {
			pts = 15
		}
		if pts > 350 {
			pts = 350
		}
		return pts
	}
	return 45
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

	msg := ""
	ledgerReason := "Punkte-Shop: " + target.Title
	switch target.ID {
	case "silver_1000":
		if _, err := tx.Exec(`UPDATE profile SET silver = silver + 100000, updated_ts = ? WHERE uid = ?`, nowTs, st.UID); err != nil {
			return st, "", err
		}
		payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": st.UID})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		msg = "+1.000 Silber aufs Konto gutgeschrieben!"
	case "gold_100":
		if _, err := tx.Exec(`UPDATE profile SET gold = gold + 10000, updated_ts = ? WHERE uid = ?`, nowTs, st.UID); err != nil {
			return st, "", err
		}
		payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": st.UID})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		msg = "+100 Gold aufs Konto gutgeschrieben!"
	case "premium_30d":
		addSec := int64(30 * 86400)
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
		msg = "+1 Monat Premium (30 Tage) aktiviert!"
	case "event_mystery_box":
		won := rollEventMysteryReward()
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": st.UID, "item_id": won.ItemID, "qty": 1})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		ledgerReason = fmt.Sprintf("Event-Überraschung: %s (%s)", won.LabelDE, won.ItemID)
		if won.IsGrand {
			msg = fmt.Sprintf("🎉 HAUPTGEWINN! %s direkt ins Inventar gesendet!", won.LabelDE)
		} else {
			msg = fmt.Sprintf("🎁 Überraschung gezogen: %s direkt ins Inventar gesendet!", won.LabelDE)
		}
	}

	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, -target.Cost, ledgerReason, nowTs); err != nil {
		return st, "", err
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
