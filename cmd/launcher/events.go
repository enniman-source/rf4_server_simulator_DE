package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type RewardItemView struct {
	ItemID string `json:"item_id"`
	NameDE string `json:"name_de"`
	Qty    int64  `json:"qty"`
}

type RewardStageView struct {
	Stage int              `json:"stage"` // 0 = Gesamt-Abschluss, 1..10 = Etappe
	Label string           `json:"label"`
	Items []RewardItemView `json:"items"`
}

type RewardBranchView struct {
	BranchID int               `json:"branch_id"`
	Title    string            `json:"title"`
	CupID    string            `json:"cup_id"`
	CupDE    string            `json:"cup_de"`
	Stages   []RewardStageView `json:"stages"`
}

type EventOption struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Subtitle    string             `json:"subtitle"`
	Category    string             `json:"category"` // off, newyear, anniversary
	Icon        string             `json:"icon"`
	MainBranch  int                `json:"main_branch"`
	ExtraBranch int                `json:"extra_branch"`
	Branches    string             `json:"branches"`
	TaskSummary string             `json:"task_summary"`
	PresetFile  string             `json:"-"`
	HasRewards  bool               `json:"has_rewards"`
	RewardPaths []RewardBranchView `json:"reward_paths"`
}

type EventsState struct {
	ActiveID         string        `json:"active_id"`
	ActiveLabel      string        `json:"active_label"`
	IsFactoryAll     bool          `json:"is_factory_all"`
	NewYearEnabled   bool          `json:"newyear_enabled"`
	AnnivEnabled     bool          `json:"anniversary_enabled"`
	CurrentBranches  string        `json:"current_branches"`
	BranchMode       string        `json:"branch_mode"` // both, main, extra
	RewardsActive    bool          `json:"rewards_active"`
	EndUnix          int64         `json:"end_unix"`
	EndDateStr       string        `json:"end_date_str"`
	HappyHourEnabled bool          `json:"happy_hour_enabled"`
	Options          []EventOption `json:"options"`
}

type branchMeta struct {
	Title string
	CupID string
	CupDE string
}

var eventBranchMeta = map[int]branchMeta{
	9:  {Title: "MMXXIV (Standard — 7 Etappen)", CupID: "ny_2024_cup", CupDE: "Pokal: Neujahrspreis MMXXIV"},
	10: {Title: "MMXXIV EXTRA (7 Etappen)", CupID: "ny_2024_extra_cup", CupDE: "Pokal: Neujahrspreis MMXXIV EXTRA"},
	11: {Title: "VII · 7 Jahre Standard (7 Etappen)", CupID: "reward_bday24", CupDE: "Pokal: RF4 – 7. Jubiläum"},
	12: {Title: "VII EXTRA · 7 Jahre Extra (7 Etappen)", CupID: "reward_bday24_prem", CupDE: "Pokal: RF4 – 7. Jubiläum Spezial"},
	13: {Title: "MMXXV (Standard — 7 Etappen)", CupID: "ny_2025_cup", CupDE: "Pokal: Neujahrspreis 2025"},
	14: {Title: "2025 EXTRA (10 Etappen)", CupID: "ny_2025_extra_cup", CupDE: "Pokal: Neujahrspreis 2025 Spezial"},
	15: {Title: "VIII · 8 Jahre Standard (7 Etappen)", CupID: "reward_bday25", CupDE: "Pokal: RF4 – 8. Jubiläum"},
	16: {Title: "VIII EXTRA · 8 Jahre Extra (7 Etappen)", CupID: "reward_bday25_prem", CupDE: "Pokal: RF4 – 8. Jubiläum Spezial"},
	17: {Title: "MMXXVI (Standard — 7 Etappen)", CupID: "ny_2026_cup", CupDE: "Pokal: Neujahrspreis 2026"},
	18: {Title: "2026 Spezial (10 Etappen)", CupID: "ny_2026_extra_cup", CupDE: "Pokal: Neujahrspreis 2026 Spezial"},
	19: {Title: "IX · 9 Jahre Standard (7 Etappen)", CupID: "reward_bday26", CupDE: "Pokal: RF4 – 9. Jubiläum"},
	20: {Title: "IX Spezial · 9 Jahre Extra (7 Etappen)", CupID: "reward_bday26_prem", CupDE: "Pokal: RF4 – 9. Jubiläum Spezial"},
}

