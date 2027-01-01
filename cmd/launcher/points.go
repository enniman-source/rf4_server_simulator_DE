package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/binary"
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
	spotFinderPassCost   = 30
	initialWelcomePoints = 20
	sandboxUnlockCode    = "rf4SuperAdmin"
	sandboxEventCode     = "rf4TopEvent"
)

type PointLedgerEntry struct {
	ID      int64  `json:"id"`
	Delta   int    `json:"delta"`
	Reason  string `json:"reason"`
	TimeStr string `json:"time_str"`
}

type PointsState struct {
	UID                  int64              `json:"uid"`
	PlayerName           string             `json:"player_name"`
	Balance              int                `json:"balance"`
	SpotPassCost         int                `json:"spot_pass_cost"`
	SpotPassActive       bool               `json:"spot_pass_active"`
	SpotPassRemainingTxt string             `json:"spot_pass_remaining_txt"`
	AdminUnlocked        bool               `json:"admin_unlocked"`
	NewlyEarned          int                `json:"newly_earned"`
	Ledger               []PointLedgerEntry `json:"ledger"`
}

type AdminAuthStatus struct {
	Unlocked       bool `json:"unlocked"`
	EventsUnlocked bool `json:"events_unlocked"`
}

type ShopBundle struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Cost        int    `json:"cost"`
	Icon        string `json:"icon"`
}

type ShopItemOption struct {
	ItemID        string `json:"item_id"`
	NameDE        string `json:"name_de"`
	Kind          string `json:"kind"`
	CategoryTag   string `json:"category_tag,omitempty"`
	EventTag      string `json:"event_tag,omitempty"`
	CostPoints    int    `json:"cost_points"`
	RequiredLevel int    `json:"required_level,omitempty"`
	MaxQty        int    `json:"max_qty,omitempty"`
}

func defaultShopBundles() []ShopBundle {
	return []ShopBundle{
		{ID: "gold_bait_10", Title: "10× Echte Goldköder", Description: "Zufälliges 10er-Pack seltener RF4-Goldköder (z.B. Maulwurfsgrille, Larven, Muschel- & Krebsfleisch)", Cost: 60, Icon: "🪱"},
		{ID: "silver_1000", Title: "+1.000 Silber", Description: "Direkt +1.000 Silber aufs Konto", Cost: 1000, Icon: "🪙"},
		{ID: "event_mystery_box", Title: "Event-Überraschungspaket", Description: "Seltene Event-Ruten, Vintage-Rollen & große Event-Boxen aus allen Weihnachts- & Jubiläums-Events", Cost: 1500, Icon: "🎁"},
		{ID: "premium_30d", Title: "+1 Monat Premium (30 Tage)", Description: "30 Tage Premium-Bonus inkl. täglicher Happy Hour", Cost: 3000, Icon: "👑"},
		{ID: "gold_100", Title: "+100 Gold", Description: "Direkt +100 Gold aufs Konto (besonderes Langzeitziel)", Cost: 5000, Icon: "💰"},
	}
}

type goldBaitItem struct {
	ItemID  string
	LabelDE string
}

var goldBaitsPool = []goldBaitItem{
	{ItemID: "gryllotalpa", LabelDE: "Maulwurfsgrille"},
	{ItemID: "maybug_larva", LabelDE: "Maikäferlarve"},
	{ItemID: "unibeetle_larva", LabelDE: "Nashornkäferlarve"},
	{ItemID: "crab_meat", LabelDE: "Krabbenfleisch"},
	{ItemID: "crawfish_meat", LabelDE: "Flusskrebsfleisch"},
	{ItemID: "unio_crassus", LabelDE: "Flussmuschelfleisch"},
	{ItemID: "bait_dreissena", LabelDE: "Zebramuschelfleisch"},
	{ItemID: "gammarus_fresh", LabelDE: "Bachflohkrebs"},
	{ItemID: "waterbug", LabelDE: "Wasserwanze"},
	{ItemID: "black_leech", LabelDE: "Schwarzer Blutegel"},
	{ItemID: "caviar", LabelDE: "Kaviar"},
	{ItemID: "baitfrog", LabelDE: "Frosch (Köder)"},
	{ItemID: "vypolzok_01", LabelDE: "Tauwurm (Goldpack)"},
	{ItemID: "fb_mussel", LabelDE: "Miesmuschel (Nordmeer)"},
	{ItemID: "fb_scallop", LabelDE: "Jakobsmuschel (Nordmeer)"},
	{ItemID: "fb_squid", LabelDE: "Kalmar (Nordmeer)"},
	{ItemID: "fb_lugworm", LabelDE: "Wattwurm (Nordmeer)"},
	{ItemID: "fb_nereis", LabelDE: "Seeringelwurm (Nordmeer)"},
	{ItemID: "fb_shrimp", LabelDE: "Garnele (Nordmeer)"},
}

