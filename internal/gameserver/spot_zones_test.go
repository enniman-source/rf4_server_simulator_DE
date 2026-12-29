package gameserver

import (
	"context"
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

func TestSpotZonesCoreEdgeColdDistancesAndHabitat(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	singleSpot := paint.FishPaint{
		ZoneEnabled: true,
		FixedPoints: []paint.FixedPoint{
			{X: 100, Z: 100, Radius: 10, Shape: "round"},
		},
	}
	// Mixed river + dead water mask (like Winding Rivulet) with a deep hole at (100, 100).
	water := []paint.WaterCell{
		{GX: 12, GZ: 12, Kind: "river", Depth: 4.0}, // (96..104, 96..104) -> deep hole
		{GX: 14, GZ: 12, Kind: "river", Depth: 2.0}, // (112..120, 96..104) -> edge 16m away
		{GX: 20, GZ: 12, Kind: "river", Depth: 1.5}, // (160..168, 96..104) -> cold 64m away
		{GX: 20, GZ: 20, Kind: "dead", Depth: 1.2},  // (160..168, 160..168) -> cold stillwater backwater
	}
	idx := buildWaterMaskIndex(water)

	// 1. Core zone (0-12m): effectiveCoreRadius(10) = 12m.
	evCore := evaluateSpotZone("惟有诺克河", "c_nase", singleSpot, 108, 100, now, idx)
	if evCore.zone != spotZoneCore || evCore.weightMult != 1.0 {
		t.Fatalf("c_nase at 8m: got zone=%v mult=%v, want Core / 1.0", evCore.zone, evCore.weightMult)
	}

	// 2. Deep hole core bonus for catfish/zander/carp.
	evHole := evaluateSpotZone("惟有诺克河", "w_catfish", singleSpot, 100, 100, now, idx)
	if evHole.zone != spotZoneCore || !evHole.inDeepHole || math.Abs(evHole.weightMult-1.25) > 1e-9 {
		t.Fatalf("w_catfish in deep hole core: got zone=%v hole=%v mult=%v, want Core/true/1.25",
			evHole.zone, evHole.inDeepHole, evHole.weightMult)
	}

	// 3. Edge/mixed zone (12-25m): 18m away -> smooth mult in [0.45, 0.70].
	evEdge := evaluateSpotZone("惟有诺克河", "c_nase", singleSpot, 118, 100, now, idx)
	if evEdge.zone != spotZoneEdge || evEdge.weightMult < 0.45 || evEdge.weightMult > 0.70 {
		t.Fatalf("c_nase at 18m: got zone=%v mult=%v, want Edge in [0.45,0.70]", evEdge.zone, evEdge.weightMult)
	}

	// 4. Cold zone (> 25m) in matching river habitat:
	//    - Staple (c.roach): 0.45
	//    - Roaming specialist (asp): 0.22
	//    - Strict current/salmonid specialist (c_nase, riv_brown_trout, a_grayling): 0.015 on shore, 0.18 boat trolling
	//    - Rare (eel): 0.02 on shore
	evColdRoach := evaluateSpotZone("惟有诺克河", "c.roach", singleSpot, 164, 100, now, idx)
	if evColdRoach.zone != spotZoneCold || math.Abs(evColdRoach.weightMult-0.45) > 1e-9 {
		t.Fatalf("cold staple c.roach: got zone=%v mult=%v, want Cold/0.45", evColdRoach.zone, evColdRoach.weightMult)
	}
	evColdAsp := evaluateSpotZone("白河", "asp", singleSpot, 164, 100, now, idx)
	if evColdAsp.zone != spotZoneCold || math.Abs(evColdAsp.weightMult-0.22) > 1e-9 {
		t.Fatalf("cold roaming specialist asp: got zone=%v mult=%v, want Cold/0.22", evColdAsp.zone, evColdAsp.weightMult)
	}
	evColdNase := evaluateSpotZone("惟有诺克河", "c_nase", singleSpot, 164, 100, now, idx)
	if evColdNase.zone != spotZoneCold || math.Abs(evColdNase.weightMult-0.015) > 1e-9 {
		t.Fatalf("cold strict specialist c_nase on shore: got zone=%v mult=%v, want Cold/0.015", evColdNase.zone, evColdNase.weightMult)
	}
	evColdTroutShore := evaluateSpotZoneForCast("白河", "riv_brown_trout", singleSpot, 164, 100, now, idx, false)
	if evColdTroutShore.zone != spotZoneCold || math.Abs(evColdTroutShore.weightMult-0.015) > 1e-9 {
		t.Fatalf("cold Belaya riv_brown_trout on wrong bank: got zone=%v mult=%v, want Cold/0.015", evColdTroutShore.zone, evColdTroutShore.weightMult)
	}
	evColdTroutTroll := evaluateSpotZoneForCast("廓里湖", "riv_brown_trout", singleSpot, 164, 100, now, idx, true)
	if evColdTroutTroll.zone != spotZoneCold || math.Abs(evColdTroutTroll.weightMult-0.18) > 1e-9 {
		t.Fatalf("cold Kuori riv_brown_trout boat trolling: got zone=%v mult=%v, want Cold/0.18", evColdTroutTroll.zone, evColdTroutTroll.weightMult)
	}
	evColdEel := evaluateSpotZone("惟有诺克河", "eel", singleSpot, 164, 100, now, idx)
	if evColdEel.zone != spotZoneCold || math.Abs(evColdEel.weightMult-0.02) > 1e-9 {
		t.Fatalf("cold rare eel on shore: got zone=%v mult=%v, want Cold/0.02", evColdEel.zone, evColdEel.weightMult)
	}

	// 5. Cold zone in WRONG habitat (river current c_nase in dead backwater): <= 0.015.
	evDeadNase := evaluateSpotZone("惟有诺克河", "c_nase", singleSpot, 164, 164, now, idx)
	if evDeadNase.zone != spotZoneCold || math.Abs(evDeadNase.weightMult-0.015) > 1e-9 {
		t.Fatalf("c_nase in dead backwater: got zone=%v mult=%v, want Cold/0.015", evDeadNase.zone, evDeadNase.weightMult)
	}

	// 6. Marine North Sea is skipped completely.
	evSea := evaluateSpotZone("挪威海", "c_nase", singleSpot, 164, 164, now, idx)
	if evSea.zone != spotZoneUnknown || evSea.weightMult != 1.0 {
		t.Fatalf("North Sea must be untouched: got zone=%v mult=%v", evSea.zone, evSea.weightMult)
	}
}

func TestSpotRotationStaggeredFiveHours(t *testing.T) {
	pool := []paint.FixedPoint{
		{X: 10, Z: 10, Radius: 10},
		{X: 80, Z: 10, Radius: 10},
		{X: 150, Z: 10, Radius: 10},
		{X: 220, Z: 10, Radius: 10},
		{X: 290, Z: 10, Radius: 10},
	}
	p := paint.FishPaint{ZoneEnabled: true, FixedPoints: pool}

	// Specialist with 5 spots -> 3 active, 2 resting.
	t0 := time.Unix(1_700_000_000, 0)
	act0, rest0 := partitionActiveSpots("惟有诺克河", "c_nase", pool, t0)
	if len(act0) != 3 || len(rest0) != 2 {
		t.Fatalf("5-spot specialist partition = %d/%d, want 3/2", len(act0), len(rest0))
	}

	// Standing directly on a resting spot yields spotZoneEdge (0.70 for strict-habitat c_nase), not Core and not Cold.
	evRest := evaluateSpotZone("惟有诺克河", "c_nase", p, rest0[0].X, rest0[0].Z, t0, nil)
	if evRest.zone != spotZoneEdge || math.Abs(evRest.weightMult-0.70) > 1e-9 {
		t.Fatalf("resting spot should act as Edge(0.70): got zone=%v mult=%v", evRest.zone, evRest.weightMult)
	}

	// Over 10 staggered 5-hour cycles, active set must rotate (not stay permanently identical).
	seenSets := map[string]bool{}
	for step := 0; step < 10; step++ {
		ts := t0.Add(time.Duration(step*5) * time.Hour)
		act, _ := partitionActiveSpots("惟有诺克河", "c_nase", pool, ts)
		sig := ""
		for _, fp := range act {
			sig += int64ToDecimal(int64(fp.X)) + ","
		}
		seenSets[sig] = true
	}
	if len(seenSets) < 2 {
		t.Fatalf("expected active spots to rotate across 5h periods, only saw %d unique sets", len(seenSets))
	}
}

func TestSpotZoneHuntWeightCoupling(t *testing.T) {
	// 1. Core in deep hole: w1 shifts 25% -> w2, w3 gets +25% bonus, w4 preserved.
	w1, w2, w3, w4, force := 35.0, 64.0, 2.0, 0.4, false
	applySpotZoneToHuntWeights(spotZoneEval{zone: spotZoneCore, inDeepHole: true}, &w1, &w2, &w3, &w4, &force)
	if math.Abs(w1-26.25) > 1e-9 || math.Abs(w2-72.75) > 1e-9 || math.Abs(w3-2.5) > 1e-9 || math.Abs(w4-0.4) > 1e-9 {
		t.Fatalf("core deep hole weights = (%v,%v,%v,%v), want (26.25,72.75,2.5,0.4)", w1, w2, w3, w4)
	}

	// 2. Edge/mixed zone: tiny 5% residual Trophy, 0 Super-Trophy, force cleared, chat-size w2 strong.
	w1, w2, w3, w4, force = 35.0, 64.0, 2.0, 0.4, true
	applySpotZoneToHuntWeights(spotZoneEval{zone: spotZoneEdge}, &w1, &w2, &w3, &w4, &force)
	if force || math.Abs(w3-0.10) > 1e-9 || w4 != 0 || w2 < 65.0 {
		t.Fatalf("edge weights = (%v,%v,%v,%v,force=%v), want w3=0.10, w4=0, force=false, strong w2", w1, w2, w3, w4, force)
	}

	// 3. Cold zone: 0 Trophy, 0 Super-Trophy, force cleared, chat-size w2 still > 50% for silver/café.
	w1, w2, w3, w4, force = 35.0, 64.0, 2.0, 0.4, true
	applySpotZoneToHuntWeights(spotZoneEval{zone: spotZoneCold}, &w1, &w2, &w3, &w4, &force)
	if force || w3 != 0 || w4 != 0 || w2 < 50.0 {
		t.Fatalf("cold weights = (%v,%v,%v,%v,force=%v), want w3=0, w4=0, force=false, w2>=50", w1, w2, w3, w4, force)
	}
}

func TestBelayaWestVsEastBankSystemFix(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "belaya_banks.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)
	ctx := context.Background()
	for k, v := range map[string]string{
		"fish_bait_rules_enabled":    "1",
		"bite_gate_enabled":          "1",
		"fish_ecology_enabled":       "1",
		"fish_distribution_enabled":  "1",
		"fish_weather_enabled":       "1",
		"lure_realism_enabled":       "1",
		"bait_pref_rotation_enabled": "1",
		"spot_zone_engine_enabled":   "1",
	} {
		setWeatherTestTunable(t, s, k, v)
	}

	evalAtTime := func(wx, wz, waterM float64, rig int64, bait string, isLure bool, now time.Time) map[string]float64 {
		lureMask := uint32(0)
		if isLure {
			lureMask = 0x400
		}
		c := fishRollContext{
			loc:                 "level_010_belaya",
			x:                   wx,
			z:                   wz,
			hasPos:              true,
			now:                 now,
			baits:               []string{bait},
			lureBait:            isLure,
			rigType:             rig,
			depthCM:             15,
			measuredWaterDepthM: waterM,
			lureLayer:           0.10,
			lureSpeed:           18,
			lureAction:          "steady",
			lureMask:            lureMask,
			weather:             fishingWeather{known: true, airTemp: 15, kind: fishingWeatherCloudy},
			cache:               newFishingRollCache(),
		}
		r := dbFishRoll{s: s, c: c, strict: true, distribution: true}
		roster := r.loadRoster(ctx, "level_010_belaya")
		r.buildCandidates(ctx, roster)
		ok := r.applyGates(ctx) && r.applyBaitRules() && r.applyEnvironment(ctx) && r.applyBaitPreferences(ctx, bait)
		if !ok {
			return nil
		}
		tot := 0.0
		for _, w := range r.wts {
			if w > 0 {
				tot += w
			}
		}
		out := map[string]float64{}
		for i, k := range r.keys {
			if r.wts[i] > 0 && tot > 0 {
				out[k] = 100.0 * r.wts[i] / tot
			}
		}
		return out
	}
	evalAt := func(wx, wz, waterM float64, rig int64, bait string, isLure bool) map[string]float64 {
		return evalAtTime(wx, wz, waterM, rig, bait, isLure, time.Unix(worldDayEpochUnix+11*realSecPerGameHour, 0))
	}

	// 1. Calm West Bank (loc10_14: x=302, z=175) on Spiker #2 006:
	//    Asp + Chub + Perch + Orfe + Pike must dominate; Trout + Grayling combined must stay < 10%.
	westSpiker := evalAt(302, 175, 1.8, 5, "spinnerbaits_2228", true)
	westSalmonids := westSpiker["riv_brown_trout"] + westSpiker["a_grayling"] + westSpiker["zs_grayling"] + westSpiker["taimen"]
	westCoarsePreds := westSpiker["asp"] + westSpiker["e.chub"] + westSpiker["perch"] + westSpiker["s.orfe"] + westSpiker["n.pike"]
	t.Logf("Belaya West (302,175) Spiker #2: salmonids=%.1f%% (trout=%.1f%% grayling=%.1f%% arctic=%.1f%% taimen=%.1f%%), asp+chub+perch+orfe+pike=%.1f%% (asp=%.1f%% chub=%.1f%% perch=%.1f%%)",
		westSalmonids, westSpiker["riv_brown_trout"], westSpiker["a_grayling"], westSpiker["zs_grayling"], westSpiker["taimen"],
		westCoarsePreds, westSpiker["asp"], westSpiker["e.chub"], westSpiker["perch"])
	if westSalmonids >= 10.0 {
		t.Fatalf("West bank Spiker salmonids too high: %.1f%% (want < 10%%)", westSalmonids)
	}
	if westCoarsePreds < 85.0 {
		t.Fatalf("West bank Spiker asp+chub+perch+orfe+pike too low: %.1f%% (want >= 85%%)", westCoarsePreds)
	}

	// 2. Rocky East Main Current (average across 5 classic rocky spots: 73:48, 73:46, 73:44, 73:47, 73:57
	//    averaged across 6 staggered 5-hour spot rotation cycles at 11:00 game time so a single
	//    hot asp cycle doesn't skew the habitat-separation check):
	//    Brown trout + European grayling must remain dominant (>= 45% average).
	eastCoords := [][2]float64{
		{380, 228}, // 73:46 rocky main current
		{372, 204}, // 73:44 gravel bar
		{380, 236}, // 73:48 north cliff
		{364, 220}, // 73:45 current seam
		{380, 189}, // 71:37 grayling/trout stretch
	}
	const rotCycles = 6
	eastSumSalm := 0.0
	for _, pt := range eastCoords {
		ptSalm := 0.0
		ptTrout := 0.0
		ptGrayling := 0.0
		ptAsp := 0.0
		for cyc := 0; cyc < rotCycles; cyc++ {
			// Advance by 5 real hours (1 full spot-rotation period, keeping 11:00 game hour: 5h = 120 game hours = 5 full game days!)
			nowC := time.Unix(worldDayEpochUnix+11*realSecPerGameHour+int64(cyc)*spotRotationPeriodSec, 0)
			res := evalAtTime(pt[0], pt[1], 2.2, 5, "spinnerbaits_2228", true, nowC)
			ptSalm += res["riv_brown_trout"] + res["a_grayling"] + res["zs_grayling"] + res["taimen"]
			ptTrout += res["riv_brown_trout"]
			ptGrayling += res["a_grayling"]
			ptAsp += res["asp"]
		}
		ptSalm /= rotCycles
		eastSumSalm += ptSalm
		t.Logf("Belaya East (%.0f,%.0f) Spiker #2 (%d-cycle avg): salmonids=%.1f%% (trout=%.1f%% grayling=%.1f%%), asp=%.1f%%",
			pt[0], pt[1], rotCycles, ptSalm, ptTrout/rotCycles, ptGrayling/rotCycles, ptAsp/rotCycles)
	}
	eastAvgSalm := eastSumSalm / float64(len(eastCoords))
	t.Logf("Belaya East 5-spot %d-cycle avg salmonids = %.1f%%", rotCycles, eastAvgSalm)
	if eastAvgSalm < 45.0 {
		t.Fatalf("East rocky current Spiker avg salmonids too low: %.1f%% (want >= 45%%)", eastAvgSalm)
	}

	// 3. Calm West Bank (302, 175) on Bottom Worm: coarse/perch/ruffe must be > 95%.
	westWorm := evalAt(302, 175, 1.8, 13, "worm_01", false)
	westWormSalmonids := westWorm["riv_brown_trout"] + westWorm["a_grayling"] + westWorm["zs_grayling"]
	t.Logf("Belaya West (302,175) Worm: salmonids=%.2f%%, roach=%.1f%% perch=%.1f%% ruffe=%.1f%% bream=%.1f%% chub=%.1f%%",
		westWormSalmonids, westWorm["c.roach"], westWorm["perch"], westWorm["ruffe"], westWorm["bream"], westWorm["e.chub"])
	if westWormSalmonids >= 2.0 {
		t.Fatalf("West bank bottom worm salmonids too high: %.2f%% (want < 2%%)", westWormSalmonids)
	}
}

func TestWindenbachLiveBaitfishMix(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "wind_live.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)
	ctx := context.Background()
	for k, v := range map[string]string{
		"fish_bait_rules_enabled":    "1",
		"bite_gate_enabled":          "1",
		"fish_ecology_enabled":       "1",
		"fish_distribution_enabled":  "1",
		"fish_weather_enabled":       "1",
		"lure_realism_enabled":       "1",
		"bait_pref_rotation_enabled": "1",
		"spot_zone_engine_enabled":   "1",
	} {
		setWeatherTestTunable(t, s, k, v)
	}

	evalWind := func(rig int64, depthCM int64, bait string) map[string]float64 {
		now := time.Unix(worldDayEpochUnix+18*realSecPerGameHour, 0)
		c := fishRollContext{
			loc:                 "level_002_kirzah_river",
			x:                   120,
			z:                   141,
			hasPos:              true,
			now:                 now,
			baits:               []string{bait},
			rigType:             rig,
			depthCM:             depthCM,
			measuredWaterDepthM: 2.0,
			weather:             fishingWeather{known: true, airTemp: 15, kind: fishingWeatherCloudy},
			cache:               newFishingRollCache(),
		}
		r := dbFishRoll{s: s, c: c, strict: true, distribution: true}
		roster := r.loadRoster(ctx, "level_002_kirzah_river")
		r.buildCandidates(ctx, roster)
		ok := r.applyGates(ctx) && r.applyBaitRules() && r.applyEnvironment(ctx) && r.applyBaitPreferences(ctx, bait)
		if !ok {
			return nil
		}
		tot := 0.0
		for _, w := range r.wts {
			if w > 0 {
				tot += w
			}
		}
		out := map[string]float64{}
		for i, k := range r.keys {
			if r.wts[i] > 0 && tot > 0 {
				out[k] = 100.0 * r.wts[i] / tot
			}
		}
		return out
	}

	botBleak := evalWind(17, 0, "c_bleak_lf")
	t.Logf("Windenbach (120,141) Bottom c_bleak_lf: barsch=%.1f%% zander=%.1f%% perch=%.1f%% chub=%.1f%% asp=%.1f%% pike=%.1f%% burbot=%.1f%% catfish=%.1f%% orfe=%.1f%%",
		botBleak["barsch"], botBleak["e.pikeperch"], botBleak["perch"], botBleak["e.chub"], botBleak["asp"],
		botBleak["n.pike"], botBleak["burbot"], botBleak["w_catfish"], botBleak["s.orfe"])
	if botBleak["e.chub"] <= 0 || botBleak["asp"] <= 0 {
		t.Fatalf("expected both chub and asp to be eligible on bottom c_bleak_lf: chub=%.2f%% asp=%.2f%%", botBleak["e.chub"], botBleak["asp"])
	}
	if botBleak["barsch"] >= 50.0 {
		t.Fatalf("barsch still dominates too strongly on bottom c_bleak_lf: %.1f%%", botBleak["barsch"])
	}

	floatBleak := evalWind(4, 90, "c_bleak_lf")
	t.Logf("Windenbach (120,141) Float(90cm) c_bleak_lf: asp=%.1f%% chub=%.1f%% pike=%.1f%% perch=%.1f%% orfe=%.1f%% barsch=%.1f%% zander=%.1f%%",
		floatBleak["asp"], floatBleak["e.chub"], floatBleak["n.pike"], floatBleak["perch"], floatBleak["s.orfe"],
		floatBleak["barsch"], floatBleak["e.pikeperch"])
	if floatBleak["asp"] <= 0 || floatBleak["e.chub"] <= 0 {
		t.Fatalf("expected asp & chub on livebait float: asp=%.2f%% chub=%.2f%%", floatBleak["asp"], floatBleak["e.chub"])
	}
}

func TestCabbageBlocksCommonCarpAndFloatSandwichSynergy(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "oldburg_cabbage.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)
	ctx := context.Background()
	for k, v := range map[string]string{
		"fish_bait_rules_enabled":    "1",
		"bite_gate_enabled":          "1",
		"fish_ecology_enabled":       "1",
		"fish_distribution_enabled":  "1",
		"fish_weather_enabled":       "1",
		"lure_realism_enabled":       "1",
		"bait_pref_rotation_enabled": "1",
		"spot_zone_engine_enabled":   "1",
	} {
		setWeatherTestTunable(t, s, k, v)
	}

	evalOldBurg := func(rig int64, depthCM int64, baits []string) map[string]float64 {
		now := time.Unix(worldDayEpochUnix+11*realSecPerGameHour, 0)
		c := fishRollContext{
			loc:                 "level_004_torfyanoe_ozero",
			x:                   236,
			z:                   164,
			hasPos:              true,
			now:                 now,
			baits:               baits,
			rigType:             rig,
			depthCM:             depthCM,
			measuredWaterDepthM: 2.0,
			weather:             fishingWeather{known: true, airTemp: 18, kind: fishingWeatherCloudy},
			cache:               newFishingRollCache(),
		}
		r := dbFishRoll{s: s, c: c, strict: true, distribution: true}
		roster := r.loadRoster(ctx, "level_004_torfyanoe_ozero")
		r.buildCandidates(ctx, roster)
		ok := r.applyGates(ctx) && r.applyBaitRules() && r.applyEnvironment(ctx) && r.applyBaitPreferences(ctx, baits[0])
		if !ok {
			return nil
		}
		tot := 0.0
		for _, w := range r.wts {
			if w > 0 {
				tot += w
			}
		}
		out := map[string]float64{}
		for i, k := range r.keys {
			if r.wts[i] > 0 && tot > 0 {
				out[k] = 100.0 * r.wts[i] / tot
			}
		}
		return out
	}

	// 1. Bottom rig with pure cabbage leaf: common carp (carp) must be 0%, g_carp & b_carp dominate!
	botCab := evalOldBurg(12, 0, []string{"cabbage"})
	t.Logf("Old Burg (47:33) Bottom cabbage: g_carp=%.1f%% b_carp=%.1f%% carp=%.1f%% tench=%.1f%%",
		botCab["g_carp"], botCab["b_carp"], botCab["carp"], botCab["tench"])
	if botCab["carp"] > 0 {
		t.Fatalf("common carp must NOT bite pure cabbage leaf, got %.2f%%", botCab["carp"])
	}
	if botCab["g_carp"] < 50.0 {
		t.Fatalf("g_carp should dominate on pure cabbage leaf, got %.1f%%", botCab["g_carp"])
	}

	// 2. Match/Waggler float rig (rig=21) with cabbage + potato sandwich vs single potato:
	//    g_carp matches BOTH baits (+35% sandwich synergy) while carp only matches potato!
	floatPot := evalOldBurg(21, 185, []string{"potato"})
	floatSand := evalOldBurg(21, 185, []string{"cabbage", "potato"})
	t.Logf("Old Burg (47:33) Float potato:          g_carp=%.1f%% carp=%.1f%% tench=%.1f%%",
		floatPot["g_carp"], floatPot["carp"], floatPot["tench"])
	t.Logf("Old Burg (47:33) Float cabbage+potato:  g_carp=%.1f%% carp=%.1f%% tench=%.1f%%",
		floatSand["g_carp"], floatSand["carp"], floatSand["tench"])
	if floatSand["g_carp"] <= floatPot["g_carp"] {
		t.Fatalf("float sandwich cabbage+potato should boost g_carp share over single potato: sand=%.1f%% vs pot=%.1f%%",
			floatSand["g_carp"], floatPot["g_carp"])
	}
}