var eventItemNameOverridesDE = map[string]string{
	"premium_3d":                "3 Tage Premium",
	"premium_7d":                "7 Tage Premium",
	"coupon_chuchelo":           "Gutschein für Präparat (Trophäe)",
	"lim_ny_pack_6":             "Neujahrs-Limonade (6er-Pack)",
	"lim_ny25_pack_6":           "Neujahrs-Limonade 2025 (6er-Pack)",
	"sd_pack_20":                "Schokoladenriegel-Box (20 Stk.)",
	"rot_porto_pack_6":          "Portwein-Box (6 Flaschen)",
	"mono_15397":                "Neujahrs-Monofilschnur",
	"spoon_lures_1725":          "Neujahrs-Blinker-Set",
	"bh_rjs_pack_5":             "Jigkopf-Box (5er-Set)",
	"zdn_bottle_cogn5":          "Cognac (5 Jahre)",
	"gorilka":                   "Gorilka",
	"tele_10231_6":              "Limitierte Neujahrs-Stipprute (6 m)",
	"var_hny_box":               "Festtags-Vareniki-Box",
	"var_hny25_box":             "Festtags-Vareniki-Box 2025",
	"var_hny26_box":             "Festtags-Vareniki-Box 2026",
	"big_coffee_can":            "Große Kaffeedose (Neujahr)",
	"big_coffee_can25":          "Große Kaffeedose 2025",
	"big_coffee_can26":          "Große Kaffeedose 2026",
	"fluoro_nys_pack":           "Fluorocarbon-Set (Neujahr)",
	"fluoro_nys_pack25":         "Fluorocarbon-Set 2025",
	"float_ny_1":                "Neujahrs-Pose",
	"bcr_5996":                  "Limitierte Neujahrs-Baitcastrolle",
	"conv_5994":                 "Limitierte Neujahrs-Multirolle",
	"spin_5995":                 "Limitierte Neujahrs-Stationärrolle",
	"rd_ice_vine":               "Eiswein (Neujahr)",
	"rd_ice_vine25":             "Eiswein 2025",
	"rd_ice_vine26":             "Eiswein 2026",
	"barrel_honey":              "Honigfass (50 Portionen)",
	"fcb_coffee_can":            "Kaffeedose",
	"ab_tea_can":                "Teedose",
	"camp_lamp_03":              "Jubiläums-Laterne",
	"tour_mednoe_120":           "Kupfersee-Reiseticket (5 Tage)",
	"ticket_boat_norw_sea_a_24": "Nordmeer-Bootsticket (24h)",
	"ticket_boat_norw_sea_a_72": "Nordmeer-Bootsticket (72h)",
}

func rewardItemLabelDE(itemID string) string {
	if ov, ok := eventItemNameOverridesDE[itemID]; ok {
		return ov
	}
	if n := baitNameDE(itemID); !looksLikeRawID(n) {
		return n
	}
	return itemID
}

