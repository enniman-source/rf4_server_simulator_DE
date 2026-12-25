package gameserver

import (
	"math"
	"testing"
	"time"
)

func TestWaterMaskDepthFallbackEnablesFloatLayersOnAllFreshwaterMaps(t *testing.T) {
	s, _ := newStaticRigTestServer(t)
	ctx := t.Context()

	// Winding Rivulet 87:101 (-76, 28) is a 1.0m water cell in fish_water_mask,
	// while 111:126 (8, 110) is a 2.0m water cell.
	cShallow := fishRollContext{loc: "lvl2_03", rigType: 1, depthCM: 60, x: -76, z: 28, hasPos: true, cache: newFishingRollCache()}
	s.prepareFishRollRuntime(ctx, &cShallow, "")
	if cShallow.measuredWaterDepthM != 0 {
		t.Fatalf("non-Mosquito measuredWaterDepthM should stay 0, got %v", cShallow.measuredWaterDepthM)
	}
	if math.Abs(cShallow.maskWaterDepthM-1.0) > 0.01 {
		t.Fatalf("Winding Rivulet (-76,28) maskWaterDepthM = %v, want 1.0", cShallow.maskWaterDepthM)
	}
	layer, known := s.rigWaterLayer(cShallow)
	if !known || math.Abs(layer-0.60) > 0.01 {
		t.Fatalf("60cm float in 1.0m water -> layer=(%.2f,%v), want (0.60,true)", layer, known)
	}

	cDeep := fishRollContext{loc: "lvl2_07", rigType: 1, depthCM: 50, x: 8, z: 110, hasPos: true, cache: newFishingRollCache()}
	s.prepareFishRollRuntime(ctx, &cDeep, "")
	if math.Abs(cDeep.maskWaterDepthM-2.0) > 0.01 {
		t.Fatalf("Winding Rivulet (8,110) maskWaterDepthM = %v, want 2.0", cDeep.maskWaterDepthM)
	}
	layerDeep, knownDeep := s.rigWaterLayer(cDeep)
	if !knownDeep || math.Abs(layerDeep-0.25) > 0.01 {
		t.Fatalf("50cm float in 2.0m water -> layer=(%.2f,%v), want (0.25,true)", layerDeep, knownDeep)
	}

	// Strictly benthic crawfish/bivalves must be blocked on a 50cm float over 2.0m water.
	setBiteGateSwitch(t, s, "1")
	cDeep.baits = []string{"worm_01"}
	cDeep.now = time.Unix(worldDayEpochUnix+22*realSecPerGameHour, 0)
	keys, _ := s.applyBiteGates(ctx, []string{"crawfish", "dreissena", "freshwater_mussel", "c_bleak"},
		[]float64{100, 100, 100, 100}, cDeep, s.biteGateConfig(), "惟有诺克河")
	for _, k := range keys {
		if freshwaterBenthicSpecies[k] {
			t.Fatalf("benthic %s must not bite a 50cm float in 2.0m water on Winding Rivulet", k)
		}
	}
}

func TestFreshwaterFloatDepthBandsAndPredatorDiets(t *testing.T) {
	s, _ := newStaticRigTestServer(t)
	ctx := t.Context()
	setBaitRuleTunable(t, s, "fish_ecology_enabled", "1")
	setBiteGateSwitch(t, s, "1")

	layerWeight := func(species string, depthCM int64, waterM float64) float64 {
		c := fishRollContext{rigType: 1, depthCM: depthCM, maskWaterDepthM: waterM, cache: newFishingRollCache()}
		p := s.effectiveFishEcology(ctx, c, species)
		return s.fishLayerWeightProfile(p, c)
	}

	// 1. Surface (20cm in 1.0m): c_bleak & frog near peak; bottom ruffe/ruffe_n/gudgeon strongly suppressed.
	if w := layerWeight("c_bleak", 20, 1.0); w < 0.85 {
		t.Errorf("c_bleak at 20cm/1.0m = %.3f, want >= 0.85", w)
	}
	if w := layerWeight("frog", 20, 1.0); w < 0.85 {
		t.Errorf("frog at 20cm/1.0m = %.3f, want >= 0.85", w)
	}
	if w := layerWeight("ruffe", 20, 1.0); w > 0.25 {
		t.Errorf("ruffe at 20cm/1.0m = %.3f, want <= 0.25", w)
	}

	// 2. Midwater (50cm in 1.0m): dace, s.orfe, e.chub, c.roach, and gudgeon active.
	for _, sp := range []string{"dace", "s.orfe", "e.chub", "c.roach", "gudgeon"} {
		if w := layerWeight(sp, 50, 1.0); w < 0.70 {
			t.Errorf("%s at 50cm/1.0m = %.3f, want >= 0.70", sp, w)
		}
	}

	// 3. Near-bottom float (80cm in 1.0m): gudgeon, ruffe, ruffe_n peak; surface c_bleak & frog suppressed.
	for _, sp := range []string{"gudgeon", "ruffe", "ruffe_n"} {
		if w := layerWeight(sp, 80, 1.0); w < 0.85 {
			t.Errorf("%s at 80cm/1.0m = %.3f, want >= 0.85", sp, w)
		}
	}
	if w := layerWeight("c_bleak", 80, 1.0); w > 0.30 {
		t.Errorf("c_bleak at 80cm/1.0m = %.3f, want <= 0.30", w)
	}
	if w := layerWeight("frog", 80, 1.0); w > 0.20 {
		t.Errorf("frog at 80cm/1.0m = %.3f, want <= 0.20", w)
	}

	// 4. Predators/carnivores must be blocked by the bite gate on plant baits like pearl barley.
	plantCtx := fishRollContext{
		loc: "lvl2_03", rigType: 1, depthCM: 50, maskWaterDepthM: 1.0,
		baits: []string{"porridge_pearl_barley"},
		now:   time.Unix(worldDayEpochUnix+12*realSecPerGameHour, 0),
		cache: newFishingRollCache(),
	}
	candidates := []string{"perch", "asp", "ruffe", "ruffe_n", "burbot", "w_catfish", "frog", "c.roach", "c_bleak"}
	wts := make([]float64, len(candidates))
	for i := range wts {
		wts[i] = 100
	}
	outKeys, _ := s.applyBiteGates(ctx, candidates, wts, plantCtx, s.biteGateConfig(), "惟有诺克河")
	gotSet := map[string]bool{}
	for _, k := range outKeys {
		gotSet[k] = true
	}
	for _, pred := range []string{"perch", "asp", "ruffe", "ruffe_n", "burbot", "w_catfish", "frog"} {
		if gotSet[pred] {
			t.Errorf("predator/carnivore %s should be blocked on porridge_pearl_barley", pred)
		}
	}
	if !gotSet["c.roach"] || !gotSet["c_bleak"] {
		t.Errorf("plant-eating fish (c.roach, c_bleak) should pass on porridge_pearl_barley, got %v", outKeys)
	}
}
