package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// --- Verified Shop Consumables (hooks, braided lines, floats — NO rods/reels) ---

type consumableItem struct {
	ItemID  string
	LabelDE string
	Qty     int64
}

var shopConsumablesPool = []consumableItem{
	{ItemID: "c_hook_20715", LabelDE: "Qualitäts-Angelhaken (Simmons)", Qty: 1},
	{ItemID: "c_hook_20718", LabelDE: "Karpfen-/Grundhaken (Simmons)", Qty: 1},
	{ItemID: "c_hook_20722", LabelDE: "Starke Allround-Haken (Simmons)", Qty: 1},
	{ItemID: "c_hook_20725", LabelDE: "Profi-Einzelhaken (APX)", Qty: 1},
	{ItemID: "braid_15006", LabelDE: "Geflochtene Schnur (Express)", Qty: 1},
	{ItemID: "braid_15012", LabelDE: "Geflochtene Schnur Mittel (Express)", Qty: 1},
	{ItemID: "braid_15018", LabelDE: "Geflochtene Schnur Stark (Express)", Qty: 1},
	{ItemID: "braid_15024", LabelDE: "Geflochtene Schnur Schwer (Express)", Qty: 1},
	{ItemID: "m_float_25180", LabelDE: "Match-Pose (Simmons)", Qty: 1},
	{ItemID: "m_float_25182", LabelDE: "Leucht-Pose (Simmons)", Qty: 1},
	{ItemID: "m_float_25184", LabelDE: "Waggler-Pose (Simmons)", Qty: 1},
	{ItemID: "hvz_waggler_gl", LabelDE: "Leucht-Waggler Grün (Van Zandt)", Qty: 1},
	{ItemID: "hvz_waggler_yl", LabelDE: "Leucht-Waggler Gelb (Van Zandt)", Qty: 1},
	{ItemID: "float_ny25_1", LabelDE: "Festliche Neujahrs-Pose", Qty: 1},
}

// Pure consumable rewards from Christmas Fair & Anniversary Events (NO rods, NO reels!).
var questConsumableRewardsPool = []consumableItem{
	// Weihnachtsmarkt Essen & Getränke
	{ItemID: "christmas_dish", LabelDE: "Teller Fischsuppe (Weihnachtsmarkt)", Qty: 3},
	{ItemID: "christmas_pancakes", LabelDE: "Pfannkuchen mit Kaviar (Weihnachtsmarkt)", Qty: 3},
	{ItemID: "fishcookie", LabelDE: "Ingwerplätzchen-Fisch (Weihnachtsmarkt)", Qty: 5},
	{ItemID: "chocofish_1", LabelDE: "Schokoladenfisch Blau (Weihnachtsmarkt)", Qty: 4},
	{ItemID: "chocofish_2", LabelDE: "Schokoladenfisch Rot (Weihnachtsmarkt)", Qty: 4},
	{ItemID: "chocofish_3", LabelDE: "Schokoladenfisch Grün (Weihnachtsmarkt)", Qty: 4},
	{ItemID: "chocolate_santa25", LabelDE: "Schokoladen-Weihnachtsmann", Qty: 3},
	{ItemID: "christmas_cup", LabelDE: "Tasse Weihnachtstee", Qty: 5},
	{ItemID: "bublik", LabelDE: "Weihnachtsmarkt-Bagel", Qty: 5},
	{ItemID: "kvas_bottle", LabelDE: "Klassischer Kwas", Qty: 4},
	{ItemID: "kvarta_bot_g", LabelDE: "Jubiläums-Kwas (Kvarta)", Qty: 3},
	{ItemID: "big_coffee_can26", LabelDE: "Große Kaffee-Dose (Neujahr 2026)", Qty: 1},
	{ItemID: "ab_tea_can_g", LabelDE: "Frühstückstee-Dose (9 Jahre)", Qty: 1},
	{ItemID: "rd_ice_vine26", LabelDE: "Kuban Eiswein 2026", Qty: 2},
	{ItemID: "barrel_honey", LabelDE: "Fass gereifter Honig", Qty: 1},
	// Event-Verbrauchsboxen (Schnüre, Haken, Posen, Getränke, Schokolade — keine Ruten/Rollen)
	{ItemID: "pom_mono_box_8", LabelDE: "Pomor Klassik-Schnur-Box", Qty: 1},
	{ItemID: "pom_mono_box_g", LabelDE: "Pomor Schnur-Set (9 Jahre)", Qty: 1},
	{ItemID: "fluoro_nys_pack25", LabelDE: "Fluorocarbon-Set (Neujahr 2025)", Qty: 1},
	{ItemID: "hook_box_ny25", LabelDE: "Happy Hook CL-13 Haken-Box", Qty: 1},
	{ItemID: "float_set_ny25", LabelDE: "Festive Lamp Posen-Set", Qty: 1},
	{ItemID: "waggler_box_g", LabelDE: "Waggler-Box (9 Jahre)", Qty: 1},
	{ItemID: "hvz_feeder_bell_box_g", LabelDE: "Feeder-Glöckchen-Box (9 Jahre)", Qty: 1},
	{ItemID: "hotbev_set_ny25", LabelDE: "Thermoskannen-Set (Neujahr)", Qty: 1},
	{ItemID: "lim_ny25_pack_6", LabelDE: "Neujahrs-Limonade 6er-Box", Qty: 1},
	{ItemID: "var_hny26_box", LabelDE: "Kyozh Johannisbeer-Box (2026)", Qty: 1},
	{ItemID: "pb_m_choc_pack1026", LabelDE: "Metropolia Milchschokolade-Box", Qty: 1},
	{ItemID: "pb_d_choc_pack1026", LabelDE: "Metropolia Zartbitter-Box", Qty: 1},
	{ItemID: "pm_medovuha_alcfree_pack6g", LabelDE: "Honigwein-Box Alkoholfrei", Qty: 1},
	{ItemID: "kvarta_pack6_g", LabelDE: "Kvarta Kwas 6er-Box", Qty: 1},
	{ItemID: "lr_dr_pack_6g", LabelDE: "Lesorub Kwas 6er-Box", Qty: 1},
}

func rollShopConsumable() consumableItem {
	return shopConsumablesPool[cryptoRandIntn(len(shopConsumablesPool))]
}

func rollQuestConsumableReward() consumableItem {
	return questConsumableRewardsPool[cryptoRandIntn(len(questConsumableRewardsPool))]
}

// --- Reward bundle helper (Silver, Gold, Premium Days, Happy Hour Min, Points, Items) ---

type QuestRewardSpec struct {
	Silver        int    `json:"silver,omitempty"`
	Gold          int    `json:"gold,omitempty"`
	PremiumDays   int    `json:"premium_days,omitempty"`
	HappyHourMin  int    `json:"happy_hour_min,omitempty"`
	Points        int    `json:"points,omitempty"`
	GoldBaitQty   int    `json:"gold_bait_qty,omitempty"`
	ShopCons      bool   `json:"shop_cons,omitempty"`
	EventConsBox  bool   `json:"event_cons_box,omitempty"`
	SummaryDE     string `json:"summary_de"`
	ClaimedDetail string `json:"claimed_detail,omitempty"`
}

func addHappyHourMinutesTx(tx *sql.Tx, uid int64, minutes int, now time.Time) error {
	if minutes <= 0 {
		return nil
	}
	nowUnix := now.Unix()
	nowTs := float64(nowUnix)
	// Ensure happy_hour_enabled = 1 in tunables so the bonus immediately applies in-game.
	if _, err := tx.Exec(`
		INSERT INTO tunables(key, value, updated_by, updated_ts)
		VALUES ('happy_hour_enabled', '1', 'launcher_quest', ?)
		ON CONFLICT(key) DO UPDATE SET value = '1', updated_ts = excluded.updated_ts
	`, nowTs); err != nil {
		return err
	}
	// Ensure player has Premium entitlement for at least the Happy Hour duration (+1h buffer),
	// because HappyHourEntitled requires active membership.
	var memType, memExp int64
	_ = tx.QueryRow(`SELECT COALESCE(membership,0), COALESCE(membership_exp,0) FROM profile WHERE uid = ?`, uid).Scan(&memType, &memExp)
	minExp := nowUnix + int64(minutes+60)*60
	if memType != 2 && (memType != 1 || memExp < minExp) {
		if _, err := tx.Exec(`UPDATE profile SET membership = 1, membership_exp = ?, updated_ts = ? WHERE uid = ?`, minExp, nowTs, uid); err != nil {
			return err
		}
	}
	// Match gameserver happyHourZone (Asia/Shanghai = UTC+8).
	hhZone := time.FixedZone("Asia/Shanghai", 8*3600)
	today := now.In(hhZone).Format("2006-01-02")
	deltaMillis := int64(minutes) * 60 * 1000
	nowMillis := now.UnixMilli()

	// Check whether happy_hour_state has the bonus_millis column (migration 00159+).
	hasBonusCol := false
	if cols, err := tx.Query(`PRAGMA table_info(happy_hour_state)`); err == nil {
		for cols.Next() {
			var cid, notnull, pk int
			var name, ctype string
			var dflt sql.NullString
			if cols.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil && name == "bonus_millis" {
				hasBonusCol = true
			}
		}
		cols.Close()
	}

	var curDay string
	var curUsed int64
	err := tx.QueryRow(`SELECT local_day, used_millis FROM happy_hour_state WHERE uid = ?`, uid).Scan(&curDay, &curUsed)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && curDay != today) {
		if hasBonusCol {
			_, err = tx.Exec(`
				INSERT INTO happy_hour_state(uid, local_day, used_millis, bonus_millis, last_tick, session_key, active, started)
				VALUES (?, ?, 0, ?, ?, '', 0, 0)
				ON CONFLICT(uid) DO UPDATE SET
					local_day = excluded.local_day,
					used_millis = 0,
					bonus_millis = excluded.bonus_millis,
					last_tick = excluded.last_tick,
					active = 0,
					started = 0
			`, uid, today, deltaMillis, nowMillis)
			return err
		}
		_, err = tx.Exec(`
			INSERT INTO happy_hour_state(uid, local_day, used_millis, last_tick, session_key, active, started)
			VALUES (?, ?, 0, ?, '', 0, 0)
			ON CONFLICT(uid) DO UPDATE SET
				local_day = excluded.local_day,
				used_millis = 0,
				last_tick = excluded.last_tick,
				active = 0,
				started = 0
		`, uid, today, nowMillis)
		return err
	}
	if err != nil {
		return err
	}
	// Never let used_millis go negative (violates CHECK(used_millis >= 0))!
	if hasBonusCol {
		_, err = tx.Exec(`UPDATE happy_hour_state SET bonus_millis = COALESCE(bonus_millis, 0) + ? WHERE uid = ?`, deltaMillis, uid)
		return err
	}
	_, err = tx.Exec(`UPDATE happy_hour_state SET used_millis = MAX(0, used_millis - ?) WHERE uid = ?`, deltaMillis, uid)
	return err
}

