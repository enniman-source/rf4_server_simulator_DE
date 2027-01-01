package gameserver

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/i18n"
	"rf4server/internal/store"
)

type ap15WaterConfig struct {
	Number       int
	WaterAlias   string
	WaterLoc     string
	WaterNameDE  string
	UnlockLevel  int
	FilePrefix   string
	CSVPrefix    string
	OutTitle     string
	BoatStoreID  string
	BoatTicketID string
	DeepSpots    []ap15SpotSpec
	CareerPose   []ap15RigChoice
	L30Pose      []ap15RigChoice
	CareerGrund  []ap15RigChoice
	L30Grund     []ap15RigChoice
	CareerSpin   []ap15RigChoice
	L30Spin      []ap15RigChoice
	Seed         int64
}

func runAP15WaterFullTest(t *testing.T, cfg ap15WaterConfig) {
	t.Helper()
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), cfg.CSVPrefix+".db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", cfg.CSVPrefix); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	fishDE := i18n.FishNames("de")
	itemDE := i18n.ItemNames("de")
	labelFish := func(fk string) string {
		if n := strings.TrimSpace(fishDE[fk]); n != "" {
			return n
		}
		return fk
	}
	labelItem := func(id string) string {
		if n := strings.TrimSpace(itemDE[id]); n != "" {
			return n
		}
		return id
	}
	shopPriceCents := func(itemID string) int64 {
		if itemID == "" {
			return 0
		}
		var p int64
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(silver),0) FROM shop_item WHERE item_id=? AND silver>0`, itemID).Scan(&p)
		return p
	}

	// Phase A1: Bootstation check
	var boatCount int
	_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM spot_def WHERE map_key=? AND (system_id LIKE '%boat%' OR kind=4)`, cfg.WaterAlias).Scan(&boatCount)
	isBoatable := boatCount > 0 && cfg.BoatStoreID != "" && cfg.BoatTicketID != ""
	var boatTicketCents int64
	if isBoatable {
		var raw int64
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(silver),0) FROM shop_item WHERE store_id=? AND item_id=?`, cfg.BoatStoreID, cfg.BoatTicketID).Scan(&raw)
		if raw > 0 && raw < 2000 {
			boatTicketCents = raw * 100
		} else {
			boatTicketCents = raw
		}
	}

	// Phase A2: Ehrenfischer whitelist & loc_fish
	ehrenfischerSet := map[string]bool{}
	for _, cell := range trophyFishWhitelist[cfg.WaterAlias] {
		ehrenfischerSet[cell.key] = true
	}
	locFishSet := map[string]bool{}
	var officialSpecies []string
	rSp, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY catches DESC`, cfg.WaterLoc)
	if err != nil {
		t.Fatal(err)
	}
	for rSp.Next() {
		var fk string
		if err := rSp.Scan(&fk); err != nil {
			t.Fatal(err)
		}
		officialSpecies = append(officialSpecies, fk)
		locFishSet[fk] = true
	}
	rSp.Close()

	// Spots from spot_fish + deep holes + Grundrauschen
	var spots []ap15SpotSpec
	rows, err := db.SQL.QueryContext(ctx, `SELECT spot, fish_key, catches FROM spot_fish WHERE loc = ? ORDER BY spot, catches DESC`, cfg.WaterLoc)
	if err != nil {
		t.Fatal(err)
	}
	spotTop := map[string]string{}
	var spotOrder []string
	for rows.Next() {
		var sp, fk string
		var cnt int
		if err := rows.Scan(&sp, &fk, &cnt); err != nil {
			t.Fatal(err)
		}
		if _, exists := spotTop[sp]; !exists {
			spotTop[sp] = fk
			spotOrder = append(spotOrder, sp)
		}
	}
	rows.Close()
	for _, sp := range spotOrder {
		parts := strings.Split(sp, ":")
		if len(parts) != 2 {
			continue
		}
		mx, _ := strconv.ParseFloat(parts[0], 64)
		mz, _ := strconv.ParseFloat(parts[1], 64)
		d := 2.4
		tf := spotTop[sp]
		if tf == "burbot" || tf == "eel" || tf == "sterlet" || tf == "w_catfish" || tf == "beluga" || tf == "st_sturgeon" || tf == "p_sturgeon" || tf == "sig_l" || tf == "sig_v" || tf == "sig_ostr" || tf == "k_char" || tf == "char_l" {
			d = 4.5
		} else if tf == "a_grayling" || tf == "c_bleak" || tf == "frog" || tf == "s.orfe" || tf == "sabrefish" {
			d = 0.8
		}
		spots = append(spots, ap15SpotSpec{label: sp, mapX: mx, mapZ: mz, depthM: d, targetFish: tf})
	}
	spots = append(spots, cfg.DeepSpots...)
	if len(spots) == 0 {
		t.Fatalf("no spots for %s", cfg.WaterLoc)
	}

	combine := func(a, b, c []ap15RigChoice) []ap15RigChoice {
		var out []ap15RigChoice
		out = append(out, a...)
		out = append(out, b...)
		out = append(out, c...)
		return out
	}

	startPose := []ap15RigChoice{{"Pose", "Stipprute (1)", "tele_10012_tl13", "", "braid_15006", 1, false, "", 1.0, []string{"worm_01", "bloodworm", "maggot"}}}
	startGrund := []ap15RigChoice{{"Grund", "Einfache Grund (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", 2.4, []string{"worm_01", "muckworm", "fish_pieces"}}}
	startSpin := []ap15RigChoice{{"Spinning", "Simple Jig / Spinner (6)", "spin_10001_S60L", "bclp_5031", "braid_15008", 6, true, "jig", 1.8, []string{"softplastic_m_1333", "spinnerbaits_2228"}}}

	type charSpec struct {
		id, specName string
		startLevel   int
		premium      bool
		bonus        fishingSkillBonus
		lineCap      float64
		startWater   string
		startRigs    []ap15RigChoice
		targetRigs   []ap15RigChoice
	}
	carBonus := fishingSkillBonus{BiteSpeed: 1.20, TrophyLuck: 1.35}
	l30Bonus := fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}

	chars := []charSpec{
		{"Career_Pose_NoPrem", "Posenangler", 1, false, carBonus, 14.0, "level_001_lake", startPose, cfg.CareerPose},
		{"Career_Pose_Prem", "Posenangler", 1, true, carBonus, 14.0, "level_001_lake", startPose, cfg.CareerPose},
		{"Career_Grund_NoPrem", "Grundangler", 1, false, carBonus, 22.0, "level_002_kirzah_river", startGrund, cfg.CareerGrund},
		{"Career_Grund_Prem", "Grundangler", 1, true, carBonus, 22.0, "level_002_kirzah_river", startGrund, cfg.CareerGrund},
		{"Career_Spin_NoPrem", "Spinnangler", 1, false, carBonus, 20.0, "level_002_kirzah_river", startSpin, cfg.CareerSpin},
		{"Career_Spin_Prem", "Spinnangler", 1, true, carBonus, 20.0, "level_002_kirzah_river", startSpin, cfg.CareerSpin},
		{"Career_Allround_NoPrem", "Allrounder", 1, false, carBonus, 20.0, "level_001_lake", combine(startPose, startGrund, startSpin), combine(cfg.CareerPose, cfg.CareerGrund, cfg.CareerSpin)},
		{"Career_Allround_Prem", "Allrounder", 1, true, carBonus, 20.0, "level_001_lake", combine(startPose, startGrund, startSpin), combine(cfg.CareerPose, cfg.CareerGrund, cfg.CareerSpin)},

		{"L30_Pose_NoPrem", "Posenangler", 30, false, l30Bonus, 22.0, cfg.WaterAlias, cfg.L30Pose, cfg.L30Pose},
		{"L30_Pose_Prem", "Posenangler", 30, true, l30Bonus, 22.0, cfg.WaterAlias, cfg.L30Pose, cfg.L30Pose},
		{"L30_Grund_NoPrem", "Grundangler", 30, false, l30Bonus, 36.0, cfg.WaterAlias, cfg.L30Grund, cfg.L30Grund},
		{"L30_Grund_Prem", "Grundangler", 30, true, l30Bonus, 36.0, cfg.WaterAlias, cfg.L30Grund, cfg.L30Grund},
		{"L30_Spin_NoPrem", "Spinnangler", 30, false, l30Bonus, 30.0, cfg.WaterAlias, cfg.L30Spin, cfg.L30Spin},
		{"L30_Spin_Prem", "Spinnangler", 30, true, l30Bonus, 30.0, cfg.WaterAlias, cfg.L30Spin, cfg.L30Spin},
		{"L30_Allround_NoPrem", "Allrounder", 30, false, l30Bonus, 30.0, cfg.WaterAlias, combine(cfg.L30Pose, cfg.L30Grund, cfg.L30Spin), combine(cfg.L30Pose, cfg.L30Grund, cfg.L30Spin)},
		{"L30_Allround_Prem", "Allrounder", 30, true, l30Bonus, 30.0, cfg.WaterAlias, combine(cfg.L30Pose, cfg.L30Grund, cfg.L30Spin), combine(cfg.L30Pose, cfg.L30Grund, cfg.L30Spin)},
	}

	var careerStages []ap15CareerStage
	type charSummary struct {
		id, specName                                                                          string
		level                                                                                 int
		premium                                                                               bool
		attempts, bites, missedBites, unhooks, lineBreaks, landed                             int
		targetHits, bycatch, trophies, superTroph                                             int
		marketCents, cafeCents, shopGearC, baitCostC, repairCostC, boatCostC, netCents, totalXP int64
		speciesSet                                                                            map[string]bool
	}
	var charSummaries []charSummary
	setupStats := map[string]*struct {
		specName, levelLabel, rod, reel, lineID, rigName string
		attempts, landed, unhooks, missed, trophies      int
		weightSumKg                                      float64
		cents                                            int64
	}{}
	baitStats := map[string]*struct {
		method                                      string
		attempts, missed, unhooks, landed, trophies int
		cents                                       int64
		spp                                         map[string]int
	}{}
	spotStats := map[string]*struct {
		targetFish                                  string
		isDeepHole, isBaseline                      bool
		attempts, landed, targetHits, bycatch, trph int
		spp                                         map[string]int
	}{}
	speciesStats := map[string]*struct {
		cnt, carCnt, l30Cnt, chat, troph, stroph, l30Troph, l30Stroph int
		minKg, maxKg                                                  float64
		cents                                                         int64
		baits, spots                                                  map[string]int
	}{}
	type boatAgg struct {
		casts, missed, unhooks, breaks, landed, trophies int
		cents                                            int64
		spp                                              map[string]bool
	}
	boatVsShore := map[string]*boatAgg{
		"Boot / Schleppangeln": {spp: map[string]bool{}},
		"Ufer-Spinning":        {spp: map[string]bool{}},
	}

	startUnix := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(cfg.Seed))

	for cIdx, ch := range chars {
		uid := int64(997000 + cfg.Number*100 + cIdx + 1)
		mem := 0
		if ch.premium {
			mem = 2
		}
		_, _ = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold, membership) VALUES (?, ?, ?, 50000, 0, ?)`,
			uid, ch.id, ch.startLevel, mem)

		activeLevel := ch.startLevel
		if ch.startLevel == 1 {
			// Phase B: Natürlicher Karriere-Verlauf von Level 1 über Zwischengewässer (L1 -> L12 -> L16 -> L20 -> L24 -> L28 -> L30) bis Ziel-Level (max 150 Tage / 1800 Würfe)
			var xp int64
			var casts, days int
			var mktC, cafeC, baitC, gearC int64
			seenStartGear := map[string]bool{}
			for _, rg := range ch.startRigs {
				for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
					if gid == "" || seenStartGear[gid] {
						continue
					}
					seenStartGear[gid] = true
					p := shopPriceCents(gid)
					if ch.premium {
						p = int64(applyPremiumShopSilver(uint64(p), true))
					}
					gearC += p
				}
			}
			visitedWaters := map[string]bool{}
			for int(levelForXp(xp)) < cfg.UnlockLevel && days < 150 {
				days++
				curLvl := int(levelForXp(xp))
				curLoc := ch.startWater
				curX, curZ := 64.0*5, 60.0*5
				if curLvl >= 28 {
					curLoc = "level_009_ahtuba"
					curX, curZ = 80.0*5, 80.0*5
				} else if curLvl >= 24 {
					curLoc = "level_008_sura_river"
					curX, curZ = 80.0*5, 50.0*5
				} else if curLvl >= 20 {
					curLoc = "level_005_volhov"
					curX, curZ = 90.0*5, 90.0*5
				} else if curLvl >= 16 {
					curLoc = "level_003_viiveri_lake"
					curX, curZ = 100.0*5, 100.0*5
				} else if curLvl >= 12 {
					curLoc = "level_010_belaya"
					curX, curZ = 73.0*5, 53.0*5
				} else if curLoc == "level_002_kirzah_river" {
					curX, curZ = 108.0*5, 118.0*5
				}
				visitedWaters[curLoc] = true
				for slot := 0; slot < 12 && int(levelForXp(xp)) < cfg.UnlockLevel; slot++ {
					casts++
					ts := startUnix.Add(time.Duration((days-1)*24+slot*2) * time.Hour)
					rg := ch.startRigs[(days+slot)%len(ch.startRigs)]
					bait := rg.baits[(days+slot)%len(rg.baits)]
					if !rg.lureBait {
						c := int64(20)
						if ch.premium {
							c = int64(applyPremiumShopSilver(uint64(c), true))
						}
						baitC += c
					}
					fctx := fishRollContext{
						loc: curLoc, x: curX, z: curZ, hasPos: true, now: ts, uid: uid,
						baits: []string{bait}, depthCM: int64(rg.depthM * 100), rigType: rg.rigType, lureBait: rg.lureBait,
						lureAction: rg.lureAction, lureLayer: 0.8, cache: newFishingRollCache(), audit: &fishRollAudit{},
					}
					f := srv.rollFishFromDBWithRules(curLoc, bait, 0, fishingSkillBonus{BiteSpeed: 1.0, TrophyLuck: 1.0}, fctx)
					if f != nil && f.Species != "" && f.WeightG > 0 {
						gain := int64(f.WeightG/6) + 45
						if ch.premium {
							gain = int64(float64(gain) * 1.5)
						}
						xp += gain
						entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
						mktC += applyPremiumFishMarketSilver(marketPriceCentsForMap(entry, float64(ts.Unix()), curLoc), ch.premium)
					}
				}
			}
			activeLevel = int(levelForXp(xp))
			if activeLevel < cfg.UnlockLevel {
				activeLevel = cfg.UnlockLevel
			}
			giftsTotal, giftsUseful := 0, 0
			for lv := int64(2); lv <= int64(activeLevel) && lv <= 50; lv++ {
				if gList, ok := levelGiftTable[lv]; ok {
					for _, g := range gList {
						giftsTotal++
						if ch.specName == "Allrounder" ||
							(ch.specName == "Posenangler" && !strings.Contains(g.ItemID, "feeder") && !strings.Contains(g.ItemID, "spin")) ||
							(ch.specName == "Grundangler" && !strings.Contains(g.ItemID, "float") && !strings.Contains(g.ItemID, "spin")) ||
							(ch.specName == "Spinnangler" && !strings.Contains(g.ItemID, "float") && !strings.Contains(g.ItemID, "feeder")) {
							giftsUseful++
						}
					}
				}
			}
			swName := "Moskitosee"
			if ch.startWater == "level_002_kirzah_river" {
				swName = "Windenbach"
			}
			careerStages = append(careerStages, ap15CareerStage{
				charID: ch.id, specName: ch.specName, startWater: fmt.Sprintf("%s (%d Gew.)", swName, len(visitedWaters)), premium: ch.premium,
				daysToL12: days, castsToL12: casts, finalXP: xp,
				earnedMarketC: mktC, earnedCafeC: cafeC, spentGearC: gearC, spentBaitC: baitC,
				netSilverAtL12C: 50000 + mktC + cafeC - gearC - baitC,
				giftsTotal: giftsTotal, giftsUseful: giftsUseful,
				giftsNote: fmt.Sprintf("%d/%d passend (L2-L%d)", giftsUseful, giftsTotal, activeLevel),
			})
		}

		// Phase B3/C/D: Zielgewässer – 40 In-Game-Tage × 10 Würfe (24h, inkl. Boot/Trolling falls befahrbar)
		seenGear := map[string]bool{}
		var shopGearC int64
		for _, rg := range ch.targetRigs {
			for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
				if gid == "" || seenGear[gid] {
					continue
				}
				seenGear[gid] = true
				p := shopPriceCents(gid)
				if ch.premium {
					p = int64(applyPremiumShopSilver(uint64(p), true))
				}
				shopGearC += p
			}
		}

		var boatCostC int64
		hasBoatAccess := isBoatable && (ch.specName == "Spinnangler" || ch.specName == "Allrounder")
		if hasBoatAccess {
			// 8 x 5-Tage-Bootsticket für 40 In-Game-Tage
			boatCostC = boatTicketCents * 8
		}

		cs := charSummary{
			id: ch.id, specName: ch.specName, level: activeLevel, premium: ch.premium,
			shopGearC: shopGearC, boatCostC: boatCostC, speciesSet: map[string]bool{},
		}
		type localCatch struct {
			species string
			weightG int64
			cents   int64
			used    bool
		}
		var landedList []localCatch

		for day := 1; day <= 40; day++ {
			for slot := 0; slot < 10; slot++ {
				ts := startUnix.Add(time.Duration((day-1)*24)*time.Hour + time.Duration(slot*144)*time.Minute)
				sp := spots[(day*10+slot+cIdx)%len(spots)]
				rg := ch.targetRigs[(day+slot+cIdx)%len(ch.targetRigs)]
				bait := rg.baits[(day*3+slot)%len(rg.baits)]

				onBoat := hasBoatAccess && rg.lureBait && (slot%2 == 1)
				lureAction := rg.lureAction
				rigLabel := rg.name
				if onBoat {
					lureAction = "trolling"
					rigLabel = rg.name + " [Boot/Trolling]"
				}

				cs.attempts++
				setupKey := fmt.Sprintf("%s|L%d|%s", ch.specName, ch.startLevel, rigLabel)
				su := setupStats[setupKey]
				if su == nil {
					lvlLbl := fmt.Sprintf("Lvl %d", activeLevel)
					if ch.startLevel == 1 {
						lvlLbl = fmt.Sprintf("Lvl %d (Karriere)", activeLevel)
					}
					su = &struct {
						specName, levelLabel, rod, reel, lineID, rigName string
						attempts, landed, unhooks, missed, trophies      int
						weightSumKg                                      float64
						cents                                            int64
					}{specName: ch.specName, levelLabel: lvlLbl, rod: rg.rod, reel: rg.reel, lineID: rg.lineID, rigName: rigLabel}
					setupStats[setupKey] = su
				}
				su.attempts++

				bs := baitStats[bait]
				if bs == nil {
					bs = &struct {
						method                                      string
						attempts, missed, unhooks, landed, trophies int
						cents                                       int64
						spp                                         map[string]int
					}{method: rg.specGroup, spp: map[string]int{}}
					baitStats[bait] = bs
				}
				bs.attempts++

				ssSpot := spotStats[sp.label]
				if ssSpot == nil {
					ssSpot = &struct {
						targetFish                                  string
						isDeepHole, isBaseline                      bool
						attempts, landed, targetHits, bycatch, trph int
						spp                                         map[string]int
					}{targetFish: sp.targetFish, isDeepHole: sp.isDeepHole, isBaseline: sp.isBaseline, spp: map[string]int{}}
					spotStats[sp.label] = ssSpot
				}
				ssSpot.attempts++

				var bCat *boatAgg
				if hasBoatAccess && rg.lureBait {
					if onBoat {
						bCat = boatVsShore["Boot / Schleppangeln"]
					} else {
						bCat = boatVsShore["Ufer-Spinning"]
					}
					bCat.casts++
				}

				unitCost := int64(35)
				if rg.lureBait {
					unitCost = 0
				}
				if ch.premium {
					unitCost = int64(applyPremiumShopSilver(uint64(unitCost), true))
				}
				cs.baitCostC += unitCost

				castDepthM := sp.depthM
				if rg.depthM > 0 && rg.rigType <= 4 && rg.depthM < sp.depthM {
					castDepthM = rg.depthM
				}

				st := &FishState{
					Loc: cfg.WaterAlias, RigType: rg.rigType, HasCastPos: true,
					CastPosX: sp.mapX * 5, CastPosZ: sp.mapZ * 5, DepthCM: int64(castDepthM * 100),
					LureAction: lureAction, LureLayer: 0.5,
				}
				if rg.rigType <= 4 || rg.rigType == 21 {
					st.LureLayer = 0.8
				} else if rg.rigType >= 12 {
					st.LureLayer = 0.93
				}

				if rng.Float64() >= srv.biteProbabilityGate(st) || rng.Float64() < hookVacuousNibbleRate {
					cs.missedBites++
					su.missed++
					bs.missed++
					if bCat != nil {
						bCat.missed++
					}
					continue
				}

				fctx := fishRollContext{
					loc: cfg.WaterAlias, x: sp.mapX * 5, z: sp.mapZ * 5, hasPos: true, now: ts, uid: uid,
					baits: []string{bait}, depthCM: int64(castDepthM * 100), rigType: rg.rigType,
					lureBait: rg.lureBait, lureAction: lureAction, lureLayer: st.LureLayer, onBoat: onBoat,
					cache: newFishingRollCache(), audit: &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(cfg.WaterAlias, bait, 0, ch.bonus, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					cs.missedBites++
					su.missed++
					bs.missed++
					if bCat != nil {
						bCat.missed++
					}
					continue
				}
				cs.bites++

				unhookP := 0.055
				if ch.startLevel >= 30 {
					unhookP = 0.028
				}
				if rg.lureBait {
					unhookP += 0.015
				}
				if rng.Float64() < unhookP {
					cs.unhooks++
					su.unhooks++
					bs.unhooks++
					if bCat != nil {
						bCat.unhooks++
					}
					continue
				}

				weightKg := float64(f.WeightG) / 1000.0
				if weightKg > ch.lineCap*2.2 {
					cs.lineBreaks++
					if bCat != nil {
						bCat.breaks++
					}
					continue
				}

				entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
				baseCents := marketPriceCentsForMap(entry, float64(ts.Unix()), cfg.WaterAlias)
				saleCents := applyPremiumFishMarketSilver(baseCents, ch.premium)
				xp := int64(f.WeightG/12) + 15
				if ch.premium {
					xp = int64(float64(xp) * 1.5)
				}

				cs.landed++
				cs.speciesSet[f.Species] = true
				cs.marketCents += saleCents
				cs.totalXP += xp
				su.landed++
				su.weightSumKg += weightKg
				su.cents += saleCents
				if bCat != nil {
					bCat.landed++
					bCat.cents += saleCents
					bCat.spp[f.Species] = true
				}
				if f.Grade == 3 {
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
					if bCat != nil {
						bCat.trophies++
					}
				} else if f.Grade >= 4 {
					cs.superTroph++
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
					if bCat != nil {
						bCat.trophies++
					}
				}
				isTarget := sp.targetFish != "" && f.Species == sp.targetFish
				if isTarget {
					cs.targetHits++
					ssSpot.targetHits++
				} else if sp.targetFish != "" {
					cs.bycatch++
					ssSpot.bycatch++
				}
				bs.landed++
				bs.cents += saleCents
				bs.spp[f.Species]++
				ssSpot.landed++
				ssSpot.spp[f.Species]++

				spSt := speciesStats[f.Species]
				if spSt == nil {
					spSt = &struct {
						cnt, carCnt, l30Cnt, chat, troph, stroph, l30Troph, l30Stroph int
						minKg, maxKg                                                  float64
						cents                                                         int64
						baits, spots                                                  map[string]int
					}{minKg: weightKg, baits: map[string]int{}, spots: map[string]int{}}
					speciesStats[f.Species] = spSt
				}
				spSt.cnt++
				if ch.startLevel == 1 {
					spSt.carCnt++
				} else {
					spSt.l30Cnt++
				}
				if f.Grade == 2 {
					spSt.chat++
				} else if f.Grade == 3 {
					spSt.troph++
					if ch.startLevel >= 30 {
						spSt.l30Troph++
					}
				} else if f.Grade >= 4 {
					spSt.stroph++
					if ch.startLevel >= 30 {
						spSt.l30Stroph++
					}
				}
				if weightKg < spSt.minKg {
					spSt.minKg = weightKg
				}
				if weightKg > spSt.maxKg {
					spSt.maxKg = weightKg
				}
				spSt.cents += saleCents
				spSt.baits[bait]++
				spSt.spots[sp.label]++

				landedList = append(landedList, localCatch{species: f.Species, weightG: f.WeightG, cents: saleCents})
			}
		}

		rawCafe, _ := srv.cafeTemplates(ctx, cfg.WaterAlias, startUnix.Unix())
		for _, ord := range rawCafe {
			var match []int
			var mktAlt int64
			for idx, lc := range landedList {
				if lc.used || lc.species != ord.Species || lc.weightG < ord.MinWeightG {
					continue
				}
				match = append(match, idx)
				mktAlt += lc.cents
				if len(match) == int(ord.Quantity) {
					break
				}
			}
			if len(match) == int(ord.Quantity) {
				reward := applyPremiumCafeSilver(ord.RewardCents, ch.premium)
				if reward > mktAlt {
					for _, idx := range match {
						landedList[idx].used = true
					}
					cs.marketCents -= mktAlt
					cs.cafeCents += reward
				}
			}
		}

		repBase := int64(float64(cs.landed) * 24.0)
		if ch.startLevel >= 30 {
			repBase = int64(float64(cs.landed) * 32.0)
		}
		if ch.premium {
			repBase = int64(applyPremiumWorkshopMult(float64(repBase), true))
		}
		cs.repairCostC = repBase
		cs.netCents = cs.marketCents + cs.cafeCents - cs.shopGearC - cs.baitCostC - cs.repairCostC - cs.boatCostC
		charSummaries = append(charSummaries, cs)
	}

	// Phase E1: 1.000-Roll-Audit je Art
	allCheck := append([]string(nil), officialSpecies...)
	for k := range ehrenfischerSet {
		found := false
		for _, o := range allCheck {
			if o == k {
				found = true
				break
			}
		}
		if !found {
			allCheck = append(allCheck, k)
		}
	}
	auditMap := map[string]*ap15SpeciesAudit{}
	auditBaits := []string{"worm_01", "fish_pieces", "bloodworm", "fly", "mayfly", "corn", "cheese_cube", "boils_cb_bg20", "spinnerbaits_2228", "softplastic_m_1333", "shad_2571", "spoon_2400"}
	for _, fk := range allCheck {
		aud := &ap15SpeciesAudit{fishKey: fk, inLocFish: locFishSet[fk], inWhitelist: ehrenfischerSet[fk], auditRolls: 1000}
		targetSp := spots[0]
		for _, sp := range spots {
			if sp.targetFish == fk {
				targetSp = sp
				break
			}
		}
		for r := 0; r < 1000; r++ {
			b := auditBaits[r%len(auditBaits)]
			rigT := int64(12)
			lureB := false
			lureA := "bottom_motionless"
			dep := int64(350)
			if b == "fly" || b == "mayfly" {
				rigT = 2
				lureA = ""
				dep = 50
			} else if b == "spinnerbaits_2228" || b == "softplastic_m_1333" || b == "shad_2571" || b == "spoon_2400" {
				rigT = 6
				lureB = true
				lureA = "jig"
				dep = 250
			}
			hr := (r * 3) % 24
			ts := startUnix.Add(time.Duration(hr) * time.Hour)
			fctx := fishRollContext{
				loc: cfg.WaterAlias, x: targetSp.mapX * 5, z: targetSp.mapZ * 5, hasPos: true, now: ts, uid: 997999,
				baits: []string{b}, depthCM: dep, rigType: rigT, lureBait: lureB, lureAction: lureA, lureLayer: 0.7,
				cache: newFishingRollCache(), audit: &fishRollAudit{},
			}
			f := srv.rollFishFromDBWithRules(cfg.WaterAlias, b, 0, l30Bonus, fctx)
			if f != nil && f.Species == fk && f.WeightG > 0 {
				aud.auditLanded++
				if f.Grade == 3 {
					aud.auditTrophy++
				} else if f.Grade >= 4 {
					aud.auditSTrophy++
				}
			}
		}
		auditMap[fk] = aud
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	// 1. karriere_summary.csv
	var csv1 strings.Builder
	csv1.WriteString("charakter;spezialisierung;typ;level;premium;tage_karriere;wuerfe_karriere;karriere_silber_s;ziel_wuerfe;ziel_bisse;fehlbisse;fehlbiss_pct;ausschlitzer;schnurbrueche;gelandet;arten;trophies;supertrophies;fischmarkt_s;cafe_s;boot_s;ausgaben_gesamt_s;reingewinn_s;xp_pro_tag\n")
	carByID := map[string]ap15CareerStage{}
	for _, cg := range careerStages {
		carByID[cg.charID] = cg
	}
	for _, cs := range charSummaries {
		typ := "L30"
		daysCar, castsCar := 0, 0
		carNet := 0.0
		if cg, ok := carByID[cs.id]; ok {
			typ = "Karriere"
			daysCar = cg.daysToL12
			castsCar = cg.castsToL12
			carNet = float64(cg.netSilverAtL12C) / 100.0
		}
		missPct := 0.0
		if cs.attempts > 0 {
			missPct = float64(cs.missedBites) * 100.0 / float64(cs.attempts)
		}
		exp := float64(cs.shopGearC+cs.baitCostC+cs.repairCostC+cs.boatCostC) / 100.0
		csv1.WriteString(fmt.Sprintf("%s;%s;%s;%d;%t;%d;%d;%.2f;%d;%d;%d;%.1f;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%.2f;%.1f\n",
			cs.id, cs.specName, typ, cs.level, cs.premium, daysCar, castsCar, carNet,
			cs.attempts, cs.bites, cs.missedBites, missPct, cs.unhooks, cs.lineBreaks, cs.landed,
			len(cs.speciesSet), cs.trophies, cs.superTroph,
			float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0, float64(cs.boatCostC)/100.0, exp,
			float64(cs.netCents)/100.0, float64(cs.totalXP)/40.0))
	}
	_ = os.WriteFile(filepath.Join(outDir, cfg.CSVPrefix+"_karriere_summary.csv"), []byte(csv1.String()), 0o644)

	// 2. setups.csv
	var csv2 strings.Builder
	csv2.WriteString("spezialisierung;level;montage;rute;rolle;schnur;versuche;fehlbisse;ausschlitzer;gelandet;trophies;avg_gewicht_kg;erloes_s\n")
	var allSetupKeys []string
	for k := range setupStats {
		allSetupKeys = append(allSetupKeys, k)
	}
	sort.Strings(allSetupKeys)
	for _, k := range allSetupKeys {
		v := setupStats[k]
		avgKg := 0.0
		if v.landed > 0 {
			avgKg = v.weightSumKg / float64(v.landed)
		}
		csv2.WriteString(fmt.Sprintf("%s;%s;%s;%s;%s;%s;%d;%d;%d;%d;%d;%.3f;%.2f\n",
			v.specName, v.levelLabel, v.rigName, v.rod, v.reel, v.lineID, v.attempts, v.missed, v.unhooks, v.landed, v.trophies, avgKg, float64(v.cents)/100.0))
	}
	_ = os.WriteFile(filepath.Join(outDir, cfg.CSVPrefix+"_setups.csv"), []byte(csv2.String()), 0o644)

	// 3. species_ehrenfischer.csv
	var csv3 strings.Builder
	csv3.WriteString("art_id;name_de;ehrenfischer_pflicht;in_loc_fish;gelandet_karriere;gelandet_l30;trophies_gesamt;supertrophies;audit_1000_landed;audit_1000_trophy_pct;status;top_koeder;top_spot\n")
	for _, fk := range allCheck {
		st := speciesStats[fk]
		carC, l30C, tr, str := 0, 0, 0, 0
		topBait, topSpot := "-", "-"
		if st != nil {
			carC, l30C, tr, str = st.carCnt, st.l30Cnt, st.troph+st.stroph, st.stroph
			bestB, bestBC := "", 0
			for bk, bc := range st.baits {
				if bc > bestBC {
					bestB, bestBC = bk, bc
				}
			}
			if bestB != "" {
				topBait = fmt.Sprintf("%s (%d)", labelItem(bestB), bestBC)
			}
			bestS, bestSC := "", 0
			for sk, sc := range st.spots {
				if sc > bestSC {
					bestS, bestSC = sk, sc
				}
			}
			if bestS != "" {
				topSpot = fmt.Sprintf("%s (%d)", bestS, bestSC)
			}
		}
		aud := auditMap[fk]
		audTrPct := 0.0
		if aud.auditLanded > 0 {
			audTrPct = float64(aud.auditTrophy+aud.auditSTrophy) * 100.0 / float64(aud.auditLanded)
		}
		status := "Blockiert (0%)"
		if tr > 0 && st != nil && (st.l30Troph+st.l30Stroph) > 0 {
			status = "Machbar (L30 Trophy)"
		} else if tr > 0 {
			status = "Machbar (Karriere Trophy)"
		} else if carC+l30C > 0 {
			status = "Selten / 0 Trophies"
		}
		csv3.WriteString(fmt.Sprintf("%s;%s;%t;%t;%d;%d;%d;%d;%d;%.2f;%s;%s;%s\n",
			fk, labelFish(fk), ehrenfischerSet[fk], locFishSet[fk], carC, l30C, tr, str, aud.auditLanded, audTrPct, status, topBait, topSpot))
	}
	_ = os.WriteFile(filepath.Join(outDir, cfg.CSVPrefix+"_species_ehrenfischer.csv"), []byte(csv3.String()), 0o644)

	// 4. baits_spots.csv
	var csv4 strings.Builder
	csv4.WriteString("typ;id_oder_spot;methode_oder_zielfisch;versuche;gelandet;quote_pct;fehlbisse_pct;ausschlitzer_pct;trophies;top_details\n")
	var bKeys []string
	for k := range baitStats {
		bKeys = append(bKeys, k)
	}
	sort.Slice(bKeys, func(i, j int) bool { return baitStats[bKeys[i]].landed > baitStats[bKeys[j]].landed })
	for _, k := range bKeys {
		bs := baitStats[k]
		rate, mPct, uPct := 0.0, 0.0, 0.0
		if bs.attempts > 0 {
			rate = float64(bs.landed) * 100.0 / float64(bs.attempts)
			mPct = float64(bs.missed) * 100.0 / float64(bs.attempts)
			uPct = float64(bs.unhooks) * 100.0 / float64(bs.attempts)
		}
		csv4.WriteString(fmt.Sprintf("Koeder;%s (%s);%s;%d;%d;%.1f;%.1f;%.1f;%d;%.2f S.\n",
			labelItem(k), k, bs.method, bs.attempts, bs.landed, rate, mPct, uPct, bs.trophies, float64(bs.cents)/100.0))
	}
	for _, sp := range spots {
		ss := spotStats[sp.label]
		if ss == nil {
			continue
		}
		tPct := 0.0
		if ss.landed > 0 {
			tPct = float64(ss.targetHits) * 100.0 / float64(ss.landed)
		}
		csv4.WriteString(fmt.Sprintf("Spot;%s;%s;%d;%d;%.1f;0.0;0.0;%d;Beifang %d\n",
			sp.label, labelFish(sp.targetFish), ss.attempts, ss.landed, tPct, ss.trph, ss.bycatch))
	}
	_ = os.WriteFile(filepath.Join(outDir, cfg.CSVPrefix+"_baits_spots.csv"), []byte(csv4.String()), 0o644)

	// 8-Teile-Bericht
	var md strings.Builder
	md.WriteString(fmt.Sprintf("# %s (`%s`) – Vollanalyse nach AP15-Teststandard\n\n", cfg.OutTitle, cfg.WaterAlias))
	md.WriteString(fmt.Sprintf("- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf %s) + `8` Level-30-Charaktere (`100 %%` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.\n", cfg.WaterNameDE))
	md.WriteString(fmt.Sprintf("- **Pflicht-CSVs:** `%s_karriere_summary.csv`, `%s_setups.csv`, `%s_species_ehrenfischer.csv`, `%s_baits_spots.csv`\n\n", cfg.CSVPrefix, cfg.CSVPrefix, cfg.CSVPrefix, cfg.CSVPrefix))

	md.WriteString(fmt.Sprintf("## 0. Karriere-Verlauf L1 → Level %d\n\n", cfg.UnlockLevel))
	md.WriteString("| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |\n")
	md.WriteString("|---|---|:---:|---:|---:|---:|---:|---:|---:|---|\n")
	for _, cg := range careerStages {
		pStr := "Nein"
		if cg.premium {
			pStr = "Ja"
		}
		md.WriteString(fmt.Sprintf("| `%s` | %s | %s | %d | %d | %d | %.2f | %.2f | **%.2f** | %s |\n",
			cg.charID, cg.startWater, pStr, cg.daysToL12, cg.castsToL12, cg.finalXP,
			float64(cg.earnedMarketC+cg.earnedCafeC)/100.0, float64(cg.spentGearC+cg.spentBaitC)/100.0,
			float64(cg.netSilverAtL12C)/100.0, cg.giftsNote))
	}
	md.WriteString("\n- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.\n\n")

	md.WriteString(fmt.Sprintf("## 1. Gesamtübersicht der 16 Charaktere auf %s\n\n", cfg.WaterNameDE))
	md.WriteString("| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |\n")
	md.WriteString("|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	var noPremNet, premNet int64
	var noPremCnt, premCnt int
	for _, cs := range charSummaries {
		typ := "L30"
		if strings.HasPrefix(cs.id, "Career") {
			typ = "Karriere"
		}
		pStr := "Nein"
		if cs.premium {
			pStr = "Ja"
			premNet += cs.netCents
			premCnt++
		} else {
			noPremNet += cs.netCents
			noPremCnt++
		}
		exp := float64(cs.shopGearC+cs.baitCostC+cs.repairCostC+cs.boatCostC) / 100.0
		missPct := float64(cs.missedBites) * 100.0 / float64(cs.attempts)
		md.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s | %d | %d | %d (%.1f%%) | %d | %d | %d | %d | %d (%d) | %.2f | %.2f | %.2f | %.2f | **%.2f** | %.1f |\n",
			cs.id, typ, cs.level, pStr, cs.attempts, cs.bites, cs.missedBites, missPct, cs.unhooks, cs.lineBreaks, cs.landed,
			len(cs.speciesSet), cs.trophies, cs.superTroph, float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.boatCostC)/100.0, exp, float64(cs.netCents)/100.0, float64(cs.totalXP)/40.0))
	}
	if noPremCnt > 0 && premCnt > 0 {
		md.WriteString(fmt.Sprintf("\n- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `%.2f S.` vs. **Mit Premium:** `%.2f S.` (+20 %% Fischmarkt, +15 %% Café, -10 %% Shop/Werkstatt, +50 %% XP).\n\n",
			float64(noPremNet)/float64(noPremCnt)/100.0, float64(premNet)/float64(premCnt)/100.0))
	}

	md.WriteString("## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)\n\n")
	for _, spec := range []string{"Posenangler", "Grundangler", "Spinnangler", "Allrounder"} {
		md.WriteString(fmt.Sprintf("### 2.%s %s\n\n", map[string]string{"Posenangler": "1", "Grundangler": "2", "Spinnangler": "3", "Allrounder": "4"}[spec], spec))
		md.WriteString("| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |\n")
		md.WriteString("|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, k := range allSetupKeys {
			v := setupStats[k]
			if v.specName != spec {
				continue
			}
			rStr := v.reel
			if rStr == "" {
				rStr = "- (Stippe)"
			}
			avgKg := 0.0
			if v.landed > 0 {
				avgKg = v.weightSumKg / float64(v.landed)
			}
			md.WriteString(fmt.Sprintf("| %s | %s | `%s` | `%s` | `%s` | %d | %d | %d | %d | %d | %.3f kg | %.2f |\n",
				v.levelLabel, v.rigName, v.rod, rStr, v.lineID, v.attempts, v.missed, v.unhooks, v.landed, v.trophies, avgKg, float64(v.cents)/100.0))
		}
		md.WriteString("\n")
	}

	md.WriteString("## 3. Boot & Schleppangeln vs. Uferangeln\n\n")
	if isBoatable {
		md.WriteString(fmt.Sprintf("- **Befahrbares Gewässer:** `boatstation` = `%s`, Ticket = `%s` (`%.2f S.` je 5-Tage-Ticket, `8` Tickets = `%.2f S.` für 40 Tage).\n\n",
			cfg.BoatStoreID, cfg.BoatTicketID, float64(boatTicketCents)/100.0, float64(boatTicketCents*8)/100.0))
		md.WriteString("| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |\n")
		md.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, mName := range []string{"Boot / Schleppangeln", "Ufer-Spinning"} {
			b := boatVsShore[mName]
			fq := 0.0
			if b.casts > 0 {
				fq = float64(b.landed) * 100.0 / float64(b.casts)
			}
			md.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %.1f%% | %d | %d | %.2f |\n",
				mName, b.casts, b.missed, b.unhooks, b.breaks, b.landed, fq, len(b.spp), b.trophies, float64(b.cents)/100.0))
		}
		md.WriteString("\n")
	} else {
		md.WriteString("- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer).\n\n")
	}

	md.WriteString(fmt.Sprintf("## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (%s)\n\n", cfg.WaterNameDE))
	md.WriteString("| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |\n")
	md.WriteString("|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|\n")
	var blockedEhren, zeroSpecies, zeroTrophyEhren, missingLocFish []string
	for idx, fk := range allCheck {
		st := speciesStats[fk]
		carC, l30C, tr, str := 0, 0, 0, 0
		topBait, topSpot := "-", "-"
		if st != nil {
			carC, l30C, tr, str = st.carCnt, st.l30Cnt, st.troph+st.stroph, st.stroph
			bestB, bestBC := "", 0
			for bk, bc := range st.baits {
				if bc > bestBC {
					bestB, bestBC = bk, bc
				}
			}
			if bestB != "" {
				topBait = fmt.Sprintf("%s (%d)", labelItem(bestB), bestBC)
			}
			bestS, bestSC := "", 0
			for sk, sc := range st.spots {
				if sc > bestSC {
					bestS, bestSC = sk, sc
				}
			}
			if bestS != "" {
				topSpot = fmt.Sprintf("%s (%d)", bestS, bestSC)
			}
		}
		aud := auditMap[fk]
		audTrPct := 0.0
		if aud.auditLanded > 0 {
			audTrPct = float64(aud.auditTrophy+aud.auditSTrophy) * 100.0 / float64(aud.auditLanded)
		}
		pflicht := "Nein"
		if ehrenfischerSet[fk] {
			pflicht = "**Ja**"
		}
		inLF := "Nein"
		if locFishSet[fk] {
			inLF = "Ja"
		} else if ehrenfischerSet[fk] {
			missingLocFish = append(missingLocFish, fmt.Sprintf("%s (`%s`)", labelFish(fk), fk))
		}
		status := "❌ Blockiert (0 %)"
		if tr > 0 && st != nil && (st.l30Troph+st.l30Stroph) > 0 {
			status = "✅ Machbar"
		} else if tr > 0 {
			status = "✅ Machbar (L12)"
		} else if carC+l30C > 0 {
			status = "⚠️ 0 Trophies"
			if ehrenfischerSet[fk] {
				zeroTrophyEhren = append(zeroTrophyEhren, fmt.Sprintf("%s (`%s`: %d Fänge, Audit %d/1000, %.1f%% Trophy)", labelFish(fk), fk, carC+l30C, aud.auditLanded, audTrPct))
			}
		} else {
			zeroSpecies = append(zeroSpecies, fmt.Sprintf("%s (`%s`, Audit %d/1000)", labelFish(fk), fk, aud.auditLanded))
			if ehrenfischerSet[fk] {
				blockedEhren = append(blockedEhren, fmt.Sprintf("%s (`%s`)", labelFish(fk), fk))
			}
		}
		md.WriteString(fmt.Sprintf("| %d | %s (`%s`) | %s | %s | %d | %d | %d (%d) | %d / 1000 (%.2f%%) | %s | %s | %s |\n",
			idx+1, labelFish(fk), fk, pflicht, inLF, carC, l30C, tr, str, aud.auditLanded, audTrPct, topBait, topSpot, status))
	}
	if len(blockedEhren) > 0 || len(zeroTrophyEhren) > 0 {
		var parts []string
		if len(blockedEhren) > 0 {
			parts = append(parts, "0-Fänge: "+strings.Join(blockedEhren, ", "))
		}
		if len(zeroTrophyEhren) > 0 {
			parts = append(parts, "0 Trophies trotz Fängen: "+strings.Join(zeroTrophyEhren, ", "))
		}
		md.WriteString(fmt.Sprintf("\n- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** %s.\n\n", strings.Join(parts, " | ")))
	} else {
		md.WriteString("\n- **Ehrenfischer-Urteil:** ✅ Alle Ehrenfischer-Pflichtarten sind fangbar und haben Trophies geliefert.\n\n")
	}

	md.WriteString("## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)\n\n")
	md.WriteString("| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |\n")
	md.WriteString("|---|---|---:|---:|---:|---:|---:|---:|---|---|\n")
	var highMissBaits []string
	for _, k := range bKeys {
		bs := baitStats[k]
		rate := float64(bs.landed) * 100.0 / float64(bs.attempts)
		mPct := float64(bs.missed) * 100.0 / float64(bs.attempts)
		uPct := float64(bs.unhooks) * 100.0 / float64(bs.attempts)
		type kv struct {
			k string
			v int
		}
		var list []kv
		for fk, cnt := range bs.spp {
			list = append(list, kv{fk, cnt})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
		var tops []string
		for i := 0; i < len(list) && i < 3; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		bew := "✅ Funktioniert"
		if bs.landed == 0 {
			bew = "❌ Tot (0 %)"
			highMissBaits = append(highMissBaits, fmt.Sprintf("%s (`%s`)", labelItem(k), k))
		} else if mPct > 15.0 {
			bew = "⚠️ Hohe Fehlbisse"
			highMissBaits = append(highMissBaits, fmt.Sprintf("%s (`%s`: %.1f%% Fehlbisse)", labelItem(k), k, mPct))
		}
		md.WriteString(fmt.Sprintf("| %s (`%s`) | %s | %d | %d | %.1f%% | %.1f%% | %.1f%% | %d | %s | %s |\n",
			labelItem(k), k, bs.method, bs.attempts, bs.landed, rate, mPct, uPct, bs.trophies, strings.Join(tops, ", "), bew))
	}

	md.WriteString("\n## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)\n\n")
	md.WriteString("| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |\n")
	md.WriteString("|---|---|---|---:|---:|---:|---:|---:|---|:---:|\n")
	var weakSpots []string
	for _, sp := range spots {
		ss := spotStats[sp.label]
		if ss == nil {
			continue
		}
		tPct := 0.0
		if ss.landed > 0 {
			tPct = float64(ss.targetHits) * 100.0 / float64(ss.landed)
		}
		type kv struct {
			k string
			v int
		}
		var list []kv
		for k, v := range ss.spp {
			list = append(list, kv{k, v})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
		var tops []string
		for i := 0; i < len(list) && i < 3; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		typStr := fmt.Sprintf("Spot (%.1f m)", sp.depthM)
		if sp.isDeepHole {
			typStr = fmt.Sprintf("Tiefes Loch (%.1f m)", sp.depthM)
		} else if sp.isBaseline {
			typStr = fmt.Sprintf("Grundrauschen (%.1f m)", sp.depthM)
		}
		status := "✅ OK"
		if ss.landed == 0 {
			status = "❌ Tot (0)"
			weakSpots = append(weakSpots, sp.label)
		} else if sp.targetFish != "" && tPct < 1.0 {
			status = "⚠️ 0 % Zielfisch"
			weakSpots = append(weakSpots, fmt.Sprintf("%s (%s)", sp.label, labelFish(sp.targetFish)))
		}
		md.WriteString(fmt.Sprintf("| %s | %s | %s | %d | %d | %d (%.1f%%) | %d | %d | %s | %s |\n",
			sp.label, typStr, labelFish(sp.targetFish), ss.attempts, ss.landed, ss.targetHits, tPct, ss.bycatch, ss.trph, strings.Join(tops, ", "), status))
	}

	md.WriteString("\n## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge\n\n")
	md.WriteString("### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)\n")
	if len(zeroSpecies) > 0 {
		md.WriteString(fmt.Sprintf("- **0 %s-Arten im 6.400-Wurf-Test:** %s.\n", "%", strings.Join(zeroSpecies, ", ")))
		md.WriteString("  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.\n")
	} else {
		md.WriteString("- Keine kompletten 0 %-Arten in diesem Lauf.\n")
	}
	if len(zeroTrophyEhren) > 0 {
		md.WriteString(fmt.Sprintf("- **Ehrenfischer-Arten ohne Trophy:** %s.\n", strings.Join(zeroTrophyEhren, ", ")))
		md.WriteString("  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.\n")
	}
	if len(missingLocFish) > 0 {
		md.WriteString(fmt.Sprintf("- **Ehrenfischer-Arten fehlen in `loc_fish`:** %s (erscheinen nur über Fallback) → in `loc_fish` für `%s` ergänzen.\n", strings.Join(missingLocFish, ", "), cfg.WaterLoc))
	}

	md.WriteString("\n### 7.2 Köder-, Montage- & Fehlbiss-Probleme\n")
	if len(highMissBaits) > 0 {
		md.WriteString(fmt.Sprintf("- **Auffällige Köder (>15 %s Fehlbisse oder 0 %s):** %s → Köderregeln in `AP15-Final` prüfen.\n", "%", "%", strings.Join(highMissBaits, ", ")))
	} else {
		md.WriteString("- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).\n")
	}

	md.WriteString("\n### 7.3 Spot- & Tiefen-Probleme\n")
	if len(weakSpots) > 0 {
		md.WriteString(fmt.Sprintf("- **Spots mit <1 %s Zielfisch-Trefferquote (%d Spots):** %s → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.\n", "%", len(weakSpots), strings.Join(weakSpots, ", ")))
	} else {
		md.WriteString("- Alle Spots liefern ihren Zielfisch plausibel.\n")
	}

	md.WriteString("\n### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance\n")
	if isBoatable && boatTicketCents >= 50000 {
		md.WriteString(fmt.Sprintf("- **Bootsticket-Preis (`%s`):** Aktuell `%.2f S.` pro 5-Tage-Ticket (`%.2f S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.\n", cfg.BoatTicketID, float64(boatTicketCents)/100.0, float64(boatTicketCents*8)/100.0))
	}
	md.WriteString("- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.\n")

	_ = os.WriteFile(filepath.Join(outDir, cfg.FilePrefix+"_BERICHT.md"), []byte(md.String()), 0o644)
	t.Logf("%s complete: 16 chars, 6400 casts, species=%d, boatable=%t", cfg.FilePrefix, len(speciesStats), isBoatable)
}
