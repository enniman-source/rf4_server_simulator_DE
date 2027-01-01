package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	dailyQuestRewardEasy   = 25
	dailyQuestRewardMedium = 45
)

type DailyQuestItem struct {
	Index         int              `json:"index"`
	TemplateKey   string           `json:"template_key"`
	Tier          string           `json:"tier"` // "leicht" or "mittel"
	Title         string           `json:"title"`
	Subtitle      string           `json:"subtitle"`
	Objectives    []QuestObjective `json:"objectives"`
	RewardPoints  int              `json:"reward_points"`
	StartedTS     float64          `json:"started_ts"`
	Completed     bool             `json:"completed"`
	Claimed       bool             `json:"claimed"`
	ClaimedDetail string           `json:"claimed_detail,omitempty"`
}

type DailyQuestState struct {
	UID         int64            `json:"uid"`
	PlayerName  string           `json:"player_name"`
	PlayerLevel int              `json:"player_level"`
	DayKey      string           `json:"day_key"`
	Quests      []DailyQuestItem `json:"quests"`
	RecentKeys  []string         `json:"recent_keys,omitempty"`
}

type dailyWaterOption struct {
	LocLevel string
	WaterDE  string
	MinLevel int
}

// Fixed casual daily-quest water pool:
// 5 starter/early waters + optional Bärensee (only when playerLevel >= 18).
var dailyQuestWaterPool = []dailyWaterOption{
	{LocLevel: "level_002_kirzah_river", WaterDE: "Windenbach", MinLevel: 1},
	{LocLevel: "level_001_lake", WaterDE: "Moskitosee", MinLevel: 1},
	{LocLevel: "level_019_american_pond", WaterDE: "Elk Lake", MinLevel: 1},
	{LocLevel: "level_010_belaya", WaterDE: "Belaja", MinLevel: 12},
	{LocLevel: "level_004_torfyanoe_ozero", WaterDE: "Alter Festungssee", MinLevel: 12},
	{LocLevel: "level_007_grass_lake", WaterDE: "Bärensee", MinLevel: 18},
}

type dailyQuestTemplate struct {
	Key            string
	Tier           string // "leicht" or "mittel"
	Title          string
	Subtitle       string
	MinLevel       int
	SkillCat       int     // 0=any, 1=float, 2=spin, 3=bottom
	MinSkillPct    float64 // required category mastery %
	RequiredNodeID int64   // optional required rig/skill node in skill_node
	FishKeys       []string
	TackleCat      int
	Target         int
	RewardPoints   int
	PickWater      bool
}

