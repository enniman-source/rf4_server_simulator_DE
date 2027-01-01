package gameserver

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/ecology/paint"
	"rf4server/internal/store"
)

func TestAP12SpinningRig16RealLuresCatchability(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap12_spin.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap12_spin"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	cases := []struct {
		lureClass  string
		baitID     string
		lureAction string
		locAlias   string
		statLoc    string
		targetFish string
		waterDE    string
		depthCM    int64
	}{
		{"Spinner", "spinnerbaits_2240", "straight", "level_001_lake", "克马羚诺也湖", "perch", "Moskitosee", 180},
		{"Spinner", "spinnerbaits_2238", "straight", "level_010_belaya", "白河", "e.chub", "Belaja", 200},
		{"Blinker (Spoon)", "spoon_lures_2058", "straight", "level_003_viiveri_lake", "廓里湖", "n.pike", "Kuori", 250},
		{"Blinker (Spoon)", "spoon_lures_2058", "straight", "level_005_volhov", "沃尔霍夫河", "e.pikeperch", "Wolchow", 350},
		{"Wobbler (Crank)", "crank_s_1911", "twitch", "level_003_viiveri_lake", "廓里湖", "l_salmon", "Kuori", 250},
		{"Wobbler (Crank)", "crank_s_1911", "stop_and_go", "level_005_volhov", "沃尔霍夫河", "a_salmon", "Wolchow", 350},
	}

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	var matrixRows [][]string
	for _, tc := range cases {
		def, err := db.GetItemDefByItemID(ctx, tc.baitID)
		if err != nil || def == nil {
			t.Fatalf("bait %s missing in item_def: %v", tc.baitID, err)
		}
		var ptsJSON string
		var sx, sz float64
		var hasPos bool
		if db.SQL.QueryRowContext(ctx, `SELECT zone_fixed_points_json FROM fish_paint WHERE loc=? AND fish_key=?`, tc.statLoc, tc.targetFish).Scan(&ptsJSON) == nil {
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &pts)
			for _, pt := range pts {
				if !pt.Dormant {
					sx, sz, hasPos = pt.X, pt.Z, true
					break
				}
			}
		}
		catches := 0
		speciesSet := map[string]int{}
		for i := 0; i < 48; i++ {
			res := srv.PlaytestRollFish(PlaytestCastInput{
				LocAlias:       tc.locAlias,
				Now:            now.Add(time.Duration(i*2) * time.Hour),
				UID:            960001,
				BaitID:         tc.baitID,
				MaxDistM:       25.0,
				X:              sx,
				Z:              sz,
				HasPos:         hasPos,
				DepthCM:        tc.depthCM,
				RigType:        5, // rig_Lure (Spinner / Blinker / Wobbler)
				LureBait:       true,
				LureAction:     tc.lureAction,
				OnBoat:         tc.statLoc == "沃尔霍夫河",
				BiteSpeedSkill: 2,
			})
			if res != nil && res.Species != "" {
				catches++
				speciesSet[res.Species]++
			}
		}
		if catches == 0 {
			t.Errorf("%s (%s, %s) on %s produced 0 catches in 48 rolls", tc.lureClass, tc.baitID, tc.lureAction, tc.waterDE)
		}
		matrixRows = append(matrixRows, []string{
			tc.baitID, fmt.Sprintf("%d", def.Category), tc.lureClass, tc.lureAction,
			tc.waterDE, fmt.Sprintf("%d", catches), fmt.Sprintf("%v", speciesSet),
		})
	}

	if err := writeAP6BOMCSV(filepath.Join("..", "..", "reports", "ap12", "ap12_spinning_matrix.csv"),
		[]string{"Koeder_ID", "Kategorie", "Klasse", "lureAction", "Gewaesser", "Faenge_40_Bisse", "Fischarten"},
		matrixRows); err != nil {
		t.Fatal(err)
	}
}

