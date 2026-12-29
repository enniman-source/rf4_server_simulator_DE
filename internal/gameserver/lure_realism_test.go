package gameserver

import (
	"math"
	"testing"
	"time"

	"rf4server/internal/ecology/paint"
)

func TestLureSpeciesCompatibilityNoBlanketBans(t *testing.T) {
	kuori := "廓里湖"

	// 1. Ruffe: blocked on metal spoons/spinners/cranks/jerks, allowed on micro soft wacky/jig.
	metalSpoon := ruleBait{id: "spoon_veikko_001", name: "Veikko 25g", category: catLure, lureType: 2, sizeClass: 2}
	if f := lureSpeciesCompatibilityFactor(kuori, "ruffe", metalSpoon); f != 0 {
		t.Fatalf("ruffe on metal spoon = %v, want 0", f)
	}
	microWacky := ruleBait{id: "wacky_001", name: "Nasty Worm 2.5", category: catLure, lureType: 9, sizeClass: 1}
	if f := lureSpeciesCompatibilityFactor(kuori, "ruffe", microWacky); f != 1.0 {
		t.Fatalf("ruffe on micro wacky = %v, want 1.0", f)
	}

	// 2. Pure coarse fish (dace/Hasel, roach, bleak, bream, carp) are STRICTLY 0% on spinners/spoons/lures!
	ulSpinner := ruleBait{id: "spiker2_018", name: "Spiker #2 018", category: catLure, lureType: 1, sizeClass: 1}
	for _, coarse := range []string{"dace", "c.roach", "c_bleak", "bream", "crucian", "carp", "tench"} {
		if f := lureSpeciesCompatibilityFactor("白河", coarse, ulSpinner); f != 0 {
			t.Fatalf("%s on UL spinner = %v, want 0", coarse, f)
		}
	}

	// 3. Vendace (Zwergmaräne): allowed (damped 0.45x) on UL mini-spinner/mini-spoon (sizeClass 1),
	// strongly damped on medium spoon (sizeClass 2), blocked on large/jerkbait.
	if f := lureSpeciesCompatibilityFactor(kuori, "vendace", ulSpinner); f <= 0 || f > 0.55 {
		t.Fatalf("vendace on UL spinner = %v, want damped in (0, 0.55]", f)
	}
	midSpoon := ruleBait{id: "soturi_22g_004", name: "Soturi 22g", category: catLure, lureType: 2, sizeClass: 2}
	if f := lureSpeciesCompatibilityFactor(kuori, "vendace", midSpoon); f <= 0 || f > 0.1 {
		t.Fatalf("vendace on medium spoon = %v, want small residual in (0, 0.1]", f)
	}
	jerkbait := ruleBait{id: "jerk_140f_001", name: "Fatso 140F", category: catLure, lureType: 7, sizeClass: 3}
	if f := lureSpeciesCompatibilityFactor(kuori, "vendace", jerkbait); f != 0 {
		t.Fatalf("vendace on jerkbait = %v, want 0", f)
	}
	if f := lureSpeciesCompatibilityFactor(kuori, "sig_kuor", jerkbait); f != 0 {
		t.Fatalf("sig_kuor on jerkbait = %v, want 0", f)
	}
	if f := lureSpeciesCompatibilityFactor(kuori, "n.pike", jerkbait); f != 1.0 {
		t.Fatalf("n.pike on jerkbait = %v, want 1.0", f)
	}

	// 4. Hard biological natural-bait laws: pike/zander/taimen NEVER eat worms or dough!
	worm := ruleBait{id: "worm_01", name: "蚯蚓", category: catBait, baitType: 6}
	dough := ruleBait{id: "dough_garlic", name: "大蒜面团", category: catBait, baitType: 13}
	livebait := ruleBait{id: "c_roach_lf", name: "拟鲤", category: catBait, baitType: 4}
	for _, pred := range []string{"n.pike", "e.pikeperch", "taimen", "a_salmon"} {
		if f := freshwaterBiologicalNaturalBaitFactor("白河", pred, worm); f != 0 {
			t.Fatalf("%s on worm = %v, want 0", pred, f)
		}
		if f := freshwaterBiologicalNaturalBaitFactor("白河", pred, dough); f != 0 {
			t.Fatalf("%s on dough = %v, want 0", pred, f)
		}
		if f := freshwaterBiologicalNaturalBaitFactor("白河", pred, livebait); f != 1.0 {
			t.Fatalf("%s on livebait = %v, want 1.0", pred, f)
		}
	}

	// 5. Realistic lure depth curve: grayling strikes shallow spinner in 1.9m river; zander stays bottom-bound.
	if f := freshwaterLureLayerFactor("白河", "a_grayling", 0.014, 0.22, 0.62, 1.94, 0.01); f < 0.75 {
		t.Fatalf("a_grayling shallow river spinner layer factor = %v, want >= 0.75", f)
	}
	if f := freshwaterLureLayerFactor("白河", "e.pikeperch", 0.014, 0.50, 1.00, 1.94, 0.01); f > 0.10 {
		t.Fatalf("e.pikeperch surface spinner layer factor = %v, want <= 0.10", f)
	}
}