var dailyQuestTemplates = []dailyQuestTemplate{
	// Tier 1: Leicht (25 Punkte, ~10-20 Min.)
	{
		Key: "dq1_float_10", Tier: "leicht",
		Title: "Entspanntes Posenangeln", Subtitle: "Fange 10 Fische mit Stipprute oder Posenrute",
		MinLevel: 1, SkillCat: 1, MinSkillPct: 0, TackleCat: 1, Target: 10, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_bottom_10", Tier: "leicht",
		Title: "Einfache Grundrunde", Subtitle: "Fange 10 Fische mit der einfachen Grundmontage",
		MinLevel: 1, SkillCat: 3, MinSkillPct: 0, TackleCat: 3, Target: 10, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_roach_5", Tier: "leicht",
		Title: "Rotaugen-Snack", Subtitle: "Fange 5 Rotaugen (mit Wurm, Teig oder Brei)",
		MinLevel: 1, FishKeys: []string{"c.roach"}, Target: 5, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_crucian_5", Tier: "leicht",
		Title: "Karauschen & Giebel", Subtitle: "Fange 5 Karauschen oder Giebel am Ufer",
		MinLevel: 1, FishKeys: []string{"crucian", "c.carp"}, Target: 5, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_bream_5", Tier: "leicht",
		Title: "Brassen-Korb", Subtitle: "Fange 5 Brassen oder Güstern",
		MinLevel: 1, FishKeys: []string{"bream", "s.bream"}, Target: 5, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_perch_5", Tier: "leicht",
		Title: "Barsch-Jagd", Subtitle: "Fange 5 Flussbarsche (Pose, Grund oder Spinn)",
		MinLevel: 1, FishKeys: []string{"perch"}, Target: 5, RewardPoints: dailyQuestRewardEasy,
	},
	{
		Key: "dq1_spin_8", Tier: "leicht",
		Title: "Leichtes Spinnfischen", Subtitle: "Fange 8 Fische mit der Spinnrute (Spinner, Blinker oder Wobbler)",
		MinLevel: 1, SkillCat: 2, MinSkillPct: 0, TackleCat: 2, Target: 8, RewardPoints: dailyQuestRewardEasy,
	},
	// Tier 2: Mittel (45 Punkte, ~20-40 Min.)
	{
		Key: "dq2_water_tour", Tier: "mittel",
		Title: "Tagesausflug am Hausgewässer", Subtitle: "Fange 10 Fische an einem freigeschalteten Startgewässer",
		MinLevel: 1, Target: 10, RewardPoints: dailyQuestRewardMedium, PickWater: true,
	},
	{
		Key: "dq2_tench_3", Tier: "mittel",
		Title: "Schleien-Ansitz", Subtitle: "Fange 3 Schleien (Moskitosee, Festungssee oder Bärensee)",
		MinLevel: 12, FishKeys: []string{"tench"}, Target: 3, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_bottom_12", Tier: "mittel",
		Title: "Grundmontage-Ausdauer", Subtitle: "Fange 12 Fische mit der Grundrute",
		MinLevel: 1, SkillCat: 3, MinSkillPct: 0, TackleCat: 3, Target: 12, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_float_12", Tier: "mittel",
		Title: "Stippen & Posen-Session", Subtitle: "Fange 12 Fische mit Stipp- oder Posenrute",
		MinLevel: 1, SkillCat: 1, MinSkillPct: 0, TackleCat: 1, Target: 12, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_spin_10", Tier: "mittel",
		Title: "Spinn-Session am Fluss", Subtitle: "Fange 10 Fische beim Spinn- oder Jigangeln",
		MinLevel: 1, SkillCat: 2, MinSkillPct: 0, TackleCat: 2, Target: 10, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_spin_pred_5", Tier: "mittel",
		Title: "Raubfisch-Spinnrunde", Subtitle: "Fange 5 Barsche, Hechte, Döbel oder Forellen mit Spinnrute",
		MinLevel: 1, SkillCat: 2, MinSkillPct: 0, TackleCat: 2, FishKeys: []string{"perch", "n.pike", "e.chub", "riv_brown_trout", "lm_b_bass", "sm_bass"}, Target: 5, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_pred_6", Tier: "mittel",
		Title: "Leichte Räuber-Runde", Subtitle: "Fange 6 Barsche, Döbel oder Rapfen",
		MinLevel: 1, SkillCat: 2, FishKeys: []string{"perch", "e.chub", "asp"}, Target: 6, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_float_coarse_8", Tier: "mittel",
		Title: "Weißfisch-Posenrunde", Subtitle: "Fange 8 Rotaugen, Rotfedern, Ukeleien oder Güstern mit der Pose",
		MinLevel: 1, SkillCat: 1, TackleCat: 1, FishKeys: []string{"c.roach", "rudd", "c_bleak", "s.bream"}, Target: 8, RewardPoints: dailyQuestRewardMedium,
	},
	{
		Key: "dq2_bottom_bream_6", Tier: "mittel",
		Title: "Brassen- & Karauschen-Grundrunde", Subtitle: "Fange 6 Brassen, Güstern oder Karauschen mit der Grundrute",
		MinLevel: 1, SkillCat: 3, TackleCat: 3, FishKeys: []string{"bream", "s.bream", "crucian"}, Target: 6, RewardPoints: dailyQuestRewardMedium,
	},
}

func currentDayKey(now time.Time) string {
	if now.IsZero() {
		now = time.Now()
	}
	return now.Format("2006-01-02")
}

func playerCatSkillPct(db *sql.DB, uid int64, cat int) float64 {
	if db == nil || uid <= 0 || cat <= 0 {
		return 0
	}
	var pts float64
	if err := db.QueryRow(`SELECT COALESCE(points, 0) FROM skill WHERE uid = ? AND skill_id = ?`, uid, cat).Scan(&pts); err == nil {
		return pts
	}
	return 0
}

func playerHasSkillNode(db *sql.DB, uid int64, nodeID int64) bool {
	if nodeID <= 0 {
		return true
	}
	if db == nil || uid <= 0 {
		return false
	}
	var lvl int
	if err := db.QueryRow(`SELECT COALESCE(level, 0) FROM skill_node WHERE uid = ? AND node_id = ?`, uid, nodeID).Scan(&lvl); err == nil {
		return lvl > 0
	}
	return false
}