func applyRewardBundleTx(tx *sql.Tx, uid int64, r QuestRewardSpec, ledgerPrefix string, now time.Time) (string, error) {
	nowTs := float64(now.Unix())
	parts := []string{}
	needRefresh := false

	if r.Silver > 0 {
		if _, err := tx.Exec(`UPDATE profile SET silver = silver + ?, updated_ts = ? WHERE uid = ?`, int64(r.Silver)*100, nowTs, uid); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("+%d Silber", r.Silver))
		needRefresh = true
	}
	if r.Gold > 0 {
		if _, err := tx.Exec(`UPDATE profile SET gold = gold + ?, updated_ts = ? WHERE uid = ?`, int64(r.Gold)*100, nowTs, uid); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("+%d Gold", r.Gold))
		needRefresh = true
	}
	if r.PremiumDays > 0 {
		var curType, curExp int64
		_ = tx.QueryRow(`SELECT COALESCE(membership,0), COALESCE(membership_exp,0) FROM profile WHERE uid = ?`, uid).Scan(&curType, &curExp)
		if curType != 2 {
			base := now.Unix()
			if curExp > base {
				base = curExp
			}
			if _, err := tx.Exec(`UPDATE profile SET membership = 1, membership_exp = ?, updated_ts = ? WHERE uid = ?`,
				base+int64(r.PremiumDays)*86400, nowTs, uid); err != nil {
				return "", err
			}
			needRefresh = true
		}
		parts = append(parts, fmt.Sprintf("+%d Tage Premium", r.PremiumDays))
	}
	if r.HappyHourMin > 0 {
		if err := addHappyHourMinutesTx(tx, uid, r.HappyHourMin, now); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("+%d Min. Happy Hour", r.HappyHourMin))
		needRefresh = true
	}
	if r.Points > 0 {
		if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance + ?, updated_ts = ? WHERE uid = ?`, r.Points, nowTs, uid); err != nil {
			return "", err
		}
		if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
			uid, r.Points, ledgerPrefix, nowTs); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("+%d Angelpunkte", r.Points))
	}
	if r.GoldBaitQty > 0 {
		won := rollGoldBait()
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": uid, "item_id": won.ItemID, "qty": r.GoldBaitQty})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%d× %s", r.GoldBaitQty, won.LabelDE))
	}
	if r.ShopCons {
		won := rollShopConsumable()
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": uid, "item_id": won.ItemID, "qty": won.Qty})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%d× %s", won.Qty, won.LabelDE))
	}
	if r.EventConsBox {
		won := rollQuestConsumableReward()
		payload, _ := json.Marshal(map[string]any{"op": "grant_item", "uid": uid, "item_id": won.ItemID, "qty": won.Qty})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("🎁 %d× %s", won.Qty, won.LabelDE))
	}
	if needRefresh {
		payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": uid})
		if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
			return "", err
		}
	}
	return strings.Join(parts, " · "), nil
}

// --- Weekly 3-Stage Procedural Casual Quest Chain ---

type QuestObjective struct {
	LabelDE    string   `json:"label_de"`
	FishKeys   []string `json:"fish_keys,omitempty"`  // empty = any fish species
	LocLevel   string   `json:"loc_level,omitempty"`  // optional water level_key filter
	WaterDE    string   `json:"water_de,omitempty"`   // display badge for LocLevel
	TackleCat  int      `json:"tackle_cat,omitempty"` // optional method filter: 1=Pose, 2=Spinn, 3=Grund
	MethodDE   string   `json:"method_de,omitempty"`  // display badge for TackleCat
	MinGrade   int      `json:"min_grade,omitempty"`
	MinWeightG int      `json:"min_weight_g,omitempty"`
	Target     int      `json:"target"`
	Current    int      `json:"current"`
	Done       bool     `json:"done"`
}

type WeeklyQuestStage struct {
	Stage       int              `json:"stage"` // 1, 2, 3
	TemplateKey string           `json:"template_key,omitempty"`
	Title       string           `json:"title"`
	Subtitle    string           `json:"subtitle"`
	Objectives  []QuestObjective `json:"objectives"`
	Reward      QuestRewardSpec  `json:"reward"`
	StartedTS   float64          `json:"started_ts"`
	Unlocked    bool             `json:"unlocked"`
	Completed   bool             `json:"completed"`
	Claimed     bool             `json:"claimed"`
	Rerolled    bool             `json:"rerolled,omitempty"`
}

type WeeklyQuestSeriesState struct {
	UID                int64              `json:"uid"`
	PlayerLevel        int                `json:"player_level,omitempty"`
	WeekKey            string             `json:"week_key"`
	SeriesNumber       int                `json:"series_number"`
	Stages             []WeeklyQuestStage `json:"stages"`
	RecentKeys         []string           `json:"recent_keys,omitempty"`
	SeriesBonus        QuestRewardSpec    `json:"series_bonus"`
	SeriesBonusReady   bool               `json:"series_bonus_ready"`
	SeriesBonusClaimed bool               `json:"series_bonus_claimed"`
	CanStartNewSeries  bool               `json:"can_start_new_series"`
}

type questSpeciesGroup struct {
	Key        string
	LabelDE    string
	FishKeys   []string
	MinLevel   int
	MinTarget  int
	MaxTarget  int
	TackleHint int // 0=any, 1=Pose, 2=Spinn, 3=Grund
}

type questWaterTheme struct {
	Key      string
	LocLevel string
	WaterDE  string
	MinLevel int
	Title    string
	Subtitle string
	Groups   []questSpeciesGroup
}

// All fish_key values below are verified against fish_paint (enabled=1) in data/rf4server.db.
var stage1SpeciesPool = []questSpeciesGroup{
	{Key: "roach", LabelDE: "Rotauge", FishKeys: []string{"c.roach", "syb_roach", "taran", "vobla"}, MinLevel: 1, MinTarget: 4, MaxTarget: 7},
	{Key: "crucian", LabelDE: "Karausche oder Giebel", FishKeys: []string{"crucian", "c.carp"}, MinLevel: 1, MinTarget: 4, MaxTarget: 7},
	{Key: "bream", LabelDE: "Brasse", FishKeys: []string{"bream", "e_bream", "b_bream"}, MinLevel: 1, MinTarget: 2, MaxTarget: 4, TackleHint: 3},
	{Key: "sbream", LabelDE: "Güster", FishKeys: []string{"s.bream"}, MinLevel: 1, MinTarget: 3, MaxTarget: 5},
	{Key: "tench", LabelDE: "Schleie", FishKeys: []string{"tench", "g_tench", "kw_tench"}, MinLevel: 1, MinTarget: 1, MaxTarget: 2},
	{Key: "rudd", LabelDE: "Rotfeder", FishKeys: []string{"rudd"}, MinLevel: 22, MinTarget: 2, MaxTarget: 4, TackleHint: 1},
	{Key: "bleak", LabelDE: "Ukelei (Laube)", FishKeys: []string{"c_bleak"}, MinLevel: 1, MinTarget: 5, MaxTarget: 9, TackleHint: 1},
	{Key: "perch", LabelDE: "Barsch", FishKeys: []string{"perch"}, MinLevel: 1, MinTarget: 3, MaxTarget: 5, TackleHint: 2},
	{Key: "chub_orfe", LabelDE: "Döbel oder Aland", FishKeys: []string{"e.chub", "s.orfe"}, MinLevel: 1, MinTarget: 2, MaxTarget: 4},
	{Key: "ruffe_gudgeon", LabelDE: "Kaulbarsch oder Gründling", FishKeys: []string{"ruffe", "ruffe_n", "gudgeon"}, MinLevel: 1, MinTarget: 2, MaxTarget: 4, TackleHint: 3},
	{Key: "frog", LabelDE: "Grasfrosch", FishKeys: []string{"frog"}, MinLevel: 1, MinTarget: 1, MaxTarget: 2, TackleHint: 1},
	{Key: "elk_bass", LabelDE: "Schwarzbarsch (Elk Lake)", FishKeys: []string{"lm_b_bass", "sm_bass"}, MinLevel: 1, MinTarget: 2, MaxTarget: 4, TackleHint: 2},
}

var stage2SpeciesPool = []questSpeciesGroup{
	{Key: "carp_mix", LabelDE: "Karpfen (Schuppen-/Spiegel-/Leder-)", FishKeys: []string{"carp", "m_carp", "l_carp", "r_carp", "n_carp", "common_carp"}, MinLevel: 1, MinTarget: 2, MaxTarget: 4, TackleHint: 3},
	{Key: "amur_carp", LabelDE: "Gras-/Schwarzer Amur oder Karpfen", FishKeys: []string{"g_carp", "b_carp", "carp", "m_carp", "common_carp"}, MinLevel: 12, MinTarget: 2, MaxTarget: 4, TackleHint: 3},
	{Key: "pike", LabelDE: "Hecht", FishKeys: []string{"n.pike"}, MinLevel: 12, MinTarget: 2, MaxTarget: 3, TackleHint: 2},
	{Key: "zander_burbot", LabelDE: "Zander oder Quappe", FishKeys: []string{"e.pikeperch", "burbot"}, MinLevel: 16, MinTarget: 1, MaxTarget: 3, TackleHint: 2},
	{Key: "roach_rudd_orfe", LabelDE: "Rotauge, Rotfeder oder Aland", FishKeys: []string{"c.roach", "rudd", "s.orfe"}, MinLevel: 1, MinTarget: 4, MaxTarget: 7, TackleHint: 1},
	{Key: "bream_sbream_float", LabelDE: "Güster, Brasse oder Karausche", FishKeys: []string{"s.bream", "bream", "crucian"}, MinLevel: 1, MinTarget: 3, MaxTarget: 6, TackleHint: 1},
	{Key: "asp_chub", LabelDE: "Rapfen oder Döbel", FishKeys: []string{"asp", "e.chub"}, MinLevel: 12, MinTarget: 2, MaxTarget: 4, TackleHint: 2},
	{Key: "trout_grayling", LabelDE: "Forelle oder Äsche", FishKeys: []string{"riv_brown_trout", "riv_rb_trout", "sevan_trout", "a_grayling", "os_grayling", "zs_grayling"}, MinLevel: 12, MinTarget: 2, MaxTarget: 4, TackleHint: 2},
	{Key: "char_palia", LabelDE: "Saibling, Palia oder Stint", FishKeys: []string{"a_char", "palia_lud", "gc_smelt"}, MinLevel: 30, MinTarget: 2, MaxTarget: 3, TackleHint: 2},
	{Key: "barbel", LabelDE: "Barbe oder Kurzbarsch-Barbe", FishKeys: []string{"c_barbel", "sh_barbel"}, MinLevel: 30, MinTarget: 1, MaxTarget: 3, TackleHint: 3},
	{Key: "bream_big", LabelDE: "Brasse oder Güster", FishKeys: []string{"bream", "e_bream", "b_bream", "s.bream"}, MinLevel: 1, MinTarget: 4, MaxTarget: 7, TackleHint: 3},
	{Key: "tench_crucian", LabelDE: "Schleie oder Karausche", FishKeys: []string{"tench", "g_tench", "kw_tench", "crucian", "c.carp"}, MinLevel: 1, MinTarget: 3, MaxTarget: 5},
	{Key: "sturgeon_sterlet", LabelDE: "Sterlet oder Russischer Stör", FishKeys: []string{"sterlet", "r_sturgeon"}, MinLevel: 30, MinTarget: 1, MaxTarget: 2, TackleHint: 3},
	{Key: "koi_copper", LabelDE: "Koi- oder Spiegelkarpfen", FishKeys: []string{"hi_utsri", "kohaku", "karasekarp", "m_carp", "l_carp"}, MinLevel: 30, MinTarget: 2, MaxTarget: 3, TackleHint: 3},
	{Key: "salmon_east", LabelDE: "Lachs oder Lenok", FishKeys: []string{"a_salmon", "l_salmon", "keta", "nerka", "gorbusha", "lenok_o"}, MinLevel: 30, MinTarget: 2, MaxTarget: 3, TackleHint: 2},
	{Key: "marine_fish", LabelDE: "Dorsch, Köhler, Lumb oder Schellfisch", FishKeys: []string{"atl_cod", "coalfish", "menek", "piksha"}, MinLevel: 34, MinTarget: 3, MaxTarget: 5},
}

// filterQuestPoolByLocFish ensures every procedural quest group has at least one
// target species present in loc_fish for an unlocked water at playerLevel.
func filterQuestPoolByLocFish(db *sql.DB, pool []questSpeciesGroup, playerLevel int) []questSpeciesGroup {
	if db == nil {
		return pool
	}
	unlocked := make([]string, 0, len(AllWaters))
	for _, w := range AllWaters {
		if w.Level <= playerLevel {
			unlocked = append(unlocked, w.Loc)
		}
	}
	if len(unlocked) == 0 {
		return pool
	}
	avail := map[string]bool{}
	placeholders := strings.Repeat("?,", len(unlocked))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, len(unlocked))
	for i, loc := range unlocked {
		args[i] = loc
	}
	rows, err := db.Query(`SELECT DISTINCT fish_key FROM loc_fish WHERE loc IN (`+placeholders+`)`, args...)
	if err != nil {
		return pool
	}
	defer rows.Close()
	for rows.Next() {
		var fk string
		if rows.Scan(&fk) == nil {
			avail[fk] = true
		}
	}
	if len(avail) == 0 {
		return pool
	}
	out := make([]questSpeciesGroup, 0, len(pool))
	for _, g := range pool {
		ok := false
		for _, fk := range g.FishKeys {
			if avail[fk] {
				ok = true
				break
			}
		}
		if ok {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return pool
	}
	return out
}

var questWaterThemes = []questWaterTheme{
	{
		Key: "water_mosquito", LocLevel: "level_001_lake", WaterDE: "Moskitosee", MinLevel: 1,
		Title: "Moskitosee-Feierabend", Subtitle: "Klassiker-Tour am Moskitosee — Pose oder Grundrute",
		Groups: []questSpeciesGroup{
			{Key: "m_roach", LabelDE: "Rotauge", FishKeys: []string{"c.roach"}, MinTarget: 3, MaxTarget: 6},
			{Key: "m_crucian", LabelDE: "Karausche oder Giebel", FishKeys: []string{"crucian", "c.carp"}, MinTarget: 3, MaxTarget: 5},
			{Key: "m_tench", LabelDE: "Schleie oder Barsch", FishKeys: []string{"tench", "perch", "s.orfe"}, MinTarget: 1, MaxTarget: 3},
		},
	},
	{
		Key: "water_winding", LocLevel: "level_002_kirzah_river", WaterDE: "Windenbach", MinLevel: 1,
		Title: "Strömung am Windenbach", Subtitle: "Abwechslungsreiche Fluss-Session am Windenbach",
		Groups: []questSpeciesGroup{
			{Key: "w_chub", LabelDE: "Döbel oder Aland", FishKeys: []string{"e.chub", "s.orfe"}, MinTarget: 2, MaxTarget: 4},
			{Key: "w_ruffe", LabelDE: "Kaulbarsch, Gründling oder Rotauge", FishKeys: []string{"ruffe", "gudgeon", "c.roach"}, MinTarget: 3, MaxTarget: 5},
			{Key: "w_bream", LabelDE: "Brasse oder Güster", FishKeys: []string{"bream", "s.bream"}, MinTarget: 2, MaxTarget: 4},
		},
	},
	{
		Key: "water_elk", LocLevel: "level_019_american_pond", WaterDE: "Elk Lake", MinLevel: 1,
		Title: "Elk-Lake-Ausflug", Subtitle: "Spinn- und Posenangeln am amerikanischen Elk Lake",
		Groups: []questSpeciesGroup{
			{Key: "e_bass", LabelDE: "Schwarzbarsch (Forellen-/Schwarz-)", FishKeys: []string{"lm_b_bass", "sm_bass"}, MinTarget: 2, MaxTarget: 4, TackleHint: 2},
			{Key: "e_any", LabelDE: "Beliebige Fische am Elk Lake", MinTarget: 5, MaxTarget: 8},
		},
	},
	{
		Key: "water_oldburg", LocLevel: "level_004_torfyanoe_ozero", WaterDE: "Alter Festungssee", MinLevel: 12,
		Title: "Alte-Festung-Allrounder", Subtitle: "Krautschneisen & Seerosen an der Alten Festung",
		Groups: []questSpeciesGroup{
			{Key: "o_bream", LabelDE: "Brasse oder Schleie", FishKeys: []string{"bream", "tench"}, MinTarget: 3, MaxTarget: 5},
			{Key: "o_carp", LabelDE: "Graskarpfen, Karpfen oder Hecht", FishKeys: []string{"g_carp", "b_carp", "carp", "n.pike"}, MinTarget: 1, MaxTarget: 3, TackleHint: 3},
			{Key: "o_eel", LabelDE: "Aal, Quappe oder Karausche", FishKeys: []string{"eel", "burbot", "crucian", "c.carp"}, MinTarget: 2, MaxTarget: 4, TackleHint: 3},
		},
	},
	{
		Key: "water_belaya", LocLevel: "level_010_belaya", WaterDE: "Belaja", MinLevel: 12,
		Title: "Belaja-Felsufer", Subtitle: "Leichtes Spinnangeln oder Grundfischen an der Belaja",
		Groups: []questSpeciesGroup{
			{Key: "b_trout", LabelDE: "Bachforelle oder Äsche", FishKeys: []string{"riv_brown_trout", "a_grayling"}, MinTarget: 2, MaxTarget: 4, TackleHint: 2},
			{Key: "b_chub", LabelDE: "Döbel, Barsch oder Aland", FishKeys: []string{"e.chub", "perch", "s.orfe"}, MinTarget: 3, MaxTarget: 5},
		},
	},
	{
		Key: "water_kuori", LocLevel: "level_003_viiveri_lake", WaterDE: "Kuori", MinLevel: 16,
		Title: "Kuori-Bergsee-Tour", Subtitle: "Glasklares Wasser auf Forelle, Saibling & Hecht",
		Groups: []questSpeciesGroup{
			{Key: "k_salmonid", LabelDE: "Forelle, Saibling oder Palia", FishKeys: []string{"riv_brown_trout", "riv_rb_trout", "sevan_trout", "a_char", "palia_lud"}, MinTarget: 2, MaxTarget: 4},
			{Key: "k_pred", LabelDE: "Hecht, Barsch oder Quappe", FishKeys: []string{"n.pike", "perch", "burbot"}, MinTarget: 2, MaxTarget: 4},
		},
	},
	{
		Key: "water_bear", LocLevel: "level_007_grass_lake", WaterDE: "Bärensee", MinLevel: 18,
		Title: "Bärensee-Karpfenansitz", Subtitle: "Boilie, Pellets & Mais am klassischen Karpfensee",
		Groups: []questSpeciesGroup{
			{Key: "br_carp", LabelDE: "Karpfen (Schuppen-/Spiegel-/Leder-)", FishKeys: []string{"carp", "m_carp", "l_carp", "common_carp"}, MinTarget: 2, MaxTarget: 4},
			{Key: "br_amur", LabelDE: "Amur, Schleie oder Barbe", FishKeys: []string{"g_carp", "b_carp", "tench", "c_barbel"}, MinTarget: 2, MaxTarget: 3},
		},
	},
	{
		Key: "water_volkhov", LocLevel: "level_005_volhov", WaterDE: "Wolchow", MinLevel: 20,
		Title: "Wolchow-Stromfahrt", Subtitle: "Großfluss-Session auf Brasse, Zander, Rapfen & Lachs",
		Groups: []questSpeciesGroup{
			{Key: "v_pred", LabelDE: "Zander, Rapfen, Lachs oder Hecht", FishKeys: []string{"e.pikeperch", "asp", "a_salmon", "n.pike"}, MinTarget: 2, MaxTarget: 4},
			{Key: "v_white", LabelDE: "Brasse, Güster oder Aland", FishKeys: []string{"bream", "s.bream", "s.orfe"}, MinTarget: 3, MaxTarget: 5},
		},
	},
	{
		Key: "water_donets", LocLevel: "level_013_sev_don", WaterDE: "Donez", MinLevel: 22,
		Title: "Donez-Artenvielfalt", Subtitle: "Fluss-Allrounder am Nord-Donez",
		Groups: []questSpeciesGroup{
			{Key: "d_white", LabelDE: "Rotauge, Taran, Brasse oder Güster", FishKeys: []string{"c.roach", "taran", "bream", "s.bream"}, MinTarget: 4, MaxTarget: 6},
			{Key: "d_pred", LabelDE: "Barsch, Zander, Rapfen oder Döbel", FishKeys: []string{"perch", "e.pikeperch", "asp", "e.chub"}, MinTarget: 2, MaxTarget: 4},
		},
	},
	{
		Key: "water_sura", LocLevel: "level_008_sura_river", WaterDE: "Sura", MinLevel: 24,
		Title: "Tiefe Löcher an der Sura", Subtitle: "Grund- und Jig-Runde auf Stör, Zander & Wels",
		Groups: []questSpeciesGroup{
			{Key: "s_deep", LabelDE: "Sterlet, Stör, Wels oder Sazan", FishKeys: []string{"sterlet", "r_sturgeon", "w_catfish", "common_carp"}, MinTarget: 1, MaxTarget: 3},
			{Key: "s_pred", LabelDE: "Zander, Barsch oder Brasse", FishKeys: []string{"e.pikeperch", "perch", "bream"}, MinTarget: 3, MaxTarget: 5},
		},
	},
	{
		Key: "water_amber", LocLevel: "level_014_carp_lake", WaterDE: "Bernsteinsee", MinLevel: 26,
		Title: "Bernsteinsee-Boilie-Runde", Subtitle: "Edle Karpfenvarianten am Bernsteinsee",
		Groups: []questSpeciesGroup{
			{Key: "a_carp", LabelDE: "Karpfen (Spiegel-/Leder-/Zeilen-/Nackt-)", FishKeys: []string{"carp", "m_carp", "l_carp", "r_carp", "n_carp"}, MinTarget: 3, MaxTarget: 5},
			{Key: "a_side", LabelDE: "Barbe, Schleie oder Amur", FishKeys: []string{"c_barbel", "tench", "g_carp", "b_carp"}, MinTarget: 1, MaxTarget: 3},
		},
	},
	{
		Key: "water_copper", LocLevel: "level_018_moskitnoe", WaterDE: "Kupfersee", MinLevel: 29,
		Title: "Kupfersee-Koi & Karpfen", Subtitle: "Feine Rigs (Zig-, Method-, Maggot-Rig) am Kupfersee",
		Groups: []questSpeciesGroup{
			{Key: "cu_koi", LabelDE: "Koi oder Spiegel-/Lederkarpfen", FishKeys: []string{"hi_utsri", "kohaku", "karasekarp", "m_carp", "l_carp", "carp"}, MinTarget: 2, MaxTarget: 4},
			{Key: "cu_side", LabelDE: "Barbe, Goldschleie oder Schleie", FishKeys: []string{"c_barbel", "g_tench", "tench"}, MinTarget: 1, MaxTarget: 3},
		},
	},
	{
		Key: "water_ladoga", LocLevel: "level_006_ladoga", WaterDE: "Ladogasee", MinLevel: 26,
		Title: "Tiefen & Kanten am Ladogasee", Subtitle: "Saibling, Lachs, Maräne & Quappe im großen Nordsee-Becken",
		Groups: []questSpeciesGroup{
			{Key: "lg_salm", LabelDE: "Ladoga-/Kriazh-Saibling oder Lachs", FishKeys: []string{"palia_lud", "palia_kr", "salvel_l", "a_salmon", "l_salmon"}, MinTarget: 2, MaxTarget: 4},
			{Key: "lg_white", LabelDE: "Valaam-/Vuoksa-Maräne oder Quappe", FishKeys: []string{"sig_valaam", "sig_vouksa", "burbot"}, MinTarget: 2, MaxTarget: 4},
		},
	},
	{
		Key: "water_ladoga_archipel", LocLevel: "level_011_ladoga_02", WaterDE: "Ladoga-Archipel", MinLevel: 27,
		Title: "Insel-Schären am Ladoga-Archipel", Subtitle: "Schleppen & Grundangeln zwischen Felsenbuchten",
		Groups: []questSpeciesGroup{
			{Key: "la_troll", LabelDE: "Atlantischer/Binnenlachs oder Ladoga-Saibling", FishKeys: []string{"a_salmon", "l_salmon", "palia_lud"}, MinTarget: 2, MaxTarget: 4},
			{Key: "la_deep", LabelDE: "Maräne, Quappe oder Baltischer Stör", FishKeys: []string{"sig_valaam", "sig_vouksa", "burbot", "osetr_balt"}, MinTarget: 2, MaxTarget: 4},
		},
	},
	{
		Key: "water_ahtuba", LocLevel: "level_009_ahtuba", WaterDE: "Achtuba", MinLevel: 28,
		Title: "Untere Wolga — Achtuba-Expedition", Subtitle: "Heringe, Weißfisch, Wels & Stör im Mündungsarm",
		Groups: []questSpeciesGroup{
			{Key: "ah_stream", LabelDE: "Schemaja, Kaspischer/Brazhnikov-Hering oder Weißlachs", FishKeys: []string{"shemaya", "b_herring", "c_herring", "wfish"}, MinTarget: 3, MaxTarget: 5},
			{Key: "ah_heavy", LabelDE: "Wels, Persischer Stör, Büffel oder Sazan", FishKeys: []string{"w_catfish", "p_sturgeon", "buffalo", "common_carp"}, MinTarget: 1, MaxTarget: 3},
		},
	},
	{
		Key: "water_tunguska", LocLevel: "level_015_tunguska", WaterDE: "Untere Tunguska", MinLevel: 30,
		Title: "Sibirien-Expedition (Tunguska)", Subtitle: "Äsche, Lenok, Saibling & sibirische Klassiker",
		Groups: []questSpeciesGroup{
			{Key: "t_salm", LabelDE: "Äsche, Lenok oder Saibling", FishKeys: []string{"os_grayling", "zs_grayling", "lenok_o", "a_char"}, MinTarget: 2, MaxTarget: 4},
			{Key: "t_any", LabelDE: "Beliebige Fische an der Tunguska", MinTarget: 5, MaxTarget: 8},
		},
	},
	{
		Key: "water_yama", LocLevel: "level_016_yama", WaterDE: "Jama", MinLevel: 32,
		Title: "Lachs-Zug an der Jama", Subtitle: "Fernöstliche Lachse mit Spinn- oder Fliegen-Setup",
		Groups: []questSpeciesGroup{
			{Key: "y_salmon", LabelDE: "Keta, Nerka, Buckellachs oder Lenok", FishKeys: []string{"keta", "nerka", "gorbusha", "lenok_o"}, MinTarget: 2, MaxTarget: 4},
			{Key: "y_any", LabelDE: "Beliebige Fische an der Jama", MinTarget: 5, MaxTarget: 8},
		},
	},
	{
		Key: "water_northsea", LocLevel: "level_012_north_sea", WaterDE: "Europäisches Nordmeer", MinLevel: 34,
		Title: "Hochsee-Bank im Nordmeer", Subtitle: "Pilken & Naturköder auf den Bänken des Nordmeers",
		Groups: []questSpeciesGroup{
			{Key: "ns_cod", LabelDE: "Dorsch, Köhler, Lumb oder Schellfisch", FishKeys: []string{"atl_cod", "coalfish", "menek", "piksha"}, MinTarget: 3, MaxTarget: 5},
			{Key: "ns_any", LabelDE: "Beliebige Meeresfische", MinTarget: 6, MaxTarget: 10},
		},
	},
}

func randBetween(minVal, maxVal int) int {
	if maxVal <= minVal {
		return minVal
	}
	return minVal + cryptoRandIntn(maxVal-minVal+1)
}

func methodLabelForQuest(cat int) string {
	switch cat {
	case 1:
		return "Posenangeln"
	case 2:
		return "Spinnangeln"
	case 3:
		return "Grundangeln"
	default:
		return ""
	}
}

func playerLevelForUID(db *sql.DB, uid int64) int {
	if db == nil {
		return 1
	}
	var lvl int
	if err := db.QueryRow(`SELECT COALESCE(level, 1) FROM profile WHERE uid = ?`, uid).Scan(&lvl); err == nil && lvl > 0 {
		return lvl
	}
	return 1
}

func stageRewardSpec(stageNum int) QuestRewardSpec {
	switch stageNum {
	case 1:
		return QuestRewardSpec{
			Points:    60,
			SummaryDE: "+60 Angelpunkte",
		}
	case 2:
		return QuestRewardSpec{
			Points:    100,
			SummaryDE: "+100 Angelpunkte",
		}
	default:
		return QuestRewardSpec{
			Points:    160,
			SummaryDE: "+160 Angelpunkte",
		}
	}
}

func playerHasAnySkillRows(db *sql.DB, uid int64) bool {
	if db == nil || uid <= 0 {
		return false
	}
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM skill WHERE uid = ?`, uid).Scan(&cnt); err == nil {
		return cnt > 0
	}
	return false
}