func TestLureColorAndRetrieveWeatherDependency(t *testing.T) {
	kuori := "廓里湖"
	silverSpoon := ruleBait{id: "spoon_silver_01", name: "Silver Spoon", category: catLure, lureType: 2, sizeClass: 2}
	firetigerSpoon := ruleBait{id: "spoon_firetiger_01", name: "Firetiger Gold", category: catLure, lureType: 2, sizeClass: 2}

	// Sunny game midday (13:00 in-game): natural/silver beats firetiger/bright.
	sunnyNoon := fishRollContext{
		now: time.Unix(worldDayEpochUnix+13*realSecPerGameHour, 0),
		weather: fishingWeather{
			known:   true,
			kind:    fishingWeatherClear,
			airTemp: 22.0,
		},
		lureSpeed: 24,
	}
	silSun := lureColorAndRetrieveFactor(kuori, "riv_brown_trout", silverSpoon, sunnyNoon)
	ftSun := lureColorAndRetrieveFactor(kuori, "riv_brown_trout", firetigerSpoon, sunnyNoon)
	if silSun <= ftSun {
		t.Fatalf("sunny midday: silver (%v) should outperform firetiger (%v)", silSun, ftSun)
	}

	// Rainy cold game evening (20:00 in-game): bright/firetiger beats silver, and slow retrieve beats burning fast.
	rainyDuskSlow := fishRollContext{
		now: time.Unix(worldDayEpochUnix+20*realSecPerGameHour, 0),
		weather: fishingWeather{
			known:   true,
			kind:    fishingWeatherRain,
			airTemp: 7.0,
		},
		lureSpeed: 16,
	}
	rainyDuskFast := rainyDuskSlow
	rainyDuskFast.lureSpeed = 45

	silRain := lureColorAndRetrieveFactor(kuori, "chartus_kuoriius", silverSpoon, rainyDuskSlow)
	ftRainSlow := lureColorAndRetrieveFactor(kuori, "chartus_kuoriius", firetigerSpoon, rainyDuskSlow)
	ftRainFast := lureColorAndRetrieveFactor(kuori, "chartus_kuoriius", firetigerSpoon, rainyDuskFast)
	if ftRainSlow <= silRain {
		t.Fatalf("rainy dusk: firetiger (%v) should outperform silver (%v)", ftRainSlow, silRain)
	}
	if ftRainSlow <= ftRainFast {
		t.Fatalf("cold dusk: slow retrieve (%v) should outperform fast retrieve (%v)", ftRainSlow, ftRainFast)
	}
}