// resolvePlayerAnglerCat returns 1=float, 2=spin, 3=bottom, or 0=allrounder.
func resolvePlayerAnglerCat(db *sql.DB, uid int64) int {
	if db == nil || uid <= 0 {
		return 0
	}
	var raw string
	if err := db.QueryRow(`SELECT v FROM kv WHERE k = ?`, fmt.Sprintf("angler_type:%d", uid)).Scan(&raw); err == nil {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "float", "stippe", "1":
			return 1
		case "spin", "spinning", "2":
			return 2
		case "bottom", "grund", "3":
			return 3
		case "allrounder", "all", "0":
			return 0
		}
	}
	// Fallback: if no explicit angler_type KV exists, infer only when a single category has points > 0.
	p1 := playerCatSkillPct(db, uid, 1)
	p2 := playerCatSkillPct(db, uid, 2)
	p3 := playerCatSkillPct(db, uid, 3)
	if p1 > 0 && p2 == 0 && p3 == 0 {
		return 1
	}
	if p2 > 0 && p1 == 0 && p3 == 0 {
		return 2
	}
	if p3 > 0 && p1 == 0 && p2 == 0 {
		return 3
	}
	return 0
}

func dailyQuestEligible(db *sql.DB, uid int64, playerLevel int, tmpl dailyQuestTemplate) bool {
	if playerLevel < tmpl.MinLevel {
		return false
	}
	anglerCat := resolvePlayerAnglerCat(db, uid)
	if anglerCat > 0 && tmpl.SkillCat > 0 && tmpl.SkillCat != anglerCat {
		return false
	}
	if tmpl.MinSkillPct > 0 && playerCatSkillPct(db, uid, tmpl.SkillCat) < tmpl.MinSkillPct {
		return false
	}
	if tmpl.RequiredNodeID > 0 && !playerHasSkillNode(db, uid, tmpl.RequiredNodeID) {
		return false
	}
	return true
}

func unlockedDailyWaters(playerLevel int) []dailyWaterOption {
	out := make([]dailyWaterOption, 0, len(dailyQuestWaterPool))
	for _, w := range dailyQuestWaterPool {
		if playerLevel >= w.MinLevel {
			out = append(out, w)
		}
	}
	if len(out) == 0 {
		out = append(out, dailyQuestWaterPool[0])
	}
	return out
}

func pickDailyTemplate(db *sql.DB, uid int64, playerLevel int, tier string, avoid map[string]bool) dailyQuestTemplate {
	candidates := make([]dailyQuestTemplate, 0, len(dailyQuestTemplates))
	fallback := make([]dailyQuestTemplate, 0, len(dailyQuestTemplates))
	for _, tmpl := range dailyQuestTemplates {
		if tmpl.Tier != tier || !dailyQuestEligible(db, uid, playerLevel, tmpl) {
			continue
		}
		fallback = append(fallback, tmpl)
		if !avoid[tmpl.Key] {
			candidates = append(candidates, tmpl)
		}
	}
	pool := candidates
	if len(pool) == 0 {
		pool = fallback
	}
	return pool[cryptoRandIntn(len(pool))]
}

func buildDailyQuestItem(idx int, tmpl dailyQuestTemplate, playerLevel int, now time.Time) DailyQuestItem {
	obj := QuestObjective{
		LabelDE:   tmpl.Subtitle,
		FishKeys:  append([]string(nil), tmpl.FishKeys...),
		TackleCat: tmpl.TackleCat,
		Target:    tmpl.Target,
	}
	title := tmpl.Title
	subtitle := tmpl.Subtitle
	if tmpl.PickWater {
		waters := unlockedDailyWaters(playerLevel)
		w := waters[cryptoRandIntn(len(waters))]
		obj.LocLevel = w.LocLevel
		obj.WaterDE = w.WaterDE
		obj.LabelDE = fmt.Sprintf("Fange %d Fische am %s", tmpl.Target, w.WaterDE)
		title = fmt.Sprintf("Tagesausflug: %s", w.WaterDE)
		subtitle = obj.LabelDE
	}
	return DailyQuestItem{
		Index:        idx,
		TemplateKey:  tmpl.Key,
		Tier:         tmpl.Tier,
		Title:        title,
		Subtitle:     subtitle,
		Objectives:   []QuestObjective{obj},
		RewardPoints: tmpl.RewardPoints,
		StartedTS:    float64(now.Unix()),
	}
}