var AllEventOptions = []EventOption{
	{
		ID:          "off",
		Title:       "Alle Events aus",
		Subtitle:    "Kein Saison- oder Jubiläums-Event aktiv — pures, ungestörtes RF4-Angeln ohne Event-Banner.",
		Category:    "off",
		Icon:        "⏸️",
		Branches:    "",
		TaskSummary: "0 Event-Aufgaben aktiv",
	},
	{
		ID:          "ny2026",
		Title:       "Weihnachten & Neujahr 2026",
		Subtitle:    "Winter-Event MMXXVI inklusive 2026-Spezialaufgaben, Festtags-Ködern, Ruten, Rollen und Pokalen.",
		Category:    "newyear",
		Icon:        "🎄",
		MainBranch:  17,
		ExtraBranch: 18,
		Branches:    "17,18",
		TaskSummary: "51 Aufgaben (Standard + Spezial)",
		PresetFile:  "newyear-2026.json",
		HasRewards:  true,
	},
	{
		ID:          "anniv2026",
		Title:       "9 Jahre RF4 Jubiläum (2026)",
		Subtitle:    "Jubiläums-Event IX & 9-Jahre-Spezialherausforderung mit allen Stufen-Geschenken & Pokalen.",
		Category:    "anniversary",
		Icon:        "🎂",
		MainBranch:  19,
		ExtraBranch: 20,
		Branches:    "19,20",
		TaskSummary: "45 Aufgaben (IX + Spezial)",
		PresetFile:  "anniversary-2026.json",
		HasRewards:  true,
	},
	{
		ID:          "ny2025",
		Title:       "Weihnachten & Neujahr 2025",
		Subtitle:    "Neujahrs-Event MMXXV + 2025 Extra-Herausforderungen inklusive Ruten, Rollen, Boxen & Pokalen.",
		Category:    "newyear",
		Icon:        "❄️",
		MainBranch:  13,
		ExtraBranch: 14,
		Branches:    "13,14",
		TaskSummary: "51 Aufgaben (MMXXV + Extra)",
		PresetFile:  "newyear-2025.json",
		HasRewards:  true,
	},
	{
		ID:          "anniv2025",
		Title:       "8 Jahre RF4 Jubiläum (2025)",
		Subtitle:    "Jubiläums-Event VIII & VIII Extra mit den originalen 8-Jahre-Belohnungen & Pokalen.",
		Category:    "anniversary",
		Icon:        "🎉",
		MainBranch:  15,
		ExtraBranch: 16,
		Branches:    "15,16",
		TaskSummary: "42 Aufgaben (VIII + Extra)",
		PresetFile:  "anniversary-2025.json",
		HasRewards:  true,
	},
	{
		ID:          "ny2024",
		Title:       "Weihnachten & Neujahr 2024",
		Subtitle:    "Klassisches Winter-Event MMXXIV + MMXXIV Extra — jetzt inkl. komplettem Belohnungspfad (Rute, 3 Rollen, Premium & Pokale)!",
		Category:    "newyear",
		Icon:        "⛄",
		MainBranch:  9,
		ExtraBranch: 10,
		Branches:    "9,10",
		TaskSummary: "42 Aufgaben (MMXXIV + Extra)",
		PresetFile:  "newyear-2024.json",
		HasRewards:  true,
	},
	{
		ID:          "anniv2024",
		Title:       "7 Jahre RF4 Jubiläum (2024)",
		Subtitle:    "Jubiläums-Event VII & VII Extra mit Ruten-, Rollen-, Box-Belohnungen & Pokalen.",
		Category:    "anniversary",
		Icon:        "🏆",
		MainBranch:  11,
		ExtraBranch: 12,
		Branches:    "11,12",
		TaskSummary: "42 Aufgaben (VII + Extra)",
		PresetFile:  "anniversary-2024.json",
		HasRewards:  true,
	},
}