func TestLureTypeHuntSelectivityHierarchy(t *testing.T) {
	evalTrophy := func(b ruleBait) float64 {
		w1, w2, w3, w4 := 10.0, 50.0, 3.0, 0.3
		applyLureTypeHuntSelectivity("n.pike", b, &w1, &w2, &w3, &w4)
		return w3 / (w1 + w2 + w3 + w4)
	}
	jerk := ruleBait{id: "j1", category: catLure, lureType: 7, sizeClass: 3}
	topwater := ruleBait{id: "p1", category: catLure, lureType: 5, sizeClass: 2}
	spoon := ruleBait{id: "s1", category: catLure, lureType: 2, sizeClass: 2}
	ulSpin := ruleBait{id: "u1", category: catLure, lureType: 1, sizeClass: 1}

	rJerk := evalTrophy(jerk)
	rTop := evalTrophy(topwater)
	rSpoon := evalTrophy(spoon)
	rUL := evalTrophy(ulSpin)
	if !(rJerk > rTop && rTop > rSpoon && rSpoon > rUL) {
		t.Fatalf("expected Trophy share Jerk(%v) > Topwater(%v) > Spoon(%v) > UL(%v)", rJerk, rTop, rSpoon, rUL)
	}
}

func TestFreshwaterShallowDepthGuardAndPikeSpots(t *testing.T) {
	kuori := "廓里湖"
	// Shallow 1.4m reed bay blocks vendace/char/whitefish and boosts reed pike.
	if f := freshwaterShallowDepthFactor(kuori, "vendace", 1.4); f > 0.05 {
		t.Fatalf("vendace at 1.4m water = %v, want <= 0.05", f)
	}
	if f := freshwaterShallowDepthFactor(kuori, "sig_kuor", 1.4); f > 0.05 {
		t.Fatalf("sig_kuor at 1.4m water = %v, want <= 0.05", f)
	}
	if f := freshwaterShallowDepthFactor(kuori, "n.pike", 1.8); f <= 1.0 {
		t.Fatalf("n.pike at 1.8m reeds = %v, want > 1.0", f)
	}
	if f := freshwaterShallowDepthFactor(kuori, "vendace", 6.5); f != 1.0 {
		t.Fatalf("vendace at 6.5m open basin = %v, want 1.0", f)
	}

	// Pike should have 4-5 active spots rather than being capped at 2-3.
	pool := make([]paint.FixedPoint, 8)
	for i := range pool {
		pool[i] = paint.FixedPoint{X: float64(i * 40), Z: float64(i * 30), Radius: 12}
	}
	active, _ := partitionActiveSpots(kuori, "n.pike", pool, time.Unix(1700000000, 0))
	if len(active) < 4 || len(active) > 5 {
		t.Fatalf("n.pike active spots = %d, want 4..5", len(active))
	}
}

func TestBoatTrollingSpotEnvelopeAndWildGrassBoilies(t *testing.T) {
	now := time.Unix(1700000000, 0)
	fp := paint.FishPaint{
		ZoneEnabled: true,
		FixedPoints: []paint.FixedPoint{
			{X: 100, Z: 100, Radius: 12},
		},
	}
	// At 16m from spot: shore cast is Edge, boat trolling is still Core (12m + 6m = 18m).
	shoreEval := evaluateSpotZoneForCast("廓里湖", "chartus_kuoriius", fp, 116, 100, now, nil, false)
	trollEval := evaluateSpotZoneForCast("廓里湖", "chartus_kuoriius", fp, 116, 100, now, nil, true)
	if shoreEval.zone != spotZoneEdge {
		t.Fatalf("shore 16m zone = %v, want edge", shoreEval.zone)
	}
	if trollEval.zone != spotZoneCore {
		t.Fatalf("boat trolling 16m zone = %v, want core", trollEval.zone)
	}

	// Far open water (100m): boat trolling keeps small cruising Trophy chance (25%) vs shore (0%).
	farShore := evaluateSpotZoneForCast("廓里湖", "chartus_kuoriius", fp, 200, 100, now, nil, false)
	farTroll := evaluateSpotZoneForCast("廓里湖", "chartus_kuoriius", fp, 200, 100, now, nil, true)
	w1s, w2s, w3s, w4s := 10.0, 50.0, 4.0, 0.4
	forceS := false
	applySpotZoneToHuntWeights(farShore, &w1s, &w2s, &w3s, &w4s, &forceS)
	if w3s != 0 || w4s != 0 {
		t.Fatalf("far shore cold trophy/super = (%v, %v), want (0, 0)", w3s, w4s)
	}
	w1t, w2t, w3t, w4t := 10.0, 50.0, 4.0, 0.4
	forceT := false
	applySpotZoneToHuntWeights(farTroll, &w1t, &w2t, &w3t, &w4t, &forceT)
	if math.Abs(w3t-1.0) > 1e-6 || w4t != 0 {
		t.Fatalf("far boat trolling cold trophy/super = (%v, %v), want (1.0, 0)", w3t, w4t)
	}

	// Wild grass / Frühlingskräuter (春草) boilies recognized cleanly.
	if !isWildGrassBoilie(ruleBait{id: "boils_mm_sh20", name: "春草 20", category: 27, baitType: 8, sizeMM: 20}) {
		t.Fatal("boils_mm_sh20 (春草) should be recognized as wild grass boilie")
	}
}

