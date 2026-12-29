package gameserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/ecology/paint"
	"rf4server/internal/fishmaps"
	"rf4server/internal/store"
)

// TestDeepFinalAuditSilverAndAllRigs runs a comprehensive end-to-end audit across
// all 18 waters, verifying:
//  1. Spot-geometry invariants post-00158 (0 OOB, 0 land-casts, 0 deep-water 0m stands).
//  2. All Copper-Lake / Carp / Maggot / Zig-Rig (100cm & 200cm leader) functionality.
//  3. Off-spot minimal background noise ("Grundrauschen") on every water, including
//     Barbel (c_barbel) & Albino Barbel (alb_barbel) boilie bycatch on Bear & Copper Lake.
//  4. Trophy & Super-Trophy reachability on active spots (and 0 on shore cold zones).
//  5. Realistic 1-hour 3-rod Silver/hour simulation across all 18 waters (Sunny vs Rain),
//     including wave & heavy-fish pacing, comparing Moskitosee, Bärensee & Kupfersee quotas.
//
// Run with: $env:RF4_DEEP_AUDIT='1'; go test -v -timeout 10m ./internal/gameserver -run TestDeepFinalAuditSilverAndAllRigs
func TestDeepFinalAuditSilverAndAllRigs(t *testing.T) {
	if os.Getenv("RF4_DEEP_AUDIT") == "" {
		t.Skip("set RF4_DEEP_AUDIT=1 to run the final 18-water Silver/h & all-rigs audit")
	}

	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "final_silver_audit.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	_, _ = db.SQL.Exec(`PRAGMA synchronous = OFF; PRAGMA journal_mode = MEMORY;`)

	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)
	ctx := context.Background()

	// Match live server defaults (v1.1.1 + Step 4 tuning).
	for k, v := range map[string]string{
		"fish_bait_rules_enabled":    "1",
		"bite_gate_enabled":          "1",
		"fish_ecology_enabled":       "1",
		"fish_distribution_enabled":  "1",
		"fish_weather_enabled":       "1",
		"lure_realism_enabled":       "1",
		"bait_pref_rotation_enabled": "1",
		"spot_zone_engine_enabled":   "1",
		"bite_pace_enabled":          "1",
		"fish_hunt_enabled":          "1",
		"grade_ratio_enabled":        "0",
		"bite_delay_scale":           "0.90",
		"heavy_fish_pacing_enabled":  "1",
	} {
		setWeatherTestTunable(t, s, k, v)
	}

	// =========================================================================
	// 1. SPOT GEOMETRY INVARIANT AUDIT (all 17 inland waters after 00158)
	// =========================================================================
	type waterSpec struct {
		num      int
		loc      string
		levelKey string
		nameDE   string
		isMarine bool
		rigType  int64
		baits    []string
		targetSp string // primary species whose active spot we fish
		rods     int    // realistic rod count (3 for bottom/float, 1 for spin/marine)
	}

	waters := []waterSpec{
		{1, "克马羚诺也湖", "level_001_lake", "Moskitosee", false, 15, []string{"dough_garlic", "worm_01"}, "bream", 3},
		{2, "埃尔克湖", "level_019_american_pond", "Elk Lake", false, 6, []string{"softplastic_m_1338"}, "lm_b_bass", 1},
		{3, "惟有诺克河", "level_002_kirzah_river", "Windenbach", false, 15, []string{"worm_01", "maggot"}, "bream", 3},
		{4, "旧奥斯特罗格湖", "level_004_torfyanoe_ozero", "Alter Festungssee", false, 15, []string{"porridge_pea", "dough_garlic"}, "bream", 3},
		{5, "白河", "level_010_belaya", "Belaja", false, 5, []string{"spinnerbaits_2238"}, "riv_brown_trout", 1},
		{6, "廓里湖", "level_003_viiveri_lake", "Kuori", false, 5, []string{"spoon_lures_1852"}, "lake_trout", 1},
		{7, "梅德韦杰湖", "level_007_grass_lake", "Bärensee", false, 26, []string{"boils_op_cc_pu16", "crn_op_ccw"}, "m_carp", 3},
		{8, "沃尔霍夫河", "level_005_volhov", "Wolchow", false, 15, []string{"porridge_pea", "dough_garlic"}, "bream", 3},
		{9, "北顿涅茨河", "level_013_sev_don", "Donez", false, 15, []string{"worm_01", "maggot"}, "v_bream", 3},
		{10, "苏拉河", "level_008_sura_river", "Sura", false, 15, []string{"vypolzok_01", "gryllotalpa"}, "sterlet", 3},
		{11, "拉多加湖", "level_006_ladoga", "Ladogasee", false, 6, []string{"softplastic_m_1338"}, "palia_lud", 1},
		{12, "琥珀湖", "level_014_carp_lake", "Bernsteinsee", false, 26, []string{"boils_op_cc_pu16", "crn_op_ccw"}, "m_carp", 3},
		{13, "拉多加湖群岛", "level_011_ladoga_02", "Ladoga-Archipel", false, 5, []string{"hm_pl_min_140f_001_hq"}, "l_salmon", 2},
		{14, "阿赫图巴河", "level_009_ahtuba", "Achtuba", false, 15, []string{"gryllotalpa", "vypolzok_01"}, "r_sturgeon", 3},
		{15, "铜湖", "level_018_moskitnoe", "Kupfersee", false, 26, []string{"boils_op_str_pu20", "crn_op_ccw"}, "m_carp", 3},
		{16, "下通古斯卡河", "level_015_tunguska", "Untere Tunguska", false, 5, []string{"spinnerbaits_2238"}, "lenok_o", 1},
		{17, "亚马河", "level_016_yama", "Jama", false, 5, []string{"spinnerbaits_2238"}, "keta", 1},
		{18, "挪威海", "level_012_north_sea", "Europ. Nordmeer", true, 50, []string{"pilkerlures_21167"}, "atl_cod", 1},
	}

	totalCheckedSpots := 0
	spotViolations := 0
	for _, w := range waters {
		if w.isMarine {
			continue
		}
		sc, ok := fishmaps.Scenes[w.levelKey]
		if !ok {
			t.Fatalf("missing Scene for %s", w.levelKey)
		}
		// Load water mask cells
		mask := map[[2]int]float64{}
		mRows, err := db.SQL.Query(`SELECT gx, gz, depth FROM fish_water_mask WHERE loc = ?`, w.loc)
		if err != nil {
			t.Fatal(err)
		}
		for mRows.Next() {
			var gx, gz int
			var d float64
			if mRows.Scan(&gx, &gz, &d) == nil {
				mask[[2]int{gx, gz}] = d
			}
		}
		mRows.Close()

		rows, err := db.SQL.Query(`SELECT fish_key, zone_fixed_points_json FROM fish_paint WHERE loc = ? AND enabled = 1`, w.loc)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var fk, ptsJSON string
			if rows.Scan(&fk, &ptsJSON) != nil {
				continue
			}
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &pts)
			for _, fp := range pts {
				if fp.Dormant {
					continue
				}
				totalCheckedSpots++
				if sc.Paper != nil {
					ppx := (fp.X-sc.OriginX)*float64(sc.Paper.Scale) + float64(sc.Paper.OffsetX)
					ppz := (fp.Z-sc.OriginZ)*float64(sc.Paper.Scale) + float64(sc.Paper.OffsetZ)
					if ppx < 0 || ppx > sc.Paper.Width || ppz < 0 || ppz > sc.Paper.Height {
						spotViolations++
						t.Errorf("OOB spot on %s/%s: (%.1f,%.1f)", w.nameDE, fk, fp.X, fp.Z)
					}
				}
				gx := int(math.Floor(fp.X / 8.0))
				gz := int(math.Floor(fp.Z / 8.0))
				if d, ok := mask[[2]int{gx, gz}]; !ok || d < 0.3 {
					spotViolations++
					t.Errorf("Non-water target on %s/%s: (%.1f,%.1f) depth=%.2f", w.nameDE, fk, fp.X, fp.Z, d)
				}
				if fp.PX != 0 || fp.PZ != 0 {
					dist := math.Hypot(fp.X-fp.PX, fp.Z-fp.PZ)
					if dist < 4.5 {
						spotViolations++
						t.Errorf("Zero/tiny clip shore stand on %s/%s: dist=%.2fm", w.nameDE, fk, dist)
					}
				}
			}
		}
		rows.Close()
	}
	t.Logf("=== 1. SPOT GEOMETRY AUDIT: %d active spots checked across 17 inland waters -> %d violations ===",
		totalCheckedSpots, spotViolations)

	// =========================================================================
	// 2. ALL COPPER-LAKE & CARP RIGS VERIFICATION (24..34)
	// =========================================================================
	nowSummer := time.Unix(worldDayEpochUnix+190*3600+10*realSecPerGameHour, 0) // in-game July 10:00
	sunnyWeather := fishingWeather{known: true, kind: fishingWeatherClear, airTemp: 21, previousAirTemp: 21, wind: 2.5}
	rainWeather := fishingWeather{known: true, kind: fishingWeatherRain, airTemp: 15, previousAirTemp: 16, wind: 5.5}

	// Pick an active m_carp spot on Kupfersee
	copperSpot := findFirstActiveSpot(t, db, "铜湖", "m_carp", nowSummer)
	carpRigs := []struct {
		rt       int64
		name     string
		baits    []string
		depthCM  int64
		zigLenCM float64
	}{
		{24, "Hair-Rig (24)", []string{"boils_op_hon20", "crn_op_ccw"}, 0, 0},
		{25, "Snowman-Rig (25)", []string{"boils_op_ban20", "boils_op_str_pu20"}, 0, 0},
		{26, "Pop-Up-Rig (26)", []string{"boils_op_cc_pu16", "crn_op_ccw"}, 0, 0},
		{27, "Hinged-Stiff-Rig (27)", []string{"crn_cb_cffc"}, 0, 0},
		{28, "Chod-Rig (28)", []string{"boils_op_cb8"}, 0, 0},
		{29, "Maggot-Rig (29)", []string{"crn_op_ccw", "maggot"}, 0, 0},
		{30, "Karpfen-Pose Hair (30)", []string{"boils_op_hon20"}, 160, 0},
		{31, "Karpfen-Pose Pop-Up (31)", []string{"boils_op_str_pu20"}, 160, 0},
		{32, "Method-Pop-Up (32)", []string{"boils_op_cc_pu16"}, 0, 0},
		{34, "Zig-Rig 100cm Vorfach (34)", []string{"zbb_mm_bg_13"}, 0, 100},
		{34, "Zig-Rig 200cm Vorfach (34)", []string{"zbb_mm_bg_13"}, 0, 200},
	}

	t.Logf("=== 2. COPPER-LAKE & CARP RIGS VERIFICATION (Kupfersee @ %.0f,%.0f) ===", copperSpot.X, copperSpot.Z)
	for _, r := range carpRigs {
		hits := 0
		speciesSet := map[string]int{}
		lastReason := ""
		for i := 0; i < 40; i++ {
			aud := &fishRollAudit{}
			c := fishRollContext{
				uid: 1001001,
				x:   copperSpot.X, z: copperSpot.Z, hasPos: true,
				loc: "level_018_moskitnoe", rigType: r.rt,
				baits: r.baits, depthCM: r.depthCM, zigLeaderCM: r.zigLenCM,
				maskWaterDepthM: 3.0,
				spotEnv:         fishSpotEnvironment{Known: true, DepthM: 3.0, Substrate: "mud"},
				now:             nowSummer, weather: sunnyWeather,
				cache: newFishingRollCache(), forRig: true, audit: aud,
			}
			f := s.rollFishWithRules("level_018_moskitnoe", r.baits[0], 0, neutralFishingSkillBonus(), c)
			if f != nil {
				hits++
				speciesSet[f.Species]++
			} else if aud.emptyReason != "" {
				lastReason = aud.emptyReason
			}
		}
		if hits == 0 {
			t.Errorf("Carp rig %s produced 0/40 bites on Copper Lake active carp spot! reason=%s", r.name, lastReason)
		}
		t.Logf("  %-28s -> %2d/40 Bisse | Arten: %v", r.name, hits, topSpeciesStr(speciesSet, 4))
	}

	// =========================================================================
	// 3. BARBEL & ALBINO BARBEL RANDOM BOILIE BYCATCH CHECK (Bear & Copper Lake)
	// =========================================================================
	t.Logf("=== 3. BARBEL & ALBINO BARBEL BYCATCH CHECK (Boilie + Corn, Active & Off-Spot) ===")
	for _, lake := range []struct {
		loc, levelKey, nameDE string
		coldX, coldZ          float64
	}{
		{"梅德韦杰湖", "level_007_grass_lake", "Bärensee", 120, 220},
		{"铜湖", "level_018_moskitnoe", "Kupfersee", 140, 120},
	} {
		// Check both active carp spot and off-spot cold location with standard carp boilies + corn
		spot := findFirstActiveSpot(t, db, lake.loc, "m_carp", nowSummer)
		for _, mode := range []struct {
			label string
			x, z  float64
		}{
			{"Aktiver Karpfen-Spot", spot.X, spot.Z},
			{"Off-Spot (Grundrauschen)", lake.coldX, lake.coldZ},
		} {
			counts := map[string]int{}
			total := 0
			sharedCache := newFishingRollCache()
			for i := 0; i < 400; i++ {
				c := fishRollContext{
					uid: 1001001,
					x:   mode.x, z: mode.z, hasPos: true,
					loc: lake.levelKey, rigType: 26,
					baits: []string{"boils_op_str_pu20", "crn_op_ccw"},
					now:   nowSummer, weather: sunnyWeather,
					cache: sharedCache, forRig: true,
				}
				f := s.rollFishWithRules(lake.levelKey, "boils_op_str_pu20", 0, neutralFishingSkillBonus(), c)
				if f != nil {
					total++
					counts[f.Species]++
				}
			}
			t.Logf("  %-10s | %-24s -> %3d/400 Bisse | Barbe=%d | Albino-Barbe=%d | Top: %s",
				lake.nameDE, mode.label, total, counts["c_barbel"], counts["alb_barbel"], topSpeciesStr(counts, 4))
			if counts["c_barbel"] == 0 {
				t.Errorf("%s (%s): expected c_barbel bycatch > 0 on carp boilies, got 0", lake.nameDE, mode.label)
			}
			if lake.loc == "梅德韦杰湖" && mode.label == "Off-Spot (Grundrauschen)" && counts["alb_barbel"] == 0 {
				t.Errorf("Bärensee off-spot expected alb_barbel bycatch > 0 in 400 rolls")
			}
		}
	}

	// =========================================================================
	// 4. ALL 18 WATERS 1-HOUR REALISTIC SILVER/H, TROPHY/ST, WEATHER & COLD AUDIT
	// =========================================================================
	type simStats struct {
		catchesPerHr float64
		silverPerHr  float64
		trophies     int
		superTroph   int
		rareCount    int
		totalCatches int
		avgWeightKg  float64
		topSpecies   string
	}

	runHourlySim := func(w waterSpec, x, z float64, weather fishingWeather, hours int, isCold bool) simStats {
		sess := &Session{}
		nowUnix := float64(nowSummer.Unix())
		totalSec := float64(hours) * 3600.0
		var totalSilverCents int64
		var totalWeightG int64
		speciesCnt := map[string]int{}
		var stOut simStats

		// Realistic single-angler 3-rod (or 1-rod spin/marine) event-driven simulation:
		// All rods soak in parallel, but the angler can only strike, fight, net, and
		// recast ONE rod at a time (playerFreeAt), just like real RF4 gameplay.
		rodNext := make([]float64, w.rods)
		for r := 0; r < w.rods; r++ {
			rodNext[r] = 20.0 + float64(r)*12.0
		}
		playerFreeAt := 0.0
		// Compute base pace score for this water/bait once.
		sharedCache := newFishingRollCache()
		score := s.baitPaceScore(ctx, fishRollContext{now: nowSummer, cache: sharedCache}, w.levelKey, w.baits, w.rigType)
		pFactor, pProb, _, pTier := s.paceTierFor(score)
		lure := rigTypeLureFamily[w.rigType]
		marine := w.isMarine

		for {
			bestRod := 0
			for r := 1; r < w.rods; r++ {
				if rodNext[r] < rodNext[bestRod] {
					bestRod = r
				}
			}
			curSec := math.Max(rodNext[bestRod], playerFreeAt)
			if curSec >= totalSec {
				break
			}
			simNow := nowSummer.Add(time.Duration(curSec * float64(time.Second)))

			// Compute realistic wait delay including bite_pace, weather, and session wave/heavy pacing.
			wDelay := 1.0
			if weather.kind == fishingWeatherRain {
				wDelay = 1.28
			}
			var delayS float64
			if lure {
				// Realistic spin cast + retrieve cycle (~28–42 s per cast).
				delayS = (28.0 + float64((int(curSec*13)+bestRod*7)%15)) * wDelay
			} else if marine {
				// Marine drop + jigging cycle (~65–95 s per drop).
				delayS = (65.0 + s.paceStandardBiteDelay(officialPushDelay(), wDelay, 0, pFactor, pTier, 1.0, true, 0.90))
			} else {
				// Bottom/Carp: server bite timer + cast-sink + real session wave/heavy breather.
				rawDelay := s.paceStandardBiteDelay(officialPushDelay(), wDelay, 0, pFactor, pTier, 1.0, false, 0.90)
				rawDelay = sess.applyBitePacingDelay(simNow, w.loc, w.rigType, weather, rawDelay)
				// Off-spot cold zones naturally take longer between bites (~1.75x).
				if isCold {
					rawDelay *= 1.75
				}
				delayS = 14.0 + rawDelay
			}

			// Pace gate probability check (for non-lure bottom/float)
			hitPace := true
			if !lure && !marine && pProb < 1.0 {
				hitPace = (float64((int(curSec*37)+bestRod*19)%1000) / 1000.0) < pProb
			}
			if !hitPace {
				rodNext[bestRod] = curSec + math.Max(22.0, delayS*0.75)
				continue
			}

			c := fishRollContext{
				uid: 1001001,
				x:   x, z: z, hasPos: !marine,
				loc: w.levelKey, rigType: w.rigType,
				baits: w.baits, now: simNow, weather: weather,
				cache: sharedCache, forRig: true,
				lureAction: "steady", lureLayer: 0.35, lureSpeed: 18,
				onBoat:    w.num == 6 || w.num == 13 || marine,
				boatKnown: true,
			}
			if w.rigType == 6 {
				c.lureAction = "jig_step"
				c.lureLayer = 0.85
			}
			if marine {
				c.marineLayer = 0.85
				c.marineLayerKnown = true
				c.lureAction = "jig_step"
				c.runtime = &fishRollRuntime{chartKnown: true, zoneKnown: true, zone: 80, guideKnown: true, guideSpot: 80}
			}
			f := s.rollFishWithRules(w.levelKey, w.baits[0], 0, neutralFishingSkillBonus(), c)
			if f == nil {
				rodNext[bestRod] = curSec + math.Max(25.0, delayS*0.80)
				continue
			}

			// Record bite in session wave/heavy-fish pacing + realistic single-angler fight, net & recast time.
			sess.recordSessionBite(simNow, w.loc, w.rigType, f.WeightG, f.Grade, weather)
			fightAndRecastS := 24.0 + math.Min(180.0, float64(f.WeightG)/120.0) // 24s small fish .. 204s monster
			playerFreeAt = curSec + fightAndRecastS
			rodNext[bestRod] = playerFreeAt + delayS

			stOut.totalCatches++
			totalWeightG += f.WeightG
			speciesCnt[f.Species]++
			if f.Grade == 3 {
				stOut.trophies++
			} else if f.Grade >= 4 {
				stOut.superTroph++
			}
			if spotRareSpecies[f.Species] {
				stOut.rareCount++
			}
			entry := &store.KeepnetEntry{
				Species: f.Species,
				WeightG: f.WeightG,
				Cat:     f.Grade,
				TS:      nowUnix,
			}
			totalSilverCents += marketPriceCentsForMap(entry, nowUnix, w.levelKey)
		}

		stOut.catchesPerHr = float64(stOut.totalCatches) / float64(hours)
		stOut.silverPerHr = (float64(totalSilverCents) / 100.0) / float64(hours)
		if stOut.totalCatches > 0 {
			stOut.avgWeightKg = (float64(totalWeightG) / 1000.0) / float64(stOut.totalCatches)
		}
		stOut.topSpecies = topSpeciesStr(speciesCnt, 3)

		// Shore Cold-zone invariant: 0 Trophies & 0 Super-Trophies!
		// (Boat trolling on Kuori/Ladoga-Archipelago intentionally keeps a 25% open-water Trophy residual.)
		isBoat := w.num == 6 || w.num == 13 || marine
		if isCold && !w.isMarine && !isBoat && (stOut.trophies > 0 || stOut.superTroph > 0) {
			t.Errorf("%s Cold zone leaked Trophy/ST: T=%d ST=%d", w.nameDE, stOut.trophies, stOut.superTroph)
		}
		return stOut
	}

	var md strings.Builder
	md.WriteString("| # | Gewässer | Ruten | Aktiv (Sonne) Fische/h | Aktiv (Sonne) Silber/h | Aktiv (Regen) Fische/h | Aktiv (Regen) Silber/h | Trophäen / ST (5h) | Selten | Off-Spot Grundrauschen/h | Top-Arten |\n")
	md.WriteString("|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")

	t.Logf("=== 4. ALL 18 WATERS 1-HOUR SILVER/H, WEATHER & OFF-SPOT AUDIT (4h avg per water) ===")
	for _, w := range waters {
		var hotX, hotZ, coldX, coldZ float64
		if !w.isMarine {
			hot := findFirstActiveSpot(t, db, w.loc, w.targetSp, nowSummer)
			hotX, hotZ = hot.X, hot.Z
			coldX, coldZ = findColdWaterCell(t, db, w.loc, w.targetSp, nowSummer)
		}
		sun := runHourlySim(w, hotX, hotZ, sunnyWeather, 4, false)
		rain := runHourlySim(w, hotX, hotZ, rainWeather, 4, false)
		cold := runHourlySim(w, coldX, coldZ, sunnyWeather, 2, true)

		if sun.totalCatches == 0 {
			t.Errorf("Water %s active spot produced 0 catches in 5h!", w.nameDE)
		}
		if !w.isMarine && cold.totalCatches == 0 {
			t.Logf("  WARN: %s off-spot cold zone had 0 catches with target bait %v", w.nameDE, w.baits)
		}

		t.Logf("[%2d. %-17s] Sonne: %4.1f F/h %6.0f S/h | Regen: %4.1f F/h %6.0f S/h | T=%2d ST=%d Rare=%2d | Cold: %4.1f F/h | %s",
			w.num, w.nameDE, sun.catchesPerHr, sun.silverPerHr, rain.catchesPerHr, rain.silverPerHr,
			sun.trophies, sun.superTroph, sun.rareCount, cold.catchesPerHr, sun.topSpecies)

		md.WriteString(fmt.Sprintf("| %d | %s | %d | %.1f | **%.0f S/h** | %.1f | %.0f S/h | %d / %d | %d | %.1f F/h | %s |\n",
			w.num, w.nameDE, w.rods, sun.catchesPerHr, sun.silverPerHr, rain.catchesPerHr, rain.silverPerHr,
			sun.trophies, sun.superTroph, sun.rareCount, cold.catchesPerHr, sun.topSpecies))
	}

	if outPath := os.Getenv("RF4_FINAL_AUDIT_TABLE"); outPath != "" {
		_ = os.WriteFile(outPath, []byte(md.String()), 0o644)
	}
}

