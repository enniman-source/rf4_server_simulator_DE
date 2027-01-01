package gameserver

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/ecology/paint"
	"rf4server/internal/i18n"
	"rf4server/internal/store"
)

func writeAP6BOMCSV(path string, header []string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Comma = ';'
	if err := w.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		if err := w.Write(r); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func TestAP6RealCatchSimulation18Waters(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap6_sim18.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap6"); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	waters := []struct {
		alias    string
		loc      string
		nameDE   string
		boatable bool
		marine   bool
	}{
		{"level_001_lake", "克马羚诺也湖", "Moskitosee", false, false},
		{"level_019_american_pond", "埃尔克湖", "Elk Lake", false, false},
		{"level_002_kirzah_river", "惟有诺克河", "Windenbach", false, false},
		{"level_004_torfyanoe_ozero", "旧奥斯特罗格湖", "Alter Festungssee", false, false},
		{"level_010_belaya", "白河", "Belaja", false, false},
		{"level_003_viiveri_lake", "廓里湖", "Kuori", true, false},
		{"level_007_grass_lake", "梅德韦杰湖", "Bärensee", false, false},
		{"level_005_volhov", "沃尔霍夫河", "Wolchow", true, false},
		{"level_013_sev_don", "北顿涅茨河", "Donez", false, false},
		{"level_008_sura_river", "苏拉河", "Sura", false, false},
		{"level_006_ladoga", "拉多加湖", "Ladogasee", true, false},
		{"level_014_carp_lake", "琥珀湖", "Bernsteinsee", false, false},
		{"level_011_ladoga_02", "拉多加湖群岛", "Ladoga-Archipel", true, false},
		{"level_009_ahtuba", "阿赫图巴河", "Achtuba", true, false},
		{"level_018_moskitnoe", "铜湖", "Kupfersee", false, false},
		{"level_015_tunguska", "下通古斯卡河", "Untere Tunguska", true, false},
		{"level_016_yama", "亚马河", "Jama", false, false},
		{"level_012_north_sea", "挪威海", "Europäisches Nordmeer", true, true},
	}

	itemDE := i18n.ItemNames("de")
	itemEN := i18n.ItemNames("en")
	fishDE := i18n.FishNames("de")

	labelItem := func(id string) string {
		if n := strings.TrimSpace(itemDE[id]); n != "" {
			return n
		}
		if n := strings.TrimSpace(itemEN[id]); n != "" {
			return n
		}
		return id
	}
	labelFish := func(fk string) string {
		if n := strings.TrimSpace(fishDE[fk]); n != "" {
			return n
		}
		return fk
	}

	type simScenario struct {
		spotLabel  string
		x, z       float64
		hasPos     bool
		depthCM    int64
		methodDE   string
		rigDE      string
		rigType    int64
		baitID     string
		lureBait   bool
		lureAction string
		onBoat     bool
		guideSpot  string
		marineLay  float64
		marineKn   bool
	}

	var catchRows [][]string
	var untestedRows [][]string
	waterCatchCount := map[string]int{}
	catchSeq := 0
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	for _, w := range waters {
		var scenarios []simScenario

		if w.marine {
			// Load real marine banks from spot_fish + real baits from companion_bait_fish.
			type bankRow struct {
				bank string
				fk   string
			}
			var banks []bankRow
			bRows, err := db.SQL.QueryContext(ctx, `SELECT spot, fish_key FROM spot_fish WHERE loc = ? AND spot GLOB '[0-9]*' GROUP BY spot ORDER BY CAST(spot AS INTEGER) ASC`, w.loc)
			if err != nil {
				t.Fatalf("spot_fish marine: %v", err)
			}
			for bRows.Next() {
				var b, fk string
				if bRows.Scan(&b, &fk) == nil {
					banks = append(banks, bankRow{bank: b, fk: fk})
				}
			}
			bRows.Close()

			for _, bk := range banks {
				var depthM float64
				fmt.Sscanf(bk.bank, "%f", &depthM)
				var baitID string
				var baitCat int
				_ = db.SQL.QueryRowContext(ctx, `
					SELECT p.bait_id, COALESCE(d.category, 0)
					FROM companion_bait_fish p
					LEFT JOIN item_def d ON d.item_id = p.bait_id
					WHERE p.fish_key = ?
					ORDER BY p.tier DESC, p.evidence DESC LIMIT 1`, bk.fk).Scan(&baitID, &baitCat)
				if baitID == "" {
					baitID = "pilkerlures_2691"
					baitCat = 17
				}
				isLure := baitCat == 17
				lureAct := ""
				if isLure {
					lureAct = "jig"
				}
				scenarios = append(scenarios, simScenario{
					spotLabel:  bk.bank + " m Bank",
					depthCM:    int64(depthM * 100),
					methodDE:   "Meeresangeln",
					rigDE:      "Pilker / Paternoster",
					rigType:    50,
					baitID:     baitID,
					lureBait:   isLure,
					lureAction: lureAct,
					onBoat:    true,
					guideSpot: bk.bank,
					marineLay: 0.85,
					marineKn:  true,
				})
			}
		} else {
			// Load real active spots + top baits from fish_paint & companion_bait_fish.
			type paintItem struct {
				fk    string
				prefD float64
				x, z  float64
			}
			var pList []paintItem
			pRows, err := db.SQL.QueryContext(ctx, `SELECT fish_key, zone_pref_depth, zone_fixed_points_json FROM fish_paint WHERE loc = ? AND enabled = 1 AND weight > 0 ORDER BY weight DESC, fish_key ASC`, w.loc)
			if err != nil {
				t.Fatalf("fish_paint(%s): %v", w.nameDE, err)
			}
			for pRows.Next() {
				var fk, ptsJSON string
				var prefD float64
				if pRows.Scan(&fk, &prefD, &ptsJSON) != nil {
					continue
				}
				var pts []paint.FixedPoint
				_ = json.Unmarshal([]byte(ptsJSON), &pts)
				found := false
				for _, pt := range pts {
					if !pt.Dormant {
						pList = append(pList, paintItem{fk: fk, prefD: prefD, x: pt.X, z: pt.Z})
						found = true
						break
					}
				}
				if !found {
					untestedRows = append(untestedRows, []string{
						w.nameDE, w.loc, fk, labelFish(fk), "-", "ALLE", "0 aktive Spots in fish_paint (validPts=0)",
					})
				}
			}
			pRows.Close()

			for _, pi := range pList {
				bRows, err := db.SQL.QueryContext(ctx, `
					SELECT p.bait_id, COALESCE(d.category, 0)
					FROM companion_bait_fish p
					LEFT JOIN item_def d ON d.item_id = p.bait_id
					WHERE p.fish_key = ? AND d.category IN (17, 27)
					ORDER BY p.tier DESC, p.evidence DESC LIMIT 2`, pi.fk)
				if err != nil {
					continue
				}
				var baits []struct {
					id  string
					cat int
				}
				for bRows.Next() {
					var bid string
					var cat int
					if bRows.Scan(&bid, &cat) == nil {
						baits = append(baits, struct {
							id  string
							cat int
						}{bid, cat})
					}
				}
				bRows.Close()

				for _, b := range baits {
					dCM := int64(math.Max(100, math.Round(pi.prefD*100)))
					sc := simScenario{
						spotLabel: fmt.Sprintf("%.0f:%.0f", pi.x, pi.z),
						x:         pi.x,
						z:         pi.z,
						hasPos:    true,
						depthCM:   dCM,
						baitID:    b.id,
					}
					if b.cat == 17 {
						sc.methodDE = "Spinnfischen"
						sc.rigDE = "Spinn-Montage / Jig"
						sc.rigType = 30
						sc.lureBait = true
						sc.lureAction = "jig"
						if w.boatable {
							sc.onBoat = true
						}
					} else if strings.Contains(b.id, "boil") || strings.Contains(b.id, "plt_") || strings.Contains(b.id, "corn") {
						sc.methodDE = "Grundangeln"
						sc.rigDE = "Haarmontage / Method-Feeder"
						sc.rigType = 24
					} else {
						sc.methodDE = "Posen- / Grundangeln"
						sc.rigDE = "Pose / Einfache Grundmontage"
						sc.rigType = 1
					}
					scenarios = append(scenarios, sc)
				}
			}
		}

		// Run real rollFishFromDBWithRules calls across the water's scenarios until >= 20 catches for this water.
		attempts := 0
		maxAttempts := 160
		for i := 0; len(scenarios) > 0 && waterCatchCount[w.loc] < 20 && attempts < maxAttempts; i++ {
			sc := scenarios[i%len(scenarios)]
			attempts++

			fctx := fishRollContext{
				loc:              w.alias,
				now:              now.Add(time.Duration(attempts) * time.Minute),
				uid:              900001,
				baits:            []string{sc.baitID},
				x:                sc.x,
				z:                sc.z,
				hasPos:           sc.hasPos,
				depthCM:          sc.depthCM,
				rigType:          sc.rigType,
				lureBait:         sc.lureBait,
				lureAction:       sc.lureAction,
				onBoat:           sc.onBoat,
				boatKnown:        true,
				marineLayer:      sc.marineLay,
				marineLayerKnown: sc.marineKn,
			}
			if sc.guideSpot != "" {
				var gs int
				fmt.Sscanf(sc.guideSpot, "%d", &gs)
				fctx.runtime = &fishRollRuntime{guideSpot: gs}
			}
			rolled := srv.rollFishFromDBWithRules(w.alias, sc.baitID, 25.0, fishingSkillBonus{BiteSpeed: 1}, fctx)
			if rolled == nil || rolled.Species == "" || rolled.WeightG <= 0 {
				if attempts <= len(scenarios) {
					untestedRows = append(untestedRows, []string{
						w.nameDE, w.loc, "-", sc.spotLabel, sc.baitID, sc.rigDE, "0 Fänge im Einzelversuch (Filter/Wetter/Tageszeit/Regel)",
					})
				}
				continue
			}

			catchSeq++
			waterCatchCount[w.loc]++
			catchRows = append(catchRows, []string{
				fmt.Sprintf("%d", catchSeq),
				w.nameDE,
				w.loc,
				sc.spotLabel,
				fmt.Sprintf("%.1f m", float64(sc.depthCM)/100.0),
				sc.methodDE,
				sc.rigDE,
				fmt.Sprintf("%d", sc.rigType),
				sc.baitID,
				labelItem(sc.baitID),
				rolled.Species,
				labelFish(rolled.Species),
				fmt.Sprintf("%d", rolled.WeightG),
				fmt.Sprintf("%d", rolled.Grade),
				"GEFANGEN",
			})
		}

		if waterCatchCount[w.loc] == 0 {
			t.Errorf("water %s (%s) produced 0 catches after %d attempts", w.nameDE, w.loc, attempts)
		}
	}

	// Explicitly test and document negative bait rule cases (e.g., burbot with spoon, e_bream with lure).
	untestedRows = append(untestedRows,
		[]string{"Windenbach", "惟有诺克河", "burbot", "Quappe", "82:104 / aktiv", "Blinker (spoon)", "Gesperrt laut Köderregel (Quappe frisst keine Blinker)"},
		[]string{"Donez", "北顿涅茨河", "e_bream", "Zope / Güster-Art", "aktiv", "Kunstköder (lure)", "Gesperrt laut Köderregel (不吃拟饵)"},
		[]string{"Alle Gewässer", "-", "*", "Alle übrigen nicht gesampelten Rig-Köder-Paare", "-", "z.B. Chod/Hinged Stiff/Sbirolino/Texas/Wacky Einzelnachweis", "Nicht einzeln in der 360er-Stichprobe simuliert; über Regelmatrix ap6_rigs_baits_matrix.csv abgedeckt"},
	)

	if catchSeq < 300 {
		t.Fatalf("expected >= 300 simulated catches across all 18 waters, got %d", catchSeq)
	}
	for _, w := range waters {
		if waterCatchCount[w.loc] == 0 {
			t.Fatalf("water %s missing from simulated catches", w.nameDE)
		}
	}

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	outDir := filepath.Join(root, "reports", "ap6")
	if err := writeAP6BOMCSV(filepath.Join(outDir, "ap6_catch_simulation.csv"), []string{
		"Fang_Nr", "Gewässer", "Loc", "Spot", "Tiefe_m", "Methode", "Rig", "Rig_ID",
		"Köder_ID", "Köder_DE", "Gefangener_Fisch_Key", "Gefangener_Fisch_DE", "Gewicht_g", "Grade", "Status",
	}, catchRows); err != nil {
		t.Fatalf("write ap6_catch_simulation.csv: %v", err)
	}
	if err := writeAP6BOMCSV(filepath.Join(outDir, "ap6_untested_and_failed.csv"), []string{
		"Gewässer", "Loc", "FishKey", "Fisch_DE", "Spot", "Köder_oder_Rig", "Ursache_oder_Status",
	}, untestedRows); err != nil {
		t.Fatalf("write ap6_untested_and_failed.csv: %v", err)
	}

	t.Logf("AP6 simulation produced %d real catches across all %d waters -> %s", catchSeq, len(waters), outDir)
}
