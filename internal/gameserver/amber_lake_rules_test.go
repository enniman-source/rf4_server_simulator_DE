package gameserver

import (
	"testing"
	"time"
)

func TestGlobalFreshwaterCarpBaitFlavorAndSizeMatrix(t *testing.T) {
	cream20 := ruleBait{id: "boils_sb_sc_pu20", name: "甜奶油 PopUp 20", category: 27, baitType: 8, sizeMM: 20}
	cream12 := ruleBait{id: "boils_op_cc_pu12", name: "椰子和奶油 Pop-Up 12", category: 27, baitType: 8, sizeMM: 12}
	caramel10 := ruleBait{id: "boils_op_car10", name: "焦糖 10", category: 27, baitType: 8, sizeMM: 10}
	cream8 := ruleBait{id: "plt_op_ccp8", name: "椰子和奶油 8", category: 27, baitType: 9, sizeMM: 8}
	cream25 := ruleBait{id: "plt_op_ccp25", name: "椰子和奶油 25", category: 27, baitType: 9, sizeMM: 25}
	berry14 := ruleBait{id: "boils_cb_fr_pu14", name: "新鲜树莓 PopUp 14", category: 27, baitType: 8, sizeMM: 14}
	berry20 := ruleBait{id: "boils_cb_fr_pu20", name: "新鲜树莓 PopUp 20", category: 27, baitType: 8, sizeMM: 20}
	garlic12 := ruleBait{id: "boils_hvz_dg_pu12", name: "饱和大蒜 PopUp 12", category: 27, baitType: 8, sizeMM: 12}
	cheese16 := ruleBait{id: "boils_cheese_16", name: "奶酪 16", category: 27, baitType: 8, sizeMM: 16}
	worm10 := ruleBait{id: "boils_op_rdw10", name: "红蚯蚓 10", category: 27, baitType: 8, sizeMM: 10}
	worm20 := ruleBait{id: "boils_op_rdw20", name: "红蚯蚓 20", category: 27, baitType: 8, sizeMM: 20}
	halibut18 := ruleBait{id: "plt_halibut_18", name: "大比目鱼 18", category: 27, baitType: 9, sizeMM: 18}
	halibutBerry14 := ruleBait{id: "boils_cb_hb_pu14", name: "庸鲽与浆果 PopUp 14", category: 27, baitType: 8, sizeMM: 14}
	salami18 := ruleBait{id: "boils_salami_18", name: "萨拉米 18", category: 27, baitType: 8, sizeMM: 18}
	creamCorn := ruleBait{id: "crn_op_ccw", name: "奶油", category: 27, baitType: 10, sizeMM: 8}
	dough := ruleBait{id: "dough_sweet", name: "甜面团", category: 27, baitType: 13}

	// 1. Works globally across ALL freshwater lakes (e.g. Copper, Bear, Old Burg, Akhtuba, Amber),
	//    while skipping North Sea (marine) and traditional dough/porridge baits.
	for _, lake := range []string{"琥珀湖", "铜湖", "梅德韦杰湖", "旧奥斯特罗格湖", "阿赫图巴河", "克马羚诺也湖"} {
		if got := freshwaterCarpBaitFactor(lake, "c.roach", []ruleBait{cream20, creamCorn}); got != 0 {
			t.Fatalf("%s: c.roach must be blocked on carp rigs, got %v", lake, got)
		}
		if got := freshwaterCarpBaitFactor(lake, "c.roach", []ruleBait{dough}); got != 1 {
			t.Fatalf("%s: c.roach on dough must remain 1.0, got %v", lake, got)
		}
	}
	if got := freshwaterCarpBaitFactor(marineNorthSeaStatLoc, "c.roach", []ruleBait{cream20}); got != 1 {
		t.Fatalf("North Sea must be untouched, got %v", got)
	}

	// 2. Cheese (奶酪) must be classified as spice, NOT sweet!
	if m := carpBaitFlavorMask(cheese16); m&flavorSpice == 0 || m&flavorSweet != 0 {
		t.Fatalf("cheese flavor mask = %b, want spice only (no sweet)", m)
	}

	// 3. No panfish (tench, bream, crucian, c.carp, s.bream) may bite fishy/meaty boilies (halibut, halibut+berry, salami).
	for _, sp := range []string{"tench", "kw_tench", "bream", "crucian", "c.carp", "s.bream"} {
		for _, fishy := range []ruleBait{halibut18, halibutBerry14, salami18} {
			if got := freshwaterCarpBaitFactor("铜湖", sp, []ruleBait{fishy}); got != 0 {
				t.Fatalf("%s must be blocked on fishy/meaty %s, got %v", sp, fishy.name, got)
			}
		}
	}

	// 4. Güster (s.bream) takes <=10mm sweet/caramel/cream/worm; blocked on >10mm or berry/spice.
	if got := freshwaterCarpBaitFactor("克马羚诺也湖", "s.bream", []ruleBait{caramel10}); got != 0.30 {
		t.Fatalf("s.bream on 10mm caramel = %v, want 0.30", got)
	}
	if got := freshwaterCarpBaitFactor("克马羚诺也湖", "s.bream", []ruleBait{cream8}); got != 0.30 {
		t.Fatalf("s.bream on 8mm cream = %v, want 0.30", got)
	}
	if got := freshwaterCarpBaitFactor("克马羚诺也湖", "s.bream", []ruleBait{cream12}); got != 0 {
		t.Fatalf("s.bream on 12mm cream = %v, want 0", got)
	}
	if got := freshwaterCarpBaitFactor("克马羚诺也湖", "s.bream", []ruleBait{berry14}); got != 0 {
		t.Fatalf("s.bream on berry = %v, want 0", got)
	}

	// 5. Bream takes <=14mm sweet/garlic/worm; blocked on berry or >14mm.
	for _, okBait := range []ruleBait{cream12, garlic12, worm10} {
		if got := freshwaterCarpBaitFactor("梅德韦杰湖", "bream", []ruleBait{okBait}); got != 0.35 {
			t.Fatalf("bream on %s = %v, want 0.35", okBait.name, got)
		}
	}
	for _, badBait := range []ruleBait{cream20, berry14, worm20} {
		if got := freshwaterCarpBaitFactor("梅德韦杰湖", "bream", []ruleBait{badBait}); got != 0 {
			t.Fatalf("bream on %s = %v, want 0", badBait.name, got)
		}
	}

	// 6. Crucian & Gibel take <=16.5mm sweet/berry/spice/small worm (0.35); >=18mm giant boilies -> rare Trophy (0.04); worm >14.5mm or fishy -> 0.
	spice12 := ruleBait{id: "boils_sb_sm_pu12", name: "七种香料 PopUp 12", category: 27, baitType: 8, sizeMM: 12}
	cream16 := ruleBait{id: "boils_op_cc_pu16", name: "椰子和奶油 Pop-Up 16", category: 27, baitType: 8, sizeMM: 16}
	for _, okBait := range []ruleBait{cream12, cream16, berry14, spice12, garlic12, worm10} {
		if got := freshwaterCarpBaitFactor("旧奥斯特罗格湖", "crucian", []ruleBait{okBait}); got != 0.35 {
			t.Fatalf("crucian on %s = %v, want 0.35", okBait.name, got)
		}
	}
	if got := freshwaterCarpBaitFactor("旧奥斯特罗格湖", "crucian", []ruleBait{berry20}); got != 0.04 {
		t.Fatalf("crucian on 20mm berry = %v, want 0.04", got)
	}
	if got := freshwaterCarpBaitFactor("旧奥斯特罗格湖", "crucian", []ruleBait{worm20}); got != 0 {
		t.Fatalf("crucian on 20mm worm boilie = %v, want 0", got)
	}

	// 7. Tench takes <24mm sweet/berry/cheese/small worm; >=24mm rare Trophy (0.06); worm >14mm -> 0.
	for _, okBait := range []ruleBait{cream20, berry20, cheese16, worm10} {
		if got := freshwaterCarpBaitFactor("铜湖", "kw_tench", []ruleBait{okBait}); got != 1 {
			t.Fatalf("kw_tench on %s = %v, want 1", okBait.name, got)
		}
	}
	if got := freshwaterCarpBaitFactor("铜湖", "kw_tench", []ruleBait{cream25}); got != 0.06 {
		t.Fatalf("kw_tench on 25mm = %v, want 0.06", got)
	}
	if got := freshwaterCarpBaitFactor("铜湖", "tench", []ruleBait{worm20}); got != 0 {
		t.Fatalf("tench on 20mm worm boilie = %v, want 0", got)
	}

	// 8. Sturgeons & Catfish take fish/meat/worm boilies & pellets ONLY, never sweet/cream/corn.
	for _, sp := range []string{"w_catfish", "r_sturgeon", "sterlet", "beluga"} {
		if got := freshwaterCarpBaitFactor("阿赫图巴河", sp, []ruleBait{halibut18}); got != 1 {
			t.Fatalf("%s on halibut pellet = %v, want 1", sp, got)
		}
		if got := freshwaterCarpBaitFactor("阿赫图巴河", sp, []ruleBait{cream20, creamCorn}); got != 0 {
			t.Fatalf("%s on sweet cream pop-up = %v, want 0", sp, got)
		}
	}

	// 9. Carp & Barbel remain 1.0 on all flavors & sizes.
	for _, sp := range []string{"m_carp", "carp", "c_barbel"} {
		for _, b := range []ruleBait{cream25, berry20, halibut18, garlic12, worm20} {
			if got := freshwaterCarpBaitFactor("梅德韦杰湖", sp, []ruleBait{b}); got != 1 {
				t.Fatalf("%s on %s = %v, want 1", sp, b.name, got)
			}
		}
	}
}