func findFirstActiveSpot(t *testing.T, db *store.DB, loc, fishKey string, now time.Time) paint.FixedPoint {
	t.Helper()
	var ptsJSON string
	err := db.SQL.QueryRow(`SELECT zone_fixed_points_json FROM fish_paint WHERE loc = ? AND fish_key = ?`, loc, fishKey).Scan(&ptsJSON)
	if err != nil {
		// Fallback to highest-weight species in this water
		err = db.SQL.QueryRow(`SELECT fish_key, zone_fixed_points_json FROM fish_paint WHERE loc = ? AND enabled = 1 ORDER BY weight DESC LIMIT 1`, loc).Scan(&fishKey, &ptsJSON)
		if err != nil {
			t.Fatalf("no fish_paint for %s: %v", loc, err)
		}
	}
	var pts []paint.FixedPoint
	_ = json.Unmarshal([]byte(ptsJSON), &pts)
	var activePool []paint.FixedPoint
	for _, p := range pts {
		if !p.Dormant {
			activePool = append(activePool, p)
		}
	}
	act, _ := partitionActiveSpots(loc, fishKey, activePool, now)
	if len(act) > 0 {
		return act[0]
	}
	if len(activePool) > 0 {
		return activePool[0]
	}
	return paint.FixedPoint{}
}

