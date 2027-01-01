package gameserver

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
	"rf4server/internal/ecology/paint"
)

func TestMasterCoverage18WatersAndRotation(t *testing.T) {
	dbPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT alias, loc FROM loc_alias ORDER BY alias`)
	if err != nil {
		t.Fatalf("query loc_alias: %v", err)
	}
	type waterRow struct{ alias, loc string }
	var waters []waterRow
	for rows.Next() {
		var w waterRow
		if err := rows.Scan(&w.alias, &w.loc); err != nil {
			t.Fatal(err)
		}
		waters = append(waters, w)
	}
	rows.Close()
	if len(waters) != 18 {
		t.Fatalf("expected 18 waters in loc_alias, got %d", len(waters))
	}

	for _, w := range waters {
		var missing int
		err := db.QueryRow(`
			SELECT COUNT(DISTINCT lf.fish_key)
			FROM loc_fish lf
			WHERE lf.loc = ?
			  AND NOT EXISTS (SELECT 1 FROM spot_fish sf WHERE sf.loc = lf.loc AND sf.fish_key = lf.fish_key)
		`, w.loc).Scan(&missing)
		if err != nil {
			t.Fatalf("%s missing check: %v", w.alias, err)
		}
		if missing != 0 {
			t.Errorf("water %s (%s) has %d loc_fish species missing from spot_fish", w.alias, w.loc, missing)
		}
	}

	// Verify partitionActiveSpots reaches every spot across consecutive 5h periods.
	pool := []paint.FixedPoint{
		{X: 10, Z: 10}, {X: 20, Z: 20}, {X: 30, Z: 30},
		{X: 40, Z: 40}, {X: 50, Z: 50}, {X: 60, Z: 60},
	}
	baseTime := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	seen := make(map[float64]bool, len(pool))
	for p := 0; p < 12; p++ {
		active, _ := partitionActiveSpots("白河", "riv_brown_trout", pool, baseTime.Add(time.Duration(p)*5*time.Hour))
		for _, pt := range active {
			seen[pt.X] = true
		}
	}
	if len(seen) != len(pool) {
		t.Fatalf("spot rotation only reached %d/%d spots over 12 periods", len(seen), len(pool))
	}
}

func TestMasterCoverageFloatTrollingJigTexas(t *testing.T) {
	// 1. Float rigs (4m-8m whip/pole & bolognese/slider/live/waggler) at 1.2m depth in 1.8m water.
	var s *Server
	for _, rigType := range []int64{1, 2, 3, 4, 21} {
		if !floatRigTypes[rigType] {
			t.Errorf("rigType %d should be classified as floatRigTypes", rigType)
		}
		layer, known := s.rigWaterLayer(fishRollContext{rigType: rigType, depthCM: 120, measuredWaterDepthM: 1.8})
		if !known || math.Abs(layer-1.2/1.8) > 1e-6 {
			t.Errorf("rigType %d water layer = (%v,%v), want (%v,true)", rigType, layer, known, 1.2/1.8)
		}
	}

	// 2. JigStep (0x80) maps to near-bottom (0.90) in lureLayerFromMotion and "jig" in classifyLureMotion.
	if got := classifyLureMotion(0x80 | 0x400); got != "jig" {
		t.Fatalf("classifyLureMotion(JigStep|UniformMotion) = %q, want jig", got)
	}
	if got := lureLayerFromMotion(0x80|0x400, 0.4, 0); math.Abs(got-0.90) > 1e-6 {
		t.Fatalf("lureLayerFromMotion(JigStep|UniformMotion) = %v, want 0.90", got)
	}

	// 3. Jig (6) & Texas (7) rigs are in lure family.
	if !rigTypeLureFamily[6] || !rigTypeLureFamily[7] {
		t.Fatalf("SimpleJig (6) and Texas (7) must be in rigTypeLureFamily")
	}

	// 4. Boat trolling (0x4000) classifies as "trolling" and deriveConditionFlags sets jigOrMotion=true (without standalone needBoat).
	if got := classifyLureMotion(0x4000); got != "trolling" {
		t.Fatalf("classifyLureMotion(0x4000) = %q, want trolling", got)
	}
	r := fishBaitRule{condition: "使用拟饵时须出现“jig阶梯”，或采用路亚钓法且使用有效船票并已上船，饵在水中运动"}
	r.deriveConditionFlags()
	if !r.jigOrMotion || r.needBoat {
		t.Fatalf("expected jigOrMotion=true and needBoat=false, got %+v", r)
	}

	// 5. Deep holes boost catfish & zander in spot zone evaluation.
	if !spotDeepHoleSpecies["w_catfish"] || !spotDeepHoleSpecies["e.pikeperch"] {
		t.Fatal("w_catfish and e.pikeperch must be in spotDeepHoleSpecies")
	}
}

func TestMasterCoverageBurbotNoBlinkerAndNoZeroWeights(t *testing.T) {
	dbPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	defer db.Close()

	// 1. Zero active fish_paint rows may have weight <= 0 anywhere (including Ladoga).
	var zeroCnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM fish_paint WHERE enabled = 1 AND weight <= 0`).Scan(&zeroCnt); err != nil {
		t.Fatalf("query zero weights: %v", err)
	}
	if zeroCnt != 0 {
		t.Fatalf("expected 0 enabled fish_paint rows with weight <= 0, got %d", zeroCnt)
	}

	// 2. companion_bait_fish must have 0 spoon (lureType=2) entries for burbot.
	var cbfSpoonCnt int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM companion_bait_fish c
		JOIN item_def i ON i.item_id = c.bait_id
		WHERE c.fish_key = 'burbot' AND i.category = 17
		  AND (json_extract(i.attrs_json, '$.mbemakijdeh') = 2 OR lower(c.bait_id) LIKE '%spoon%')
	`).Scan(&cbfSpoonCnt); err != nil {
		t.Fatalf("query burbot spoons in cbf: %v", err)
	}
	if cbfSpoonCnt != 0 {
		t.Fatalf("expected 0 burbot spoon rows in companion_bait_fish, got %d", cbfSpoonCnt)
	}

	// 3. Burbot bait rule & lure_realism must block all Blinker/spoon variants, while allowing fish_pieces & soft lures.
	rBurbot, ok := lookupFishBaitRule("江鳕")
	if !ok {
		t.Fatal("missing 江鳕 rule")
	}
	spoons := []ruleBait{
		{id: "spoon_lures_1", name: "Blinker", category: 17, lureType: 2},
		{id: "hm_spoon_sud_hq", name: "Handgefertigter Blinker", category: 17, lureType: 2},
		{id: "kuori_spoon_1", name: "Kuori Spoon", category: 17, lureType: 2},
		{id: "soturi_22g_1", name: "Soturi 22g", category: 17, lureType: 2},
	}
	for _, sp := range spoons {
		if baitAllowedByRule(rBurbot, sp, nil) {
			t.Errorf("burbot rule must NOT allow spoon %s", sp.id)
		}
		if !baitBlockedByRule(rBurbot, fishRollContext{rigType: 5}, sp) {
			t.Errorf("burbot rule must block spoon %s", sp.id)
		}
		if got := lureSpeciesCompatibilityFactor("白河", "burbot", sp); got != 0 {
			t.Errorf("lureSpeciesCompatibilityFactor(burbot, %s) = %v, want 0", sp.id, got)
		}
	}
	// Valid burbot baits must remain allowed (fish_pieces & soft plastic jig).
	fishPieces := ruleBait{id: "fish_pieces", name: "鱼块", category: 27, baitType: 14}
	softLure := ruleBait{id: "soft_1", name: "软饵类", category: 17, lureType: 8}
	if !baitAllowedByRule(rBurbot, fishPieces, nil) || baitBlockedByRule(rBurbot, fishRollContext{rigType: 12}, fishPieces) {
		t.Fatal("burbot must still allow fish_pieces on bottom rigs")
	}
	if !baitAllowedByRule(rBurbot, softLure, nil) || baitBlockedByRule(rBurbot, fishRollContext{rigType: 6}, softLure) {
		t.Fatal("burbot must still allow soft lures on jig rigs")
	}

	// 4. 东方欧鳊 must not have contradictory 亮片 in allow alongside 不吃拟饵.
	rEBream, ok := lookupFishBaitRule("东方欧鳊")
	if !ok {
		t.Fatal("missing 东方欧鳊 rule")
	}
	if baitAllowedByRule(rEBream, spoons[0], nil) {
		t.Fatal("东方欧鳊 must not allow 亮片 while denying lures")
	}
}

func TestMasterCoverageLeaderBuoyancyAndPresentation(t *testing.T) {
	// 1. Zig Rig (34): Nylon (1) keeps Zig foam higher than Fluoro (2) and Braid (3); longer leader rises higher.
	cBase := fishRollContext{
		rigType:             rigTypeBottomFixedZigRig,
		measuredWaterDepthM: 4.0,
		zigLeaderCM:         150,
		baits:               []string{"zig_foam_yellow"},
		leader:              leaderRigSpec{known: true, material: 1, lengthCM: 150, hookWeightG: 0.6},
	}
	layerNylon150 := zigRigWaterLayer(cBase)
	cBaseLong := cBase
	cBaseLong.zigLeaderCM = 300
	cBaseLong.leader.lengthCM = 300
	layerNylon300 := zigRigWaterLayer(cBaseLong)
	if !(layerNylon300 < layerNylon150) {
		t.Fatalf("longer Zig leader (300cm=%v) must suspend higher (smaller layer) than 150cm (%v)", layerNylon300, layerNylon150)
	}

	cBraid := cBase
	cBraid.leader.material = 3
	layerBraid := zigRigWaterLayer(cBraid)
	if !(layerBraid > layerNylon150) {
		t.Fatalf("braided Zig leader (%v) must sag deeper than nylon (%v)", layerBraid, layerNylon150)
	}
	if !(rigSpecializationEnvWeight("carp", cBase) > rigSpecializationEnvWeight("carp", cBraid)) {
		t.Fatal("nylon Zig presentation must outperform braided Zig presentation")
	}

	// 2. Heavy hook pulls Zig foam deeper and reduces floating Pop-Up/Maggot presentation.
	cHeavyHook := cBase
	cHeavyHook.leader.hookWeightG = 2.2
	if !(zigRigWaterLayer(cHeavyHook) > layerNylon150) {
		t.Fatal("heavy hook must pull Zig foam deeper")
	}

	// 3. Chod/Pop-Up (28/26): stiff mono/fluoro beats soft braid on mud/silt, whereas Hair Rig (24) keeps soft braid natural.
	cChodMono := fishRollContext{
		rigType: rigTypeBottomChod,
		spotEnv: fishSpotEnvironment{Known: true, Substrate: "mud"},
		baits:   []string{"boil_popup_16"},
		leader:  leaderRigSpec{known: true, material: 1, lengthCM: 12, hookWeightG: 0.8},
	}
	cChodBraid := cChodMono
	cChodBraid.leader.material = 3
	if !(leaderRigPresentationFactor("carp", cChodMono) > leaderRigPresentationFactor("carp", cChodBraid)) {
		t.Fatal("Chod Rig with stiff mono must outperform soft braid")
	}

	cHairBraid := fishRollContext{
		rigType: rigTypeBottomHair,
		baits:   []string{"boil_strawberry_20"},
		leader:  leaderRigSpec{known: true, material: 3, lengthCM: 25, hookWeightG: 0.8},
	}
	if leaderRigPresentationFactor("carp", cHairBraid) < 1.0 {
		t.Fatalf("classic Hair Rig with soft braid must stay >= 1.0, got %v", leaderRigPresentationFactor("carp", cHairBraid))
	}

	// 4. Maggot Rig (29) with floating artificial corn vs heavy hook.
	cMaggotLight := fishRollContext{
		rigType: rigTypeBottomMaggot,
		baits:   []string{"maggot", "art_corn_float"},
		leader:  leaderRigSpec{known: true, material: 2, lengthCM: 18, hookWeightG: 0.5, terminalWeightG: 40},
	}
	cMaggotHeavy := cMaggotLight
	cMaggotHeavy.leader.hookWeightG = 2.5
	if !(leaderRigPresentationFactor("tench", cMaggotLight) > leaderRigPresentationFactor("tench", cMaggotHeavy)) {
		t.Fatal("Maggot Rig with floating corn and light hook must outperform heavy hook")
	}

	// 5. Rocket Feeder (18) and Mark Float (23) must stay excluded from fish-catching skill/rig maps.
	for _, nonCatchRig := range []int64{18, 23} {
		if _, ok := rigTypeToSkillNode[nonCatchRig]; ok {
			t.Errorf("non-catching rigType %d must NOT be in rigTypeToSkillNode", nonCatchRig)
		}
		if floatRigTypes[nonCatchRig] || rigTypeLureFamily[nonCatchRig] {
			t.Errorf("non-catching rigType %d must NOT be in float/lure maps", nonCatchRig)
		}
	}
}

func TestMasterCoverageSkillBonusesAllMethods(t *testing.T) {
	// Verify all implemented fish-catching rigTypes have a valid skill node mapping.
	requiredRigs := []int64{
		1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17,
		19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35,
		50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60,
	}
	for _, rt := range requiredRigs {
		if node, ok := rigTypeToSkillNode[rt]; !ok || node <= 0 {
			t.Errorf("rigType %d missing from rigTypeToSkillNode", rt)
		}
	}

	// Verify exact percentage-point Trophy (+0.50pp/pt) and Super-Trophy (+0.01pp/pt)
	// and size shift (-2.5% w1->w2 per pt) at 0, 1, 3 (max) points across different base weights.
	var s *Server
	for _, baseTotal := range []float64{100.0, 40.0} {
		eval := func(pts int64) (w1, w2, w3, w4 float64) {
			w1 = baseTotal * 0.35
			w2 = baseTotal * 0.64
			w3 = baseTotal * 0.008
			w4 = baseTotal * 0.002
			c := fishRollContext{rigType: rigTypeBottomLoop, skill: fishingSkillBonus{RigSkillLearned: pts}}
			s.applyRigSkillAndSpecHuntModifiers("bream", c, &w1, &w2, &w3, &w4, false)
			return w1, w2, w3, w4
		}
		w1_0, _, w3_0, w4_0 := eval(0)
		w1_1, _, w3_1, w4_1 := eval(1)
		w1_3, w2_3, w3_3, w4_3 := eval(3)

		t0 := w3_0 / baseTotal * 100
		t1 := w3_1 / baseTotal * 100
		t3 := w3_3 / baseTotal * 100
		st0 := w4_0 / baseTotal * 100
		st1 := w4_1 / baseTotal * 100
		st3 := w4_3 / baseTotal * 100

		if math.Abs((t1-t0)-0.50) > 0.001 {
			t.Errorf("base=%v 1pt Trophy delta = %.4f pp, want +0.50 pp", baseTotal, t1-t0)
		}
		if math.Abs((t3-t0)-1.50) > 0.001 {
			t.Errorf("base=%v 3pt Trophy delta = %.4f pp, want +1.50 pp", baseTotal, t3-t0)
		}
		if math.Abs((st1-st0)-0.02) > 0.0005 {
			t.Errorf("base=%v 1pt Super-Trophy delta = %.4f pp, want +0.02 pp", baseTotal, st1-st0)
		}
		if math.Abs((st3-st0)-0.06) > 0.0005 {
			t.Errorf("base=%v 3pt Super-Trophy delta = %.4f pp, want +0.06 pp", baseTotal, st3-st0)
		}
		if !(w1_3 < w1_1 && w1_1 < w1_0 && w2_3 > baseTotal*0.64) {
			t.Errorf("base=%v expected w1 to shrink and w2 to grow with skill points", baseTotal)
		}
	}
}
