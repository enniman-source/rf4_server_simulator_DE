package gameserver

import (
	"math"
	"testing"
)

func almostEq(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestRigTypeToSkillNodeMappings(t *testing.T) {
	want := map[int64]int64{
		1:  502, // FloatSimple
		2:  504, // FloatBolognese
		21: 508, // FloatWaggler
		11: 713, // Wacky
		22: 714, // Jerkbait
		13: 304, // Paternoster
		14: 306, // Inline
		15: 308, // Loop
		16: 324, // Method
		24: 318, // Hair
		25: 319, // Snowman
		26: 320, // PopUp
		27: 321, // HingedStiff
		28: 322, // Chod
		29: 323, // Maggot
		32: 325, // MethodPopUp
		34: 326, // FixedZigRig
		50: 1003,
	}
	for rt, node := range want {
		if got := rigTypeToSkillNode[rt]; got != node {
			t.Errorf("rigType %d -> node %d, want %d", rt, got, node)
		}
	}
}

func TestRigSkillLearnedAndGearBonusMath(t *testing.T) {
	srv := &Server{}

	// Case 1: 3/3 own learned skill points, no rod bonus -> +1.50% Trophy, +0.30% Super-Trophy.
	w1, w2, w3, w4 := 35.0, 64.0, 0.8, 0.2
	c := fishRollContext{
		rigType: rigTypeBottomLoop,
		skill: fishingSkillBonus{
			RigSkillLearned: 3,
		},
	}
	srv.applyRigSkillAndSpecHuntModifiers("bream", c, &w1, &w2, &w3, &w4, false)
	if !almostEq(w3, 0.8+1.50, 1e-6) {
		t.Errorf("3/3 learned w3 = %.4f, want %.4f", w3, 0.8+1.50)
	}
	if !almostEq(w4, 0.2+0.30, 1e-6) {
		t.Errorf("3/3 learned w4 = %.4f, want %.4f", w4, 0.2+0.30)
	}
	if !(w1 < 35.0 && w2 > 64.0) {
		t.Errorf("expected G1->G2 shift for 3/3 learned skills, got w1=%.3f w2=%.3f", w1, w2)
	}

	// Case 2: 0 own skill points, rod has +2 on rig AND +7% category bonus -> +0.09% Trophy, STRICTLY +0.00% Super-Trophy!
	w1, w2, w3, w4 = 35.0, 64.0, 0.8, 0.2
	cGearOnly := fishRollContext{
		rigType: rigTypeFloatWaggler,
		skill: fishingSkillBonus{
			RigSkillLearned:     0,
			RigGearNodeBonus:    2,
			CatGearMasteryBonus: 7.0,
		},
	}
	srv.applyRigSkillAndSpecHuntModifiers("bream", cGearOnly, &w1, &w2, &w3, &w4, false)
	if !almostEq(w3, 0.8+0.09, 1e-6) {
		t.Errorf("gear-only w3 = %.4f, want %.4f", w3, 0.8+0.09)
	}
	if !almostEq(w4, 0.2, 1e-9) {
		t.Errorf("gear-only MUST NOT boost Super-Trophy! got w4=%.6f want 0.2", w4)
	}

	// Case 3: 3/3 own skill points + rod (+1 rig, +7% cat) -> +1.58% Trophy, still EXACTLY +0.30% Super-Trophy!
	w1, w2, w3, w4 = 35.0, 64.0, 0.8, 0.2
	cBoth := fishRollContext{
		rigType: rigTypeBottomPopup,
		skill: fishingSkillBonus{
			RigSkillLearned:     3,
			RigGearNodeBonus:    1,
			CatGearMasteryBonus: 7.0,
		},
	}
	srv.applyRigSkillAndSpecHuntModifiers("carp", cBoth, &w1, &w2, &w3, &w4, false)
	if !almostEq(w3, 0.8+1.50+0.08, 1e-6) {
		t.Errorf("combined w3 = %.4f, want %.4f", w3, 0.8+1.58)
	}
	if !almostEq(w4, 0.2+0.30, 1e-6) {
		t.Errorf("combined w4 = %.4f, want %.4f (gear bonus must not add to w4)", w4, 0.2+0.30)
	}
}

const rigTypeFloatWaggler = int64(21)

func TestZigRigMaggotRigAndChodMechanics(t *testing.T) {
	srv := &Server{}

	// Zig-Rig (34) suspends in mid-water / upper column, NOT bottom 0.93!
	zigLayer, ok := srv.rigWaterLayer(fishRollContext{rigType: rigTypeBottomFixedZigRig})
	if !ok || zigLayer >= 0.65 || zigLayer <= 0.10 {
		t.Fatalf("Zig-Rig should suspend in mid-water, got layer=%.3f ok=%v", zigLayer, ok)
	}
	if w := rigSpecializationEnvWeight("g_carp", fishRollContext{rigType: rigTypeBottomFixedZigRig}); w < 1.25 {
		t.Errorf("Zig-Rig should boost Grass Carp, got %.2f", w)
	}
	if w := rigSpecializationEnvWeight("ruffe", fishRollContext{rigType: rigTypeBottomFixedZigRig}); w > 0.15 {
		t.Errorf("Zig-Rig should strongly suppress bottom-huggers like Ruffe, got %.2f", w)
	}

	// Maggot-Rig (29) boosts tench/bream/carp & bite pace.
	if w := rigSpecializationEnvWeight("tench", fishRollContext{rigType: rigTypeBottomMaggot}); w < 1.18 {
		t.Errorf("Maggot-Rig should boost Tench, got %.2f", w)
	}
	if p := rigPaceMultiplier(rigTypeBottomMaggot); p <= 1.10 {
		t.Errorf("Maggot-Rig should accelerate bite pace, got %.2f", p)
	}

	// Chod-Rig (28) gets mud/weed substrate bonus + carp bonus.
	chodCtx := fishRollContext{
		rigType: rigTypeBottomChod,
		spotEnv: fishSpotEnvironment{Known: true, Substrate: "mud"},
	}
	if w := rigSpecializationEnvWeight("m_carp", chodCtx); w < 1.25 {
		t.Errorf("Chod-Rig on mud for Mirror Carp should combine substrate+carp bonus, got %.2f", w)
	}
}