func TestAP12F5HookLineAndTrophyComparison(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap12_f5.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap12_f5"); err != nil {
		t.Fatal(err)
	}
	if err := db.TunableSet(ctx, "grade_ratio_enabled", "1", "ap12_f5"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	cases := []struct {
		name        string
		rigType     int64
		hookID      string
		matchStr    string
		lineDiamMM  float64
		depthCM     int64
	}{
		{"Float_orig_20008_14_Match0", 1, "orig_20008_14", "0", 0.26, 100},
		{"Float_clas_20045_Gr14_Match0", 1, "clas_20045", "0", 0.26, 100},
		{"Float_clas_20260_Small2_Match1", 1, "clas_20260", "1", 0.16, 100},
		{"Float_clas_20045_Gr14_Match1", 1, "clas_20045", "1", 0.26, 100},
		{"Float_clas_20533_Gr14_Q100_Match1", 1, "clas_20533", "1", 0.26, 100},
		{"Float_c_hook_20725_Large16_Match1", 1, "c_hook_20725", "1", 0.45, 100},
		{"Bottom_clas_20045_Gr14_Match1", 16, "clas_20045", "1", 0.26, 200},
		{"Bottom_c_hook_20734_Size12_Match1", 16, "c_hook_20734", "1", 0.45, 200},
	}

	const sampleN = 500
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	var rows [][]string

	for _, tc := range cases {
		if err := db.TunableSet(ctx, tunableHookSpawnMatchStrength, tc.matchStr, "ap12_f5"); err != nil {
			t.Fatal(err)
		}
		srv.tunAt = time.Time{}

		var bites, g1, g2, g3, g4 int
		var totalW int64
		var sumSolid, sumHold float64
		p, hasProf := srv.hookBiteProfileFor(tc.hookID)

		for i := 0; i < sampleN; i++ {
			spec := gearPhysicsSpec{
				HookItemID:     tc.hookID,
				HookSize:       p.Size,
				HookLengthMM:   p.LengthMM,
				HookStrengthKg: p.StrengthKg,
			}
			fctx := fishRollContext{
				loc:       "level_001_lake",
				now:       now.Add(time.Duration(i*5) * time.Minute),
				uid:       960500,
				baits:     []string{"porridge_pearl_barley"},
				x:         310.9,
				z:         429.9,
				hasPos:    true,
				depthCM:   tc.depthCM,
				rigType:   tc.rigType,
				hook:      spec,
				boatKnown: true,
			}
			f := srv.rollFishFromDBWithRules("level_001_lake", "porridge_pearl_barley", 15.0, fishingSkillBonus{BiteSpeed: 2}, fctx)
			if f == nil || f.Species == "" {
				continue
			}
			bites++
			totalW += f.WeightG
			switch f.Grade {
			case 1:
				g1++
			case 2:
				g2++
			case 3:
				g3++
			case 4:
				g4++
			}
			solid := 0.85
			hold := 0.90
			if f.HookSpawnMatched && hasProf {
				solid, hold = applyHookBiteProfile(f.WeightG, spec, p, solid, hold)
			}
			sumSolid += solid
			sumHold += hold
		}

		avgW := 0.0
		if bites > 0 {
			avgW = float64(totalW) / float64(bites)
		}
		chatPct := float64(g2) * 100.0 / float64(max(1, bites))
		trophyPct := float64(g3) * 100.0 / float64(max(1, bites))
		superPct := float64(g4) * 100.0 / float64(max(1, bites))
		avgSolid := sumSolid / float64(max(1, bites))
		avgHold := sumHold / float64(max(1, bites))

		t.Logf("%-34s | bites=%3d | avgW=%6.1fg | G1=%3d G2=%3d(%.1f%%) G3=%2d(%.1f%%) G4=%d(%.1f%%) | solid=%.3f hold=%.3f",
			tc.name, bites, avgW, g1, g2, chatPct, g3, trophyPct, g4, superPct, avgSolid, avgHold)

		rows = append(rows, []string{
			tc.name, fmt.Sprintf("%d", tc.rigType), tc.hookID, fmt.Sprintf("%d", p.Size),
			fmt.Sprintf("%.2f", p.LengthMM), fmt.Sprintf("%d", p.Quality), tc.matchStr,
			fmt.Sprintf("%.2f", tc.lineDiamMM), fmt.Sprintf("%d", sampleN), fmt.Sprintf("%d", bites),
			fmt.Sprintf("%.1f", avgW), fmt.Sprintf("%d", g1), fmt.Sprintf("%d", g2),
			fmt.Sprintf("%d", g3), fmt.Sprintf("%d", g4),
			fmt.Sprintf("%.2f", chatPct), fmt.Sprintf("%.2f", trophyPct), fmt.Sprintf("%.2f", superPct),
			fmt.Sprintf("%.3f", avgSolid), fmt.Sprintf("%.3f", avgHold),
		})
	}

	if err := writeAP6BOMCSV(filepath.Join("..", "..", "reports", "ap12", "AP12_F5_HOOK_LINE_COMPARISON.csv"),
		[]string{"Szenario", "RigTyp", "Haken_ID", "Haken_Size", "Haken_Laenge_mm", "Haken_Qualitaet", "HookSpawnMatch", "Schnur_mm", "Stichprobe", "Bisse", "Avg_Gewicht_g", "Grade_1", "Grade_2", "Grade_3_Trophy", "Grade_4_Super", "Chat_Pct", "Trophy_Pct", "SuperTrophy_Pct", "Avg_SolidProb", "Avg_HoldProb"},
		rows); err != nil {
		t.Fatal(err)
	}
}