func rollGoldBait() goldBaitItem {
	return goldBaitsPool[cryptoRandIntn(len(goldBaitsPool))]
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
	// High-value 1,500-point Event Mystery Box:
	// 60% Grand Prize Event Rods & Vintage Reels, 40% Event Boxes & Sets.
	roll := cryptoRandIntn(100)
	if roll < 60 {
		return eventMysteryGrandPool[cryptoRandIntn(len(eventMysteryGrandPool))]
	}
	return eventMysteryBoxesPool[cryptoRandIntn(len(eventMysteryBoxesPool))]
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
		CREATE TABLE IF NOT EXISTS launcher_spot_pass (
			uid         INTEGER NOT NULL,
			period      INTEGER NOT NULL,
			unlocked_ts REAL    NOT NULL DEFAULT 0,
			PRIMARY KEY(uid, period)
		);
		CREATE TABLE IF NOT EXISTS launcher_weekly_quests (
			uid        INTEGER NOT NULL,
			week_key   TEXT    NOT NULL,
			state_json TEXT    NOT NULL,
			updated_ts REAL    NOT NULL DEFAULT 0,
			PRIMARY KEY(uid, week_key)
		);
		CREATE TABLE IF NOT EXISTS launcher_daily_quests (
			uid        INTEGER NOT NULL,
			day_key    TEXT    NOT NULL,
			state_json TEXT    NOT NULL,
			updated_ts REAL    NOT NULL DEFAULT 0,
			PRIMARY KEY(uid, day_key)
		);
		CREATE TABLE IF NOT EXISTS launcher_login_bonus (
			uid            INTEGER PRIMARY KEY,
			day_count      INTEGER NOT NULL DEFAULT 0,
			last_claim_day TEXT    NOT NULL DEFAULT '',
			cycle          INTEGER NOT NULL DEFAULT 1,
			updated_ts     REAL    NOT NULL DEFAULT 0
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

func (m *Manager) IsEventsUnlocked() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.eventsUnlocked
}

func (m *Manager) setEventsUnlocked(v bool) {
	m.mu.Lock()
	m.eventsUnlocked = v
	m.mu.Unlock()
}

func (m *Manager) GetAdminAuthStatus() AdminAuthStatus {
	return AdminAuthStatus{
		Unlocked:       m.IsAdminUnlocked(),
		EventsUnlocked: m.IsEventsUnlocked(),
	}
}

func (m *Manager) UnlockAdminByCode(code string) (AdminAuthStatus, error) {
	if strings.TrimSpace(code) != sandboxUnlockCode {
		return m.GetAdminAuthStatus(), errors.New("Ungültiger Code")
	}
	m.setAdminUnlocked(true)
	return m.GetAdminAuthStatus(), nil
}

func (m *Manager) UnlockEventsByCode(code string) (AdminAuthStatus, error) {
	if strings.TrimSpace(code) != sandboxEventCode {
		return m.GetAdminAuthStatus(), errors.New("Ungültiger Code")
	}
	m.setEventsUnlocked(true)
	return m.GetAdminAuthStatus(), nil
}

func (m *Manager) LogoutAdmin() AdminAuthStatus {
	m.setAdminUnlocked(false)
	return m.GetAdminAuthStatus()
}

func (m *Manager) LogoutEvents() AdminAuthStatus {
	m.setEventsUnlocked(false)
	return m.GetAdminAuthStatus()
}

func resolveStrictProfileUID(db *sql.DB, requestedUID int64) (int64, string, error) {
	if requestedUID <= 0 {
		return 0, "", errors.New("Kein aktiver Charakter ausgewählt (UID fehlt oder ungültig)")
	}
	var name string
	err := db.QueryRow(`SELECT COALESCE(NULLIF(TRIM(name), ''), printf('uid_%d', uid)) FROM profile WHERE uid = ?`, requestedUID).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", fmt.Errorf("Charakter mit UID %d existiert nicht in profile", requestedUID)
		}
		return 0, "", err
	}
	return requestedUID, name, nil
}

