package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"rf4server/internal/gameserver"
	"rf4server/internal/i18n"
)

// TuningState holds safe player-facing server comfort & gameplay settings
// (deliberately excluding ecology/fish weights & bait rules so the calibrated 18 waters stay protected).
type TuningState struct {
	WorkshopInstantRepair bool    `json:"workshop_instant_repair"`
	ConditionHealthOn     bool    `json:"condition_health_enabled"`
	ConditionFishingPause bool    `json:"condition_fishing_pause_enabled"`
	HappyHourEnabled      bool    `json:"happy_hour_enabled"`
	HappyHourDailyMinutes int     `json:"happy_hour_daily_minutes"`
	BiteOffEnabled        bool    `json:"bite_off_enabled"`
	BiteDelayScale        float64 `json:"bite_delay_scale"`
	SonarEcho             bool    `json:"sonar_echo"`
	SkillGainMode         string  `json:"skill_gain_mode"` // native, fixed100
}

type PlayerSummary struct {
	UID            int64   `json:"uid"`
	Name           string  `json:"name"`
	Level          int64   `json:"level"`
	XP             int64   `json:"xp"`
	Silver         float64 `json:"silver"`
	Gold           float64 `json:"gold"`
	Membership     int64   `json:"membership"` // 0=Kein, 1=Zeitbegrenzt, 2=Dauerhaft
	MembershipExp  int64   `json:"membership_exp"`
	MembershipText string  `json:"membership_text"`
	LastWaterDE    string  `json:"last_water_de"`
	EnergyPct      int     `json:"energy_pct"`
	HealthPct      int     `json:"health_pct"`
	ComfortPct     int     `json:"comfort_pct"`
}

type PlayerUpdateRequest struct {
	UID        int64    `json:"uid"`
	Name       *string  `json:"name"`
	Level      *int64   `json:"level"`
	Silver     *float64 `json:"silver"` // human silver, converted to *100 cents
	Gold       *float64 `json:"gold"`   // human gold, converted to *100 cents
	Membership *int64   `json:"membership"`
	PremDays   *int64   `json:"prem_days"`
}

type ItemSearchResult struct {
	ItemID string `json:"item_id"`
	NameDE string `json:"name_de"`
	Kind   string `json:"kind"`
}

var skillGainKeys = []string{
	"skill_gain_pct_float",
	"skill_gain_pct_spin",
	"skill_gain_pct_bottom",
	"skill_gain_pct_sea",
	"skill_gain_pct_baits",
	"skill_gain_pct_groundbait",
	"skill_gain_pct_lures",
	"skill_gain_pct_cooking",
}

func (m *Manager) GetTuningState() (TuningState, error) {
	st := TuningState{
		WorkshopInstantRepair: true,
		ConditionHealthOn:     false,
		ConditionFishingPause: false,
		HappyHourEnabled:      true,
		HappyHourDailyMinutes: 60,
		BiteOffEnabled:        false,
		BiteDelayScale:        0.90,
		SonarEcho:             true,
		SkillGainMode:         "native",
	}
	if !fileExists(m.dbPath) {
		return st, nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return st, err
	}
	defer db.Close()

	vals := map[string]string{}
	rows, err := db.Query(`SELECT key, value FROM tunables`)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			vals[k] = strings.TrimSpace(v)
		}
	}

	if v, ok := vals["workshop_instant_repair"]; ok {
		st.WorkshopInstantRepair = v == "1"
	}
	if v, ok := vals["condition_health_enabled"]; ok {
		st.ConditionHealthOn = v == "1"
	}
	if v, ok := vals["condition_fishing_pause_enabled"]; ok {
		st.ConditionFishingPause = v == "1"
	}
	if v, ok := vals["happy_hour_enabled"]; ok {
		st.HappyHourEnabled = v == "1"
	}
	if v, ok := vals["happy_hour_daily_minutes"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 15 {
			st.HappyHourDailyMinutes = n
		}
	}
	if v, ok := vals["bite_off_enabled"]; ok {
		st.BiteOffEnabled = v == "1"
	}
	if v, ok := vals["bite_delay_scale"]; ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0.3 && f <= 2.0 {
			st.BiteDelayScale = round2(f)
		}
	}
	if v, ok := vals["sonar_echo"]; ok {
		st.SonarEcho = v == "1"
	}
	all100 := true
	for _, k := range skillGainKeys {
		if vals[k] != "100" && vals[k] != "100.0" {
			all100 = false
			break
		}
	}
	if all100 {
		st.SkillGainMode = "fixed100"
	}
	return st, nil
}