func weeklyMethodEligible(db *sql.DB, uid int64, playerLevel int, tackleCat int, minLevel int) bool {
	if playerLevel < minLevel {
		return false
	}
	anglerCat := resolvePlayerAnglerCat(db, uid)
	if anglerCat > 0 && tackleCat > 0 && tackleCat != anglerCat {
		return false
	}
	if tackleCat == 2 && db != nil && uid > 0 && playerHasAnySkillRows(db, uid) {
		return playerCatSkillPct(db, uid, 2) > 0
	}
	return true
}

func pickDistinctGroups(pool []questSpeciesGroup, playerLevel, anglerCat, count int) []questSpeciesGroup {
	eligible := make([]questSpeciesGroup, 0, len(pool))
	for _, g := range pool {
		if g.MinLevel <= playerLevel && (anglerCat == 0 || g.TackleHint == 0 || g.TackleHint == anglerCat) {
			eligible = append(eligible, g)
		}
	}
	if len(eligible) == 0 {
		for _, g := range pool {
			if g.MinLevel <= playerLevel {
				eligible = append(eligible, g)
			}
		}
	}
	if len(eligible) == 0 {
		eligible = append(eligible, pool...)
	}
	// Fisher-Yates shuffle with crypto rand.
	for i := len(eligible) - 1; i > 0; i-- {
		j := cryptoRandIntn(i + 1)
		eligible[i], eligible[j] = eligible[j], eligible[i]
	}
	if count > len(eligible) {
		count = len(eligible)
	}
	return eligible[:count]
}

