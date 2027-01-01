package gameserver

import (
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/store"
)

func openAP14TestServer(t *testing.T) (*Server, *store.DB) {
	t.Helper()
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap14.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.BiteModeSet(ctx, "realistic", "ap14"); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)
	return srv, db
}

func TestAP14_PartA_34mBankVsComparison(t *testing.T) {
	srv, _ := openAP14TestServer(t)
	const nsLoc = "level_012_north_sea"
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	type bankSpec struct {
		name  string
		x, z  float64
		depth float64
	}
	banks := []bankSpec{
		{"34m-Bank", 2342.1, -275.4, 34.0},
		{"55m-Bank", 3710.5, -25.4, 55.0},
		{"80m-Bank", 3281.6, -925.4, 80.0},
	}

	type rigSpec struct {
		name       string
		rigType    int64
		baits      []string
		lureAction string
		lureMask   uint32
		lureLayer  float64
		marineL    float64
		marineOK   bool
	}
	rigs := []rigSpec{
		{"Pilker(50)@bottom", 50, []string{"pilkerlures_2667"}, "marine_jig", 0x800, 0.93, 0.93, true},
		{"Pilker(50)@fresh(0.05)", 50, []string{"pilkerlures_2667"}, "vertical_dive", 0x80000, 0.05, 0.05, true},
		{"MarineJig(51)@bottom", 51, []string{"softplastic_m_1953", "okt_21089_3"}, "marine_jig", 0x800, 0.93, 0.93, true},
		{"MarineBottom(55)@bottom", 55, []string{"fish_pieces"}, "bottom_motionless", 0x800, 0.93, 0.93, true},
		{"TrollingLure(5)@shad", 5, []string{"shad_2571"}, "trolling", 0x4000, 0.50, 0, false},
	}

	for _, b := range banks {
		guideSpot := seaGuideSpotForPoint(b.x, b.z)
		sonarZone, sonarOK := sonarZoneForPoint("level_016_sea", b.x, b.z)
		t.Logf("=== %s (x=%.1f z=%.1f) guideSpot=%d sonarZone=%d(ok=%v) ===", b.name, b.x, b.z, guideSpot, sonarZone, sonarOK)

		for _, r := range rigs {
			hits := 0
			emptyReasons := map[string]int{}
			speciesCounts := map[string]int{}
			st := &FishState{
				Loc:             nsLoc,
				RigType:         r.rigType,
				HasCastPos:      true,
				CastPosX:        b.x,
				CastPosZ:        b.z,
				DepthCM:         int64(b.depth * 100),
				LureLayer:       r.lureLayer,
				LureAction:      r.lureAction,
				LureMotionMask:  r.lureMask,
				MarineLayer:     r.marineL,
				MarineLayerSeen: r.marineOK,
				ReelSetting:     15,
			}
			gateP := srv.biteProbabilityGate(st)
			marineP := srv.marineLayerBiteProbability(gateP, st, len(r.baits))

			for i := 0; i < 60; i++ {
				rc := fishRollContext{
					loc:              nsLoc,
					x:                b.x,
					z:                b.z,
					hasPos:           true,
					baits:            r.baits,
					lureBait:         r.rigType == 5 || r.rigType == 50 || r.rigType == 51,
					depthCM:          int64(b.depth * 100),
					lureLayer:        r.lureLayer,
					lureAction:       r.lureAction,
					lureMask:         r.lureMask,
					lureSpeed:        15,
					rigType:          r.rigType,
					marineLayer:      r.marineL,
					marineLayerKnown: r.marineOK,
					onBoat:           true,
					boatKnown:        true,
					cache:            newFishingRollCache(),
					audit:            &fishRollAudit{},
					now:              now.Add(time.Duration(i) * time.Minute),
				}
				f := srv.rollFishFromDBWithRules(nsLoc, r.baits[0], 0, fishingSkillBonus{}, rc)
				if f == nil {
					reason := rc.audit.emptyReason
					if reason == "" {
						reason = "unknown_nil"
					}
					emptyReasons[reason]++
				} else {
					hits++
					speciesCounts[f.Species]++
				}
			}
			t.Logf("  %-24s gateP=%.3f marineP=%.3f hits=%d/60 species=%v empty=%v",
				r.name, gateP, marineP, hits, speciesCounts, emptyReasons)
		}
	}
}

