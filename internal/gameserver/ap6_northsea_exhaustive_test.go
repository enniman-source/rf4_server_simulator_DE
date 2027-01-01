package gameserver

import (
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/i18n"
	"rf4server/internal/store"
)

func TestNorthSeaExhaustiveCatchAndRecords(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ns_exhaustive.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap6_exh"); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsAlias = "level_012_north_sea"
	const nsLoc = "挪威海"
	fishDE := i18n.FishNames("de")
	itemDE := i18n.ItemNames("de")
	itemEN := i18n.ItemNames("en")

	labelFish := func(fk string) string {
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

	// All 57 North Sea species from loc_fish
	var allSpecies []string
	rows, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY fish_key`, nsLoc)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var fk string
		if rows.Scan(&fk) == nil {
			allSpecies = append(allSpecies, fk)
		}
	}
	rows.Close()
	if len(allSpecies) != 57 {
		t.Fatalf("expected 57 North Sea species in loc_fish, got %d", len(allSpecies))
	}

	// Key depths covering harbor/shallow, banks, slopes, and deep trenches from sea_chart_marks.json
	banks := []int{5, 9, 12, 30, 34, 38, 41, 45, 55, 60, 66, 72, 75, 80, 90, 100, 119, 120, 126, 160, 170, 180, 190, 200, 215}

	type rigBaitCfg struct {
		methodDE    string
		rigDE       string
		rigType     int64
		baitID      string
		lureBait    bool
		lureAction  string
		marineLayer float64
	}
	configs := []rigBaitCfg{
		{"Pilken", "Einfache Pilker-Montage (50)", 50, "pilkerlures_2691", true, "jig", 0.85},
		{"Pilken", "Pilker mit Beifänger (51)", 51, "pilkerlures_21176", true, "jig", 0.85},
		{"Pilken / Blinker", "Meeresblinker / Kraken-Pilker (50)", 50, "pilkerlures_21165", true, "jig", 0.85},
		{"Gummifisch", "Schwere Gummifisch-Montage (52)", 52, "softplastic_g_1285", true, "jig", 0.85},
		{"Rasselblei", "Rasselblei-Montage (53)", 53, "fb_lugworm", false, "", 0.85},
		{"Toter Köderfisch", "Toter Köderfisch / Fetzen (54)", 54, "fish_pieces", false, "", 0.85},
		{"Marine-Doppel-Rig", "Hochwertige Doppel-Montage (55)", 55, "monojig_2453", true, "jig", 0.85},
		{"Paternoster", "Marine-Paternoster 3-Haken (57)", 57, "okt_21094_3", true, "jig", 0.25},
		{"Trolling", "Boot-Trolling (30)", 30, "pilkerlures_2691", true, "trolling", 0.15},
	}

	type speciesTrack struct {
		caught       int
		firstSpot    string
		firstMethod  string
		firstBait    string
		trophyCount  int
		maxWeightG   int64
		maxGrade     int64
		trophySpot   string
		trophyRig    string
		trophyBait   string
	}
	tracks := map[string]*speciesTrack{}
	for _, fk := range allSpecies {
		tracks[fk] = &speciesTrack{}
	}

	var spotMethodRows [][]string
	var recordRows [][]string
	recordCount := 0
	baseTime := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	step := 0

	recordCatch := func(f *RolledFish, bank int, cfg rigBaitCfg) {
		if f == nil || f.Species == "" || f.WeightG <= 0 {
			return
		}
		tr, ok := tracks[f.Species]
		if !ok {
			tr = &speciesTrack{}
			tracks[f.Species] = tr
		}
		spotLbl := fmt.Sprintf("%d m Bank", bank)
		tr.caught++
		if tr.firstSpot == "" {
			tr.firstSpot = spotLbl
			tr.firstMethod = cfg.rigDE
			tr.firstBait = cfg.baitID
		}
		if f.WeightG > tr.maxWeightG {
			tr.maxWeightG = f.WeightG
		}
		if f.Grade > tr.maxGrade {
			tr.maxGrade = f.Grade
		}
		if f.Grade >= 3 {
			tr.trophyCount++
			if tr.trophySpot == "" {
				tr.trophySpot = spotLbl
				tr.trophyRig = cfg.rigDE
				tr.trophyBait = cfg.baitID
			}
		}
		if f.WeightG >= 200000 {
			recordCount++
			recordRows = append(recordRows, []string{
				fmt.Sprintf("%d", recordCount), f.Species, labelFish(f.Species),
				fmt.Sprintf("%.2f", float64(f.WeightG)/1000.0), fmt.Sprintf("%d", f.Grade),
				spotLbl, fmt.Sprintf("%d m", bank), cfg.methodDE, cfg.rigDE, cfg.baitID, labelItem(cfg.baitID),
			})
		}
	}

	// Phase 1: Sweep every bank x every method/rig/bait config (5 attempts each = 25 * 9 * 5 = 1125 real casts).
	for _, bank := range banks {
		for _, cfg := range configs {
			catches := 0
			spMap := map[string]int{}
			for a := 0; a < 5; a++ {
				step++
				fctx := fishRollContext{
					loc:              nsAlias,
					now:              baseTime.Add(time.Duration(step*5) * time.Minute),
					uid:              920001,
					baits:            []string{cfg.baitID},
					depthCM:          int64(bank * 100),
					rigType:          cfg.rigType,
					lureBait:         cfg.lureBait,
					lureAction:       cfg.lureAction,
					onBoat:           true,
					boatKnown:        true,
					marineLayer:      cfg.marineLayer,
					marineLayerKnown: true,
					runtime:          &fishRollRuntime{guideSpot: bank},
				}
				f := srv.rollFishFromDBWithRules(nsAlias, cfg.baitID, 0, fishingSkillBonus{BiteSpeed: 1.6, TrophyLuck: 5}, fctx)
				if f != nil && f.Species != "" && f.WeightG > 0 {
					catches++
					spMap[f.Species]++
					recordCatch(f, bank, cfg)
				}
			}
			var spList []string
			for k, v := range spMap {
				spList = append(spList, fmt.Sprintf("%s:%d", k, v))
			}
			sort.Strings(spList)
			spotMethodRows = append(spotMethodRows, []string{
				fmt.Sprintf("%d m Bank", bank), fmt.Sprintf("%d m", bank),
				cfg.methodDE, cfg.rigDE, cfg.baitID, labelItem(cfg.baitID),
				"5", fmt.Sprintf("%d", catches), fmt.Sprintf("%d", len(spMap)), strings.Join(spList, " | "),
			})
		}
	}

	// Phase 2: Targeted deep-trench & species/trophy completion sweep for any species still missing catch or trophy,
	// and to ensure >= 5 record fish (>= 200 kg) across deep holes/banks.
	heavyBanks := []int{62, 75, 80, 120, 133, 160, 170, 180, 190, 200, 215}
	for round := 0; round < 25000; round++ {
		var missing []string
		for _, fk := range allSpecies {
			if tracks[fk].caught == 0 || tracks[fk].trophyCount == 0 {
				missing = append(missing, fk)
			}
		}
		if recordCount >= 5 && len(missing) == 0 {
			break
		}
		step++
		bank := heavyBanks[round%len(heavyBanks)]
		cfg := configs[round%len(configs)]
		// Pick top bait & natural water layer for a missing species round-robin.
		if len(missing) > 0 && round%2 == 0 {
			fk := missing[(round/2)%len(missing)]
			var bid string
			var cat int
			_ = db.SQL.QueryRowContext(ctx, `
				SELECT p.bait_id, COALESCE(d.category, 0)
				FROM companion_bait_fish p LEFT JOIN item_def d ON d.item_id=p.bait_id
				WHERE p.fish_key=? ORDER BY p.tier DESC, p.evidence DESC LIMIT 1`, fk).Scan(&bid, &cat)
			if bid != "" {
				cfg.baitID = bid
				cfg.lureBait = cat == 17
				if cfg.lureBait {
					cfg.lureAction = "jig"
				} else {
					cfg.lureAction = ""
				}
			}
			var prefD float64
			if db.SQL.QueryRowContext(ctx, `SELECT zone_pref_depth FROM fish_paint WHERE loc=? AND fish_key=?`, nsLoc, fk).Scan(&prefD) == nil && prefD > 0 {
				bank = int(prefD)
				if prefD <= 20 {
					cfg.marineLayer = 0.15
				} else {
					cfg.marineLayer = 0.85
				}
			}
		}
		fctx := fishRollContext{
			loc:              nsAlias,
			now:              baseTime.Add(time.Duration(step*5) * time.Minute),
			uid:              920002,
			baits:            []string{cfg.baitID},
			depthCM:          int64(bank * 100),
			rigType:          cfg.rigType,
			lureBait:         cfg.lureBait,
			lureAction:       cfg.lureAction,
			onBoat:           true,
			boatKnown:        true,
			marineLayer:      cfg.marineLayer,
			marineLayerKnown: true,
			runtime:          &fishRollRuntime{guideSpot: bank},
		}
		f := srv.rollFishFromDBWithRules(nsAlias, cfg.baitID, 0, fishingSkillBonus{BiteSpeed: 1.6, TrophyLuck: 5}, fctx)
		recordCatch(f, bank, cfg)
	}

	var speciesOut [][]string
	caughtSpeciesCnt := 0
	trophySpeciesCnt := 0
	for _, fk := range allSpecies {
		tr := tracks[fk]
		if tr.caught > 0 {
			caughtSpeciesCnt++
		}
		if tr.trophyCount > 0 {
			trophySpeciesCnt++
		}
		speciesOut = append(speciesOut, []string{
			fk, labelFish(fk), fmt.Sprintf("%d", tr.caught), tr.firstSpot, tr.firstMethod, tr.firstBait,
			fmt.Sprintf("%d", tr.trophyCount), fmt.Sprintf("%d", tr.maxWeightG), fmt.Sprintf("%d", tr.maxGrade),
			tr.trophySpot, tr.trophyRig, tr.trophyBait,
		})
	}

	outDir := filepath.Join("..", "..", "reports", "northsea")
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_exhaustive_spot_method_catches.csv"), []string{
		"Bank", "Tiefe", "Methode", "Montage", "Köder_ID", "Köder_Name", "Versuche", "Fänge", "Artenvielfalt", "Gefangene_Arten",
	}, spotMethodRows)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_all_57_species_trophies.csv"), []string{
		"FishKey", "Fisch_DE", "Fänge_Gesamt", "Erster_Spot", "Erste_Montage", "Erster_Köder",
		"Trophäen_Anzahl", "Max_Gewicht_g", "Max_Grade", "Trophäen_Spot", "Trophäen_Montage", "Trophäen_Köder",
	}, speciesOut)
	_ = writeAP6BOMCSV(filepath.Join(outDir, "northsea_record_fish_200kg_plus.csv"), []string{
		"Rekord_Nr", "FishKey", "Fisch_DE", "Gewicht_kg", "Grade", "Bank", "Tiefe", "Methode", "Montage", "Köder_ID", "Köder_Name",
	}, recordRows)

	t.Logf("Exhaustive North Sea test: caughtSpecies=%d/57, trophySpecies=%d/57, recordFish200kg+=%d",
		caughtSpeciesCnt, trophySpeciesCnt, recordCount)

	if caughtSpeciesCnt < 57 {
		t.Errorf("expected all 57 species caught at least once, got %d/57", caughtSpeciesCnt)
	}
	if trophySpeciesCnt < 57 {
		t.Errorf("expected all 57 species to have >= 1 trophy, got %d/57", trophySpeciesCnt)
	}
	if recordCount < 5 {
		t.Errorf("expected >= 5 record fish (>= 200 kg), got %d", recordCount)
	}
}