func TestFreshwaterInsectBiologicalSelectivity(t *testing.T) {
	loc := "克马羚诺也湖"
	insects := []ruleBait{
		{id: "cricket", category: catBait, baitType: 7},
		{id: "grasshopper", category: catBait, baitType: 7},
		{id: "maybug", category: catBait, baitType: 7},
		{id: "dorbeetle", category: catBait, baitType: 7},
		{id: "waterbug", category: catBait, baitType: 7},
		{id: "fly", category: catBait, baitType: 7},
		{id: "mayfly", category: catBait, baitType: 7},
		{id: "gadfly", category: catBait, baitType: 7},
		{id: "gadfly_little", category: catBait, baitType: 7},
		{id: "gryllotalpa", category: catBait, baitType: 7},
	}
	blocked := []string{
		"a.sleeper", "c.roach", "crucian", "c.carp", "tench", "g_tench",
		"bream", "s.bream", "ruffe", "ruffe_n", "gudgeon", "eel", "n.pike", "e.pikeperch",
	}
	for _, fk := range blocked {
		for _, b := range insects {
			if got := freshwaterBiologicalNaturalBaitFactor(loc, fk, b); got != 0 {
				t.Errorf("%s must NOT bite insect %s at Mosquito Lake, got factor=%v", fk, b.id, got)
			}
		}
	}

	// True insect eaters must remain allowed.
	for _, tc := range []struct {
		fish string
		bait ruleBait
	}{
		{"e.chub", ruleBait{id: "cricket", category: catBait, baitType: 7}},
		{"s.orfe", ruleBait{id: "grasshopper", category: catBait, baitType: 7}},
		{"riv_brown_trout", ruleBait{id: "maybug", category: catBait, baitType: 7}},
		{"a_grayling", ruleBait{id: "grasshopper", category: catBait, baitType: 7}},
		{"c_bleak", ruleBait{id: "fly", category: catBait, baitType: 7}},
		{"rudd", ruleBait{id: "mayfly", category: catBait, baitType: 7}},
		{"sterlet", ruleBait{id: "gryllotalpa", category: catBait, baitType: 7}},
		{"w_catfish", ruleBait{id: "gryllotalpa", category: catBait, baitType: 7}},
	} {
		if got := freshwaterBiologicalNaturalBaitFactor("白河", tc.fish, tc.bait); got <= 0 {
			t.Errorf("%s should still accept %s, got factor=%v", tc.fish, tc.bait.id, got)
		}
	}

	// Earthworm rule (蚯蚓) must NOT match insect baitType=7 in legalAlternative.
	sleeperRule := fishBaitRule{allow: []string{"蚯蚓", "红蚯蚓", "毛翅目幼虫", "鱼肉"}}
	if (ruleBait{id: "cricket", category: catBait, baitType: 7}).legalAlternative(sleeperRule) {
		t.Fatal("earthworm-only rule must not match cricket (baitType=7)")
	}
	if !(ruleBait{id: "worm_01", category: catBait, baitType: 6}).legalAlternative(sleeperRule) {
		t.Fatal("earthworm rule must still match worm_01 (baitType=6)")
	}

	// Northern Pike never bites dead fish_pieces / fish_flesh, but still takes livebait.
	if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "n.pike", ruleBait{id: "fish_pieces", category: catBait, baitType: 14}); got != 0 {
		t.Fatalf("n.pike must NOT bite fish_pieces, got %v", got)
	}
	if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "n.pike", ruleBait{id: "fish_flesh", category: catBait, baitType: 14}); got != 0 {
		t.Fatalf("n.pike must NOT bite fish_flesh, got %v", got)
	}
	if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "n.pike", ruleBait{id: "c_bleak_lf", category: catBait, baitType: 4}); got <= 0 {
		t.Fatalf("n.pike must still accept livebait c_bleak_lf, got %v", got)
	}

	// Hook size selectivity: #2/0 (size=21) blocks 33g Amur Sleeper, #1/0 (size=20) strongly dampens,
	// #8 (size=14) stays 1.0, and large targets (eel, burbot, carp) stay 1.0 on #2/0.
	if got := freshwaterHookSizeFactor("旧奥斯特罗格湖", "a.sleeper", gearPhysicsSpec{HookPresent: true, HookSize: 21}); got != 0 {
		t.Fatalf("a.sleeper on #2/0 hook (size=21) = %v, want 0", got)
	}
	if got := freshwaterHookSizeFactor("旧奥斯特罗格湖", "a.sleeper", gearPhysicsSpec{HookPresent: true, HookSize: 20}); got > 0.05 {
		t.Fatalf("a.sleeper on #1/0 hook (size=20) = %v, want <= 0.05", got)
	}
	if got := freshwaterHookSizeFactor("旧奥斯特罗格湖", "a.sleeper", gearPhysicsSpec{HookPresent: true, HookSize: 14}); got != 1.0 {
		t.Fatalf("a.sleeper on #8 hook (size=14) = %v, want 1.0", got)
	}
	for _, big := range []string{"eel", "burbot", "w_catfish", "carp", "n.pike"} {
		if got := freshwaterHookSizeFactor("旧奥斯特罗格湖", big, gearPhysicsSpec{HookPresent: true, HookSize: 21}); got != 1.0 {
			t.Fatalf("%s on #2/0 hook (size=21) = %v, want 1.0", big, got)
		}
	}
}