func TestAP14_PartB_TrollingDepthMatrix(t *testing.T) {
	ctx := t.Context()
	srv, _ := openAP14TestServer(t)
	const nsLoc = "挪威海"
	depthsM := []float64{5, 12, 20, 35, 70, 80}
	waterDepthsM := []float64{34, 80, 170, 300}

	lureDive, lureType := srv.lureCoreForGear(ctx, "")
	_ = lureDive
	_ = lureType

	t.Log("=== Trolling Depth Matrix: rig_type=5 (shad_2571) vs rig_type=50 (pilkerlures_2667) ===")
	for _, wd := range waterDepthsM {
		for _, setM := range depthsM {
			// Case 1: rig_type=5 (trolling wobbler/crank), 17/12 setDepthM, NO f1 telemetry (LureDepthCM=0)
			st5NoF1 := &FishState{
				Loc:        nsLoc,
				RigType:    5,
				DepthCM:    int64(setM * 100),
				LureAction: "trolling",
				LureDive:   0.62,
			}
			eff5NoF1 := st5NoF1.effectiveBaitDepthCMLocked(time.Now())

			// Case 2: rig_type=5 (trolling wobbler/crank), WITH 14/7 f1 = -setM at waterDepthM = wd
			st5WithF1 := &FishState{
				Loc:         nsLoc,
				RigType:     5,
				DepthCM:     int64(setM * 100),
				LureDepthCM: lureDepthCMFromY(-setM, wd),
				LureAction:  "trolling",
			}
			if layer, ok := lureLayerFromDepth(-setM, wd); ok {
				st5WithF1.LureLayer = layer
			}
			eff5WithF1 := st5WithF1.effectiveBaitDepthCMLocked(time.Now())
			layer5, _ := srv.rigWaterLayer(fishRollContext{
				rigType:   5,
				depthCM:   eff5WithF1,
				lureLayer: st5WithF1.LureLayer,
			})

			// Case 3: rig_type=50 (Marine Pilker), 17/12 setDepthM, marineLayerEnabled=1, no f1
			st50 := &FishState{
				Loc:             nsLoc,
				RigType:         50,
				DepthCM:         int64(setM * 100),
				MarineLayer:     0.50,
				MarineLayerSeen: true,
			}
			catch50 := marineCatchDepthCMLocked(st50, st50.effectiveBaitDepthCMLocked(time.Now()))

			t.Logf("water=%3.0fm set=%2.0fm | rig5(noF1)=%4dcm | rig5(f1)=%4dcm layer=%.3f | rig50(noF1)=%4dcm (marineL=%.2f)",
				wd, setM, eff5NoF1, eff5WithF1, layer5, catch50, st50.MarineLayer)
		}
	}

	// Also check lureDesignDiveLayer for common trolling wobblers in static.sqlite3
	rows, err := srv.DB.SQL.QueryContext(ctx, `SELECT item_id, attrs_json FROM item_def WHERE category=17 AND (item_id LIKE '%wobbler%' OR item_id LIKE '%shad%' OR item_id LIKE '%crank%' OR item_id LIKE '%minnow%') LIMIT 12`)
	if err == nil {
		defer rows.Close()
		t.Log("=== Sample Lure DiveDepth (lureLayerFullScaleM=5.0m) ===")
		for rows.Next() {
			var id, attrs string
			if rows.Scan(&id, &attrs) == nil {
				var m map[string]any
				if json.Unmarshal([]byte(attrs), &m) == nil {
					if dl, ok := lureDesignDiveLayer(m); ok {
						designM := lureFloatAttr(m, lureDesignDiveAttr)
						t.Logf("  %-26s designM=%.2fm -> diveLayer=%.3f (fullScale=5.0m)", id, designM, dl)
					}
				}
			}
		}
	}
}