func generateDailyQuests(db *sql.DB, uid int64, playerName string, playerLevel int, dayKey string, recent []string, now time.Time) DailyQuestState {
	avoid := make(map[string]bool, len(recent)+2)
	for _, k := range recent {
		avoid[k] = true
	}
	t1 := pickDailyTemplate(db, uid, playerLevel, "leicht", avoid)
	avoid[t1.Key] = true
	t2 := pickDailyTemplate(db, uid, playerLevel, "mittel", avoid)

	q1 := buildDailyQuestItem(1, t1, playerLevel, now)
	q2 := buildDailyQuestItem(2, t2, playerLevel, now)
	recent = appendRecentKey(recent, t1.Key)
	recent = appendRecentKey(recent, t2.Key)

	return DailyQuestState{
		UID:         uid,
		PlayerName:  playerName,
		PlayerLevel: playerLevel,
		DayKey:      dayKey,
		Quests:      []DailyQuestItem{q1, q2},
		RecentKeys:  recent,
	}
}

func evaluateDailyQuestProgress(db *sql.DB, st *DailyQuestState) {
	if db == nil || st == nil || len(st.Quests) == 0 {
		return
	}
	var minStart float64
	for _, q := range st.Quests {
		if q.StartedTS > 0 && (minStart == 0 || q.StartedTS < minStart) {
			minStart = q.StartedTS
		}
	}
	rows, err := db.Query(`PRAGMA table_info(catch_log)`)
	if err != nil {
		return
	}
	hasLocLevel, hasLoc, hasTackleCat := false, false, false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil {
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
	rows.Close()

	locLevelExpr, locExpr, tackleExpr := "''", "''", "0"
	if hasLocLevel {
		locLevelExpr = "COALESCE(loc_level,'')"
	}
	if hasLoc {
		locExpr = "COALESCE(loc,'')"
	}
	if hasTackleCat {
		tackleExpr = "COALESCE(tackle_cat,0)"
	}

	type catchRow struct {
		ts        float64
		fk        string
		locLevel  string
		loc       string
		tackleCat int
	}
	qRows, err := db.Query(fmt.Sprintf(`
		SELECT COALESCE(ts,0), COALESCE(fish_key,''), %s, %s, %s
		FROM catch_log
		WHERE ts >= ? AND uid = ?
	`, locLevelExpr, locExpr, tackleExpr), minStart, st.UID)
	if err != nil {
		return
	}
	defer qRows.Close()

	var catches []catchRow
	for qRows.Next() {
		var cr catchRow
		if qRows.Scan(&cr.ts, &cr.fk, &cr.locLevel, &cr.loc, &cr.tackleCat) == nil {
			catches = append(catches, cr)
		}
	}

	locByLevel := make(map[string]string, len(AllWaters))
	for _, w := range AllWaters {
		locByLevel[w.LevelKey] = w.Loc
	}

	for i := range st.Quests {
		q := &st.Quests[i]
		if q.Claimed {
			q.Completed = true
			for j := range q.Objectives {
				q.Objectives[j].Current = q.Objectives[j].Target
				q.Objectives[j].Done = true
			}
			continue
		}
		allDone := true
		for j := range q.Objectives {
			obj := &q.Objectives[j]
			cnt := 0
			for _, cr := range catches {
				if cr.ts < q.StartedTS {
					continue
				}
				if len(obj.FishKeys) > 0 {
					matched := false
					for _, want := range obj.FishKeys {
						if strings.EqualFold(cr.fk, want) {
							matched = true
							break
						}
					}
					if !matched {
						continue
					}
				}
				if obj.LocLevel != "" {
					wantLoc := locByLevel[obj.LocLevel]
					if cr.locLevel != obj.LocLevel && (wantLoc == "" || cr.loc != wantLoc) {
						continue
					}
				}
				if obj.TackleCat > 0 && cr.tackleCat != obj.TackleCat {
					continue
				}
				cnt++
			}
			if cnt > obj.Target {
				cnt = obj.Target
			}
			obj.Current = cnt
			obj.Done = cnt >= obj.Target
			if !obj.Done {
				allDone = false
			}
		}
		q.Completed = allDone
	}
}

func (m *Manager) GetDailyQuests(requestedUID int64, now time.Time) (DailyQuestState, error) {
	if now.IsZero() {
		now = time.Now()
	}
	dayKey := currentDayKey(now)
	out := DailyQuestState{DayKey: dayKey, Quests: []DailyQuestItem{}}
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

	uid, pName, err := resolveStrictProfileUID(db, requestedUID)
	if err != nil {
		return out, err
	}
	lvl := playerLevelForUID(db, uid)

	var stateJSON string
	err = db.QueryRow(`SELECT state_json FROM launcher_daily_quests WHERE uid = ? AND day_key = ?`, uid, dayKey).Scan(&stateJSON)
	if errors.Is(err, sql.ErrNoRows) {
		var recent []string
		var prevJSON string
		if prevErr := db.QueryRow(`SELECT state_json FROM launcher_daily_quests WHERE uid = ? ORDER BY updated_ts DESC LIMIT 1`, uid).Scan(&prevJSON); prevErr == nil {
			var prev DailyQuestState
			if json.Unmarshal([]byte(prevJSON), &prev) == nil {
				recent = prev.RecentKeys
			}
		}
		st := generateDailyQuests(db, uid, pName, lvl, dayKey, recent, now)
		b, _ := json.Marshal(st)
		if _, insErr := db.Exec(`INSERT OR REPLACE INTO launcher_daily_quests(uid, day_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
			uid, dayKey, string(b), float64(now.Unix())); insErr != nil {
			return out, insErr
		}
		evaluateDailyQuestProgress(db, &st)
		return st, nil
	} else if err != nil {
		return out, err
	}

	var st DailyQuestState
	if err := json.Unmarshal([]byte(stateJSON), &st); err != nil {
		st = generateDailyQuests(db, uid, pName, lvl, dayKey, nil, now)
	}
	st.UID = uid
	st.PlayerName = pName
	st.PlayerLevel = lvl
	evaluateDailyQuestProgress(db, &st)
	return st, nil
}

func (m *Manager) ClaimDailyQuest(requestedUID int64, index int, now time.Time) (DailyQuestState, string, error) {
	if now.IsZero() {
		now = time.Now()
	}
	if index < 1 || index > 2 {
		return DailyQuestState{}, "", errors.New("Ungültige Tagesquest")
	}
	st, err := m.GetDailyQuests(requestedUID, now)
	if err != nil {
		return st, "", err
	}
	_, _ = m.SyncAndGetPoints(st.UID)

	idx := index - 1
	if idx >= len(st.Quests) {
		return st, "", errors.New("Tagesquest nicht gefunden")
	}
	if st.Quests[idx].Claimed {
		return st, "", errors.New("Tagesquest-Belohnung wurde bereits abgeholt")
	}
	if !st.Quests[idx].Completed {
		return st, "", errors.New("Tagesquest-Ziel noch nicht erfüllt")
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

	var curJSON string
	if err := tx.QueryRow(`SELECT state_json FROM launcher_daily_quests WHERE uid = ? AND day_key = ?`, st.UID, st.DayKey).Scan(&curJSON); err == nil {
		var cur DailyQuestState
		if json.Unmarshal([]byte(curJSON), &cur) == nil && idx < len(cur.Quests) {
			if cur.Quests[idx].Claimed {
				return st, "", errors.New("Tagesquest-Belohnung wurde bereits abgeholt")
			}
			st = cur
		}
	}

	pts := st.Quests[idx].RewardPoints
	nowTs := float64(now.Unix())
	if _, err := tx.Exec(`UPDATE launcher_points SET balance = balance + ?, updated_ts = ? WHERE uid = ?`, pts, nowTs, st.UID); err != nil {
		return st, "", err
	}
	reason := fmt.Sprintf("Tagesquest %d: %s", index, st.Quests[idx].Title)
	if _, err := tx.Exec(`INSERT INTO launcher_point_ledger(uid, delta, reason, created_ts) VALUES (?, ?, ?, ?)`,
		st.UID, pts, reason, nowTs); err != nil {
		return st, "", err
	}
	st.Quests[idx].Claimed = true
	st.Quests[idx].ClaimedDetail = fmt.Sprintf("+%d Angelpunkte", pts)
	b, _ := json.Marshal(st)
	if _, err := tx.Exec(`INSERT OR REPLACE INTO launcher_daily_quests(uid, day_key, state_json, updated_ts) VALUES (?, ?, ?, ?)`,
		st.UID, st.DayKey, string(b), nowTs); err != nil {
		return st, "", err
	}
	if err := tx.Commit(); err != nil {
		return st, "", err
	}
	nextSt, _ := m.GetDailyQuests(st.UID, now)
	return nextSt, fmt.Sprintf("☀️ Tagesquest %d abgeschlossen: +%d Angelpunkte!", index, pts), nil
}
