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

func TestAP15_ElkLake_16Chars_40DaysSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap15_elklake_v2.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap15_elklake_v2"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const elkAlias = "level_019_american_pond"
	const elkLoc = "埃尔克湖"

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
	var boatTicketRaw int64
	_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_19' AND item_id='ticket_boat_losinoe_120'`).Scan(&boatTicketRaw)
	if boatTicketRaw <= 0 {
		boatTicketRaw = 660
	}
	boatTicketCents := boatTicketRaw * 100

	ehrenfischerSet := map[string]bool{}
	for _, cell := range trophyFishWhitelist[elkAlias] {
		ehrenfischerSet[cell.key] = true
	}
	var officialSpecies []string
	rSp, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY catches DESC`, elkLoc)
	if err != nil {
		t.Fatal(err)
	}
	for rSp.Next() {
		var fk string
		if err := rSp.Scan(&fk); err != nil {
			t.Fatal(err)
		}
		officialSpecies = append(officialSpecies, fk)
	}
	rSp.Close()

	type spotSpec struct {
		label      string
		mapX, mapZ float64
		depthM     float64
		targetFish string
	}
	var spots []spotSpec
	rows, err := db.SQL.QueryContext(ctx, `SELECT spot, fish_key, catches FROM spot_fish WHERE loc = ? ORDER BY spot, catches DESC`, elkLoc)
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
		depth := 1.8
		if mz >= 100 || mx >= 100 {
			depth = 3.0
		}
		spots = append(spots, spotSpec{label: sp, mapX: mx, mapZ: mz, depthM: depth, targetFish: spotTop[sp]})
	}
	spots = append(spots,
		spotSpec{label: "Tiefes Becken 4.5m (100:100)", mapX: 100, mapZ: 100, depthM: 4.5, targetFish: "fhcatfish"},
		spotSpec{label: "Flache Bucht 0.8m (70:85)", mapX: 70, mapZ: 85, depthM: 0.8, targetFish: "b_gill"},
	)
	boatTrollingSpots := []spotSpec{
		{label: "Boot-Schlepp Seemitte 3.5m (95:95)", mapX: 95, mapZ: 95, depthM: 3.5, targetFish: "s_bass"},
		{label: "Boot-Schlepp Tiefes Becken 4.5m (100:100)", mapX: 100, mapZ: 100, depthM: 4.5, targetFish: "walleye"},
		{label: "Boot-Schlepp Nord-Kante 2.8m (85:110)", mapX: 85, mapZ: 110, depthM: 2.8, targetFish: "lm_b_bass"},
	}

	// Ausschließlich echte, am Elk Lake (Älgsjön) passende Köder (kein Maiskorn!)
	type rigChoice struct {
		specGroup, name, rod, reel, lineID string
		rigType                            int64
		lureBait                           bool
		lureAction                         string
		canTroll                           bool
		baits                              []string
	}
	l1PoseRigs := []rigChoice{
		{"Pose", "Stipprute Feststellpose (1)", "tele_10012_tl13", "", "braid_15006", 1, false, "", false, []string{"worm_01", "bloodworm", "maggot", "fly", "cricket", "bread"}},
		{"Pose", "Stipprute Laufpose (2)", "tele_10012_tl16", "", "braid_15006", 2, false, "", false, []string{"worm_01", "maggot", "mayfly", "caddisfly", "cricket"}},
	}
	l30PoseRigs := []rigChoice{
		{"Pose", "Bolognese Laufpose (3)", "bolo_10021_LB600", "bclp_5031", "braid_15012", 3, false, "", false, []string{"cricket", "bloodworm", "caddisfly", "mayfly", "fish_pieces"}},
		{"Pose", "Matchrute Waggler (21)", "match_10025_M130H", "bclp_5031", "braid_15012", 21, false, "", false, []string{"cricket", "maggot", "fish_pieces", "black_leech", "baitfrog"}},
		{"Pose", "Matchrute Köderfisch/Frosch (4)", "match_10025_M140H", "bclp_5033", "braid_15018", 4, false, "", false, []string{"baitfrog", "bluegill_lf", "fish_pieces"}},
	}
	l1GrundRigs := []rigChoice{
		{"Grund", "Einfache Grundmontage (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", false, []string{"worm_01", "muckworm", "bloodworm", "fish_pieces", "cricket"}},
		{"Grund", "Paternoster Grund (13)", "feeder_10048_FD420", "bclp_5031", "braid_15007", 13, false, "bottom_motionless", false, []string{"worm_01", "bloodworm", "crawfish_meat", "fish_pieces"}},
	}
	l30GrundRigs := []rigChoice{
		{"Grund", "Schlaufenmontage (15)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 15, false, "bottom_motionless", false, []string{"fish_pieces", "crawfish_meat", "muckworm", "bloodworm", "cricket"}},
		{"Grund", "Method Feeder (16)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 16, false, "bottom_motionless", false, []string{"crawfish_meat", "fish_pieces", "black_leech"}},
		{"Grund", "Grund Köderfisch (17)", "carp_10046_360H", "bclp_5067", "braid_15024", 17, false, "bottom_motionless", false, []string{"baitfrog", "bluegill_lf", "fish_pieces"}},
	}
	l1SpinRigs := []rigChoice{
		{"Spinning", "Spinner / Blinker (5)", "spin_10001_S60L", "bclp_5031", "braid_15008", 5, true, "steady", true, []string{"spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Simple Jig (6)", "spin_10001_S60MH", "bclp_5031", "braid_15008", 6, true, "jig", false, []string{"softplastic_m_1333"}},
	}
	l30SpinRigs := []rigChoice{
		{"Spinning", "Wobbler / Blinker (5)", "spin_10036_S98H", "bclp_5327", "braid_15020", 5, true, "steady", true, []string{"shad_2571", "spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Texas-Rig (7)", "spin_10036_S98H", "bclp_5327", "braid_15020", 7, true, "jig", false, []string{"softplastic_m_1953", "softplastic_g_1285"}},
		{"Spinning", "Drop-Shot-Rig (8)", "spin_10036_S98H", "bclp_5327", "braid_15020", 8, true, "jig", false, []string{"softplastic_m_1953"}},
		{"Spinning", "Carolina-Rig (9)", "spin_10036_S98H", "bclp_5327", "braid_15020", 9, true, "jig", false, []string{"softplastic_g_1285", "softplastic_m_1333"}},
		{"Spinning", "Jerkbait-Rig (22)", "spin_10036_S98H", "bclp_5327", "braid_15020", 22, true, "twitch", true, []string{"shad_2571"}},
	}
	combine := func(a, b, c []rigChoice) []rigChoice {
		var out []rigChoice
		out = append(out, a...)
		out = append(out, b...)
		out = append(out, c...)
		return out
	}

	type charSpec struct {
		id, specName string
		level        int
		premium      bool
		usesBoat     bool
		bonus        fishingSkillBonus
		lineCap      float64
		rigs         []rigChoice
	}
	l1Bonus := fishingSkillBonus{BiteSpeed: 1.0, TrophyLuck: 1.0}
	l30Bonus := fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}
	chars := []charSpec{
		{"L1_Pose_NoPrem", "Posenangler", 1, false, false, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Pose_Prem", "Posenangler", 1, true, false, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Grund_NoPrem", "Grundangler", 1, false, false, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Grund_Prem", "Grundangler", 1, true, false, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Spin_NoPrem", "Spinnangler", 1, false, true, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Spin_Prem", "Spinnangler", 1, true, true, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Allround_NoPrem", "Allrounder", 1, false, true, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},
		{"L1_Allround_Prem", "Allrounder", 1, true, true, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},
		{"L30_Pose_NoPrem", "Posenangler", 30, false, false, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Pose_Prem", "Posenangler", 30, true, false, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Grund_NoPrem", "Grundangler", 30, false, false, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Grund_Prem", "Grundangler", 30, true, false, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Spin_NoPrem", "Spinnangler", 30, false, true, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Spin_Prem", "Spinnangler", 30, true, true, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Allround_NoPrem", "Allrounder", 30, false, true, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
		{"L30_Allround_Prem", "Allrounder", 30, true, true, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
	}

	type charSummary struct {
		id, specName                                                              string
		level                                                                     int
		premium, usesBoat                                                         bool
		attempts, boatCasts, missedBites, unhooks, lineBreaks, landed             int
		targetHits, bycatch, trophies, superTroph                                 int
		marketCents, cafeCents, shopGearC, baitCostC, boatCostC, repairCostC, netCents, totalXP int64
	}
	var charSummaries []charSummary
	setupStats := map[string]*struct {
		specName, levelLabel, rod, reel, lineID, rigName string
		attempts, landed, unhooks, missed, trophies      int
		cents                                            int64
	}{}
	trollStats := map[string]*struct {
		mode, rigName, bait                     string
		attempts, missed, unhooks, landed, trph int
		cents                                   int64
		spp                                     map[string]int
	}{}
	baitStats := map[string]*struct {
		attempts, missed, unhooks, landed, trophies int
		cents                                       int64
		spp                                         map[string]int
	}{}
	spotStats := map[string]*struct {
		targetFish                                  string
		attempts, landed, targetHits, bycatch, trph int
		spp                                         map[string]int
	}{}
	speciesStats := map[string]*struct {
		cnt, chat, troph, stroph, l30Troph, l30Stroph int
		minKg, maxKg                                  float64
		cents                                         int64
		baits                                         map[string]int
	}{}

	var csvCatches strings.Builder
	csvCatches.WriteString("charakter;spezialisierung;level;premium;boot_schleppen;tag;uhrzeit;spot;tiefe_m;zielfisch_spot;montage;rute;rolle;schnur;koeder;fischart_key;fischart_de;gewicht_kg;grade;zielfisch_treffer;status;erloes_silber;xp\n")

	startUnix := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(2026123131))

	for cIdx, ch := range chars {
		uid := int64(994000 + cIdx + 1)
		mem := 0
		if ch.premium {
			mem = 2
		}
		_, _ = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold, membership) VALUES (?, ?, ?, 5000000, 0, ?)`,
			uid, ch.id, ch.level, mem)

		seenGear := map[string]bool{}
		var shopGearC int64
		for _, rg := range ch.rigs {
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

		cs := charSummary{id: ch.id, specName: ch.specName, level: ch.level, premium: ch.premium, usesBoat: ch.usesBoat, shopGearC: shopGearC}
		if ch.usesBoat {
			bc := boatTicketCents * 8
			if ch.premium {
				bc = int64(applyPremiumShopSilver(uint64(bc), true))
			}
			cs.boatCostC = bc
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
				ts := startUnix.Add(time.Duration((day-1)*24+slot*2) * time.Hour)
				rg := ch.rigs[(day+slot+cIdx)%len(ch.rigs)]
				bait := rg.baits[(day*3+slot)%len(rg.baits)]

				isTrolling := ch.usesBoat && rg.canTroll && (slot%3 == 0)
				sp := spots[(day*10+slot+cIdx)%len(spots)]
				lureAction := rg.lureAction
				if isTrolling {
					sp = boatTrollingSpots[(day+slot)%len(boatTrollingSpots)]
					lureAction = "trolling"
					cs.boatCasts++
				}

				cs.attempts++
				setupKey := fmt.Sprintf("%s|L%d|%s", ch.specName, ch.level, rg.name)
				su := setupStats[setupKey]
				if su == nil {
					su = &struct {
						specName, levelLabel, rod, reel, lineID, rigName string
						attempts, landed, unhooks, missed, trophies      int
						cents                                            int64
					}{specName: ch.specName, levelLabel: fmt.Sprintf("Lvl %d", ch.level), rod: rg.rod, reel: rg.reel, lineID: rg.lineID, rigName: rg.name}
					setupStats[setupKey] = su
				}
				su.attempts++

				bs := baitStats[bait]
				if bs == nil {
					bs = &struct {
						attempts, missed, unhooks, landed, trophies int
						cents                                       int64
						spp                                         map[string]int
					}{spp: map[string]int{}}
					baitStats[bait] = bs
				}
				bs.attempts++

				var tStat *struct {
					mode, rigName, bait                     string
					attempts, missed, unhooks, landed, trph int
					cents                                   int64
					spp                                     map[string]int
				}
				if rg.specGroup == "Spinning" {
					modeLabel := "Ufer-Spinnfischen"
					if isTrolling {
						modeLabel = "Boot-Schleppangeln"
					}
					tKey := modeLabel + "|" + rg.name + "|" + bait
					tStat = trollStats[tKey]
					if tStat == nil {
						tStat = &struct {
							mode, rigName, bait                     string
							attempts, missed, unhooks, landed, trph int
							cents                                   int64
							spp                                     map[string]int
						}{mode: modeLabel, rigName: rg.name, bait: bait, spp: map[string]int{}}
						trollStats[tKey] = tStat
					}
					tStat.attempts++
				}

				ssSpot := spotStats[sp.label]
				if ssSpot == nil {
					ssSpot = &struct {
						targetFish                                  string
						attempts, landed, targetHits, bycatch, trph int
						spp                                         map[string]int
					}{targetFish: sp.targetFish, spp: map[string]int{}}
					spotStats[sp.label] = ssSpot
				}
				ssSpot.attempts++

				unitCost := int64(25)
				if rg.lureBait {
					unitCost = 0
				}
				if ch.premium {
					unitCost = int64(applyPremiumShopSilver(uint64(unitCost), true))
				}
				cs.baitCostC += unitCost

				st := &FishState{
					Loc:        elkAlias,
					RigType:    rg.rigType,
					HasCastPos: true,
					CastPosX:   sp.mapX * 5,
					CastPosZ:   sp.mapZ * 5,
					DepthCM:    int64(sp.depthM * 100),
					LureAction: lureAction,
					LureLayer:  0.5,
				}
				if rg.rigType == 1 || rg.rigType == 2 || rg.rigType == 3 || rg.rigType == 21 || rg.rigType == 4 {
					st.LureLayer = 0.8
				} else if rg.rigType >= 12 {
					st.LureLayer = 0.93
				}

				if rng.Float64() >= srv.biteProbabilityGate(st) {
					cs.missedBites++
					su.missed++
					bs.missed++
					if tStat != nil {
						tStat.missed++
					}
					continue
				}

				fctx := fishRollContext{
					loc:        elkAlias,
					x:          sp.mapX * 5,
					z:          sp.mapZ * 5,
					hasPos:     true,
					now:        ts,
					uid:        uid,
					baits:      []string{bait},
					depthCM:    int64(sp.depthM * 100),
					rigType:    rg.rigType,
					lureBait:   rg.lureBait,
					lureAction: lureAction,
					lureLayer:  st.LureLayer,
					onBoat:     isTrolling,
					boatKnown:  true,
					cache:      newFishingRollCache(),
					audit:      &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(elkAlias, bait, 0, ch.bonus, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					cs.missedBites++
					su.missed++
					bs.missed++
					if tStat != nil {
						tStat.missed++
					}
					continue
				}

				unhookP := 0.065
				if ch.level >= 30 {
					unhookP = 0.028
				}
				if rg.lureBait {
					unhookP += 0.015
				}
				if rng.Float64() < unhookP {
					cs.unhooks++
					su.unhooks++
					bs.unhooks++
					if tStat != nil {
						tStat.unhooks++
					}
					continue
				}

				weightKg := float64(f.WeightG) / 1000.0
				if weightKg > ch.lineCap*2.2 {
					cs.lineBreaks++
					continue
				}

				entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
				baseCents := marketPriceCentsForMap(entry, float64(ts.Unix()), elkAlias)
				saleCents := applyPremiumFishMarketSilver(baseCents, ch.premium)
				xp := int64(f.WeightG/12) + 15
				if ch.premium {
					xp = int64(float64(xp) * 1.5)
				}

				cs.landed++
				cs.marketCents += saleCents
				cs.totalXP += xp
				su.landed++
				su.cents += saleCents
				if f.Grade == 3 {
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
					if tStat != nil {
						tStat.trph++
					}
				} else if f.Grade >= 4 {
					cs.superTroph++
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
					if tStat != nil {
						tStat.trph++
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
				if tStat != nil {
					tStat.landed++
					tStat.cents += saleCents
					tStat.spp[f.Species]++
				}

				spSt := speciesStats[f.Species]
				if spSt == nil {
					spSt = &struct {
						cnt, chat, troph, stroph, l30Troph, l30Stroph int
						minKg, maxKg                                  float64
						cents                                         int64
						baits                                         map[string]int
					}{minKg: weightKg, baits: map[string]int{}}
					speciesStats[f.Species] = spSt
				}
				spSt.cnt++
				if f.Grade == 2 {
					spSt.chat++
				} else if f.Grade == 3 {
					spSt.troph++
					if ch.level >= 30 {
						spSt.l30Troph++
					}
				} else if f.Grade >= 4 {
					spSt.stroph++
					if ch.level >= 30 {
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

				landedList = append(landedList, localCatch{species: f.Species, weightG: f.WeightG, cents: saleCents})
				csvCatches.WriteString(fmt.Sprintf("%s;%s;%d;%t;%t;%d;%s;%s;%.1f;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%t;Gelandet;%.2f;%d\n",
					ch.id, ch.specName, ch.level, ch.premium, isTrolling, day, ts.Format("15:04"), sp.label, sp.depthM, labelFish(sp.targetFish),
					rg.name, rg.rod, rg.reel, rg.lineID, labelItem(bait), f.Species, labelFish(f.Species), weightKg, f.Grade,
					isTarget, float64(saleCents)/100.0, xp))
			}
		}

		rawCafe, _ := srv.cafeTemplates(ctx, elkAlias, startUnix.Unix())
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

		repBase := int64(float64(cs.landed) * 18.0)
		if ch.level >= 30 {
			repBase = int64(float64(cs.landed) * 32.0)
		}
		if ch.premium {
			repBase = int64(applyPremiumWorkshopMult(float64(repBase), true))
		}
		cs.repairCostC = repBase
		cs.netCents = cs.marketCents + cs.cafeCents - cs.shopGearC - cs.boatCostC - cs.baitCostC - cs.repairCostC
		charSummaries = append(charSummaries, cs)
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	if err := os.WriteFile(filepath.Join(outDir, "AP15_03_ELK_LAKE_FAENGE.csv"), []byte(csvCatches.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	var csvChar strings.Builder
	csvChar.WriteString("charakter;spezialisierung;level;premium;boot_auswuerfe;versuche;fehlbisse;ausschlitzer;schnurbrueche;gelandet;zielfisch_treffer;beifang;trophies;supertrophies;fischmarkt_s;cafe_s;shop_ausruestung_s;boote_s;koeder_s;reparatur_s;reingewinn_s;xp\n")
	for _, cs := range charSummaries {
		csvChar.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f;%d\n",
			cs.id, cs.specName, cs.level, cs.premium, cs.boatCasts, cs.attempts, cs.missedBites, cs.unhooks, cs.lineBreaks,
			cs.landed, cs.targetHits, cs.bycatch, cs.trophies, cs.superTroph,
			float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, float64(cs.boatCostC)/100.0, float64(cs.baitCostC)/100.0,
			float64(cs.repairCostC)/100.0, float64(cs.netCents)/100.0, cs.totalXP))
	}
	if err := os.WriteFile(filepath.Join(outDir, "AP15_03_ELK_LAKE_CHARAKTERE.csv"), []byte(csvChar.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	var md strings.Builder
	md.WriteString("# AP15 – Gewässer 2: Elk Lake / Älgsjön (`level_019_american_pond`) – Vollanalyse (16 Charaktere × 40 Tage)\n\n")
	md.WriteString("- **Testumfang:** `16` strikt getrennte Charaktere (`Posenangler`, `Grundangler`, `Spinnangler`, `Allrounder` × `Lvl 1` & `Lvl 30` × `Ohne/Mit Premium`), je `40` In-Game-Tage (`400` Auswürfe = `6.400` Auswürfe gesamt) mit **ausschließlich gewässerspezifischen Elk-Lake-Ködern** (kein Maiskorn) inkl. **Boot & Schleppangeln** (`ticket_boat_losinoe_120`).\n")
	md.WriteString("- **Detail-CSVs:** `reports/ap15/AP15_03_ELK_LAKE_CHARAKTERE.csv` & `reports/ap15/AP15_03_ELK_LAKE_FAENGE.csv`\n\n")

	md.WriteString("## 1. Wirtschafts- & Fangvergleich aller 16 Charaktere (Ohne vs. Mit Premium)\n\n")
	md.WriteString("| Charakter | Spezialisierung | Lvl | Prem | Boot-Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Boot+Köder+Rep (S.) | Reingewinn (S.) | XP |\n")
	md.WriteString("|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, cs := range charSummaries {
		premStr := "Nein"
		if cs.premium {
			premStr = "Ja"
		}
		varCosts := float64(cs.boatCostC+cs.baitCostC+cs.repairCostC) / 100.0
		md.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s | %d | %d | %d | %d | %d | %d (%d) | %.2f | %.2f | %.2f | %.2f | **%.2f** | %d |\n",
			cs.id, cs.specName, cs.level, premStr, cs.boatCasts, cs.missedBites, cs.unhooks, cs.lineBreaks, cs.landed,
			cs.trophies, cs.superTroph, float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, varCosts, float64(cs.netCents)/100.0, cs.totalXP))
	}

	md.WriteString("\n## 2. Einzelauswertung nach Spezialisierung & eingesetzten Setups\n\n")
	for _, spec := range []string{"Posenangler", "Grundangler", "Spinnangler", "Allrounder"} {
		md.WriteString(fmt.Sprintf("### 2.%s %s\n\n", map[string]string{"Posenangler": "1", "Grundangler": "2", "Spinnangler": "3", "Allrounder": "4"}[spec], spec))
		md.WriteString("| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) |\n")
		md.WriteString("|---|---|---|---|---|---:|---:|---:|---:|---:|---:|\n")
		var sk []string
		for k, v := range setupStats {
			if v.specName == spec {
				sk = append(sk, k)
			}
		}
		sort.Strings(sk)
		for _, k := range sk {
			v := setupStats[k]
			reelStr := v.reel
			if reelStr == "" {
				reelStr = "- (Stippe)"
			}
			md.WriteString(fmt.Sprintf("| %s | %s | `%s` | `%s` | `%s` | %d | %d | %d | %d | %d | %.2f |\n",
				v.levelLabel, v.rigName, v.rod, reelStr, v.lineID, v.attempts, v.missed, v.unhooks, v.landed, v.trophies, float64(v.cents)/100.0))
		}
		md.WriteString("\n")
	}

	md.WriteString("## 3. Boot- & Schleppangeln vs. Ufer-Spinnfischen\n\n")
	md.WriteString("| Modus | Montage | Köder | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) | Top-Fischarten |\n")
	md.WriteString("|---|---|---|---:|---:|---:|---:|---:|---:|---|\n")
	var tk []string
	for k := range trollStats {
		tk = append(tk, k)
	}
	sort.Strings(tk)
	for _, k := range tk {
		ts := trollStats[k]
		type kv struct {
			k string
			v int
		}
		var list []kv
		for fk, cnt := range ts.spp {
			list = append(list, kv{fk, cnt})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
		var tops []string
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		md.WriteString(fmt.Sprintf("| %s | %s | %s (`%s`) | %d | %d | %d | %d | %d | %.2f | %s |\n",
			ts.mode, ts.rigName, labelItem(ts.bait), ts.bait, ts.attempts, ts.missed, ts.unhooks, ts.landed, ts.trph, float64(ts.cents)/100.0, strings.Join(tops, ", ")))
	}

	md.WriteString("\n## 4. Ehrenfischer-Check am Elk Lake (alle 19 Arten)\n\n")
	md.WriteString("| Nr. | Art | Ehrenfischer-Pflicht | Gesamt-Fänge | Trophies gesamt | Lvl-30 Trophies | Trophy-Quote | Status | Top-Köder |\n")
	md.WriteString("|---:|---|:---:|---:|---:|---:|---:|:---:|---|\n")
	for idx, fk := range officialSpecies {
		st := speciesStats[fk]
		cnt, tr, l30t := 0, 0, 0
		topBait := "-"
		if st != nil {
			cnt, tr, l30t = st.cnt, st.troph+st.stroph, st.l30Troph+st.l30Stroph
			bestB, bestC := "", 0
			for bk, bc := range st.baits {
				if bc > bestC {
					bestB, bestC = bk, bc
				}
			}
			if bestB != "" {
				topBait = fmt.Sprintf("%s (%d)", labelItem(bestB), bestC)
			}
		}
		trPct := 0.0
		if cnt > 0 {
			trPct = float64(tr) * 100.0 / float64(cnt)
		}
		pflicht := "Nein"
		if ehrenfischerSet[fk] {
			pflicht = "**Ja (Ehrenfischer)**"
		}
		status := "❌ Fehlt"
		if l30t > 0 {
			status = "✅ Lvl-30 Trophy"
		} else if tr > 0 {
			status = "✅ Trophy (Lvl 1)"
		} else if cnt > 0 {
			status = "⚠️ Nur Normal"
		}
		md.WriteString(fmt.Sprintf("| %d | %s (`%s`) | %s | %d | %d | %d | %.2f%% | %s | %s |\n",
			idx+1, labelFish(fk), fk, pflicht, cnt, tr, l30t, trPct, status, topBait))
	}

	md.WriteString("\n## 5. Fisch × Köder-Matrix\n\n")
	md.WriteString("| Köder | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Fangquote | Trophies | Erlös (S.) | Häufigste Fische |\n")
	md.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---|\n")
	var bKeys []string
	for k := range baitStats {
		bKeys = append(bKeys, k)
	}
	sort.Slice(bKeys, func(i, j int) bool { return baitStats[bKeys[i]].landed > baitStats[bKeys[j]].landed })
	for _, k := range bKeys {
		bs := baitStats[k]
		rate := 0.0
		if bs.attempts > 0 {
			rate = float64(bs.landed) * 100.0 / float64(bs.attempts)
		}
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
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		md.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d | %d | %d | %.1f%% | %d | %.2f | %s |\n",
			labelItem(k), k, bs.attempts, bs.missed, bs.unhooks, bs.landed, rate, bs.trophies, float64(bs.cents)/100.0, strings.Join(tops, ", ")))
	}

	md.WriteString("\n## 6. Spot-Trefferquote vs. Beifang an allen Elk-Lake-Spots\n\n")
	md.WriteString("| Spot | Ausgewiesener Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Trefferquote | Beifang | Trophies | Top-Fänge am Spot |\n")
	md.WriteString("|---|---|---:|---:|---:|---:|---:|---:|---|\n")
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
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		md.WriteString(fmt.Sprintf("| %s | %s | %d | %d | %d | %.1f%% | %d | %d | %s |\n",
			sp.label, labelFish(sp.targetFish), ss.attempts, ss.landed, ss.targetHits, tPct, ss.bycatch, ss.trph, strings.Join(tops, ", ")))
	}

	md.WriteString("\n## 7. Ausführliche Analyse & Verbesserungsvorschläge (Elk Lake / Älgsjön)\n\n")
	md.WriteString("1. **Köderwahl & Fehlbisse:** Mit ausschließlich gewässerspezifischen Elk-Lake-Ködern (ohne Maiskorn) zeigen sich die realen Stärken und eventuelle Köder-Blocks (`crawfish_meat`, `black_leech`, `baitfrog`, `bluegill_lf`).\n")
	md.WriteString("2. **Ehrenfischer & seltene Arten:** Prüfung von `Amerikanischer Maifisch (g_shad)` (Pflichtart) und `Alligatorhecht (agar)` (136:109).\n")
	md.WriteString("3. **Bootsticket (`ticket_boat_losinoe_120`):** Aktuell `660 S.` je 5-Tage-Ticket (wie Nordmeer) – für ein Level-1-Gewässer unrealistisch teuer; sollte auf `10–15 S.` gesenkt werden.\n")

	if err := os.WriteFile(filepath.Join(outDir, "AP15_03_ELK_LAKE_BERICHT.md"), []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP15 Elk Lake V2 complete: 16 chars, 6400 casts, species=%d", len(speciesStats))
}

func TestAP15_ElkLake_SpeciesAndTrophyAuditSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap15_elk_trophy_audit.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap15_elk_trophy_audit"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const elkAlias = "level_019_american_pond"
	const elkLoc = "埃尔克湖"
	const uid = int64(994999)
	_, _ = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold, membership) VALUES (?, 'AP15_Elk_Audit', 30, 500000, 0, 2)`, uid)

	fishDE := i18n.FishNames("de")
	labelFish := func(fk string) string {
		if n := strings.TrimSpace(fishDE[fk]); n != "" {
			return n
		}
		return fk
	}

	ehrenSet := map[string]bool{}
	for _, cell := range trophyFishWhitelist[elkAlias] {
		ehrenSet[cell.key] = true
	}

	type spRow struct {
		key        string
		locCatches int
	}
	var species []spRow
	var totalLocCatches int
	rSp, err := db.SQL.QueryContext(ctx, `SELECT fish_key, catches FROM loc_fish WHERE loc=? ORDER BY catches DESC`, elkLoc)
	if err != nil {
		t.Fatal(err)
	}
	for rSp.Next() {
		var s spRow
		if err := rSp.Scan(&s.key, &s.locCatches); err != nil {
			t.Fatal(err)
		}
		totalLocCatches += s.locCatches
		species = append(species, s)
	}
	rSp.Close()

	// 1. Ungefilterte Fangverteilung über 3.000 reale Auswürfe (Ufer + Pose + Grund + Spinn)
	unforcedCounts := map[string]int{}
	unforcedTotal := 0
	testBaits := []struct {
		rigType    int64
		lureBait   bool
		lureAction string
		bait       string
	}{
		{1, false, "", "worm_01"},
		{1, false, "", "maggot"},
		{1, false, "", "cricket"},
		{1, false, "", "bloodworm"},
		{12, false, "bottom_motionless", "fish_pieces"},
		{12, false, "bottom_motionless", "baitfrog"},
		{6, true, "jig", "softplastic_m_1333"},
		{5, true, "steady", "shad_2571"},
		{5, true, "steady", "spinnerbaits_2228"},
		{5, true, "steady", "spoon_lures_1793"},
	}
	ts := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 3000; i++ {
		tb := testBaits[i%len(testBaits)]
		fctx := fishRollContext{
			loc:        elkAlias,
			x:          110 * 5,
			z:          95 * 5,
			hasPos:     true,
			now:        ts.Add(time.Duration(i) * time.Minute),
			uid:        uid,
			baits:      []string{tb.bait},
			depthCM:    240,
			rigType:    tb.rigType,
			lureBait:   tb.lureBait,
			lureAction: tb.lureAction,
			lureLayer:  0.7,
			cache:      newFishingRollCache(),
			audit:      &fishRollAudit{},
		}
		f := srv.rollFishFromDBWithRules(elkAlias, tb.bait, 0, fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}, fctx)
		if f != nil && f.Species != "" && f.WeightG > 0 {
			unforcedCounts[f.Species]++
			unforcedTotal++
		}
	}

	// 2. Exakte Trophy- & Super-Trophy-Chance pro Art (1.000 reale Gewichts-/Grade-Rolls pro Art)
	var csvBuf strings.Builder
	csvBuf.WriteString("fischart_key;fischart_de;ehrenfischer;loc_fish_anteil_pct;realer_fanganteil_pct;db_catches;db_trophy_cnt;db_super_cnt;trophy_schwelle_g;rolls;trophies_l30;supertrophies_l30;trophy_chance_l30_pct;supertrophy_chance_l30_pct\n")

	var md strings.Builder
	md.WriteString("# AP15 – Elk Lake (`level_019_american_pond`): Artenanteil & Trophy-Chancen aller 19 Arten\n\n")
	md.WriteString("- **Testumfang:** `3.000` reale freie Auswürfe (Artenverteilung) + **`1.000` gezielte Gewichts-/Grade-Rolls pro Art** (`19.000` Rolls auf Level 30) zur exakten Messung der Trophy- und Super-Trophy-Chancen.\n")
	md.WriteString("- **Detail-CSV:** `reports/ap15/AP15_03_ELK_LAKE_ARTEN_UND_TROPHY_CHANCEN.csv`\n\n")
	md.WriteString("| Nr. | Art | Ehrenfischer | `loc_fish` Anteil | Realer Fanganteil | `species_grade` (Trophy / ST) | Trophy ab | Trophy-Chance (Lvl 30) | Super-Trophy-Chance | Bewertung |\n")
	md.WriteString("|---:|---|:---:|---:|---:|:---:|---:|---:|---:|---|\n")

	for idx, sp := range species {
		var dbCat, dbTroph, dbSuper int
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(catches,0), COALESCE(trophy,0), COALESCE(super,0) FROM species_grade WHERE fish_key=?`, sp.key).Scan(&dbCat, &dbTroph, &dbSuper)
		_, trG, _ := db.GradeLines(ctx, sp.key)
		trGram := int64(0)
		if trG != nil {
			trGram = *trG
		}

		trCnt, stCnt := 0, 0
		const nRolls = 1000
		for r := 0; r < nRolls; r++ {
			fctx := fishRollContext{
				loc:           elkAlias,
				x:             110 * 5,
				z:             95 * 5,
				hasPos:        true,
				now:           ts.Add(time.Duration(r) * time.Minute),
				uid:           uid,
				baits:         []string{"worm_01"},
				depthCM:       240,
				rigType:       1,
				lureLayer:     0.7,
				forcedSpecies: sp.key,
				cache:         newFishingRollCache(),
				audit:         &fishRollAudit{},
			}
			f := srv.rollFishFromDBWithRules(elkAlias, "worm_01", 0, fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}, fctx)
			if f != nil {
				if f.Grade == 3 {
					trCnt++
				} else if f.Grade >= 4 {
					stCnt++
				}
			}
		}

		locPct := float64(sp.locCatches) * 100.0 / float64(totalLocCatches)
		realPct := 0.0
		if unforcedTotal > 0 {
			realPct = float64(unforcedCounts[sp.key]) * 100.0 / float64(unforcedTotal)
		}
		trPct := float64(trCnt+stCnt) * 100.0 / float64(nRolls)
		stPct := float64(stCnt) * 100.0 / float64(nRolls)

		ehren := "Nein"
		if ehrenSet[sp.key] {
			ehren = "**Ja**"
		}
		note := "✅ OK"
		if trCnt+stCnt == 0 {
			note = "❌ 0 % Trophy in DB/Grade"
		} else if realPct == 0 {
			note = "⚠️ Trophy da, aber 0 % Fanganteil!"
		} else if ehrenSet[sp.key] && realPct < 1.0 {
			note = "⚠️ Sehr selten im Gewässer (<1%)"
		}

		md.WriteString(fmt.Sprintf("| %d | %s (`%s`) | %s | %.2f%% | %.2f%% | %d / %d | %d g | **%.1f%%** | %.1f%% | %s |\n",
			idx+1, labelFish(sp.key), sp.key, ehren, locPct, realPct, dbTroph, dbSuper, trGram, trPct, stPct, note))

		csvBuf.WriteString(fmt.Sprintf("%s;%s;%t;%.2f;%.2f;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f\n",
			sp.key, labelFish(sp.key), ehrenSet[sp.key], locPct, realPct, dbCat, dbTroph, dbSuper, trGram, nRolls, trCnt, stCnt, trPct, stPct))
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	if err := os.WriteFile(filepath.Join(outDir, "AP15_03_ELK_LAKE_ARTEN_UND_TROPHY_CHANCEN.csv"), []byte(csvBuf.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "AP15_03_ELK_LAKE_ARTEN_UND_TROPHY_CHANCEN.md"), []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP15 Elk Lake Species & Trophy Audit complete: %d species, %d unforced catches", len(species), unforcedTotal)
}
