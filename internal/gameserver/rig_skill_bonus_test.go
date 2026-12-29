package gameserver

import (
	"math"
	"testing"
	"time"

	"rf4server/internal/ecology/paint"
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

func TestZigRigLeaderLengthDepthPhysics(t *testing.T) {
	srv := &Server{}

	// 3.0 m water depth, 100 cm (1.0 m) leader -> bait rises 1.0 m off bottom = 2.0 m from surface -> layer = 2/3 ≈ 0.667.
	c1m := fishRollContext{
		rigType:     rigTypeBottomFixedZigRig,
		zigLeaderCM: 100,
		spotEnv:     fishSpotEnvironment{Known: true, DepthM: 3.0},
	}
	got1, ok := srv.rigWaterLayer(c1m)
	if !ok || !almostEq(got1, 2.0/3.0, 0.01) {
		t.Fatalf("Zig-Rig 100cm leader in 3m water: got layer=%.4f ok=%v, want ~0.667", got1, ok)
	}

	// 3.0 m water depth, 200 cm (2.0 m) leader -> bait rises 2.0 m off bottom = 1.0 m from surface -> layer = 1/3 ≈ 0.333.
	c2m := fishRollContext{
		rigType:     rigTypeBottomFixedZigRig,
		zigLeaderCM: 200,
		spotEnv:     fishSpotEnvironment{Known: true, DepthM: 3.0},
	}
	got2, ok := srv.rigWaterLayer(c2m)
	if !ok || !almostEq(got2, 1.0/3.0, 0.01) {
		t.Fatalf("Zig-Rig 200cm leader in 3m water: got layer=%.4f ok=%v, want ~0.333", got2, ok)
	}

	// Longer leader rises higher in the water column -> brighter & warmer than bottom rig (0.93).
	profile := fishEcologyProfile{Activity: 1.0}
	condBottom := fishWaterConditionsFor(profile, fishRollContext{rigType: rigTypeBottomHair, now: fixedSummerNoon()})
	condZig := fishWaterConditionsFor(profile, fishRollContext{
		rigType:     rigTypeBottomFixedZigRig,
		zigLeaderCM: 200,
		spotEnv:     fishSpotEnvironment{Known: true, DepthM: 3.0},
		now:         fixedSummerNoon(),
	})
	if condZig.Light <= condBottom.Light || condZig.WaterTempC <= condBottom.WaterTempC {
		t.Errorf("Zig-Rig mid-water should be warmer & brighter than bottom 0.93: zig=%+v bottom=%+v", condZig, condBottom)
	}
}

func fixedSummerNoon() time.Time {
	return time.Unix(worldDayEpochUnix+190*3600+12*realSecPerGameHour, 0)
}

func TestSessionHeavyFishAndCarpWavePacing(t *testing.T) {
	sess := &Session{}
	t0 := time.Date(2026, 12, 26, 14, 0, 0, 0, time.UTC)
	sunny := fishingWeather{known: true, kind: fishingWeatherClear}
	rain := fishingWeather{known: true, kind: fishingWeatherRain}

	// Weather modulation: sunny is noticeably brisker than rain.
	mSun := sess.bitePacingDelayMultiplier(t0, "铜湖", rigTypeBottomPopup, sunny)
	mRain := sess.bitePacingDelayMultiplier(t0, "铜湖", rigTypeBottomPopup, rain)
	if !(mSun < 1.0 && mRain > 1.2) {
		t.Fatalf("expected sunny<1.0 & rain>1.2, got sunny=%.2f rain=%.2f", mSun, mRain)
	}

	// Lure rigs are unaffected by bottom wave/heavy-fish pacing.
	if mLure := sess.bitePacingDelayMultiplier(t0, "白河", 5, rain); mLure != 1.0 {
		t.Fatalf("lure rig should stay 1.0, got %.2f", mLure)
	}

	// 3 quick carp bites in 2 minutes trigger a calm wave breather (~2.35x).
	sess.recordSessionBite(t0, "铜湖", rigTypeBottomPopup, 4500, 2, sunny)
	sess.recordSessionBite(t0.Add(40*time.Second), "铜湖", rigTypeBottomPopup, 5200, 2, sunny)
	sess.recordSessionBite(t0.Add(90*time.Second), "铜湖", rigTypeBottomPopup, 14000, 2, sunny) // heavy 14kg!

	mCalm := sess.bitePacingDelayMultiplier(t0.Add(100*time.Second), "铜湖", rigTypeBottomPopup, sunny)
	if mCalm < 2.0 {
		t.Fatalf("expected strong calm+heavy breather after 3 carp incl. 14kg, got %.2f", mCalm)
	}
	// After 7 minutes the wave breather & heavy cooldown have expired.
	mAfter := sess.bitePacingDelayMultiplier(t0.Add(8*time.Minute), "铜湖", rigTypeBottomPopup, sunny)
	if mAfter >= 1.1 {
		t.Fatalf("expected normal sunny rhythm after breather expires, got %.2f", mAfter)
	}
}

func TestBarbelColdZoneBycatchOnCarpLakes(t *testing.T) {
	now := time.Date(2026, 12, 26, 14, 0, 0, 0, time.UTC)
	farPaint := paint.FishPaint{
		ZoneEnabled: true,
		FixedPoints: []paint.FixedPoint{{X: 10, Z: 10, Radius: 12}},
	}
	// Off-spot (200 m away) on Bear Lake & Copper Lake: c_barbel gets realistic 0.16 cold bycatch,
	// alb_barbel gets 0.05 on Bear Lake, while strict river trout on Belaja stays 0.015.
	evBearBarbel := evaluateSpotZone("梅德韦杰湖", "c_barbel", farPaint, 250, 250, now, nil)
	if evBearBarbel.zone != spotZoneCold || !almostEq(evBearBarbel.weightMult, 0.16, 1e-6) {
		t.Fatalf("Bear Lake off-spot c_barbel = %+v, want Cold 0.16", evBearBarbel)
	}
	evCopperBarbel := evaluateSpotZone("铜湖", "c_barbel", farPaint, 250, 250, now, nil)
	if evCopperBarbel.zone != spotZoneCold || !almostEq(evCopperBarbel.weightMult, 0.24, 1e-6) {
		t.Fatalf("Copper Lake off-spot c_barbel = %+v, want Cold 0.24", evCopperBarbel)
	}
	evBearAlb := evaluateSpotZone("梅德韦杰湖", "alb_barbel", farPaint, 250, 250, now, nil)
	if evBearAlb.zone != spotZoneCold || !almostEq(evBearAlb.weightMult, 0.05, 1e-6) {
		t.Fatalf("Bear Lake off-spot alb_barbel = %+v, want Cold 0.05", evBearAlb)
	}
	evBelajaTrout := evaluateSpotZone("白河", "riv_brown_trout", farPaint, 250, 250, now, nil)
	if evBelajaTrout.zone != spotZoneCold || !almostEq(evBelajaTrout.weightMult, 0.015, 1e-6) {
		t.Fatalf("Belaja off-spot trout must stay strict 0.015, got %+v", evBelajaTrout)
	}
}