func TestEelCooldownBurbotCatfishBycatchAndDaytimeSleeper(t *testing.T) {
	// 1. Amur Sleeper MUST still bite fish_pieces freely during the day with normal hooks (#6..#1).
	if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "a.sleeper", ruleBait{id: "fish_pieces", category: catBait, baitType: 14}); got != 1.0 {
		t.Fatalf("a.sleeper on fish_pieces biological factor = %v, want 1.0", got)
	}
	for _, sz := range []int64{12, 14, 16, 17} {
		if got := freshwaterHookSizeFactor("旧奥斯特罗格湖", "a.sleeper", gearPhysicsSpec{HookPresent: true, HookSize: sz}); got != 1.0 {
			t.Fatalf("a.sleeper on normal hook size=%d got %v, want 1.0", sz, got)
		}
	}

	// 2. Per-session nocturnal eel cooldown: 7 min dry, 5 min rainy.
	sess := &Session{}
	t0 := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	dry := fishingWeather{known: true, kind: fishingWeatherClear}
	rainy := fishingWeather{known: true, kind: fishingWeatherRain}
	if sess.eelCooldownActive(t0, dry) {
		t.Fatal("fresh session must not start in eel cooldown")
	}
	sess.markEelBite(t0)
	if !sess.eelCooldownActive(t0.Add(6*time.Minute), dry) {
		t.Fatal("dry weather eel cooldown should still be active at +6 min")
	}
	if sess.eelCooldownActive(t0.Add(7*time.Minute+time.Second), dry) {
		t.Fatal("dry weather eel cooldown should expire after 7 min")
	}
	if !sess.eelCooldownActive(t0.Add(4*time.Minute), rainy) {
		t.Fatal("rainy weather eel cooldown should be active at +4 min")
	}
	if sess.eelCooldownActive(t0.Add(5*time.Minute+time.Second), rainy) {
		t.Fatal("rainy weather eel cooldown should expire after 5 min")
	}

	// 3. Burbot (0.35 in 2m shallows) and catfish stay available as off-spot fish-piece bycatch.
	if got := freshwaterShallowDepthFactor("旧奥斯特罗格湖", "burbot", 2.0); got < 0.30 {
		t.Fatalf("burbot shallow 2m factor = %v, want >= 0.30 for night shore bycatch", got)
	}

	// 4. Grass Frog (frog) strictly takes fly & mayfly only (no maggot, bloodworm, or earthworm).
	for _, okBait := range []ruleBait{
		{id: "fly", category: catBait, baitType: 7},
		{id: "mayfly", category: catBait, baitType: 7},
	} {
		if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "frog", okBait); got != 1.0 {
			t.Fatalf("frog on %s got %v, want 1.0", okBait.id, got)
		}
	}
	for _, badBait := range []ruleBait{
		{id: "maggot", category: catBait, baitType: 6},
		{id: "bloodworm", category: catBait, baitType: 6},
		{id: "worm_01", category: catBait, baitType: 6},
	} {
		if got := freshwaterBiologicalNaturalBaitFactor("旧奥斯特罗格湖", "frog", badBait); got != 0.0 {
			t.Fatalf("frog on %s got %v, want 0.0", badBait.id, got)
		}
	}
}