func (m *Manager) SaveTuningState(req TuningState) (TuningState, error) {
	if !fileExists(m.dbPath) {
		return TuningState{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	if req.HappyHourDailyMinutes < 15 {
		req.HappyHourDailyMinutes = 15
	}
	if req.HappyHourDailyMinutes > 1440 {
		req.HappyHourDailyMinutes = 1440
	}
	if req.BiteDelayScale < 0.40 {
		req.BiteDelayScale = 0.40
	}
	if req.BiteDelayScale > 1.60 {
		req.BiteDelayScale = 1.60
	}
	boolStr := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return TuningState{}, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return TuningState{}, err
	}
	defer tx.Rollback()

	nowTs := float64(time.Now().Unix())
	upsert := func(k, v string) error {
		_, err := tx.Exec(`
			INSERT INTO tunables(key, value, updated_by, updated_ts)
			VALUES (?, ?, 'rf4_launcher', ?)
			ON CONFLICT(key) DO UPDATE SET
				value = excluded.value,
				updated_by = excluded.updated_by,
				updated_ts = excluded.updated_ts
		`, k, v, nowTs)
		return err
	}

	updates := [][2]string{
		{"workshop_instant_repair", boolStr(req.WorkshopInstantRepair)},
		{"condition_health_enabled", boolStr(req.ConditionHealthOn)},
		{"condition_fishing_pause_enabled", boolStr(req.ConditionFishingPause)},
		{"happy_hour_enabled", boolStr(req.HappyHourEnabled)},
		{"happy_hour_daily_minutes", strconv.Itoa(req.HappyHourDailyMinutes)},
		{"bite_off_enabled", boolStr(req.BiteOffEnabled)},
		{"bite_delay_scale", fmt.Sprintf("%.2f", req.BiteDelayScale)},
		{"sonar_echo", boolStr(req.SonarEcho)},
	}
	for _, kv := range updates {
		if err := upsert(kv[0], kv[1]); err != nil {
			return TuningState{}, err
		}
	}

	// Apply skill gain mode across all 8 skill categories.
	if req.SkillGainMode == "fixed100" {
		for _, k := range skillGainKeys {
			if err := upsert(k, "100"); err != nil {
				return TuningState{}, err
			}
		}
	} else {
		for _, k := range skillGainKeys {
			if _, err := tx.Exec(`DELETE FROM tunables WHERE key = ?`, k); err != nil {
				return TuningState{}, err
			}
		}
	}

	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, `{"op":"reload_tunables"}`, nowTs); err != nil {
		return TuningState{}, err
	}
	if err := tx.Commit(); err != nil {
		return TuningState{}, err
	}
	return m.GetTuningState()
}