func TestAP12F6SpinningAllMethodsProductionLogic(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap12_f6.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap12_f6"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	cases := []struct {
		methodName string
		rigType    int64
		baitID     string
		lureAction string
		locAlias   string
		statLoc    string
		targetFish string
		depthCM    int64
	}{
		{"Spinner (rig_Lure)", 5, "spinnerbaits_2240", "straight", "level_010_belaya", "白河", "e.chub", 150},
		{"Blinker (rig_Lure)", 5, "spoon_lures_2058", "straight", "level_003_viiveri_lake", "廓里湖", "n.pike", 250},
		{"Wobbler (rig_Lure)", 5, "crank_s_1911", "twitch", "level_005_volhov", "沃尔霍夫河", "a_salmon", 300},
		{"Topwater (rig_Lure)", 5, "topwater_1093", "walk_dog", "level_001_lake", "克马羚诺也湖", "perch", 50},
		{"Gummifisch / Jig (rig_SimpleJig)", 6, "softplastic_2418", "jig_step", "level_005_volhov", "沃尔霍夫河", "e.pikeperch", 350},
		{"Texas-Rig (rig_Texas)", 7, "softplastic_2418", "jig_step", "level_003_viiveri_lake", "廓里湖", "perch", 250},
		{"Drop-Shot (rig_DropShot)", 8, "softplastic_2418", "twitch", "level_003_viiveri_lake", "廓里湖", "perch", 250},
		{"Carolina-Rig (rig_Carolina)", 9, "softplastic_2418", "jig_step", "level_005_volhov", "沃尔霍夫河", "e.pikeperch", 350},
		{"Three-Way-Rig (rig_ThreeWay)", 10, "softplastic_2418", "steady", "level_005_volhov", "沃尔霍夫河", "e.pikeperch", 350},
		{"Wacky-Rig (rig_Wacky)", 11, "softplastic_2418", "twitch", "level_001_lake", "克马羚诺也湖", "perch", 120},
	}

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	var rows [][]string

	for _, tc := range cases {
		def, err := db.GetItemDefByItemID(ctx, tc.baitID)
		if err != nil || def == nil {
			t.Fatalf("lure %s missing in item_def: %v", tc.baitID, err)
		}
		var ptsJSON string
		var sx, sz float64
		var hasPos bool
		if err := db.SQL.QueryRowContext(ctx, `SELECT zone_fixed_points_json FROM fish_paint WHERE loc=? AND fish_key=? AND enabled=1`, tc.statLoc, tc.targetFish).Scan(&ptsJSON); err == nil && ptsJSON != "" {
			var pts []paint.FixedPoint
			if json.Unmarshal([]byte(ptsJSON), &pts) == nil {
				for _, p := range pts {
					if !p.Dormant && p.Active {
						sx, sz, hasPos = p.X, p.Z, true
						break
					}
				}
			}
		}

		catches := 0
		speciesSet := map[string]int{}
		for i := 0; i < 40; i++ {
			res := srv.PlaytestRollFish(PlaytestCastInput{
				LocAlias:       tc.locAlias,
				Now:            now.Add(time.Duration(i*30) * time.Minute),
				UID:            960600,
				BaitID:         tc.baitID,
				MaxDistM:       25.0,
				X:              sx,
				Z:              sz,
				HasPos:         hasPos,
				DepthCM:        tc.depthCM,
				RigType:        tc.rigType,
				LureBait:       true,
				LureAction:     tc.lureAction,
				OnBoat:         tc.statLoc == "沃尔霍夫河",
				BiteSpeedSkill: 2,
			})
			if res != nil && res.Species != "" {
				catches++
				speciesSet[res.Species]++
			}
		}
		if catches == 0 {
			t.Errorf("%s (rig=%d, lure=%s, action=%s) produced 0 catches in 40 rolls", tc.methodName, tc.rigType, tc.baitID, tc.lureAction)
		}
		t.Logf("%-34s | rig=%2d | catches=%2d/40 | species=%v", tc.methodName, tc.rigType, catches, speciesSet)
		rows = append(rows, []string{
			tc.methodName, fmt.Sprintf("%d", tc.rigType), tc.baitID, tc.lureAction,
			tc.locAlias, fmt.Sprintf("%d", catches), fmt.Sprintf("%v", speciesSet),
		})
	}

	if err := writeAP6BOMCSV(filepath.Join("..", "..", "reports", "ap12", "AP12_F6_SPINNING_METHODS_MATRIX.csv"),
		[]string{"Methode", "RigTyp", "Koeder_ID", "LureAction", "Gewaesser", "Faenge_40_Rolls", "Fischarten"},
		rows); err != nil {
		t.Fatal(err)
	}
}