func TestRareSpeciesCooldownAndGentlerCoreBoost(t *testing.T) {
	if spotRareCoreMaxBoost >= spotCoreMaxBoost || spotRareCoreMaxBoost < 1.2 || spotRareCoreMaxBoost > 1.8 {
		t.Fatalf("spotRareCoreMaxBoost=%v should stay gently below spotCoreMaxBoost=%v", spotRareCoreMaxBoost, spotCoreMaxBoost)
	}
	sess := &Session{}
	t0 := time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC)
	dry := fishingWeather{known: true, kind: fishingWeatherClear}
	rainy := fishingWeather{known: true, kind: fishingWeatherRain}

	// Normal fish must never trigger rare cooldown.
	sess.markRareFishBite("c.roach", t0)
	if m := sess.activeRareCooldowns(t0.Add(time.Minute), dry); len(m) != 0 {
		t.Fatalf("staple species c.roach must not trigger rare cooldown, got %v", m)
	}

	// Golden Tench (g_tench): 11 min dry, 9 min rainy -> ~3-5 catches/hour on a hot spot.
	sess.markRareFishBite("g_tench", t0)
	if m := sess.activeRareCooldowns(t0.Add(10*time.Minute), dry); !m["g_tench"] {
		t.Fatal("g_tench dry cooldown should still be active at +10 min")
	}
	if m := sess.activeRareCooldowns(t0.Add(11*time.Minute+time.Second), dry); m["g_tench"] {
		t.Fatal("g_tench dry cooldown should expire after 11 min")
	}
	if m := sess.activeRareCooldowns(t0.Add(8*time.Minute), rainy); !m["g_tench"] {
		t.Fatal("g_tench rainy cooldown should still be active at +8 min")
	}
	if m := sess.activeRareCooldowns(t0.Add(9*time.Minute+time.Second), rainy); m["g_tench"] {
		t.Fatal("g_tench rainy cooldown should expire after 9 min")
	}

	// Copper Lake Koi (kohaku): shorter 4 min dry / 3 min rainy per species so Copper Lake stays lively.
	sess.markRareFishBite("kohaku", t0)
	if m := sess.activeRareCooldowns(t0.Add(3*time.Minute+30*time.Second), dry); !m["kohaku"] {
		t.Fatal("kohaku dry cooldown should be active at +3m30s")
	}
	if m := sess.activeRareCooldowns(t0.Add(4*time.Minute+time.Second), dry); m["kohaku"] {
		t.Fatal("kohaku dry cooldown should expire after 4 min")
	}
}