func (m *Manager) ListPlayers() ([]PlayerSummary, error) {
	if !fileExists(m.dbPath) {
		return []PlayerSummary{}, nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	levelToWater := map[string]string{}
	for _, w := range AllWaters {
		levelToWater[w.LevelKey] = w.NameDE
	}

	rows, err := db.Query(`
		SELECT p.uid, p.name, p.level, p.xp, p.silver, p.gold,
		       p.membership, p.membership_exp, COALESCE(p.last_level_key, ''),
		       COALESCE(c.primary_value, 1.0), COALESCE(c.secondary_value, 1.0), COALESCE(c.comfort_value, 1.0)
		FROM profile p
		LEFT JOIN player_condition c ON c.uid = p.uid
		ORDER BY p.uid ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []PlayerSummary{}
	for rows.Next() {
		var ps PlayerSummary
		var silverCents, goldCents int64
		var lastLvl string
		var pri, sec, comf float64
		if err := rows.Scan(&ps.UID, &ps.Name, &ps.Level, &ps.XP, &silverCents, &goldCents,
			&ps.Membership, &ps.MembershipExp, &lastLvl, &pri, &sec, &comf); err != nil {
			continue
		}
		ps.Silver = round2(float64(silverCents) / 100.0)
		ps.Gold = round2(float64(goldCents) / 100.0)
		if wName, ok := levelToWater[lastLvl]; ok {
			ps.LastWaterDE = wName
		} else if lastLvl != "" {
			ps.LastWaterDE = lastLvl
		} else {
			ps.LastWaterDE = "—"
		}
		ps.EnergyPct = clampPct(pri)
		ps.HealthPct = clampPct(sec)
		ps.ComfortPct = clampPct(comf)
		switch ps.Membership {
		case 2:
			ps.MembershipText = "Dauerhaft Premium"
		case 1:
			if ps.MembershipExp > time.Now().Unix() {
				days := int((ps.MembershipExp - time.Now().Unix() + 86399) / 86400)
				ps.MembershipText = fmt.Sprintf("Premium (%d Tage)", days)
			} else {
				ps.MembershipText = "Abgelaufen"
			}
		default:
			ps.MembershipText = "Kein Premium"
		}
		out = append(out, ps)
	}
	return out, nil
}

func clampPct(v float64) int {
	p := int(math.Round(v * 100.0))
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func (m *Manager) UpdatePlayer(req PlayerUpdateRequest) error {
	if req.UID <= 0 {
		return errors.New("Ungültige Spieler-UID")
	}
	if !fileExists(m.dbPath) {
		return errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	var curName string
	var curLvl, curXP, curSilver, curGold, curMem, curMemExp int64
	if err := db.QueryRow(`SELECT name, level, xp, silver, gold, membership, membership_exp FROM profile WHERE uid=?`, req.UID).
		Scan(&curName, &curLvl, &curXP, &curSilver, &curGold, &curMem, &curMemExp); err != nil {
		return errors.New("Spielerprofil nicht gefunden")
	}

	name := curName
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		name = strings.TrimSpace(*req.Name)
	}
	var reqLvl *int64
	if req.Level != nil {
		v := *req.Level
		if v < 1 {
			v = 1
		}
		if v > 60 {
			v = 60
		}
		reqLvl = &v
	}
	lvl, xpAfter := gameserver.AdminResolveLevelXP(reqLvl, nil, curLvl, curXP)

	silver := curSilver
	if req.Silver != nil && *req.Silver >= 0 {
		silver = int64(math.Round(*req.Silver * 100.0))
	}
	gold := curGold
	if req.Gold != nil && *req.Gold >= 0 {
		gold = int64(math.Round(*req.Gold * 100.0))
	}

	mem, memExp := curMem, curMemExp
	if req.Membership != nil {
		mem = *req.Membership
		switch mem {
		case 0:
			memExp = 0
		case 1:
			days := int64(30)
			if req.PremDays != nil && *req.PremDays > 0 {
				days = *req.PremDays
			}
			memExp = time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
		case 2:
			memExp = 0
		default:
			return errors.New("Ungültiger Premium-Status")
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	nowTs := float64(time.Now().Unix())
	if _, err := tx.Exec(`
		UPDATE profile SET name=?, level=?, xp=?, silver=?, gold=?, membership=?, membership_exp=?, updated_ts=?
		WHERE uid=?
	`, name, lvl, xpAfter, silver, gold, mem, memExp, nowTs, req.UID); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": req.UID})
	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *Manager) RestorePlayerCondition(uid int64) error {
	if uid <= 0 {
		return errors.New("Ungültige Spieler-UID")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	nowTs := float64(time.Now().Unix())
	if _, err := tx.Exec(`
		INSERT INTO player_condition(uid, primary_value, secondary_value, comfort_value, luck_penalty, updated_ts)
		VALUES (?, 1.0, 1.0, 1.0, 0.0, ?)
		ON CONFLICT(uid) DO UPDATE SET
			primary_value = 1.0, secondary_value = 1.0, comfort_value = 1.0, luck_penalty = 0.0, updated_ts = excluded.updated_ts
	`, uid, nowTs); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": uid})
	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *Manager) ResetPlayerHappyHour(uid int64) error {
	if uid <= 0 {
		return errors.New("Ungültige Spieler-UID")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	nowTs := float64(time.Now().Unix())
	payload, _ := json.Marshal(map[string]any{"op": "reset_happy_hour", "uid": uid})
	_, err = db.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
	return err
}

func (m *Manager) SearchItems(query string, limit int) ([]ItemSearchResult, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if len(q) < 2 {
		return []ItemSearchResult{}, nil
	}
	if limit <= 0 || limit > 40 {
		limit = 25
	}
	if !fileExists(m.dbPath) {
		return []ItemSearchResult{}, nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	deNames := i18n.ItemNames("de")
	enNames := i18n.ItemNames("en")

	rows, err := db.Query(`SELECT item_id, COALESCE(kind, '') FROM item_def ORDER BY item_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []ItemSearchResult{}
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
			matches = append(matches, ItemSearchResult{ItemID: id, NameDE: name, Kind: kind})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		// Exact prefix match first.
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

func (m *Manager) GrantItem(uid int64, itemID string, qty int64) error {
	itemID = strings.TrimSpace(itemID)
	if uid <= 0 || itemID == "" {
		return errors.New("Spieler und Item-ID erforderlich")
	}
	if qty < 1 {
		qty = 1
	}
	if qty > 999 {
		qty = 999
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	var exists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM item_def WHERE item_id = ?`, itemID).Scan(&exists); err != nil || exists == 0 {
		return fmt.Errorf("Item '%s' existiert nicht im Katalog", itemID)
	}
	nowTs := float64(time.Now().Unix())
	payload, _ := json.Marshal(map[string]any{
		"op": "grant_item", "uid": uid, "item_id": itemID, "qty": qty,
	})
	_, err = db.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
	return err
}
