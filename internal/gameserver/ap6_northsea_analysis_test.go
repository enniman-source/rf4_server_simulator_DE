package gameserver

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/ecology/paint"
	"rf4server/internal/i18n"
	"rf4server/internal/store"
)

func TestNorthSeaFullAnalysisAndCSVs(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ns_analysis.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.BiteModeSet(ctx, "realistic", "ap6_ns"); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsLoc = "挪威海"
	const nsAlias = "level_012_north_sea"
	fishDE := i18n.FishNames("de")
	fishZH := i18n.FishNames("zh")
	itemDE := i18n.ItemNames("de")
	itemEN := i18n.ItemNames("en")

	labelFishDE := func(fk string) string {
		if n := strings.TrimSpace(fishDE[fk]); n != "" {
			return n
		}
		return fk
	}
	labelItem := func(id string) string {
		if n := strings.TrimSpace(itemDE[id]); n != "" {
			return n
		}
		if n := strings.TrimSpace(itemEN[id]); n != "" {
			return n
		}
		return id
	}

	// --- 0. Diagnostic: Trace why previous AP6 simulation returned 20x lophius_p ---
	diagBait := "pilkerlures_2691"
	diagCtx := fishRollContext{
		loc:              nsAlias,
		now:              time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC),
		uid:              900001,
		baits:            []string{diagBait},
		depthCM:          3400,
		rigType:          50,
		lureBait:         true,
		onBoat:           true,
		boatKnown:        true,
		marineLayer:      0.85,
		marineLayerKnown: true,
		runtime:          &fishRollRuntime{guideSpot: 34},
	}
	rDiag := dbFishRoll{s: srv, c: diagCtx, strict: true, distribution: true}
	roster := rDiag.loadRoster(ctx, nsAlias)
	rDiag.buildCandidates(ctx, roster)
	t.Logf("DIAG[1-candidates]: count=%d", len(rDiag.keys))
	rDiag.applyGates(ctx)
	t.Logf("DIAG[2-after applyGates]: count=%d keys=%v", len(rDiag.keys), rDiag.keys)
	rDiag.applyBaitRules()
	t.Logf("DIAG[3-after applyBaitRules]: count=%d keys=%v", len(rDiag.keys), rDiag.keys)
	rDiag.applyEnvironment(ctx)
	t.Logf("DIAG[4-after applyEnvironment]: count=%d keys=%v", len(rDiag.keys), rDiag.keys)
	rDiag.applyBaitPreferences(ctx, diagBait)
	t.Logf("DIAG[5-after applyBaitPreferences]: count=%d", len(rDiag.keys))
	for i := range rDiag.keys {
		t.Logf("  DIAG survivor[%d]: %s weight=%.6f", i, rDiag.keys[i], rDiag.wts[i])
	}

	// --- 1. Spot & Bank Inventory from spot_fish + fish_paint ---
	type spotFishEntry struct {
		fk      string
		catches int
	}
	spotEntries := map[string][]spotFishEntry{}
	var spotNames []string
	sfRows, err := db.SQL.QueryContext(ctx, `SELECT spot, fish_key, catches FROM spot_fish WHERE loc=? ORDER BY CAST(spot AS INTEGER), spot, catches DESC`, nsLoc)
	if err != nil {
		t.Fatal(err)
	}
	for sfRows.Next() {
		var sp, fk string
		var cnt int
		if sfRows.Scan(&sp, &fk, &cnt) == nil {
			if _, ok := spotEntries[sp]; !ok {
				spotNames = append(spotNames, sp)
			}
			spotEntries[sp] = append(spotEntries[sp], spotFishEntry{fk: fk, catches: cnt})
		}
	}
	sfRows.Close()

	type paintMeta struct {
		fk        string
		weight    int
		prefDepth float64
		pts       []paint.FixedPoint
	}
	paintByFish := map[string]paintMeta{}
	var allFishKeys []string
	fpRows, err := db.SQL.QueryContext(ctx, `SELECT fish_key, weight, zone_pref_depth, zone_fixed_points_json FROM fish_paint WHERE loc=? AND enabled=1 ORDER BY weight DESC, fish_key ASC`, nsLoc)
	if err != nil {
		t.Fatal(err)
	}
	for fpRows.Next() {
		var fk, ptsJSON string
		var wt int
		var pd float64
		if fpRows.Scan(&fk, &wt, &pd, &ptsJSON) == nil {
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &pts)
			paintByFish[fk] = paintMeta{fk: fk, weight: wt, prefDepth: pd, pts: pts}
			allFishKeys = append(allFishKeys, fk)
		}
	}
	fpRows.Close()

	// Helper to classify spot type & depth.
	classifySpot := func(sp string) (bankName, spotType, depthRange string, isGuide bool) {
		if n, err := strconv.Atoi(sp); err == nil {
			return fmt.Sprintf("%d m Bank", n), "Echolot/Guide-Bank", fmt.Sprintf("%d m", n), isSeaGuideSpot(n)
		}
		if strings.HasSuffix(sp, "m-Bank") {
			return sp, "Bank (Text)", strings.TrimSuffix(sp, "m-Bank") + " m", false
		}
		if strings.Contains(sp, "noname") {
			return "55 m (noname)", "Bank (noname)", "55 m", false
		}
		if strings.Contains(sp, ":") {
			parts := strings.Split(sp, ":")
			return "Koordinaten-Spot " + sp, "Koordinaten / Tiefenbereich", parts[0] + "–" + parts[1] + " m / Grid", false
		}
		return sp, "Sonstiger Spot", "-", false
	}

	var spotInvRows [][]string
	var bankDistRows [][]string
	var depthLayerRows [][]string
	for _, sp := range spotNames {
		entries := spotEntries[sp]
		bankName, spotType, depthRange, guide := classifySpot(sp)
		var common, rare, targets []string
		for _, e := range entries {
			pm := paintByFish[e.fk]
			lbl := fmt.Sprintf("%s (%s, %d)", labelFishDE(e.fk), e.fk, e.catches)
			if pm.weight >= 20 {
				common = append(common, lbl)
			} else if pm.weight <= 10 {
				rare = append(rare, lbl)
			} else {
				targets = append(targets, lbl)
			}
		}
		spotInvRows = append(spotInvRows, []string{
			sp, bankName, spotType, depthRange, fmt.Sprintf("%v", guide),
			fmt.Sprintf("%d", len(entries)), "Boot / Marine-Grund / Pilken / Trolling (bei Boot)",
		})
		bankDistRows = append(bankDistRows, []string{
			sp, bankName, sp, depthRange,
			strings.Join(common, " | "), strings.Join(rare, " | "), strings.Join(targets, " | "),
			fmt.Sprintf("%d Arten (%d häufig)", len(entries), len(common)),
		})
	}

	// Add fish_paint physical coordinate positions into spot inventory & depth layers.
	totalPaintPts := 0
	for _, fk := range allFishKeys {
		pm := paintByFish[fk]
		for _, pt := range pm.pts {
			if pt.Dormant {
				continue
			}
			totalPaintPts++
			spotInvRows = append(spotInvRows, []string{
				fmt.Sprintf("%.0f:%.0f", pt.X, pt.Z),
				fmt.Sprintf("fish_paint (%s)", labelFishDE(fk)),
				"Karten-Koordinate (fish_paint)",
				fmt.Sprintf("%.1f m (Pref)", pm.prefDepth),
				"false", "1", "Marine / Trolling",
			})
		}
		layer := "Mittelwasser / Grund"
		if pm.prefDepth <= 15 {
			layer = "Oberfläche / Flachwasser (<=15 m)"
		} else if pm.prefDepth >= 120 {
			layer = "Tiefwasser / Tiefsee (>=120 m)"
		}
		depthLayerRows = append(depthLayerRows, []string{
			fk, labelFishDE(fk), fmt.Sprintf("%.1f m", pm.prefDepth), layer,
			fmt.Sprintf("%d", len(pm.pts)), fmt.Sprintf("%d", pm.weight),
		})
	}

	// --- 2. Fish Species Inventory + Bait/Method Matrix ---
	var fishDistRows [][]string
	var baitMatrixRows [][]string
	var coverageGapRows [][]string

	// Count spot_fish occurrences per fish.
	sfByFish := map[string][]string{}
	for _, sp := range spotNames {
		for _, e := range spotEntries[sp] {
			sfByFish[e.fk] = append(sfByFish[e.fk], fmt.Sprintf("%s(%d)", sp, e.catches))
		}
	}

	for _, fk := range allFishKeys {
		pm := paintByFish[fk]
		bRows, _ := db.SQL.QueryContext(ctx, `
			SELECT p.bait_id, COALESCE(d.category, 0), p.evidence
			FROM companion_bait_fish p
			LEFT JOIN item_def d ON d.item_id = p.bait_id
			WHERE p.fish_key = ?
			ORDER BY p.tier DESC, p.evidence DESC LIMIT 6`, fk)
		var baits []string
		for bRows.Next() {
			var bid string
			var cat, ev int
			if bRows.Scan(&bid, &cat, &ev) == nil {
				baits = append(baits, fmt.Sprintf("%s (%s, ev=%d)", labelItem(bid), bid, ev))
				method := "Marine-Grundangeln / Paternoster"
				if cat == 17 {
					method = "Pilken / Gummifisch / Trolling"
				}
				baitMatrixRows = append(baitMatrixRows, []string{
					fk, labelFishDE(fk), bid, labelItem(bid), fmt.Sprintf("%d", cat), method, fmt.Sprintf("%d", ev),
				})
			}
		}
		bRows.Close()

		sfList := sfByFish[fk]
		fishDistRows = append(fishDistRows, []string{
			labelFishDE(fk), fk, fishZH[fk], "Ja", "Ja",
			fmt.Sprintf("%d", len(pm.pts)), fmt.Sprintf("%d", len(sfList)),
			fmt.Sprintf("%.1f m", pm.prefDepth), strings.Join(baits, " | "),
			fmt.Sprintf("%d", pm.weight), strings.Join(sfList, ", "),
		})
		if len(pm.pts) == 0 {
			coverageGapRows = append(coverageGapRows, []string{
				fk, labelFishDE(fk), "fish_paint", "0 Koordinaten in fish_paint (zone_fixed_points_json=[])",
				fmt.Sprintf("%d spot_fish-Einträge: %s", len(sfList), strings.Join(sfList, ", ")),
			})
		}
	}

	// --- 3. Run all 10 Comparison Scenarios across real banks ---
	type scenarioCfg struct {
		num        int
		name       string
		rigType    int64
		rigName    string
		baitID     string
		lureBait   bool
		lureAction string
		onBoat     bool
		gearCapKg  float64
		bonus      fishingSkillBonus
		spots      []int
	}
	scenarios := []scenarioCfg{
		{1, "Einfacher Pilker ohne Beifänger", 50, "Pilker-Montage (50)", "pilkerlures_2691", true, "jig", true, 30, fishingSkillBonus{BiteSpeed: 1}, []int{30, 34, 41, 55, 80}},
		{2, "Pilker mit Beifänger", 55, "Pilker + Beifänger (55)", "pilkerlures_21176", true, "jig", true, 45, fishingSkillBonus{BiteSpeed: 1.2, TrophyLuck: 2}, []int{30, 34, 41, 55, 80}},
		{3, "Rasselblei", 53, "Rasselblei-Montage (53)", "fb_lugworm", false, "", true, 40, fishingSkillBonus{BiteSpeed: 1.1, TrophyLuck: 1}, []int{34, 41, 55, 120}},
		{4, "Toter Köderfisch", 54, "Toter Köderfisch (54)", "fish_pieces", false, "", true, 45, fishingSkillBonus{BiteSpeed: 1.1, TrophyLuck: 2}, []int{34, 55, 80, 120}},
		{5, "Großer Köderfisch / Filet", 54, "Großer Köderfisch (54)", "okt_21094_3", true, "", true, 80, fishingSkillBonus{BiteSpeed: 1.2, TrophyLuck: 3}, []int{55, 80, 120, 170}},
		{6, "Großer Gummifisch", 52, "Gummifisch-Montage (52)", "softplastic_g_1285", true, "jig", true, 40, fishingSkillBonus{BiteSpeed: 1.1, TrophyLuck: 2}, []int{34, 41, 55, 80}},
		{7, "Hochwertige Marine-Montage", 55, "Marine-Paternoster/Doppel (55)", "monojig_2453", true, "jig", true, 90, fishingSkillBonus{BiteSpeed: 1.5, TrophyLuck: 5}, []int{34, 55, 80, 120, 170}},
		{8, "Trolling", 30, "Trolling-Montage (30)", "pilkerlures_2691", true, "trolling", true, 50, fishingSkillBonus{BiteSpeed: 1.2, TrophyLuck: 2}, []int{30, 34, 41, 80}},
		{9, "Hohe Skills und gute Ausrüstung", 55, "Pro-Marine-Setup (55)", "pilkerlures_2691", true, "jig", true, 100, fishingSkillBonus{BiteSpeed: 1.6, TrophyLuck: 5}, []int{30, 34, 41, 55, 80, 120, 170}},
		{10, "Niedrige Skills und einfache Ausrüstung", 50, "Basis-Setup (50)", "pilkerlures_2691", true, "", true, 15, fishingSkillBonus{BiteSpeed: 1.0}, []int{30, 34, 41}},
	}

	var simRows [][]string
	var compRows [][]string
	baseTime := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	for _, sc := range scenarios {
		const attempts = 50
		catches := 0
		speciesFreq := map[string]int{}
		var minG, sumG, maxG int64
		underChat, chat, trophy, superTrophy := 0, 0, 0, 0

		for i := 0; i < attempts; i++ {
			sp := sc.spots[i%len(sc.spots)]
			fctx := fishRollContext{
				loc:              nsAlias,
				now:              baseTime.Add(time.Duration(i*7) * time.Minute),
				uid:              910000 + int64(sc.num),
				baits:            []string{sc.baitID},
				depthCM:          int64(sp * 100),
				rigType:          sc.rigType,
				lureBait:         sc.lureBait,
				lureAction:       sc.lureAction,
				onBoat:           sc.onBoat,
				boatKnown:        true,
				marineLayer:      0.85,
				marineLayerKnown: true,
				runtime:          &fishRollRuntime{guideSpot: sp},
			}
			f := srv.rollFishFromDBWithRules(nsAlias, sc.baitID, sc.gearCapKg, sc.bonus, fctx)
			if f == nil || f.Species == "" || f.WeightG <= 0 {
				continue
			}
			catches++
			speciesFreq[f.Species]++
			if minG == 0 || f.WeightG < minG {
				minG = f.WeightG
			}
			if f.WeightG > maxG {
				maxG = f.WeightG
			}
			sumG += f.WeightG
			switch {
			case f.Grade <= 1:
				underChat++
			case f.Grade == 2:
				chat++
			case f.Grade == 3:
				trophy++
			default:
				superTrophy++
			}
			simRows = append(simRows, []string{
				fmt.Sprintf("%d", sc.num), sc.name, fmt.Sprintf("%d m Bank", sp),
				fmt.Sprintf("%d m", sp), sc.rigName, sc.baitID, labelItem(sc.baitID),
				f.Species, labelFishDE(f.Species), fmt.Sprintf("%d", f.WeightG), fmt.Sprintf("%d", f.Grade),
			})
		}
		avgG := int64(0)
		if catches > 0 {
			avgG = sumG / int64(catches)
		}
		var freqParts []string
		for fk, cnt := range speciesFreq {
			freqParts = append(freqParts, fmt.Sprintf("%s:%d", fk, cnt))
		}
		sort.Strings(freqParts)
		compRows = append(compRows, []string{
			fmt.Sprintf("%d", sc.num), sc.name, fmt.Sprintf("%d", attempts), fmt.Sprintf("%d", catches),
			fmt.Sprintf("%d", len(speciesFreq)), fmt.Sprintf("%d", minG), fmt.Sprintf("%d", avgG), fmt.Sprintf("%d", maxG),
			fmt.Sprintf("%d", underChat), fmt.Sprintf("%d", chat), fmt.Sprintf("%d", trophy), fmt.Sprintf("%d", superTrophy),
			strings.Join(freqParts, " | "),
		})
	}

	// --- 4. External Catch Reports (observed search_web results) ---
	extRows := [][]string{
		{"https://steamcommunity.com", "Steam Community Guide", "2025/2026", "Community", "Mehrere Arten (Kabeljau, Heilbutt, Rotbarsch)", "34m Bank / Tiefe Löcher 100-144m", "-", "34-144 m", "Pilker / Gummimax / Fischfetzen", "Pilken / Grund / Drift", "Pilker / Marine-Grund", "Variabel"},
		{"https://rf4game.com", "RF4 Offizielles Forum", "2025/2026", "Community", "Dorsch, Köhler, Leng, Seewolf, Rotbarsch", "55m Loch / 80m / 120m / 170m", "-", "55-170 m", "Hunter 1000 / Lurker 100 / Quicker 4.5 / Stor Fisk", "Pilken / Jig / Grund", "Pilker / Paternoster", "Trophy-Berichte"},
		{"https://rr4farmtrof.com", "RF4 Community Farm/Spot Guide", "2025/2026", "Community", "Dorsch, Köhler, Pollack, Makrele", "34m Sandbank / 41m Bank", "-", "34-41 m", "Pilker / Marine Shads", "Pilken / Jig", "Pilker-Montage", "500-1100 Silber/Std"},
	}

	outDir := filepath.Join("..", "..", "reports", "northsea")
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_spot_inventory.csv"), []string{"Spot_ID", "Bank", "Typ", "Tiefe", "GuideSpot", "Arten_Anzahl", "Methoden"}, spotInvRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_bank_distribution.csv"), []string{"Spot", "Bank", "Koordinaten", "Tiefe", "Häufige_Arten", "Seltene_Arten", "Zielfische", "Grundrauschen"}, bankDistRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_fish_distribution.csv"), []string{"Fischart_DE", "FishKey", "Fisch_ZH", "Im_Spiel", "Nordmeer", "Paint_Koordinaten", "SpotFish_Einträge", "Pref_Tiefe", "Bekannte_Köder", "Gewichtung", "SpotFish_Details"}, fishDistRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_depth_layers.csv"), []string{"FishKey", "Fisch_DE", "Pref_Tiefe", "Wasserschicht", "Paint_Spots", "Gewicht"}, depthLayerRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_bait_method_matrix.csv"), []string{"FishKey", "Fisch_DE", "Köder_ID", "Köder_Name", "Kategorie", "Methode", "Evidenz"}, baitMatrixRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_external_catch_reports.csv"), []string{"URL", "Quelle", "Veröffentlichung", "Typ", "Fischart", "Spot_Bank", "Koordinaten", "Tiefe", "Köder", "Methode", "Rig", "Fanggröße"}, extRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_simulation_results.csv"), []string{"Szenario_Nr", "Szenario", "Bank", "Tiefe", "Rig", "Köder_ID", "Köder_Name", "FishKey", "Fisch_DE", "Gewicht_g", "Grade"}, simRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_method_quality_comparison.csv"), []string{"Szenario_Nr", "Szenario", "Versuche", "Fänge", "Artenvielfalt", "Min_g", "Avg_g", "Max_g", "Unter_Chat", "Chat", "Trophy", "Super_Trophy", "Arten_Verteilung"}, compRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_coverage_gaps.csv"), []string{"FishKey", "Fisch_DE", "Quelle", "Lücke", "Details"}, coverageGapRows)

	t.Logf("North Sea Analysis complete: %d spot_fish banks, %d fish_paint coords, %d species, %d sim catches -> %s",
		len(spotNames), totalPaintPts, len(allFishKeys), len(simRows), outDir)
}