func TestGlobalOversizedBoilieForcesTrophyForCrucianAndTench(t *testing.T) {
	s, _ := newStaticRigTestServer(t)
	setBaitRuleTunable(t, s, "grade_ratio_enabled", "0")
	setBaitRuleTunable(t, s, "fish_hunt_enabled", "1")
	ctx := t.Context()

	// Works on Copper Lake, Bear Lake, Amber Lake, Old Burg alike!
	c := fishRollContext{
		loc:   "loc18_11",
		baits: []string{"boils_sb_sc_pu20", "crn_op_ccw"},
		now:   time.Unix(worldDayEpochUnix+12*realSecPerGameHour, 0),
		cache: newFishingRollCache(),
		audit: &fishRollAudit{statLoc: "铜湖"},
	}
	for range 30 {
		w, g, _, _ := s.sampleHuntWeight(ctx, "crucian", 1, 1, 0, c, nil)
		if g < 3 || w <= 0 {
			t.Fatalf("crucian on 20mm pop-up rolled grade=%d weight=%dg, want Trophy+ (>=3)", g, w)
		}
	}
	c25 := c
	c25.baits = []string{"plt_op_ccp25"}
	for range 30 {
		w, g, _, _ := s.sampleHuntWeight(ctx, "kw_tench", 1, 1, 0, c25, nil)
		if g < 3 || w <= 0 {
			t.Fatalf("kw_tench on 25mm pellet rolled grade=%d weight=%dg, want Trophy+ (>=3)", g, w)
		}
	}
}
