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

	var curDay string
	var curUsed int64
	err := tx.QueryRow(`SELECT local_day, used_millis FROM happy_hour_state WHERE uid = ?`, uid).Scan(&curDay, &curUsed)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && curDay != today) {
		// Create today's row with negative used_millis so remaining = daily - used = daily + minutes!
		_, err = tx.Exec(`
			INSERT INTO happy_hour_state(uid, local_day, used_millis, last_tick, session_key, active, started)
			VALUES (?, ?, ?, ?, '', 0, 0)
			ON CONFLICT(uid) DO UPDATE SET
				local_day = excluded.local_day,
				used_millis = excluded.used_millis,
				last_tick = excluded.last_tick,
				active = 0,
				started = 0
		`, uid, today, -deltaMillis, nowMillis)
		return err
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE happy_hour_state SET used_millis = used_millis - ? WHERE uid = ?`, deltaMillis, uid)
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

// --- Weekly 3-Stage Casual Quest Chain ---

type QuestObjective struct {
	LabelDE    string   `json:"label_de"`
	FishKeys   []string `json:"fish_keys,omitempty"` // empty = any fish species
	MinGrade   int      `json:"min_grade,omitempty"`
	MinWeightG int      `json:"min_weight_g,omitempty"`
	Target     int      `json:"target"`
	Current    int      `json:"current"`
	Done       bool     `json:"done"`
}

type WeeklyQuestStage struct {
	Stage      int              `json:"stage"` // 1, 2, 3
	Title      string           `json:"title"`
	Subtitle   string           `json:"subtitle"`
	Objectives []QuestObjective `json:"objectives"`
	Reward     QuestRewardSpec  `json:"reward"`
	StartedTS  float64          `json:"started_ts"`
	Unlocked   bool             `json:"unlocked"`
	Completed  bool             `json:"completed"`
	Claimed    bool             `json:"claimed"`
}

type WeeklyQuestSeriesState struct {
	UID                int64              `json:"uid"`
	WeekKey            string             `json:"week_key"`
	SeriesNumber       int                `json:"series_number"`
	Stages             []WeeklyQuestStage `json:"stages"`
	SeriesBonus        QuestRewardSpec    `json:"series_bonus"`
	SeriesBonusReady   bool               `json:"series_bonus_ready"`
	SeriesBonusClaimed bool               `json:"series_bonus_claimed"`
	CanStartNewSeries  bool               `json:"can_start_new_series"`
}

type questTemplate struct {
	Title      string
	Subtitle   string
	Objectives []QuestObjective
}

var stage1Templates = []questTemplate{
	{
		Title:    "Entspannter Ufer-Mix",
		Subtitle: "Klassisches Grund- & Posenangeln an Moskitosee, Windenbach oder Alter Festung",
		Objectives: []QuestObjective{
			{LabelDE: "Rotauge", FishKeys: []string{"c.roach", "syb_roach", "taran", "vobla"}, Target: 5},
			{LabelDE: "Brasse", FishKeys: []string{"bream", "b_bream"}, Target: 3},
			{LabelDE: "Schleie", FishKeys: []string{"tench", "g_tench", "kw_tench"}, Target: 1},
		},
	},
	{
		Title:    "Kleinfisch-Sprint am Steg",
		Subtitle: "Schnelle Bisse mit leichter Pose oder Grundrute",
		Objectives: []QuestObjective{
			{LabelDE: "Ukelei (Laube)", FishKeys: []string{"c_bleak"}, Target: 8},
			{LabelDE: "Barsch", FishKeys: []string{"perch"}, Target: 3},
			{LabelDE: "Grasfrosch", FishKeys: []string{"frog"}, Target: 1},
		},
	},
	{
		Title:    "Stillwasser-Feierabend",
		Subtitle: "Gemütlicher Abend auf Friedfisch mit Wurm, Made oder Teig",
		Objectives: []QuestObjective{
			{LabelDE: "Karausche oder Giebel", FishKeys: []string{"crucian", "c.carp"}, Target: 6},
			{LabelDE: "Güster", FishKeys: []string{"s.bream"}, Target: 3},
			{LabelDE: "Rotfeder", FishKeys: []string{"rudd"}, Target: 2},
		},
	},
	{
		Title:    "Fluss-Aufwärmrunde",
		Subtitle: "Strömungsfische am Windenbach, Belaja oder Donez",
		Objectives: []QuestObjective{
			{LabelDE: "Döbel oder Aland", FishKeys: []string{"e.chub", "s.orfe", "ide"}, Target: 3},
			{LabelDE: "Rotauge", FishKeys: []string{"c.roach", "syb_roach"}, Target: 4},
			{LabelDE: "Kaulbarsch oder Gründling", FishKeys: []string{"ruffe", "ruffe_n", "gudgeon"}, Target: 3},
		},
	},
	{
		Title:    "Krautkanten-Runde",
		Subtitle: "Zwischen Seerosen & Schilf auf klassische Friedfische",
		Objectives: []QuestObjective{
			{LabelDE: "Schleie", FishKeys: []string{"tench", "g_tench", "kw_tench"}, Target: 2},
			{LabelDE: "Karausche oder Giebel", FishKeys: []string{"crucian", "c.carp"}, Target: 5},
			{LabelDE: "Beliebige Fische gesamt", Target: 10},
		},
	},
}

var stage2Templates = []questTemplate{
	{
		Title:    "Alte Festung Allrounder",
		Subtitle: "Karpfen, Friedfisch und ein Räuber in einer lockeren Abendrunde",
		Objectives: []QuestObjective{
			{LabelDE: "Karpfen (Schuppen-/Spiegel-/Wild-)", FishKeys: []string{"carp", "m_carp", "l_carp", "r_carp", "f_carp", "n_carp", "sazan"}, Target: 2},
			{LabelDE: "Schleie", FishKeys: []string{"tench", "g_tench", "kw_tench"}, Target: 1},
			{LabelDE: "Güster oder Brasse", FishKeys: []string{"s.bream", "bream"}, Target: 4},
			{LabelDE: "Hecht", FishKeys: []string{"n.pike"}, Target: 1},
		},
	},
	{
		Title:    "Räuber-Stunde",
		Subtitle: "Spinnrute oder Köderfisch auf klassische Raubfische",
		Objectives: []QuestObjective{
			{LabelDE: "Hecht", FishKeys: []string{"n.pike"}, Target: 2},
			{LabelDE: "Barsch", FishKeys: []string{"perch"}, Target: 4},
			{LabelDE: "Zander oder Quappe", FishKeys: []string{"e.pikeperch", "burbot"}, Target: 1},
		},
	},
	{
		Title:    "Weißfisch-Strecke",
		Subtitle: "Voller Kescher beim Grund- und Posenangeln",
		Objectives: []QuestObjective{
			{LabelDE: "Brasse", FishKeys: []string{"bream", "b_bream"}, Target: 5},
			{LabelDE: "Güster", FishKeys: []string{"s.bream"}, Target: 4},
			{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: 4},
		},
	},
	{
		Title:    "Gras- & Karpfen-Abend",
		Subtitle: "Kohlblatt, Kartoffel, Mais oder Boilie auswerfen",
		Objectives: []QuestObjective{
			{LabelDE: "Weißer/Schwarzer Amur oder Karpfen", FishKeys: []string{"w_amur", "b_amur", "carp", "m_carp", "l_carp", "r_carp", "sazan"}, Target: 3},
			{LabelDE: "Schleie", FishKeys: []string{"tench", "g_tench", "kw_tench"}, Target: 2},
			{LabelDE: "Karausche oder Giebel", FishKeys: []string{"crucian", "c.carp"}, Target: 3},
		},
	},
	{
		Title:    "Fluss-Spinnrunde",
		Subtitle: "Aktives Angeln mit Spinner, Blinker oder Wobbler",
		Objectives: []QuestObjective{
			{LabelDE: "Barsch", FishKeys: []string{"perch"}, Target: 4},
			{LabelDE: "Döbel, Rapfen oder Forelle", FishKeys: []string{"e.chub", "asp", "riv_brown_trout", "lake_trout", "rainbow_trout", "grayling"}, Target: 3},
			{LabelDE: "Beliebige Fische gesamt", Target: 12},
		},
	},
}

var stage3Templates = []questTemplate{
	{
		Title:    "Feierabend-Chatjäger",
		Subtitle: "Zeige konstante Bisse auf deinem Lieblingsgewässer",
		Objectives: []QuestObjective{
			{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: 6},
			{LabelDE: "Fische ab 1,5 kg", MinWeightG: 1500, Target: 3},
			{LabelDE: "Beliebige Fische gesamt", Target: 15},
		},
	},
	{
		Title:    "Großfisch-Probe",
		Subtitle: "Ein paar ordentliche Brocken für den Wochenabschluss",
		Objectives: []QuestObjective{
			{LabelDE: "Fische ab 2,0 kg", MinWeightG: 2000, Target: 3},
			{LabelDE: "Karpfen, Amur oder Hecht", FishKeys: []string{"carp", "m_carp", "l_carp", "r_carp", "sazan", "w_amur", "b_amur", "n.pike"}, Target: 2},
			{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: 5},
		},
	},
	{
		Title:    "Nachtschicht & Dämmerung",
		Subtitle: "Perfekt für Aal, Quappe, Brasse oder Schleie",
		Objectives: []QuestObjective{
			{LabelDE: "Aal, Quappe oder Brasse", FishKeys: []string{"eel", "burbot", "bream"}, Target: 4},
			{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: 5},
			{LabelDE: "Beliebige Fische gesamt", Target: 12},
		},
	},
	{
		Title:    "Silber-Kescher",
		Subtitle: "Ordentlich Fische landen und die Wochenreihe vollenden",
		Objectives: []QuestObjective{
			{LabelDE: "Beliebige Fische gesamt", Target: 18},
			{LabelDE: "Chat-Fische (beliebige Art)", MinGrade: 2, Target: 6},
			{LabelDE: "Fische ab 1,0 kg", MinWeightG: 1000, Target: 4},
		},
	},
}

func currentWeekKey(now time.Time) string {
	y, w := now.ISOWeek()
	return fmt.Sprintf("%04d-W%02d", y, w)
}

func generateWeeklyQuestSeries(uid int64, weekKey string, seriesNum int, now time.Time) WeeklyQuestSeriesState {
	t1 := stage1Templates[cryptoRandIntn(len(stage1Templates))]
	t2 := stage2Templates[cryptoRandIntn(len(stage2Templates))]
	t3 := stage3Templates[cryptoRandIntn(len(stage3Templates))]
	cloneObjs := func(src []QuestObjective) []QuestObjective {
		dst := make([]QuestObjective, len(src))
		for i, o := range src {
			cp := o
			if len(o.FishKeys) > 0 {
				cp.FishKeys = append([]string(nil), o.FishKeys...)
			}
			dst[i] = cp
		}
		return dst
	}
	nowTs := float64(now.Unix())
	return WeeklyQuestSeriesState{
		UID:          uid,
		WeekKey:      weekKey,
		SeriesNumber: seriesNum,
		Stages: []WeeklyQuestStage{
			{
				Stage:      1,
				Title:      t1.Title,
				Subtitle:   t1.Subtitle,
				Objectives: cloneObjs(t1.Objectives),
				Reward: QuestRewardSpec{
					Silver:       500,
					HappyHourMin: 60,
					GoldBaitQty:  10,
					SummaryDE:    "+500 Silber · +60 Min. Happy Hour · 10× Goldköder",
				},
				StartedTS: nowTs,
				Unlocked:  true,
			},
			{
				Stage:      2,
				Title:      t2.Title,
				Subtitle:   t2.Subtitle,
				Objectives: cloneObjs(t2.Objectives),
				Reward: QuestRewardSpec{
					PremiumDays:  3,
					HappyHourMin: 60,
					ShopCons:     true,
					SummaryDE:    "+3 Tage Premium · +60 Min. Happy Hour · Shop-Zubehör (Schnur/Haken/Pose)",
				},
				Unlocked: false,
			},
			{
				Stage:      3,
				Title:      t3.Title,
				Subtitle:   t3.Subtitle,
				Objectives: cloneObjs(t3.Objectives),
				Reward: QuestRewardSpec{
					Gold:         5,
					Silver:       750,
					HappyHourMin: 120,
					GoldBaitQty:  10,
					SummaryDE:    "+5 Gold · +750 Silber · +120 Min. Happy Hour · 10× Goldköder",
				},
				Unlocked: false,
			},
		},
		SeriesBonus: QuestRewardSpec{
			EventConsBox: true,
			HappyHourMin: 120,
			Points:       50,
			SummaryDE:    "🎁 Zufälliges Weihnachts-/Event-Verbrauchsgeschenk (Essen, Getränke, Schnur/Haken/Posen-Box) · +120 Min. Happy Hour · +50 Pkt.",
		},
	}
}

func evaluateQuestProgress(db *sql.DB, st *WeeklyQuestSeriesState) {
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

		// Query catches since stage.StartedTS.
		rows, err := db.Query(`
			SELECT COALESCE(fish_key,''), COALESCE(grade,0), COALESCE(weight_g,0)
			FROM catch_log
			WHERE ts >= ? AND (uid = ? OR uid = 0)
		`, stage.StartedTS, st.UID)
		if err != nil {
			continue
		}
		type cRow struct {
			fk      string
			grade   int
			weightG int
		}
		var catches []cRow
		for rows.Next() {
			var cr cRow
			if err := rows.Scan(&cr.fk, &cr.grade, &cr.weightG); err == nil {
				catches = append(catches, cr)
			}
		}
		rows.Close()

		stageDone := true
		for j := range stage.Objectives {
			obj := &stage.Objectives[j]
			cnt := 0
			for _, cr := range catches {
				if obj.MinGrade > 0 && cr.grade < obj.MinGrade {
					continue
				}
				if obj.MinWeightG > 0 && cr.weightG < obj.MinWeightG {
					continue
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
		return generateWeeklyQuestSeries(1001001, wk, 1, now), nil
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return WeeklyQuestSeriesState{}, err
	}
	defer db.Close()
	if err := ensurePointsSchema(db); err != nil {
		return WeeklyQuestSeriesState{}, err
	}

	uid, _ := resolvePrimaryUID(db, requestedUID)
	var raw string
	err = db.QueryRow(`SELECT state_json FROM launcher_weekly_quests WHERE uid = ? AND week_key = ?`, uid, wk).Scan(&raw)
	var st WeeklyQuestSeriesState
	if errors.Is(err, sql.ErrNoRows) {
		st = generateWeeklyQuestSeries(uid, wk, 1, now)
		b, _ := json.Marshal(st)
		_, _ = db.Exec(`INSERT OR REPLACE INTO launcher_weekly_quests(uid, week_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
			uid, wk, string(b), float64(now.Unix()))
	} else if err != nil {
		return WeeklyQuestSeriesState{}, err
	} else {
		if err := json.Unmarshal([]byte(raw), &st); err != nil || len(st.Stages) != 3 {
			st = generateWeeklyQuestSeries(uid, wk, 1, now)
		}
		st.UID = uid
		st.WeekKey = wk
	}
	evaluateQuestProgress(db, &st)
	return st, nil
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
	next := generateWeeklyQuestSeries(cur.UID, cur.WeekKey, cur.SeriesNumber+1, now)
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return cur, err
	}
	defer db.Close()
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
		case 21:
			d.Icon = "🔥"
			d.Title = "+5 Gold · 120m HH · 10× Goldköder"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 5, HappyHourMin: 120, GoldBaitQty: 10, SummaryDE: "+5 Gold · +120 Min. Happy Hour · 10× Goldköder"}
		case 30:
			d.Icon = "🏆"
			d.Title = "MONATSPREIS: +15 Gold · 7T Prem · 120m HH · Geschenk"
			d.Milestone = true
			d.Reward = QuestRewardSpec{Gold: 15, PremiumDays: 7, HappyHourMin: 120, EventConsBox: true, SummaryDE: "+15 Gold · +7 Tage Premium · +120 Min. Happy Hour · Event-Geschenk"}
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

	uid, _ := resolvePrimaryUID(db, requestedUID)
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