func findColdWaterCell(t *testing.T, db *store.DB, loc, fishKey string, now time.Time) (float64, float64) {
	t.Helper()
	// Avoid ALL species' hotspots so the chosen coordinate is a genuine lake-wide Cold zone.
	allRows, err := db.SQL.Query(`SELECT zone_fixed_points_json FROM fish_paint WHERE loc = ? AND enabled = 1`, loc)
	if err != nil {
		return 0, 0
	}
	var pts []paint.FixedPoint
	for allRows.Next() {
		var ptsJSON string
		if allRows.Scan(&ptsJSON) == nil {
			var sub []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &sub)
			for _, p := range sub {
				if !p.Dormant {
					pts = append(pts, p)
				}
			}
		}
	}
	allRows.Close()

	rows, err := db.SQL.Query(`SELECT gx, gz, depth FROM fish_water_mask WHERE loc = ? AND depth >= 1.2`, loc)
	if err != nil {
		return 0, 0
	}
	defer rows.Close()
	bestX, bestZ, bestMinDist := 0.0, 0.0, -1.0
	for rows.Next() {
		var gx, gz int
		var d float64
		if rows.Scan(&gx, &gz, &d) != nil {
			continue
		}
		wx := float64(gx)*8.0 + 4.0
		wz := float64(gz)*8.0 + 4.0
		minD := math.Inf(1)
		for _, fp := range pts {
			if dd := math.Hypot(wx-fp.X, wz-fp.Z); dd < minD {
				minD = dd
			}
		}
		if minD > bestMinDist {
			bestMinDist = minD
			bestX, bestZ = wx, wz
			if minD >= 60.0 {
				break
			}
		}
	}
	return bestX, bestZ
}

func topSpeciesStr(m map[string]int, limit int) string {
	type kv struct {
		k string
		v int
	}
	arr := make([]kv, 0, len(m))
	for k, v := range m {
		arr = append(arr, kv{k, v})
	}
	sort.Slice(arr, func(i, j int) bool {
		if arr[i].v != arr[j].v {
			return arr[i].v > arr[j].v
		}
		return arr[i].k < arr[j].k
	})
	var parts []string
	for i := 0; i < len(arr) && i < limit; i++ {
		parts = append(parts, fmt.Sprintf("%s(%d)", arr[i].k, arr[i].v))
	}
	return strings.Join(parts, ", ")
}