func buildStageCandidate(stageNum, playerLevel int) WeeklyQuestStage {
	return buildStageCandidateWithDB(nil, 0, stageNum, playerLevel)
}

func buildStageCandidateWithDB(db *sql.DB, uid int64, stageNum, playerLevel int) WeeklyQuestStage {
	if playerLevel < 1 {
		playerLevel = 1
	}
	unlockedWaters := make([]questWaterTheme, 0, len(questWaterThemes))
	for _, w := range questWaterThemes {
		if w.MinLevel <= playerLevel {
			unlockedWaters = append(unlockedWaters, w)
		}
	}

	switch stageNum {
	case 1:
		// 35% water-specific starter tour, 25% method sprint (Pose/Grund/Spinn), 40% procedural species mix.
		roll := cryptoRandIntn(100)
		if roll < 35 && len(unlockedWaters) > 0 {
			anglerCat := resolvePlayerAnglerCat(db, uid)
			wt := unlockedWaters[cryptoRandIntn(len(unlockedWaters))]
			objs := make([]QuestObjective, 0, len(wt.Groups)+1)
			for _, g := range wt.Groups {
				if anglerCat > 0 && g.TackleHint > 0 && g.TackleHint != anglerCat {
					continue
				}
				objs = append(objs, QuestObjective{
					LabelDE:  g.LabelDE,
					FishKeys: append([]string(nil), g.FishKeys...),
					LocLevel: wt.LocLevel,
					WaterDE:  wt.WaterDE,
					Target:   randBetween(g.MinTarget, g.MaxTarget),
				})
			}
			if len(objs) < 3 {
				objs = append(objs, QuestObjective{
					LabelDE:  fmt.Sprintf("Beliebige Fische (%s)", wt.WaterDE),
					LocLevel: wt.LocLevel,
					WaterDE:  wt.WaterDE,
					Target:   randBetween(6, 9),
				})
			}
			return WeeklyQuestStage{
				Stage:       1,
				TemplateKey: "s1_" + wt.Key,
				Title:       wt.Title,
				Subtitle:    wt.Subtitle,
				Objectives:  objs,
				Reward:      stageRewardSpec(1),
			}
		}
		if roll < 60 {
			allMethods := []struct {
				cat      int
				minLv    int
				key      string
				title    string
				subtitle string
			}{
				{1, 1, "method_float", "Posen-Aufwärmrunde", "Entspanntes Stippen, Match- oder Bolognesefischen"},
				{3, 1, "method_bottom", "Feeder- & Grund-Start", "Korb füllen, auswerfen und entspannt Bisse abwarten"},
				{2, 1, "method_spin", "Spinn-Einstieg", "Aktive Runde mit Spinner, Blinker, Jig oder Wobbler"},
			}
			methods := make([]struct {
				cat      int
				minLv    int
				key      string
				title    string
				subtitle string
			}, 0, len(allMethods))
			for _, cand := range allMethods {
				if weeklyMethodEligible(db, uid, playerLevel, cand.cat, cand.minLv) {
					methods = append(methods, cand)
				}
			}
			if len(methods) > 0 {
				m := methods[cryptoRandIntn(len(methods))]
				var speciesObj QuestObjective
				switch m.cat {
				case 1:
					speciesObj = QuestObjective{LabelDE: "Rotauge, Rotfeder, Ukelei oder Karausche", FishKeys: []string{"c.roach", "rudd", "c_bleak", "crucian", "c.carp"}, TackleCat: 1, MethodDE: "Posenangeln", Target: randBetween(4, 7)}
				case 2:
					speciesObj = QuestObjective{LabelDE: "Barsch, Hecht, Döbel oder Forelle", FishKeys: []string{"perch", "n.pike", "e.chub", "riv_brown_trout", "lm_b_bass", "sm_bass"}, TackleCat: 2, MethodDE: "Spinnangeln", Target: randBetween(3, 5)}
				default:
					speciesObj = QuestObjective{LabelDE: "Brasse, Güster, Kaulbarsch oder Schleie", FishKeys: []string{"bream", "s.bream", "ruffe", "gudgeon", "tench", "crucian"}, TackleCat: 3, MethodDE: "Grundangeln", Target: randBetween(4, 6)}
				}
				return WeeklyQuestStage{
					Stage:       1,
					TemplateKey: "s1_" + m.key,
					Title:       m.title,
					Subtitle:    m.subtitle,
					Objectives: []QuestObjective{
						speciesObj,
						{LabelDE: fmt.Sprintf("Beliebige Fische (%s)", methodLabelForQuest(m.cat)), TackleCat: m.cat, MethodDE: methodLabelForQuest(m.cat), Target: randBetween(7, 11)},
						{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(2, 4)},
					},
					Reward: stageRewardSpec(1),
				}
			}
		}
		// Procedural 3-species mix (hundreds of combos!)
		picked := pickDistinctGroups(filterQuestPoolByLocFish(db, stage1SpeciesPool, playerLevel), playerLevel, resolvePlayerAnglerCat(db, uid), 3)
		titles := []string{"Entspannter Ufer-Mix", "Bunter Friedfisch-Start", "Feierabend-Runde", "Krautkanten-Mix", "Steg- & Ufer-Tour"}
		objs := make([]QuestObjective, 0, 3)
		keyParts := []string{"s1_mix"}
		for _, g := range picked {
			keyParts = append(keyParts, g.Key)
			objs = append(objs, QuestObjective{
				LabelDE:  g.LabelDE,
				FishKeys: append([]string(nil), g.FishKeys...),
				Target:   randBetween(g.MinTarget, g.MaxTarget),
			})
		}
		return WeeklyQuestStage{
			Stage:       1,
			TemplateKey: strings.Join(keyParts, "_"),
			Title:       titles[cryptoRandIntn(len(titles))],
			Subtitle:    "Freie Gewässerwahl — bunte Arten-Mischung zum Einangeln",
			Objectives:  objs,
			Reward:      stageRewardSpec(1),
		}

	case 2:
		// 45% level-scaled water safari (bias toward higher unlocked waters!), 55% procedural mid-session combo.
		roll := cryptoRandIntn(100)
		if roll < 45 && len(unlockedWaters) > 0 {
			anglerCat := resolvePlayerAnglerCat(db, uid)
			wt := unlockedWaters[cryptoRandIntn(len(unlockedWaters))]
			objs := make([]QuestObjective, 0, len(wt.Groups)+1)
			for _, g := range wt.Groups {
				if anglerCat > 0 && g.TackleHint > 0 && g.TackleHint != anglerCat {
					continue
				}
				objs = append(objs, QuestObjective{
					LabelDE:  g.LabelDE,
					FishKeys: append([]string(nil), g.FishKeys...),
					LocLevel: wt.LocLevel,
					WaterDE:  wt.WaterDE,
					Target:   randBetween(g.MinTarget, g.MaxTarget),
				})
			}
			if len(objs) == 0 {
				objs = append(objs, QuestObjective{
					LabelDE:  fmt.Sprintf("Beliebige Fische (%s)", wt.WaterDE),
					LocLevel: wt.LocLevel,
					WaterDE:  wt.WaterDE,
					Target:   randBetween(6, 10),
				})
			}
			objs = append(objs, QuestObjective{
				LabelDE:  fmt.Sprintf("Chat-Fische (%s)", wt.WaterDE),
				LocLevel: wt.LocLevel,
				WaterDE:  wt.WaterDE,
				MinGrade: 2,
				Target:   randBetween(3, 5),
			})
			return WeeklyQuestStage{
				Stage:       2,
				TemplateKey: "s2_" + wt.Key,
				Title:       wt.Title,
				Subtitle:    wt.Subtitle,
				Objectives:  objs,
				Reward:      stageRewardSpec(2),
			}
		}
		picked := pickDistinctGroups(filterQuestPoolByLocFish(db, stage2SpeciesPool, playerLevel), playerLevel, resolvePlayerAnglerCat(db, uid), 2)
		titles := []string{"Zielfisch-Strecke", "Allrounder-Session", "Meister-Mix", "Abend-Ansitz", "Revier-Herausforderung"}
		objs := make([]QuestObjective, 0, 3)
		keyParts := []string{"s2_mix"}
		for _, g := range picked {
			keyParts = append(keyParts, g.Key)
			objs = append(objs, QuestObjective{
				LabelDE:  g.LabelDE,
				FishKeys: append([]string(nil), g.FishKeys...),
				Target:   randBetween(g.MinTarget, g.MaxTarget),
			})
		}
		objs = append(objs, QuestObjective{
			LabelDE:  "Chat-Fische (beliebige Art)",
			MinGrade: 2,
			Target:   randBetween(4, 6),
		})
		return WeeklyQuestStage{
			Stage:       2,
			TemplateKey: strings.Join(keyParts, "_"),
			Title:       titles[cryptoRandIntn(len(titles))],
			Subtitle:    "Passend zu deinem Spieler-Level — entspannt in 1–2 Sessions machbar",
			Objectives:  objs,
			Reward:      stageRewardSpec(2),
		}

	default:
		// Stage 3: Level-scaled Finale (Chat hunter, Heavyweights, Night Shift, Big Carp/Koi, Predator Pro, Marine).
		type s3Builder struct {
			key   string
			minLv int
			build func() WeeklyQuestStage
		}
		minWt := 1000
		minWtLabel := "1,0 kg"
		switch {
		case playerLevel >= 26:
			minWt, minWtLabel = 3000, "3,0 kg"
		case playerLevel >= 18:
			minWt, minWtLabel = 2000, "2,0 kg"
		case playerLevel >= 12:
			minWt, minWtLabel = 1500, "1,5 kg"
		}
		builders := []s3Builder{
			{
				key: "s3_chat_hunter", minLv: 1,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_chat_hunter",
						Title: "Feierabend-Chatjäger", Subtitle: "Zeige konstante Bisse auf deinem Lieblingsgewässer",
						Objectives: []QuestObjective{
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(5, 8)},
							{LabelDE: fmt.Sprintf("Fische ab %s", minWtLabel), MinWeightG: minWt, Target: randBetween(2, 4)},
							{LabelDE: "Beliebige Fische gesamt", Target: randBetween(12, 16)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_night_shift", minLv: 1,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_night_shift",
						Title: "Nachtschicht & Dämmerung", Subtitle: "Perfekt für Aal, Quappe, Brasse, Kaulbarsch oder Wels",
						Objectives: []QuestObjective{
							{LabelDE: "Aal, Quappe, Brasse, Kaulbarsch oder Wels", FishKeys: []string{"eel", "burbot", "bream", "e_bream", "ruffe", "w_catfish"}, Target: randBetween(3, 5)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(4, 6)},
							{LabelDE: "Beliebige Fische gesamt", Target: randBetween(10, 14)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_silver_net", minLv: 1,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_silver_net",
						Title: "Silber-Kescher", Subtitle: "Ordentlich Fische landen und die Wochenreihe vollenden",
						Objectives: []QuestObjective{
							{LabelDE: "Beliebige Fische gesamt", Target: randBetween(14, 19)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(5, 7)},
							{LabelDE: fmt.Sprintf("Fische ab %s", minWtLabel), MinWeightG: minWt, Target: randBetween(3, 5)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_predator_pro", minLv: 3,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_predator_pro",
						Title: "Raubfisch-Finale", Subtitle: "Spinnrute oder Köderfisch auf starke Räuber",
						Objectives: []QuestObjective{
							{LabelDE: "Hecht, Zander, Rapfen, Barsch oder Forelle", FishKeys: []string{"n.pike", "e.pikeperch", "asp", "perch", "riv_brown_trout", "riv_rb_trout", "a_char", "lm_b_bass"}, Target: randBetween(4, 6)},
							{LabelDE: "Fische beim Spinnangeln", TackleCat: 2, MethodDE: "Spinnangeln", Target: randBetween(6, 10)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(4, 6)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_heavy_carp", minLv: 12,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_heavy_carp",
						Title: "Karpfen- & Amur-Finale", Subtitle: "Starke Drills mit Boilie, Mais, Kartoffel oder Zig-Rig",
						Objectives: []QuestObjective{
							{LabelDE: "Karpfen, Amur, Koi oder Barbe", FishKeys: []string{"carp", "m_carp", "l_carp", "r_carp", "n_carp", "common_carp", "g_carp", "b_carp", "hi_utsri", "kohaku", "karasekarp", "c_barbel"}, Target: randBetween(3, 5)},
							{LabelDE: fmt.Sprintf("Fische ab %s", minWtLabel), MinWeightG: minWt, Target: randBetween(3, 4)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(4, 6)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_salmonid_gold", minLv: 16,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_salmonid_gold",
						Title: "Salmoniden-Meister", Subtitle: "Forelle, Saibling, Äsche, Lachs & Lenok",
						Objectives: []QuestObjective{
							{LabelDE: "Forelle, Saibling, Äsche, Lachs oder Lenok", FishKeys: []string{"riv_brown_trout", "riv_rb_trout", "sevan_trout", "a_char", "palia_lud", "a_grayling", "os_grayling", "zs_grayling", "a_salmon", "l_salmon", "keta", "nerka", "gorbusha", "lenok_o"}, Target: randBetween(3, 5)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(5, 7)},
							{LabelDE: "Beliebige Fische gesamt", Target: randBetween(10, 14)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
			{
				key: "s3_marine_master", minLv: 34,
				build: func() WeeklyQuestStage {
					return WeeklyQuestStage{
						Stage: 3, TemplateKey: "s3_marine_master",
						Title: "Nordmeer-Kapitän", Subtitle: "Hochsee-Bänke am Europäischen Nordmeer",
						Objectives: []QuestObjective{
							{LabelDE: "Dorsch, Köhler, Lumb oder Schellfisch", FishKeys: []string{"atl_cod", "coalfish", "menek", "piksha"}, LocLevel: "level_012_north_sea", WaterDE: "Europäisches Nordmeer", Target: randBetween(4, 6)},
							{LabelDE: "Fische ab 3,0 kg", MinWeightG: 3000, Target: randBetween(3, 5)},
							{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: randBetween(5, 7)},
						},
						Reward: stageRewardSpec(3),
					}
				},
			},
		}
		anglerCat := resolvePlayerAnglerCat(db, uid)
		eligible := make([]s3Builder, 0, len(builders))
		for _, b := range builders {
			if b.minLv > playerLevel {
				continue
			}
			if b.key == "s3_predator_pro" && !weeklyMethodEligible(db, uid, playerLevel, 2, b.minLv) {
				continue
			}
			if anglerCat == 1 && b.key == "s3_heavy_carp" {
				continue
			}
			if anglerCat == 2 && (b.key == "s3_heavy_carp" || b.key == "s3_night_shift") {
				continue
			}
			if anglerCat == 3 && b.key == "s3_salmonid_gold" {
				continue
			}
			eligible = append(eligible, b)
		}
		return eligible[cryptoRandIntn(len(eligible))].build()
	}
}

func generateStageAvoidRecent(stageNum, playerLevel int, avoid map[string]bool) WeeklyQuestStage {
	return generateStageAvoidRecentWithDB(nil, 0, stageNum, playerLevel, avoid)
}

func generateStageAvoidRecentWithDB(db *sql.DB, uid int64, stageNum, playerLevel int, avoid map[string]bool) WeeklyQuestStage {
	var best WeeklyQuestStage
	for attempt := 0; attempt < 64; attempt++ {
		cand := buildStageCandidateWithDB(db, uid, stageNum, playerLevel)
		best = cand
		if !avoid[cand.TemplateKey] {
			return cand
		}
	}
	return best
}

func appendRecentKey(recent []string, key string) []string {
	if key == "" {
		return recent
	}
	out := make([]string, 0, len(recent)+1)
	for _, r := range recent {
		if r != "" && r != key {
			out = append(out, r)
		}
	}
	out = append(out, key)
	if len(out) > 18 {
		out = out[len(out)-18:]
	}
	return out
}

func currentWeekKey(now time.Time) string {
	y, w := now.ISOWeek()
	return fmt.Sprintf("%04d-W%02d", y, w)
}

// --- Hard Anti-Repeat Helpers ---
func stageSignatureKeys(st WeeklyQuestStage) ([]string, []string) {
	var fishKeys, waterKeys []string
	seenFish := map[string]bool{}
	seenWater := map[string]bool{}
	for _, obj := range st.Objectives {
		if obj.LocLevel != "" && !seenWater[obj.LocLevel] {
			seenWater[obj.LocLevel] = true
			waterKeys = append(waterKeys, obj.LocLevel)
		}
		for _, fk := range obj.FishKeys {
			if fk != "" && !seenFish[fk] {
				seenFish[fk] = true
				fishKeys = append(fishKeys, fk)
			}
		}
	}
	return fishKeys, waterKeys
}

func stageConflictsSeries(cand WeeklyQuestStage, usedFish, usedWater map[string]bool) bool {
	fishKeys, waterKeys := stageSignatureKeys(cand)
	for _, fk := range fishKeys {
		if usedFish[fk] {
			return true
		}
	}
	for _, wk := range waterKeys {
		if usedWater[wk] {
			return true
		}
	}
	return false
}

func generateStageStrict(db *sql.DB, uid int64, stageNum, playerLevel int, avoid map[string]bool, usedFish, usedWater map[string]bool) WeeklyQuestStage {
	var fallback WeeklyQuestStage
	// Pass 1: strikt (kein Template-Repeat + keine Fisch-/Gew?sser-Kollision in der Reihe)
	for attempt := 0; attempt < 96; attempt++ {
		cand := buildStageCandidateWithDB(db, uid, stageNum, playerLevel)
		if fallback.TemplateKey == "" {
			fallback = cand
		}
		if !avoid[cand.TemplateKey] && !stageConflictsSeries(cand, usedFish, usedWater) {
			return cand
		}
	}
	// Pass 2: nur Template-Repeat vermeiden, falls Pool zu klein ist
	for attempt := 0; attempt < 64; attempt++ {
		cand := buildStageCandidateWithDB(db, uid, stageNum, playerLevel)
		if !avoid[cand.TemplateKey] {
			return cand
		}
	}
	return fallback
}

func generateWeeklyQuestSeries(uid int64, weekKey string, seriesNum int, playerLevel int, recentKeys []string, now time.Time) WeeklyQuestSeriesState {
	return generateWeeklyQuestSeriesWithDB(nil, uid, weekKey, seriesNum, playerLevel, recentKeys, now)
}

func generateWeeklyQuestSeriesWithDB(db *sql.DB, uid int64, weekKey string, seriesNum int, playerLevel int, recentKeys []string, now time.Time) WeeklyQuestSeriesState {
	if playerLevel < 1 {
		playerLevel = 1
	}
	avoid := make(map[string]bool, len(recentKeys)+4)
	for _, k := range recentKeys {
		avoid[k] = true
	}
	usedFish := map[string]bool{}
	usedWater := map[string]bool{}
	recordStage := func(st WeeklyQuestStage) {
		avoid[st.TemplateKey] = true
		fishKeys, waterKeys := stageSignatureKeys(st)
		for _, fk := range fishKeys {
			usedFish[fk] = true
		}
		for _, wk := range waterKeys {
			usedWater[wk] = true
		}
	}
	s1 := generateStageStrict(db, uid, 1, playerLevel, avoid, usedFish, usedWater)
	recordStage(s1)
	s2 := generateStageStrict(db, uid, 2, playerLevel, avoid, usedFish, usedWater)
	recordStage(s2)
	s3 := generateStageStrict(db, uid, 3, playerLevel, avoid, usedFish, usedWater)
	recordStage(s3)

	nowTs := float64(now.Unix())
	s1.StartedTS = nowTs
	s1.Unlocked = true
	s2.Unlocked = false
	s3.Unlocked = false

	nextRecent := appendRecentKey(recentKeys, s1.TemplateKey)
	nextRecent = appendRecentKey(nextRecent, s2.TemplateKey)
	nextRecent = appendRecentKey(nextRecent, s3.TemplateKey)

	return WeeklyQuestSeriesState{
		UID:          uid,
		PlayerLevel:  playerLevel,
		WeekKey:      weekKey,
		SeriesNumber: seriesNum,
		Stages:       []WeeklyQuestStage{s1, s2, s3},
		RecentKeys:   nextRecent,
		SeriesBonus: QuestRewardSpec{
			EventConsBox: true,
			HappyHourMin: 120,
			Points:       50,
			SummaryDE:    "🎁 Zufälliges Weihnachts-/Event-Verbrauchsgeschenk (Essen, Getränke, Schnur/Haken/Posen-Box) · +120 Min. Happy Hour · +50 Pkt.",
		},
	}
}

func catchLogHasColumns(db *sql.DB) (hasLocLevel bool, hasLoc bool, hasTackleCat bool) {
	rows, err := db.Query(`PRAGMA table_info(catch_log)`)
	if err != nil {
		return false, false, false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			switch name {
			case "loc_level":
				hasLocLevel = true
			case "loc":
				hasLoc = true
			case "tackle_cat":
				hasTackleCat = true
			}
		}
	}
	return hasLocLevel, hasLoc, hasTackleCat
}

func evaluateQuestProgress(db *sql.DB, st *WeeklyQuestSeriesState) {
	hasLocLevel, hasLoc, hasTackleCat := catchLogHasColumns(db)
	locLevelExpr := "''"
	if hasLocLevel {
		locLevelExpr = "COALESCE(loc_level,'')"
	}
	locExpr := "''"
	if hasLoc {
		locExpr = "COALESCE(loc,'')"
	}
	tackleExpr := "0"
	if hasTackleCat {
		tackleExpr = "COALESCE(tackle_cat,0)"
	}
	catchQuery := fmt.Sprintf(`
		SELECT COALESCE(fish_key,''), COALESCE(grade,0), COALESCE(weight_g,0), %s, %s, %s
		FROM catch_log
		WHERE ts >= ? AND uid = ?
	`, locLevelExpr, locExpr, tackleExpr)

	// Map level_key -> Chinese loc name for extra matching resilience.
	locByLevel := make(map[string]string, len(AllWaters))
	for _, w := range AllWaters {
		locByLevel[w.LevelKey] = w.Loc
	}

	allClaimed := true
	for i := range st.Stages {
		stage := &st.Stages[i]
		if !stage.Unlocked {
			allClaimed = false
			continue
		}
		if stage.Claimed {
			stage.Completed = true
			for j := range stage.Objectives {
				stage.Objectives[j].Current = stage.Objectives[j].Target
				stage.Objectives[j].Done = true
			}
			continue
		}
		allClaimed = false

		rows, err := db.Query(catchQuery, stage.StartedTS, st.UID)
		if err != nil {
			continue
		}
		type cRow struct {
			fk        string
			grade     int
			weightG   int
			locLevel  string
			loc       string
			tackleCat int
		}
		var catches []cRow
		for rows.Next() {
			var cr cRow
			if err := rows.Scan(&cr.fk, &cr.grade, &cr.weightG, &cr.locLevel, &cr.loc, &cr.tackleCat); err == nil {
				catches = append(catches, cr)
			}
		}
		rows.Close()

		stageDone := true
		for j := range stage.Objectives {
			obj := &stage.Objectives[j]
			cnt := 0
			wantLoc := locByLevel[obj.LocLevel]
			for _, cr := range catches {
				if obj.MinGrade > 0 && cr.grade < obj.MinGrade {
					continue
				}
				if obj.MinWeightG > 0 && cr.weightG < obj.MinWeightG {
					continue
				}
				if obj.LocLevel != "" && (hasLocLevel || hasLoc) {
					if cr.locLevel != obj.LocLevel && (wantLoc == "" || cr.loc != wantLoc) {
						continue
					}
				}
				if obj.TackleCat > 0 && hasTackleCat {
					if cr.tackleCat != obj.TackleCat {
						continue
					}
				}
				if len(obj.FishKeys) > 0 {
					matched := false
					for _, k := range obj.FishKeys {
						if cr.fk == k {
							matched = true
							break
						}
					}
					if !matched {
						continue
					}
				}
				cnt++
			}
			if cnt > obj.Target {
				cnt = obj.Target
			}
			obj.Current = cnt
			obj.Done = cnt >= obj.Target
			if !obj.Done {
				stageDone = false
			}
		}
		stage.Completed = stageDone
	}
	st.SeriesBonusReady = allClaimed && !st.SeriesBonusClaimed
	st.CanStartNewSeries = allClaimed && st.SeriesBonusClaimed
}

func (m *Manager) GetWeeklyQuests(requestedUID int64, now time.Time) (WeeklyQuestSeriesState, error) {
	if now.IsZero() {
		now = time.Now()
	}
	wk := currentWeekKey(now)
	if !fileExists(m.dbPath) {
		return WeeklyQuestSeriesState{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return WeeklyQuestSeriesState{}, err
	}
	defer db.Close()
	if err := ensurePointsSchema(db); err != nil {
		return WeeklyQuestSeriesState{}, err
	}

	uid, _, err := resolveStrictProfileUID(db, requestedUID)
	if err != nil {
		return WeeklyQuestSeriesState{}, err
	}
	playerLevel := playerLevelForUID(db, uid)
	var raw string
	err = db.QueryRow(`SELECT state_json FROM launcher_weekly_quests WHERE uid = ? AND week_key = ?`, uid, wk).Scan(&raw)
	var st WeeklyQuestSeriesState
	if errors.Is(err, sql.ErrNoRows) {
		// Carry over recent keys from the previous week so even a week change never repeats immediately.
		var prevRaw string
		var prevRecent []string
		if db.QueryRow(`SELECT state_json FROM launcher_weekly_quests WHERE uid = ? ORDER BY updated_ts DESC LIMIT 1`, uid).Scan(&prevRaw) == nil {
			var prevSt WeeklyQuestSeriesState
			if json.Unmarshal([]byte(prevRaw), &prevSt) == nil {
				prevRecent = prevSt.RecentKeys
			}
		}
		st = generateWeeklyQuestSeriesWithDB(db, uid, wk, 1, playerLevel, prevRecent, now)
		b, _ := json.Marshal(st)
		_, _ = db.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
			uid, wk, string(b), float64(now.Unix()))
	} else if err != nil {
		return WeeklyQuestSeriesState{}, err
	} else {
		if err := json.Unmarshal([]byte(raw), &st); err != nil || len(st.Stages) != 3 {
			st = generateWeeklyQuestSeriesWithDB(db, uid, wk, 1, playerLevel, nil, now)
		}
		st.UID = uid
		st.PlayerLevel = playerLevel
		st.WeekKey = wk
	}
	evaluateQuestProgress(db, &st)
	return st, nil
}

func (m *Manager) RerollWeeklyQuestStage(requestedUID int64, stageNum int, now time.Time) (WeeklyQuestSeriesState, string, error) {
	if now.IsZero() {
		now = time.Now()
	}
	if stageNum < 1 || stageNum > 3 {
		return WeeklyQuestSeriesState{}, "", errors.New("Ungültige Quest-Stufe")
	}
	st, err := m.GetWeeklyQuests(requestedUID, now)
	if err != nil {
		return st, "", err
	}
	idx := stageNum - 1
	if !st.Stages[idx].Unlocked {
		return st, "", errors.New("Diese Quest-Stufe ist noch nicht freigeschaltet")
	}
	if st.Stages[idx].Claimed {
		return st, "", errors.New("Abgeschlossene Quests können nicht neu gewürfelt werden")
	}
	if st.Stages[idx].Rerolled && !m.IsAdminUnlocked() {
		return st, "", errors.New("Diese Quest wurde bereits einmal gratis neu ausgewürfelt")
	}

	avoid := make(map[string]bool, len(st.RecentKeys)+4)
	for _, k := range st.RecentKeys {
		avoid[k] = true
	}
	for _, s := range st.Stages {
		if s.TemplateKey != "" {
			avoid[s.TemplateKey] = true
		}
	}
	oldTitle := st.Stages[idx].Title
	oldKey := st.Stages[idx].TemplateKey

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()
	fresh := generateStageAvoidRecentWithDB(db, st.UID, stageNum, st.PlayerLevel, avoid)
	fresh.Stage = stageNum
	fresh.Reward = st.Stages[idx].Reward
	fresh.StartedTS = float64(now.Unix())
	fresh.Unlocked = true
	fresh.Completed = false
	fresh.Claimed = false
	fresh.Rerolled = true

	st.Stages[idx] = fresh
	st.RecentKeys = appendRecentKey(st.RecentKeys, oldKey)
	st.RecentKeys = appendRecentKey(st.RecentKeys, fresh.TemplateKey)

	b, _ := json.Marshal(st)
	if _, err := db.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
		st.UID, st.WeekKey, string(b), float64(now.Unix())); err != nil {
		return st, "", err
	}
	evaluateQuestProgress(db, &st)
	return st, fmt.Sprintf("🎲 Quest %d neu ausgewürfelt: „%s“ → „%s“", stageNum, oldTitle, fresh.Title), nil
}

func (m *Manager) ClaimWeeklyQuestStage(requestedUID int64, stageNum int, now time.Time) (WeeklyQuestSeriesState, string, error) {
	if now.IsZero() {
		now = time.Now()
	}
	if stageNum < 1 || stageNum > 3 {
		return WeeklyQuestSeriesState{}, "", errors.New("Ungültige Quest-Stufe")
	}
	st, err := m.GetWeeklyQuests(requestedUID, now)
	if err != nil {
		return st, "", err
	}
	// Ensure points account exists before crediting rewards.
	_, _ = m.SyncAndGetPoints(st.UID)

	idx := stageNum - 1
	if !st.Stages[idx].Unlocked {
		return st, "", errors.New("Diese Quest-Stufe ist noch nicht freigeschaltet")
	}
	if st.Stages[idx].Claimed {
		return st, "", errors.New("Belohnung wurde bereits abgeholt")
	}
	if !st.Stages[idx].Completed {
		return st, "", errors.New("Quest-Ziele sind noch nicht vollständig erfüllt")
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return st, "", err
	}
	defer tx.Rollback()

	// Re-check persisted state inside the transaction to prevent double-claims on concurrent requests.
	var curJSON string
	if err := tx.QueryRow(`SELECT state_json FROM launcher_weekly_quests WHERE uid = ? AND week_key = ?`, st.UID, st.WeekKey).Scan(&curJSON); err == nil {
		var cur WeeklyQuestSeriesState
		if json.Unmarshal([]byte(curJSON), &cur) == nil && idx < len(cur.Stages) {
			if cur.Stages[idx].Claimed {
				return st, "", errors.New("Belohnung wurde bereits abgeholt")
			}
			st = cur
		}
	}

	detail, err := applyRewardBundleTx(tx, st.UID, st.Stages[idx].Reward, fmt.Sprintf("Quest Stufe %d: %s", stageNum, st.Stages[idx].Title), now)
	if err != nil {
		return st, "", err
	}
	st.Stages[idx].Claimed = true
	st.Stages[idx].Reward.ClaimedDetail = detail
	// Unlock next stage and start its catch clock from now!
	if idx+1 < len(st.Stages) {
		st.Stages[idx+1].Unlocked = true
		st.Stages[idx+1].StartedTS = float64(now.Unix())
	}
	b, _ := json.Marshal(st)
	if _, err := tx.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
		st.UID, st.WeekKey, string(b), float64(now.Unix())); err != nil {
		return st, "", err
	}
	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.GetWeeklyQuests(st.UID, now)
	return nextSt, fmt.Sprintf("✅ Quest %d abgeschlossen: %s", stageNum, detail), nil
}

func (m *Manager) ClaimWeeklySeriesBonus(requestedUID int64, now time.Time) (WeeklyQuestSeriesState, string, error) {
	if now.IsZero() {
		now = time.Now()
	}
	st, err := m.GetWeeklyQuests(requestedUID, now)
	if err != nil {
		return st, "", err
	}
	_, _ = m.SyncAndGetPoints(st.UID)

	if st.SeriesBonusClaimed {
		return st, "", errors.New("Abschlussbonus wurde bereits abgeholt")
	}
	if !st.SeriesBonusReady {
		return st, "", errors.New("Bitte zuerst alle 3 Quests abschließen und abholen")
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return st, "", err
	}
	defer tx.Rollback()

	// Re-check persisted state inside the transaction to prevent double-claims on concurrent requests.
	var curJSON string
	if err := tx.QueryRow(`SELECT state_json FROM launcher_weekly_quests WHERE uid = ? AND week_key = ?`, st.UID, st.WeekKey).Scan(&curJSON); err == nil {
		var cur WeeklyQuestSeriesState
		if json.Unmarshal([]byte(curJSON), &cur) == nil {
			if cur.SeriesBonusClaimed {
				return st, "", errors.New("Abschlussbonus wurde bereits abgeholt")
			}
			st = cur
		}
	}

	detail, err := applyRewardBundleTx(tx, st.UID, st.SeriesBonus, "Wochen-Questreihe Abschlussbonus", now)
	if err != nil {
		return st, "", err
	}
	st.SeriesBonusClaimed = true
	st.SeriesBonus.ClaimedDetail = detail
	b, _ := json.Marshal(st)
	if _, err := tx.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
		st.UID, st.WeekKey, string(b), float64(now.Unix())); err != nil {
		return st, "", err
	}
	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.GetWeeklyQuests(st.UID, now)
	return nextSt, fmt.Sprintf("🏆 Wochen-Abschlussbonus erhalten: %s", detail), nil
}

func (m *Manager) StartNewWeeklyQuestSeries(requestedUID int64, now time.Time) (WeeklyQuestSeriesState, error) {
	if now.IsZero() {
		now = time.Now()
	}
	cur, err := m.GetWeeklyQuests(requestedUID, now)
	if err != nil {
		return cur, err
	}
	if !cur.CanStartNewSeries && !m.IsAdminUnlocked() {
		return cur, errors.New("Neue Questreihe erst nach Abschluss aller 3 Quests und Abholen des Abschlussbonus möglich")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return cur, err
	}
	defer db.Close()
	playerLevel := playerLevelForUID(db, cur.UID)
	next := generateWeeklyQuestSeriesWithDB(db, cur.UID, cur.WeekKey, cur.SeriesNumber+1, playerLevel, cur.RecentKeys, now)
	b, _ := json.Marshal(next)
	if _, err := db.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
		next.UID, next.WeekKey, string(b), float64(now.Unix())); err != nil {
		return cur, err
	}
	evaluateQuestProgress(db, &next)
	return next, nil
}

// --- 30-Day Casual Login Bonus (no reset penalty on missed days!) ---

type LoginBonusDay struct {
	Day       int             `json:"day"`
	Icon      string          `json:"icon"`
	Title     string          `json:"title"`
	Milestone bool            `json:"milestone"`
	Claimed   bool            `json:"claimed"`
	IsNext    bool            `json:"is_next"`
	Reward    QuestRewardSpec `json:"reward"`
}

type LoginBonusState struct {
	UID           int64           `json:"uid"`
	Cycle         int             `json:"cycle"`
	DaysClaimed   int             `json:"days_claimed"`
	LastClaimDay  string          `json:"last_claim_day"`
	TodayStr      string          `json:"today_str"`
	CanClaimToday bool            `json:"can_claim_today"`
	NextDay       int             `json:"next_day"`
	Days          []LoginBonusDay `json:"days"`
}

func buildLoginBonusCalendar() []LoginBonusDay {
	days := make([]LoginBonusDay, 30)
	for i := 1; i <= 30; i++ {
		var d LoginBonusDay
		d.Day = i
		switch i {
		case 7:
			d.Icon = "⭐"
			d.Title = "+2 Gold · 60m HH · 10× Goldköder"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 2, HappyHourMin: 60, GoldBaitQty: 10, SummaryDE: "+2 Gold · +60 Min. Happy Hour · 10× Goldköder"}
		case 14:
			d.Icon = "👑"
			d.Title = "+3 Tage Premium · 500 S · Event-Geschenk"
			d.Milestone = true
			d.Reward = QuestRewardSpec{PremiumDays: 3, Silver: 500, EventConsBox: true, SummaryDE: "+3 Tage Premium · +500 Silber · Weihnachts-/Event-Verbrauchsgeschenk"}
		case 15:
			d.Icon = "💎"
			d.Title = "+20 Gold · +30 Pkt. · 5× Goldköder"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 20, Points: 30, GoldBaitQty: 5, SummaryDE: "+20 Gold · +30 Angelpunkte · 5× Goldköder"}
		case 21:
			d.Icon = "🔥"
			d.Title = "+5 Gold · 120m HH · 10× Goldköder"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 5, HappyHourMin: 120, GoldBaitQty: 10, SummaryDE: "+5 Gold · +120 Min. Happy Hour · 10× Goldköder"}
		case 30:
			d.Icon = "🏆"
			d.Title = "MONATSPREIS: 30 Tage Premium · +15 Gold · Geschenk"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 15, PremiumDays: 30, HappyHourMin: 120, EventConsBox: true, SummaryDE: "30 Tage Premium · +15 Gold · +120 Min. Happy Hour · Event-Geschenk"}
		default:
			switch i % 5 {
			case 1:
				sil := 150 + (i/5)*50
				d.Icon = "🪙"
				d.Title = fmt.Sprintf("+%d Silber · +10 Pkt.", sil)
				d.Reward = QuestRewardSpec{Silver: sil, Points: 10, SummaryDE: fmt.Sprintf("+%d Silber · +10 Angelpunkte", sil)}
			case 2:
				d.Icon = "🪱"
				d.Title = "5× Echte Goldköder"
				d.Reward = QuestRewardSpec{GoldBaitQty: 5, SummaryDE: "5× Zufalls-Goldköder"}
			case 3:
				d.Icon = "⚡"
				d.Title = "+60 Min. Happy Hour · +15 Pkt."
				d.Reward = QuestRewardSpec{HappyHourMin: 60, Points: 15, SummaryDE: "+60 Min. Happy Hour · +15 Angelpunkte"}
			case 4:
				d.Icon = "🪝"
				d.Title = "Shop-Zubehör (Schnur/Haken/Pose)"
				d.Reward = QuestRewardSpec{ShopCons: true, Silver: 100, SummaryDE: "Shop-Zubehör (Schnur/Haken/Pose) · +100 Silber"}
			case 0:
				d.Icon = "🎁"
				d.Title = "Weihnachtsmarkt-Leckerei · +20 Pkt."
				d.Reward = QuestRewardSpec{EventConsBox: true, Points: 20, SummaryDE: "Weihnachtsmarkt-/Event-Verbrauchsgeschenk · +20 Angelpunkte"}
			}
		}
		days[i-1] = d
	}
	return days
}

func (m *Manager) GetLoginBonusState(requestedUID int64, now time.Time) (LoginBonusState, error) {
	if now.IsZero() {
		now = time.Now()
	}
	today := now.Format("2006-01-02")
	out := LoginBonusState{
		Cycle:         1,
		TodayStr:      today,
		CanClaimToday: true,
		NextDay:       1,
		Days:          buildLoginBonusCalendar(),
	}
	if !fileExists(m.dbPath) {
		out.Days[0].IsNext = true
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

	uid, _, err := resolveStrictProfileUID(db, requestedUID)
	if err != nil {
		return out, err
	}
	out.UID = uid
	var dayCount, cycle int
	var lastDay string
	err = db.QueryRow(`SELECT day_count, last_claim_day, cycle FROM launcher_login_bonus WHERE uid = ?`, uid).
		Scan(&dayCount, &lastDay, &cycle)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	if cycle <= 0 {
		cycle = 1
	}
	if dayCount < 0 {
		dayCount = 0
	}
	if dayCount > 30 {
		dayCount = 30
	}
	out.Cycle = cycle
	out.DaysClaimed = dayCount
	out.LastClaimDay = lastDay
	out.CanClaimToday = lastDay != today
	if dayCount >= 30 && out.CanClaimToday {
		// Ready to roll into next 30-day cycle!
		out.NextDay = 1
	} else if dayCount < 30 {
		out.NextDay = dayCount + 1
	} else {
		out.NextDay = 30
	}

	for i := range out.Days {
		if dayCount >= 30 && out.CanClaimToday {
			out.Days[i].Claimed = false
			out.Days[i].IsNext = i == 0
		} else {
			out.Days[i].Claimed = out.Days[i].Day <= dayCount
			out.Days[i].IsNext = out.CanClaimToday && out.Days[i].Day == out.NextDay
		}
	}
	return out, nil
}

func (m *Manager) ClaimLoginBonus(requestedUID int64, now time.Time) (LoginBonusState, string, error) {
	if now.IsZero() {
		now = time.Now()
	}
	st, err := m.GetLoginBonusState(requestedUID, now)
	if err != nil {
		return st, "", err
	}
	if !st.CanClaimToday {
		return st, "", errors.New("Du hast deinen heutigen Tagesbonus bereits abgeholt. Komm morgen wieder!")
	}
	_, _ = m.SyncAndGetPoints(st.UID)

	nextCycle := st.Cycle
	nextDay := st.DaysClaimed + 1
	if st.DaysClaimed >= 30 {
		nextCycle++
		nextDay = 1
	}
	cal := buildLoginBonusCalendar()
	daySpec := cal[nextDay-1]

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return st, "", err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return st, "", err
	}
	defer tx.Rollback()

	// Re-check last_claim_day inside the transaction to prevent double-claims on concurrent requests.
	var lastDay string
	if err := tx.QueryRow(`SELECT last_claim_day FROM launcher_login_bonus WHERE uid = ?`, st.UID).Scan(&lastDay); err == nil && lastDay == st.TodayStr {
		return st, "", errors.New("Du hast deinen heutigen Tagesbonus bereits abgeholt. Komm morgen wieder!")
	}

	detail, err := applyRewardBundleTx(tx, st.UID, daySpec.Reward, fmt.Sprintf("Login-Bonus Tag %d (Monat %d)", nextDay, nextCycle), now)
	if err != nil {
		return st, "", err
	}
	nowTs := float64(math.Round(float64(now.Unix())))
	if _, err := tx.Exec(`
		INSERT INTO launcher_login_bonus(uid, day_count, last_claim_day, cycle, updated_ts)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET
			day_count = excluded.day_count,
			last_claim_day = excluded.last_claim_day,
			cycle = excluded.cycle,
			updated_ts = excluded.updated_ts
	`, st.UID, nextDay, st.TodayStr, nextCycle, nowTs); err != nil {
		return st, "", err
	}
	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.GetLoginBonusState(st.UID, now)
	return nextSt, fmt.Sprintf("📅 Login-Bonus Tag %d abgeholt: %s", nextDay, detail), nil
}
