package gameserver

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"path/filepath"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/ecology/paint"
	"rf4server/internal/store"
)

func TestAP10Comprehensive18WatersAudit(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap10_audit.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap10"); err != nil {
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

	now := time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)
	var summaryRows [][]string
	var speciesRows [][]string

	for _, w := range waters {
		pRows, err := db.SQL.QueryContext(ctx, `
			SELECT fish_key, zone_pref_depth, zone_fixed_points_json
			FROM fish_paint
			WHERE loc = ? AND enabled = 1 AND weight > 0
			ORDER BY fish_key ASC`, w.loc)
		if err != nil {
			t.Fatalf("fish_paint(%s): %v", w.nameDE, err)
		}

		type spTarget struct {
			fk    string
			prefD float64
			pts   []paint.FixedPoint
		}
		var speciesList []spTarget
		var allPts []paint.FixedPoint
		minR, maxR := 1e9, 0.0
		lt12Count := 0
		spotCount := 0

		for pRows.Next() {
			var fk, ptsJSON string
			var prefD float64
			if pRows.Scan(&fk, &prefD, &ptsJSON) != nil {
				continue
			}
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &pts)
			var activePts []paint.FixedPoint
			for _, pt := range pts {
				if pt.Dormant {
					continue
				}
				spotCount++
				if pt.Radius < 12.0 {
					lt12Count++
				}
				if pt.Radius < minR {
					minR = pt.Radius
				}
				if pt.Radius > maxR {
					maxR = pt.Radius
				}
				activePts = append(activePts, pt)
				allPts = append(allPts, pt)
			}
			speciesList = append(speciesList, spTarget{fk: fk, prefD: prefD, pts: activePts})
		}
		pRows.Close()

		if lt12Count > 0 {
			t.Errorf("%s (%s): found %d spots with radius < 12m (minR=%.1f)", w.nameDE, w.loc, lt12Count, minR)
		}
		if minR == 1e9 {
			minR = 0
		}

		// Test each species on an active spot with its top matching baits/methods.
		caughtSpecies := 0
		totalTrophies := 0
		for _, sp := range speciesList {
			type baitCand struct {
				id  string
				cat int
			}
			var baits []baitCand
			bRows, bErr := db.SQL.QueryContext(ctx, `
				SELECT p.bait_id, COALESCE(d.category, 0)
				FROM companion_bait_fish p
				LEFT JOIN item_def d ON d.item_id = p.bait_id
				WHERE p.fish_key = ? AND d.category IN (17, 27)
				ORDER BY p.tier DESC, p.evidence DESC LIMIT 3`, sp.fk)
			if bErr == nil {
				for bRows.Next() {
					var bc baitCand
					if bRows.Scan(&bc.id, &bc.cat) == nil && bc.id != "" {
						baits = append(baits, bc)
					}
				}
				bRows.Close()
			}
			if len(baits) == 0 {
				if w.marine {
					baits = append(baits, baitCand{"pilkerlures_2691", 17})
				} else {
					baits = append(baits, baitCand{"baits_worm", 27})
				}
			}

			var sx, sz float64
			hasPos := false
			if len(sp.pts) > 0 {
				active, _ := partitionActiveSpots(w.loc, sp.fk, sp.pts, now)
				if len(active) > 0 {
					sx, sz = active[0].X, active[0].Z
				} else {
					sx, sz = sp.pts[0].X, sp.pts[0].Z
				}
				hasPos = true
			}
			depthCM := int64(math.Max(120, sp.prefD*100))
			if w.marine {
				depthCM = 5500
			}

			caughtCount := 0
			trophyCount := 0
			maxWeight := int64(0)
			usedMethod := "Grundangeln"
			usedRig := int64(6)
			usedBait := baits[0].id
			for attempt := 0; attempt < 60; attempt++ {
				bc := baits[attempt%len(baits)]
				rigType := int64(6)
				methodDE := "Grundangeln"
				lureBait := false
				lureAct := ""
				if w.marine {
					rigType = 50
					methodDE = "Meeresangeln"
					if bc.cat == 17 {
						lureBait = true
						lureAct = "jig"
					}
				} else if bc.cat == 17 {
					rigType = 16
					methodDE = "Spinnfischen"
					lureBait = true
					lureAct = "straight"
				} else if sp.prefD > 0 && sp.prefD <= 2.2 {
					rigType = 0
					methodDE = "Posenangeln"
				}
				// Alternate day (12:00) and night (23:00) so diurnal & nocturnal species both bite.
				castNow := now.Add(time.Duration((attempt%12)*2) * time.Hour)
				fctx := fishRollContext{
					loc:              w.alias,
					now:              castNow,
					uid:              950001,
					baits:            []string{bc.id},
					x:                sx,
					z:                sz,
					hasPos:           hasPos,
					depthCM:          depthCM,
					rigType:          rigType,
					lureBait:         lureBait,
					lureAction:       lureAct,
					onBoat:           w.marine,
					boatKnown:        true,
					marineLayer:      0.85,
					marineLayerKnown: w.marine,
				}
				if w.marine {
					fctx.runtime = &fishRollRuntime{guideSpot: 55}
				}
				res := srv.rollFishFromDBWithRules(w.alias, bc.id, 25.0, fishingSkillBonus{BiteSpeed: 3}, fctx)
				if res != nil && res.Species != "" && res.WeightG > 0 {
					if res.Species == sp.fk {
						caughtCount++
						usedMethod = methodDE
						usedRig = rigType
						usedBait = bc.id
						if res.WeightG > maxWeight {
							maxWeight = res.WeightG
						}
						if res.Grade >= 3 {
							trophyCount++
						}
					}
				}
			}
			if caughtCount > 0 {
				caughtSpecies++
			}
			totalTrophies += trophyCount
			speciesRows = append(speciesRows, []string{
				w.nameDE, w.loc, sp.fk, sp.fk, usedMethod, fmt.Sprintf("%d", usedRig),
				usedBait, fmt.Sprintf("%d", caughtCount), fmt.Sprintf("%d", maxWeight), fmt.Sprintf("%d", trophyCount),
			})
		}

		// Test off-spot Grundrauschen (Cold zone > 40m from any spot) for freshwater maps.
		coldCatches := 0
		coldChatSize := 0
		if !w.marine {
			maxX, maxZ := 200.0, 200.0
			for _, pt := range allPts {
				if pt.X > maxX {
					maxX = pt.X
				}
				if pt.Z > maxZ {
					maxZ = pt.Z
				}
			}
			coldX, coldZ := maxX+55.0, maxZ+55.0
			coldBaits := []string{"bloodworm", "muckworm"}
			for attempt := 0; attempt < 40; attempt++ {
				cb := coldBaits[attempt%len(coldBaits)]
				fctx := fishRollContext{
					loc:       w.alias,
					now:       now.Add(time.Duration(attempt) * time.Minute),
					uid:       950002,
					baits:     []string{cb},
					x:         coldX,
					z:         coldZ,
					hasPos:    true,
					depthCM:   200,
					rigType:   6,
					boatKnown: true,
				}
				res := srv.rollFishFromDBWithRules(w.alias, cb, 20.0, fishingSkillBonus{BiteSpeed: 1}, fctx)
				if res != nil && res.Species != "" && res.WeightG > 0 {
					coldCatches++
					if res.Grade >= 2 {
						coldChatSize++
					}
				}
			}
			if coldCatches == 0 {
				t.Errorf("%s (%s): Grundrauschen (off-spot) produced 0 catches", w.nameDE, w.loc)
			}
		}

		summaryRows = append(summaryRows, []string{
			w.nameDE, w.loc, fmt.Sprintf("%d", spotCount),
			fmt.Sprintf("%.1f", minR), fmt.Sprintf("%.1f", maxR),
			fmt.Sprintf("%d", len(speciesList)), fmt.Sprintf("%d", caughtSpecies),
			fmt.Sprintf("%d", totalTrophies), fmt.Sprintf("%d", coldCatches), fmt.Sprintf("%d", coldChatSize),
		})
	}

	if err := writeAP6BOMCSV(filepath.Join("..", "..", "reports", "ap10", "ap10_18_waters_summary.csv"),
		[]string{"Gewaesser", "Loc", "Aktive_Spots", "Min_Radius_m", "Max_Radius_m", "Arten_Gesamt", "Arten_Gefangen", "Trophies_An_Spots", "Grundrauschen_Faenge", "Grundrauschen_Chatgroesse"},
		summaryRows); err != nil {
		t.Fatal(err)
	}
	if err := writeAP6BOMCSV(filepath.Join("..", "..", "reports", "ap10", "ap10_species_methods.csv"),
		[]string{"Gewaesser", "Loc", "FishKey", "NameDE", "Methode", "RigType", "Koeder", "Faenge_45_Wuerfe", "Max_Gewicht_g", "Trophies"},
		speciesRows); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP10 audit finished across %d waters (%d species entries)", len(summaryRows), len(speciesRows))
}