func (m *Manager) loadRewardPaths(opt EventOption) []RewardBranchView {
	if opt.PresetFile == "" {
		return nil
	}
	presetPath := filepath.Join(m.root, "internal", "admin", "web", "event-reward-presets", opt.PresetFile)
	raw, err := os.ReadFile(presetPath)
	if err != nil {
		return nil
	}
	var parsed map[string]map[string][]struct {
		Item string `json:"item"`
		Qty  int64  `json:"qty"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil
	}

	branchIDs := []int{}
	for k := range parsed {
		if id, err := strconv.Atoi(k); err == nil {
			branchIDs = append(branchIDs, id)
		}
	}
	sort.Ints(branchIDs)

	out := make([]RewardBranchView, 0, len(branchIDs))
	for _, bid := range branchIDs {
		meta := eventBranchMeta[bid]
		bv := RewardBranchView{
			BranchID: bid,
			Title:    meta.Title,
			CupID:    meta.CupID,
			CupDE:    meta.CupDE,
		}
		if bv.Title == "" {
			bv.Title = fmt.Sprintf("Zweig %d", bid)
		}
		stageMap := parsed[strconv.Itoa(bid)]
		stageNums := []int{}
		for sk := range stageMap {
			if sn, err := strconv.Atoi(sk); err == nil {
				stageNums = append(stageNums, sn)
			}
		}
		// Order: Stage 1..N first, then Stage 0 (Gesamt-Abschluss) at the end!
		sort.Slice(stageNums, func(i, j int) bool {
			if stageNums[i] == 0 {
				return false
			}
			if stageNums[j] == 0 {
				return true
			}
			return stageNums[i] < stageNums[j]
		})
		for _, sn := range stageNums {
			lbl := fmt.Sprintf("Etappe %d", sn)
			if sn == 0 {
				lbl = "🏆 Gesamt-Abschluss (Bonus + Pokal)"
			}
			items := make([]RewardItemView, 0, len(stageMap[strconv.Itoa(sn)]))
			for _, it := range stageMap[strconv.Itoa(sn)] {
				qty := it.Qty
				if qty < 1 {
					qty = 1
				}
				items = append(items, RewardItemView{
					ItemID: it.Item,
					NameDE: rewardItemLabelDE(it.Item),
					Qty:    qty,
				})
			}
			bv.Stages = append(bv.Stages, RewardStageView{
				Stage: sn,
				Label: lbl,
				Items: items,
			})
		}
		out = append(out, bv)
	}
	return out
}

func openReadWriteDB(dbPath string) (*sql.DB, error) {
	dsn := "file:" + filepath.ToSlash(dbPath) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func (m *Manager) GetEventsState() (EventsState, error) {
	opts := make([]EventOption, len(AllEventOptions))
	for i, opt := range AllEventOptions {
		opt.RewardPaths = m.loadRewardPaths(opt)
		opts[i] = opt
	}
	st := EventsState{
		ActiveID:         "off",
		ActiveLabel:      "Alle Events aus",
		BranchMode:       "both",
		HappyHourEnabled: true,
		Options:          opts,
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
	rows, err := db.Query(`SELECT key, value FROM tunables WHERE key IN ('event_newyear_enabled','event_anniversary_enabled','event_branches','event_stage_gifts','event_anniversary_end_unix','happy_hour_enabled')`)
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

	nyStr, hasNY := vals["event_newyear_enabled"]
	anStr, hasAN := vals["event_anniversary_enabled"]
	brStr, hasBR := vals["event_branches"]
	giftsStr := vals["event_stage_gifts"]
	endStr := vals["event_anniversary_end_unix"]
	hhStr, hasHH := vals["happy_hour_enabled"]

	st.NewYearEnabled = (!hasNY) || nyStr == "1"
	st.AnnivEnabled = hasAN && anStr == "1"
	if !hasBR {
		brStr = "9,10,11,12,13,14,15,16,17,18,19,20"
	}
	st.CurrentBranches = brStr
	st.RewardsActive = len(giftsStr) > 2 && giftsStr != "{}"
	st.HappyHourEnabled = (!hasHH) || hhStr == "1"
	if endUnix, err := strconv.ParseInt(endStr, 10, 64); err == nil && endUnix > 0 {
		st.EndUnix = endUnix
		st.EndDateStr = time.Unix(endUnix, 0).Format("02.01.2006 15:04")
	}

	if (!st.NewYearEnabled && !st.AnnivEnabled) || strings.TrimSpace(brStr) == "" {
		st.ActiveID = "off"
		st.ActiveLabel = "Alle Events aus"
		return st, nil
	}

	cat := "newyear"
	if st.AnnivEnabled && !st.NewYearEnabled {
		cat = "anniversary"
	}
	for _, opt := range opts {
		if opt.Category != cat {
			continue
		}
		mainStr := strconv.Itoa(opt.MainBranch)
		extraStr := strconv.Itoa(opt.ExtraBranch)
		switch brStr {
		case opt.Branches:
			st.ActiveID = opt.ID
			st.ActiveLabel = opt.Title
			st.BranchMode = "both"
			return st, nil
		case mainStr:
			st.ActiveID = opt.ID
			st.ActiveLabel = opt.Title + " (nur Standard)"
			st.BranchMode = "main"
			return st, nil
		case extraStr:
			st.ActiveID = opt.ID
			st.ActiveLabel = opt.Title + " (nur Extra)"
			st.BranchMode = "extra"
			return st, nil
		}
	}

	st.ActiveID = "custom"
	st.IsFactoryAll = true
	st.ActiveLabel = "Werkszustand (mehrere Events gleichzeitig)"
	return st, nil
}

type EventActivateRequest struct {
	EventID        string `json:"event_id"`
	IncludeRewards *bool  `json:"include_rewards"`
	BranchMode     string `json:"branch_mode"` // both, main, extra
	DurationDays   int    `json:"duration_days"`
}

func filterPresetJSONByBranches(raw []byte, keepBranches map[string]bool) string {
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ""
	}
	filtered := map[string]json.RawMessage{}
	for k, v := range parsed {
		if keepBranches[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		return ""
	}
	b, err := json.Marshal(filtered)
	if err != nil {
		return ""
	}
	return string(b)
}

// SetExclusiveEvent enables exactly ONE event (or disables all when eventID == "off")
// with optional stage rewards and branch selection, and notifies the live gameserver.
func (m *Manager) SetExclusiveEvent(req EventActivateRequest) (EventsState, error) {
	eventID := strings.TrimSpace(req.EventID)
	var chosen *EventOption
	for i := range AllEventOptions {
		if AllEventOptions[i].ID == eventID {
			chosen = &AllEventOptions[i]
			break
		}
	}
	if chosen == nil {
		return EventsState{}, fmt.Errorf("Unbekanntes Event: %s", eventID)
	}
	if !fileExists(m.dbPath) {
		return EventsState{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
	}

	includeRewards := true
	if req.IncludeRewards != nil {
		includeRewards = *req.IncludeRewards
	}
	branchMode := strings.TrimSpace(req.BranchMode)
	if branchMode != "main" && branchMode != "extra" {
		branchMode = "both"
	}
	durationDays := req.DurationDays
	if durationDays < 7 || durationDays > 730 {
		durationDays = 180
	}

	branches := ""
	keepMap := map[string]bool{}
	if chosen.Category != "off" {
		switch branchMode {
		case "main":
			branches = strconv.Itoa(chosen.MainBranch)
			keepMap[branches] = true
		case "extra":
			branches = strconv.Itoa(chosen.ExtraBranch)
			keepMap[branches] = true
		default:
			branches = chosen.Branches
			keepMap[strconv.Itoa(chosen.MainBranch)] = true
			keepMap[strconv.Itoa(chosen.ExtraBranch)] = true
		}
	}

	var giftsJSON string
	if includeRewards && chosen.PresetFile != "" && len(keepMap) > 0 {
		presetPath := filepath.Join(m.root, "internal", "admin", "web", "event-reward-presets", chosen.PresetFile)
		if raw, err := os.ReadFile(presetPath); err == nil {
			giftsJSON = filterPresetJSONByBranches(raw, keepMap)
		}
	}

	nyVal := "0"
	anVal := "0"
	switch chosen.Category {
	case "newyear":
		nyVal = "1"
	case "anniversary":
		anVal = "1"
	}

	endUnix := fmt.Sprintf("%d", time.Now().Add(time.Duration(durationDays)*24*time.Hour).Unix())
	nowTs := float64(time.Now().Unix())

	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return EventsState{}, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return EventsState{}, err
	}
	defer tx.Rollback()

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

	for _, kv := range [][2]string{
		{"event_newyear_enabled", nyVal},
		{"event_anniversary_enabled", anVal},
		{"event_branches", branches},
		{"event_stage_gifts", giftsJSON},
		{"event_anniversary_end_unix", endUnix},
	} {
		if err := upsert(kv[0], kv[1]); err != nil {
			return EventsState{}, fmt.Errorf("Tunable %s konnte nicht gespeichert werden: %w", kv[0], err)
		}
	}

	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, `{"op":"reload_tunables"}`, nowTs); err != nil {
		return EventsState{}, fmt.Errorf("reload_tunables konnte nicht eingereiht werden: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return EventsState{}, err
	}
	return m.GetEventsState()
}

func (m *Manager) SetHappyHour(enabled bool) (EventsState, error) {
	if !fileExists(m.dbPath) {
		return EventsState{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	val := "0"
	if enabled {
		val = "1"
	}
	nowTs := float64(time.Now().Unix())
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return EventsState{}, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return EventsState{}, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`
		INSERT INTO tunables(key, value, updated_by, updated_ts)
		VALUES ('happy_hour_enabled', ?, 'rf4_launcher', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_by = excluded.updated_by, updated_ts = excluded.updated_ts
	`, val, nowTs); err != nil {
		return EventsState{}, err
	}
	if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, `{"op":"reload_tunables"}`, nowTs); err != nil {
		return EventsState{}, err
	}
	if err := tx.Commit(); err != nil {
		return EventsState{}, err
	}
	return m.GetEventsState()
}