// SyncAndGetPoints credits any newly caught fish from catch_log and returns the player's current PointsState.
func (m *Manager) SyncAndGetPoints(requestedUID int64) (PointsState, error) {
	out := PointsState{
		SpotPassCost:  spotFinderPassCost,
		AdminUnlocked: m.IsAdminUnlocked(),
		Ledger:        []PointLedgerEntry{},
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

	uid, pname, err := resolveStrictProfileUID(db, requestedUID)
	if err != nil {
		return out, err
	}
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
		WHERE id > ? AND uid = ?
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

	now := time.Now()
	period := now.Unix() / spotRotationPeriodSec
	var hasPass int
	_ = db.QueryRow(`SELECT COUNT(*) FROM launcher_spot_pass WHERE uid = ? AND period = ?`, uid, period).Scan(&hasPass)
	out.SpotPassActive = m.IsAdminUnlocked() || hasPass > 0
	out.SpotPassRemainingTxt = formatPassRemaining(now)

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

func formatPassRemaining(now time.Time) string {
	if now.IsZero() {
		now = time.Now()
	}
	period := now.Unix() / spotRotationPeriodSec
	nextEdge := (period + 1) * spotRotationPeriodSec
	remMin := int((nextEdge - now.Unix()) / 60)
	if remMin < 1 {
		remMin = 1
	}
	if remMin >= 60 {
		return fmt.Sprintf("noch %dh %dm", remMin/60, remMin%60)
	}
	return fmt.Sprintf("noch %d Min.", remMin)
}

// HasSpotFinderPass checks whether the player has an active 5-hour Spot-Finder pass
// from purchase time (or has admin mode active).
func (m *Manager) HasSpotFinderPass(requestedUID int64, now time.Time) (bool, string) {
	if now.IsZero() {
		now = time.Now()
	}
	if m.IsAdminUnlocked() {
		return true, "Admin-Modus (immer offen)"
	}
	if !fileExists(m.dbPath) {
		return false, "5h ab Freischaltung"
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return false, "5h ab Freischaltung"
	}
	defer db.Close()

	uid, _, err := resolveStrictProfileUID(db, requestedUID)
	if err != nil {
		return false, ""
	}
	var unlockedTS sql.NullFloat64
	_ = db.QueryRow(`SELECT MAX(unlocked_ts) FROM launcher_spot_pass WHERE uid = ?`, uid).Scan(&unlockedTS)
	if unlockedTS.Valid && unlockedTS.Float64 > 0 {
		remSec := int64(unlockedTS.Float64) + spotRotationPeriodSec - now.Unix()
		if remSec > 0 {
			h := remSec / 3600
			mins := (remSec % 3600) / 60
			if h > 0 {
				return true, fmt.Sprintf("noch %dh %02dm", h, mins)
			}
			if mins < 1 {
				mins = 1
			}
			return true, fmt.Sprintf("noch %dm", mins)
		}
	}
	return false, "5h ab Freischaltung"
}

// UnlockSpotFinderPass unlocks all 18 waters in the Spot-Finder for 5 full hours from purchase time (30 points).
func (m *Manager) UnlockSpotFinderPass(requestedUID int64, now time.Time) (PointsState, error) {
	if now.IsZero() {
		now = time.Now()
	}
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, err
	}
	if m.IsAdminUnlocked() {
		return st, nil
	}
	if active, _ := m.HasSpotFinderPass(st.UID, now); active {
		return st, nil
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return st, err
	}
	defer tx.Rollback()

	nowUnix := now.Unix()
	nowTs := float64(nowUnix)
	// Check inside tx so concurrent clicks cannot double-charge.
	var existingTS sql.NullFloat64
	_ = tx.QueryRow(`SELECT MAX(unlocked_ts) FROM launcher_spot_pass WHERE uid = ?`, st.UID).Scan(&existingTS)
	if existingTS.Valid && existingTS.Float64 > 0 && nowUnix < int64(existingTS.Float64)+spotRotationPeriodSec {
		return st, nil
	}
	if _, err := tx.Exec(`
		INSERT OR REPLACE INTO launcher_spot_pass(uid, period, unlocked_ts)
		VALUES (?, ?, ?)
	`, st.UID, nowUnix, nowTs); err != nil {
		return st, err
	}

	var bal int
	if err := tx.QueryRow(`SELECT balance FROM launcher_points WHERE uid = ?`, st.UID).Scan(&bal); err != nil {
		return st, err
	}
	if bal < spotFinderPassCost {
		return st, fmt.Errorf("Nicht genug Angelpunkte (%d Pkt. vorhanden, benötigt: %d Pkt.). Geh erst ein paar Fische fangen!", bal, spotFinderPassCost)
	}
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance - ?, updated_ts = ? WHERE uid = ?`,
		spotFinderPassCost, nowTs, st.UID); err != nil {
		return st, err
	}
	reason := "Spot-Finder Pass: Alle 18 Gewässer freigeschaltet (5h aktiv)"
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, -spotFinderPassCost, reason, nowTs); err != nil {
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

type itemBundleComponent struct {
	ItemID string `json:"cemjmlpafmc"`
	Qty    int    `json:"ljnnpokapig"`
}

type itemDefMeta struct {
	Category      int
	Kind          string
	RequiredLevel int
	Components    []itemBundleComponent
}

func parseItemAttrs(attrsJSON string) (int, []itemBundleComponent) {
	reqLevel := 1
	var components []itemBundleComponent
	if strings.TrimSpace(attrsJSON) == "" {
		return reqLevel, nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(attrsJSON), &raw); err != nil {
		return reqLevel, nil
	}
	if lvlRaw, ok := raw["dlmaaeecbci"]; ok {
		var lvlFloat float64
		if json.Unmarshal(lvlRaw, &lvlFloat) == nil && int(lvlFloat) > 1 {
			reqLevel = int(lvlFloat)
		}
	}
	if compRaw, ok := raw["nbkhfhenbag"]; ok && string(compRaw) != "null" {
		_ = json.Unmarshal(compRaw, &components)
	}
	return reqLevel, components
}

func isBlockedShopItem(itemID string, category int) bool {
	low := strings.ToLower(strings.TrimSpace(itemID))
	if low == "" || strings.HasPrefix(low, "wallet_") {
		return true
	}
	switch category {
	case 43, // wallet_*
		74, // coupon_*
		75, // internal premium_3d / premium_7d
		76, // level_*_house
		46, // internal groundbait state (feed_amur, feedcompleted)
		48, 49, 50, 51, 53, 54, 81, // internal reel/gear placeholders
		36, 4, 5, 7, 8, 9, 34, 52: // internal workshop parts (blanks, handles, guides, bearings, spools, brakes, knobs, gear mechs)
		return true
	}
	return false
}

func shopItemMaxQty(category int, unitCost int) int {
	switch category {
	case 3, 6, 62, 63, 77, 79: // rods, reels, boats, motors, echo sounders, rod pods
		return 1
	}
	if unitCost >= 1000 {
		return 1
	}
	return 20
}

func (m *Manager) loadItemMetaMap(db *sql.DB) map[string]itemDefMeta {
	metas := map[string]itemDefMeta{}
	loadFrom := func(d *sql.DB) {
		if d == nil {
			return
		}
		rows, err := d.Query(`SELECT item_id, COALESCE(category, 0), COALESCE(kind, ''), COALESCE(attrs_json, '{}') FROM item_def`)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id, kind, attrs string
			var cat int
			if err := rows.Scan(&id, &cat, &kind, &attrs); err == nil {
				reqLvl, comps := parseItemAttrs(attrs)
				metas[id] = itemDefMeta{
					Category:      cat,
					Kind:          kind,
					RequiredLevel: reqLvl,
					Components:    comps,
				}
			}
		}
	}
	staticPath := filepath.Join(m.root, "server_data", "static.sqlite3")
	if fileExists(staticPath) {
		if sdb, err := openReadOnlyDB(staticPath); err == nil {
			loadFrom(sdb)
			_ = sdb.Close()
		}
	}
	loadFrom(db)
	return metas
}

func (m *Manager) loadItemPointPrices() map[string]int {
	return m.loadItemPointPricesWithDB(nil)
}

func (m *Manager) loadItemPointPricesWithDB(userDB *sql.DB) map[string]int {
	prices := map[string]int{}
	rawCosts := map[string][2]float64{} // [0]=silverCents, [1]=goldCents

	collectFromDB := func(d *sql.DB) {
		if d == nil {
			return
		}
		// 1. Primary source: shop_item (official shelf prices; preserves silver where item_price may have silver=0).
		if rows, err := d.Query(`SELECT item_id, COALESCE(MIN(NULLIF(silver, 0)), 0), COALESCE(MIN(NULLIF(gold, 0)), 0) FROM shop_item GROUP BY item_id`); err == nil {
			for rows.Next() {
				var id string
				var silver, gold float64
				if err := rows.Scan(&id, &silver, &gold); err == nil && (silver > 0 || gold > 0) {
					rawCosts[id] = [2]float64{silver, gold}
				}
			}
			rows.Close()
		}
		// 2. Fallback source: item_price ONLY if shop_item had neither silver nor gold.
		if rows, err := d.Query(`SELECT item_id, COALESCE(silver, 0), COALESCE(gold, 0) FROM item_price`); err == nil {
			for rows.Next() {
				var id string
				var silver, gold float64
				if err := rows.Scan(&id, &silver, &gold); err == nil && (silver > 0 || gold > 0) {
					if cur, ok := rawCosts[id]; !ok || (cur[0] == 0 && cur[1] == 0) {
						rawCosts[id] = [2]float64{silver, gold}
					}
				}
			}
			rows.Close()
		}
	}

	staticPath := filepath.Join(m.root, "server_data", "static.sqlite3")
	if fileExists(staticPath) {
		if sdb, err := openReadOnlyDB(staticPath); err == nil {
			collectFromDB(sdb)
			_ = sdb.Close()
		}
	}
	collectFromDB(userDB)

	for id, sg := range rawCosts {
		if c := computeItemPointCost(sg[0], sg[1]); c > 0 {
			prices[id] = c
		}
	}

	metas := m.loadItemMetaMap(userDB)

	// 3. Resolve set/box component sums so sets/boxes are priced fairly and never cheaper than their components.
	var resolvePrice func(id string, depth int) int
	resolvePrice = func(id string, depth int) int {
		if depth > 6 {
			return prices[id]
		}
		direct := prices[id]
		meta, ok := metas[id]
		if !ok || len(meta.Components) == 0 {
			return direct
		}
		compSum := 0
		for _, comp := range meta.Components {
			if comp.ItemID == "" || comp.Qty <= 0 {
				continue
			}
			unit := resolvePrice(comp.ItemID, depth+1)
			if unit <= 0 {
				unit = 50
			}
			compSum += unit * comp.Qty
		}
		if compSum > direct {
			return compSum
		}
		return direct
	}
	for id, meta := range metas {
		if len(meta.Components) > 0 {
			if resolved := resolvePrice(id, 0); resolved > 0 {
				prices[id] = resolved
			}
		}
	}

	// 4. Category medians for unpriced event/catalog items.
	catVals := map[int][]int{}
	for id, meta := range metas {
		if p := prices[id]; p > 0 {
			catVals[meta.Category] = append(catVals[meta.Category], p)
		}
	}
	catMedian := map[int]int{}
	for cat, vals := range catVals {
		sort.Ints(vals)
		med := vals[len(vals)/2]
		if med < 50 {
			med = 50
		}
		catMedian[cat] = med
	}
	for id, meta := range metas {
		if prices[id] > 0 || isBlockedShopItem(id, meta.Category) {
			continue
		}
		if med := catMedian[meta.Category]; med > 0 {
			prices[id] = med
			continue
		}
		switch meta.Category {
		case 73: // gift bags / event boxes
			prices[id] = 250
		case 72, 82: // event cups / card decks
			prices[id] = 150
		case 3, 6, 62, 63, 77, 79: // equipment
			prices[id] = 500
		default:
			prices[id] = 50
		}
	}

	return prices
}

func computeItemPointCost(silverCents, goldCents float64) int {
	// static.sqlite3 stores silver/gold in cents (100 = 1.00).
	// Binding conversion rates: 1 Silver = 1 Point (1000 Silver = 1000 Pts), 1 Gold = 50 Points (100 Gold = 5000 Pts).
	silverPts := 0
	if silverCents > 0 {
		silverPts = int(math.Round(silverCents / 100.0))
		if silverPts < 1 {
			silverPts = 1
		}
	}
	goldPts := 0
	if goldCents > 0 {
		goldPts = int(math.Round((goldCents / 100.0) * 50.0))
		if goldPts < 1 {
			goldPts = 1
		}
	}
	if silverPts > goldPts {
		return silverPts
	}
	return goldPts
}

func (m *Manager) SearchPointShopItems(query string, limit int) ([]ShopItemOption, error) {
	queries := expandSearchQueries(query)
	if len(queries) == 0 || len(queries[0]) < 2 {
		return []ShopItemOption{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 150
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
	priceMap := m.loadItemPointPricesWithDB(db)

	rows, err := db.Query(`SELECT item_id, COALESCE(category, 0), COALESCE(kind, ''), COALESCE(brand, ''), COALESCE(attrs_json, '{}') FROM item_def ORDER BY item_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type scoredShop struct {
		opt   ShopItemOption
		score int
	}
	matches := []scoredShop{}
	for rows.Next() {
		var id, kind, brand, attrs string
		var cat int
		if err := rows.Scan(&id, &cat, &kind, &brand, &attrs); err != nil {
			continue
		}
		if isBlockedShopItem(id, cat) {
			continue
		}
		name, catTag, evTag, hay := resolveLauncherItemMeta(id, cat, kind, brand, attrs, deNames, enNames)
		if matchesAnySearchQuery(hay, queries) {
			cost := priceMap[id]
			if cost <= 0 {
				cost = 50
			}
			reqLvl, _ := parseItemAttrs(attrs)
			matches = append(matches, scoredShop{
				opt: ShopItemOption{
					ItemID:        id,
					NameDE:        name,
					Kind:          kind,
					CategoryTag:   catTag,
					EventTag:      evTag,
					CostPoints:    cost,
					RequiredLevel: reqLvl,
					MaxQty:        shopItemMaxQty(cat, cost),
				},
				score: itemSearchPriority(name, id, cat, queries),
			})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].opt.NameDE < matches[j].opt.NameDE
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]ShopItemOption, len(matches))
	for i := range matches {
		out[i] = matches[i].opt
	}
	return out, nil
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
	case "gold_bait_10":
		won := rollGoldBait()
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": st.UID, "item_id": won.ItemID, "qty": 10})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return st, "", err
		}
		ledgerReason = fmt.Sprintf("Goldköder-Pack: 10× %s (%s)", won.LabelDE, won.ItemID)
		msg = fmt.Sprintf("🪱 10× %s direkt ins Inventar gesendet!", won.LabelDE)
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
	st, err := m.SyncAndGetPoints(requestedUID)
	if err != nil {
		return st, "", err
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	var cat int
	var kind, attrsJSON string
	if err := db.QueryRow(`SELECT COALESCE(category, 0), COALESCE(kind, ''), COALESCE(attrs_json, '{}') FROM item_def WHERE item_id = ?`, itemID).
		Scan(&cat, &kind, &attrsJSON); err != nil {
		return st, "", fmt.Errorf("Item '%s' existiert nicht im Katalog", itemID)
	}
	if isBlockedShopItem(itemID, cat) {
		return st, "", fmt.Errorf("Item '%s' ist ein internes System-Item und nicht im Shop kaufbar", itemID)
	}

	reqLevel, _ := parseItemAttrs(attrsJSON)
	playerLevel := 1
	_ = db.QueryRow(`SELECT COALESCE(level, 1) FROM profile WHERE uid = ?`, st.UID).Scan(&playerLevel)
	if playerLevel < reqLevel {
		return st, "", fmt.Errorf("Level %d erforderlich (dein Charakter hat Level %d)", reqLevel, playerLevel)
	}

	priceMap := m.loadItemPointPricesWithDB(db)
	unitCost := priceMap[itemID]
	if unitCost <= 0 {
		unitCost = 50
	}
	maxQty := shopItemMaxQty(cat, unitCost)
	if qty > int64(maxQty) {
		return st, "", fmt.Errorf("Für '%s' sind maximal %d Stück pro Kauf zulässig", rewardItemLabelDE(itemID), maxQty)
	}

	totalCost := unitCost * int(qty)
	if st.Balance < totalCost {
		return st, "", fmt.Errorf("Nicht genug Angelpunkte (%d vorhanden, benötigt: %d Pkt.)", st.Balance, totalCost)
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
