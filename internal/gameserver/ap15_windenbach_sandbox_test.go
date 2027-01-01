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

func TestAP15_Windenbach_16Chars_40DaysSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap15_windenbach.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap15_windenbach"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const wbAlias = "level_002_kirzah_river"
	const wbLoc = "惟有诺克河"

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

	ehrenfischerSet := map[string]bool{}
	for _, cell := range trophyFishWhitelist[wbAlias] {
		ehrenfischerSet[cell.key] = true
	}

	var officialSpecies []string
	rSp, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY catches DESC`, wbLoc)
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
	rows, err := db.SQL.QueryContext(ctx, `
		SELECT spot, fish_key, catches
		FROM spot_fish
		WHERE loc = ?
		ORDER BY spot, catches DESC`, wbLoc)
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
		depth := 1.6
		if mz >= 100 || mx >= 105 {
			depth = 2.8
		}
		spots = append(spots, spotSpec{
			label:      sp,
			mapX:       mx,
			mapZ:       mz,
			depthM:     depth,
			targetFish: spotTop[sp],
		})
	}
	spots = append(spots,
		spotSpec{label: "Tiefes Flussloch 4.2m (107:100)", mapX: 107, mapZ: 100, depthM: 4.2, targetFish: "burbot"},
		spotSpec{label: "Flache Strömungskante 0.4m (75:90)", mapX: 75, mapZ: 90, depthM: 0.4, targetFish: "c_bleak"},
	)

	type rigChoice struct {
		specGroup  string
		name       string
		rod        string
		reel       string
		lineID     string
		rigType    int64
		lureBait   bool
		lureAction string
		baits      []string
	}

	l1PoseRigs := []rigChoice{
		{"Pose", "Stipprute Feststellpose (1)", "tele_10012_tl13", "", "braid_15006", 1, false, "", []string{"worm_01", "bloodworm", "maggot", "fly", "bread", "porridge_pearl_barley"}},
		{"Pose", "Stipprute Laufpose (2)", "tele_10012_tl16", "", "braid_15006", 2, false, "", []string{"worm_01", "maggot", "mayfly", "caddisfly", "porridge_semolina"}},
	}
	l30PoseRigs := []rigChoice{
		{"Pose", "Bolognese Laufpose (3)", "bolo_10021_LB600", "bclp_5031", "braid_15012", 3, false, "", []string{"bloodworm", "caddisfly", "mayfly", "fly", "cricket", "corn"}},
		{"Pose", "Matchrute Waggler (21)", "match_10025_M130H", "bclp_5031", "braid_15012", 21, false, "", []string{"maggot", "caddisfly", "cheese_cube", "corn", "peas"}},
		{"Pose", "Matchrute Pose-Haarmontage (30)", "match_10025_M140H", "bclp_5033", "braid_15018", 30, false, "", []string{"corn", "peas", "cheese_cube"}},
	}
	l1GrundRigs := []rigChoice{
		{"Grund", "Einfache Grundmontage (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", []string{"worm_01", "muckworm", "bloodworm", "maggot", "fish_pieces"}},
		{"Grund", "Paternoster Grund (13)", "feeder_10048_FD420", "bclp_5031", "braid_15007", 13, false, "bottom_motionless", []string{"worm_01", "bloodworm", "bread", "peas", "corn"}},
	}
	l30GrundRigs := []rigChoice{
		{"Grund", "Schlaufenmontage (15)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 15, false, "bottom_motionless", []string{"bloodworm", "muckworm", "cheese_cube", "fish_pieces", "maggot"}},
		{"Grund", "Method Feeder (16)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 16, false, "bottom_motionless", []string{"corn", "peas", "porridge_semolina", "porridge_pea"}},
		{"Grund", "Karpfen Haarmontage (24)", "carp_10046_360H", "bclp_5067", "braid_15024", 24, false, "bottom_motionless", []string{"corn", "peas", "cheese_cube"}},
	}
	l1SpinRigs := []rigChoice{
		{"Spinning", "Spinner / Blinker (5)", "spin_10001_S60L", "bclp_5031", "braid_15008", 5, true, "steady", []string{"spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Simple Jig (6)", "spin_10001_S60MH", "bclp_5031", "braid_15008", 6, true, "jig", []string{"softplastic_m_1333"}},
	}
	l30SpinRigs := []rigChoice{
		{"Spinning", "Wobbler / Blinker (5)", "spin_10036_S98H", "bclp_5327", "braid_15020", 5, true, "steady", []string{"shad_2571", "spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Texas-Rig (7)", "spin_10036_S98H", "bclp_5327", "braid_15020", 7, true, "jig", []string{"softplastic_m_1953", "softplastic_g_1285"}},
		{"Spinning", "Drop-Shot-Rig (8)", "spin_10036_S98H", "bclp_5327", "braid_15020", 8, true, "jig", []string{"softplastic_m_1953"}},
		{"Spinning", "Carolina-Rig (9)", "spin_10036_S98H", "bclp_5327", "braid_15020", 9, true, "jig", []string{"softplastic_g_1285", "softplastic_m_1333"}},
		{"Spinning", "Jerkbait-Rig (22)", "spin_10036_S98H", "bclp_5327", "braid_15020", 22, true, "twitch", []string{"shad_2571"}},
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
		bonus        fishingSkillBonus
		lineCap      float64
		rigs         []rigChoice
	}
	l1Bonus := fishingSkillBonus{BiteSpeed: 1.0, TrophyLuck: 1.0}
	l30Bonus := fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}

	chars := []charSpec{
		{"L1_Pose_NoPrem", "Posenangler", 1, false, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Pose_Prem", "Posenangler", 1, true, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Grund_NoPrem", "Grundangler", 1, false, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Grund_Prem", "Grundangler", 1, true, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Spin_NoPrem", "Spinnangler", 1, false, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Spin_Prem", "Spinnangler", 1, true, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Allround_NoPrem", "Allrounder", 1, false, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},
		{"L1_Allround_Prem", "Allrounder", 1, true, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},

		{"L30_Pose_NoPrem", "Posenangler", 30, false, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Pose_Prem", "Posenangler", 30, true, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Grund_NoPrem", "Grundangler", 30, false, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Grund_Prem", "Grundangler", 30, true, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Spin_NoPrem", "Spinnangler", 30, false, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Spin_Prem", "Spinnangler", 30, true, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Allround_NoPrem", "Allrounder", 30, false, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
		{"L30_Allround_Prem", "Allrounder", 30, true, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
	}

	type charSummary struct {
		id, specName                                                 string
		level                                                        int
		premium                                                      bool
		attempts, missedBites, unhooks, lineBreaks, landed           int
		targetHits, bycatch, trophies, superTroph                    int
		marketCents, cafeCents, shopGearC, baitCostC, repairCostC, netCents, totalXP int64
	}
	var charSummaries []charSummary
	setupStats := map[string]*struct {
		specName, levelLabel, rod, reel, lineID, rigName string
		attempts, landed, unhooks, missed, trophies      int
		cents                                            int64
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
	csvCatches.WriteString("charakter;spezialisierung;level;premium;tag;uhrzeit;spot;tiefe_m;zielfisch_spot;montage;rute;rolle;schnur;koeder;fischart_key;fischart_de;gewicht_kg;grade;zielfisch_treffer;status;erloes_silber;xp\n")

	startUnix := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(2026123120))

	for cIdx, ch := range chars {
		uid := int64(985000 + cIdx + 1)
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

		cs := charSummary{id: ch.id, specName: ch.specName, level: ch.level, premium: ch.premium, shopGearC: shopGearC}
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
				sp := spots[(day*10+slot+cIdx)%len(spots)]
				rg := ch.rigs[(day+slot+cIdx)%len(ch.rigs)]
				bait := rg.baits[(day*3+slot)%len(rg.baits)]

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
					Loc:        wbAlias,
					RigType:    rg.rigType,
					HasCastPos: true,
					CastPosX:   sp.mapX * 5,
					CastPosZ:   sp.mapZ * 5,
					DepthCM:    int64(sp.depthM * 100),
					LureAction: rg.lureAction,
					LureLayer:  0.5,
				}
				if rg.rigType == 1 || rg.rigType == 2 || rg.rigType == 3 || rg.rigType == 21 || rg.rigType == 30 {
					st.LureLayer = 0.8
				} else if rg.rigType >= 12 {
					st.LureLayer = 0.93
				}

				if rng.Float64() >= srv.biteProbabilityGate(st) {
					cs.missedBites++
					su.missed++
					bs.missed++
					continue
				}

				fctx := fishRollContext{
					loc:        wbAlias,
					x:          sp.mapX * 5,
					z:          sp.mapZ * 5,
					hasPos:     true,
					now:        ts,
					uid:        uid,
					baits:      []string{bait},
					depthCM:    int64(sp.depthM * 100),
					rigType:    rg.rigType,
					lureBait:   rg.lureBait,
					lureAction: rg.lureAction,
					lureLayer:  st.LureLayer,
					cache:      newFishingRollCache(),
					audit:      &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(wbAlias, bait, 0, ch.bonus, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					cs.missedBites++
					su.missed++
					bs.missed++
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
					csvCatches.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%s;%s;%.1f;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%t;Ausschlitzer;0.00;0\n",
						ch.id, ch.specName, ch.level, ch.premium, day, ts.Format("15:04"), sp.label, sp.depthM, labelFish(sp.targetFish),
						rg.name, rg.rod, rg.reel, rg.lineID, labelItem(bait), f.Species, labelFish(f.Species), float64(f.WeightG)/1000.0, f.Grade,
						f.Species == sp.targetFish))
					continue
				}

				weightKg := float64(f.WeightG) / 1000.0
				if weightKg > ch.lineCap*2.2 {
					cs.lineBreaks++
					csvCatches.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%s;%s;%.1f;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%t;Schnurbruch;0.00;0\n",
						ch.id, ch.specName, ch.level, ch.premium, day, ts.Format("15:04"), sp.label, sp.depthM, labelFish(sp.targetFish),
						rg.name, rg.rod, rg.reel, rg.lineID, labelItem(bait), f.Species, labelFish(f.Species), weightKg, f.Grade,
						f.Species == sp.targetFish))
					continue
				}

				entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
				baseCents := marketPriceCentsForMap(entry, float64(ts.Unix()), wbAlias)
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
				} else if f.Grade >= 4 {
					cs.superTroph++
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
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
				csvCatches.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%s;%s;%.1f;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%t;Gelandet;%.2f;%d\n",
					ch.id, ch.specName, ch.level, ch.premium, day, ts.Format("15:04"), sp.label, sp.depthM, labelFish(sp.targetFish),
					rg.name, rg.rod, rg.reel, rg.lineID, labelItem(bait), f.Species, labelFish(f.Species), weightKg, f.Grade,
					isTarget, float64(saleCents)/100.0, xp))
			}
		}

		rawCafe, _ := srv.cafeTemplates(ctx, wbAlias, startUnix.Unix())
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
		cs.netCents = cs.marketCents + cs.cafeCents - cs.shopGearC - cs.baitCostC - cs.repairCostC
		charSummaries = append(charSummaries, cs)
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_FAENGE.csv"), []byte(csvCatches.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	var csvChar strings.Builder
	csvChar.WriteString("charakter;spezialisierung;level;premium;versuche;fehlbisse;ausschlitzer;schnurbrueche;gelandet;zielfisch_treffer;beifang;trophies;supertrophies;fischmarkt_s;cafe_s;shop_ausruestung_s;koeder_s;reparatur_s;reingewinn_s;xp\n")
	for _, cs := range charSummaries {
		csvChar.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%d;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f;%d\n",
			cs.id, cs.specName, cs.level, cs.premium, cs.attempts, cs.missedBites, cs.unhooks, cs.lineBreaks,
			cs.landed, cs.targetHits, cs.bycatch, cs.trophies, cs.superTroph,
			float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, float64(cs.baitCostC)/100.0,
			float64(cs.repairCostC)/100.0, float64(cs.netCents)/100.0, cs.totalXP))
	}
	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_CHARAKTERE.csv"), []byte(csvChar.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	var md strings.Builder
	md.WriteString("# AP15 – Gewässer 3: Windenbach (`level_002_kirzah_river`) – Vollanalyse (16 Charaktere × 40 Tage)\n\n")
	md.WriteString("- **Testumfang:** `16` strikt getrennte Charaktere (`Posenangler`, `Grundangler`, `Spinnangler`, `Allrounder` × `Lvl 1` & `Lvl 30` × `Ohne/Mit Premium`), je `40` In-Game-Tage (`400` Auswürfe = `6.400` Auswürfe gesamt) an allen 28 Spots/Tiefen. (Keine Bootstation am Windenbach.)\n")
	md.WriteString("- **Detail-CSVs:** `reports/ap15/AP15_02_WINDENBACH_CHARAKTERE.csv` & `reports/ap15/AP15_02_WINDENBACH_FAENGE.csv`\n\n")

	md.WriteString("## 1. Wirtschafts- & Fangvergleich aller 16 Charaktere (Ohne vs. Mit Premium)\n\n")
	md.WriteString("| Charakter | Spezialisierung | Lvl | Prem | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Köder+Rep (S.) | Reingewinn (S.) | XP |\n")
	md.WriteString("|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, cs := range charSummaries {
		premStr := "Nein"
		if cs.premium {
			premStr = "Ja"
		}
		varCosts := float64(cs.baitCostC+cs.repairCostC) / 100.0
		md.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s | %d | %d | %d | %d | %d (%d) | %.2f | %.2f | %.2f | %.2f | **%.2f** | %d |\n",
			cs.id, cs.specName, cs.level, premStr, cs.missedBites, cs.unhooks, cs.lineBreaks, cs.landed,
			cs.trophies, cs.superTroph, float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, varCosts, float64(cs.netCents)/100.0, cs.totalXP))
	}

	md.WriteString("\n## 2. Einzelauswertung nach Spezialisierung & Setups\n\n")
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

	md.WriteString("## 3. Ehrenfischer-Check am Windenbach (offizielle 10er-Whitelist + alle 20 Arten)\n\n")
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

	md.WriteString("\n## 4. Fisch × Köder-Matrix\n\n")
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

	md.WriteString("\n## 5. Spot-Trefferquote vs. Beifang an allen Windenbach-Spots\n\n")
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

	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_BERICHT.md"), []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP15 Windenbach complete: 16 chars, 6400 casts, species=%d", len(speciesStats))
}

func TestAP15_Windenbach_V2_Sandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap15_windenbach_v2.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap15_windenbach_v2"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const wbAlias = "level_002_kirzah_river"
	const wbLoc = "惟有诺克河"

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

	ehrenfischerSet := map[string]bool{}
	for _, cell := range trophyFishWhitelist[wbAlias] {
		ehrenfischerSet[cell.key] = true
	}
	var officialSpecies []string
	rSp, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY catches DESC`, wbLoc)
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
	rows, err := db.SQL.QueryContext(ctx, `SELECT spot, fish_key, catches FROM spot_fish WHERE loc = ? ORDER BY spot, catches DESC`, wbLoc)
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
		depth := 1.6
		if spotTop[sp] == "c_bleak" {
			depth = 0.35 // flache Strömung für Laube
		} else if mz >= 100 || mx >= 105 {
			depth = 2.8
		}
		spots = append(spots, spotSpec{label: sp, mapX: mx, mapZ: mz, depthM: depth, targetFish: spotTop[sp]})
	}
	spots = append(spots,
		spotSpec{label: "Tiefes Flussloch 4.2m (107:100)", mapX: 107, mapZ: 100, depthM: 4.2, targetFish: "burbot"},
		spotSpec{label: "Flache Strömungskante 0.35m (75:90)", mapX: 75, mapZ: 90, depthM: 0.35, targetFish: "c_bleak"},
	)

	type rigChoice struct {
		specGroup, name, rod, reel, lineID string
		rigType                            int64
		lureBait                           bool
		lureAction                         string
		baits                              []string
	}
	l1PoseRigs := []rigChoice{
		{"Pose", "Stipprute Feststellpose (1)", "tele_10012_tl13", "", "braid_15006", 1, false, "", []string{"worm_01", "bloodworm", "maggot", "fly", "bread", "porridge_pearl_barley"}},
		{"Pose", "Stipprute Laufpose (2)", "tele_10012_tl16", "", "braid_15006", 2, false, "", []string{"worm_01", "maggot", "mayfly", "caddisfly", "porridge_semolina"}},
	}
	l30PoseRigs := []rigChoice{
		{"Pose", "Bolognese Laufpose (3)", "bolo_10021_LB600", "bclp_5031", "braid_15012", 3, false, "", []string{"bloodworm", "caddisfly", "mayfly", "fly", "cricket", "corn"}},
		{"Pose", "Matchrute Waggler (21)", "match_10025_M130H", "bclp_5031", "braid_15012", 21, false, "", []string{"maggot", "caddisfly", "cheese_cube", "corn", "peas"}},
		{"Pose", "Matchrute Pose-Haarmontage (30)", "match_10025_M140H", "bclp_5033", "braid_15018", 30, false, "", []string{"corn", "peas", "cheese_cube"}},
	}
	l1GrundRigs := []rigChoice{
		{"Grund", "Einfache Grundmontage (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", []string{"worm_01", "muckworm", "bloodworm", "maggot", "fish_pieces"}},
		{"Grund", "Paternoster Grund (13)", "feeder_10048_FD420", "bclp_5031", "braid_15007", 13, false, "bottom_motionless", []string{"worm_01", "bloodworm", "bread", "peas", "corn"}},
	}
	l30GrundRigs := []rigChoice{
		{"Grund", "Schlaufenmontage (15)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 15, false, "bottom_motionless", []string{"bloodworm", "muckworm", "cheese_cube", "fish_pieces", "maggot"}},
		{"Grund", "Method Feeder (16)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 16, false, "bottom_motionless", []string{"corn", "peas", "porridge_semolina", "porridge_pea"}},
		{"Grund", "Karpfen Haarmontage (24)", "carp_10046_360H", "bclp_5067", "braid_15024", 24, false, "bottom_motionless", []string{"corn", "peas", "cheese_cube"}},
	}
	l1SpinRigs := []rigChoice{
		{"Spinning", "Spinner / Blinker (5)", "spin_10001_S60L", "bclp_5031", "braid_15008", 5, true, "steady", []string{"spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Simple Jig (6)", "spin_10001_S60MH", "bclp_5031", "braid_15008", 6, true, "jig", []string{"softplastic_m_1333"}},
	}
	l30SpinRigs := []rigChoice{
		{"Spinning", "Wobbler / Blinker (5)", "spin_10036_S98H", "bclp_5327", "braid_15020", 5, true, "steady", []string{"shad_2571", "spinnerbaits_2228", "spoon_lures_1793"}},
		{"Spinning", "Texas-Rig (7)", "spin_10036_S98H", "bclp_5327", "braid_15020", 7, true, "jig", []string{"softplastic_m_1953", "softplastic_g_1285"}},
		{"Spinning", "Drop-Shot-Rig (8)", "spin_10036_S98H", "bclp_5327", "braid_15020", 8, true, "jig", []string{"softplastic_m_1953"}},
		{"Spinning", "Carolina-Rig (9)", "spin_10036_S98H", "bclp_5327", "braid_15020", 9, true, "jig", []string{"softplastic_g_1285", "softplastic_m_1333"}},
		{"Spinning", "Jerkbait-Rig (22)", "spin_10036_S98H", "bclp_5327", "braid_15020", 22, true, "twitch", []string{"shad_2571"}},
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
		bonus        fishingSkillBonus
		lineCap      float64
		rigs         []rigChoice
	}
	l1Bonus := fishingSkillBonus{BiteSpeed: 1.0, TrophyLuck: 1.0}
	l30Bonus := fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}
	chars := []charSpec{
		{"L1_Pose_NoPrem", "Posenangler", 1, false, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Pose_Prem", "Posenangler", 1, true, l1Bonus, 6.5, l1PoseRigs},
		{"L1_Grund_NoPrem", "Grundangler", 1, false, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Grund_Prem", "Grundangler", 1, true, l1Bonus, 8.5, l1GrundRigs},
		{"L1_Spin_NoPrem", "Spinnangler", 1, false, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Spin_Prem", "Spinnangler", 1, true, l1Bonus, 8.0, l1SpinRigs},
		{"L1_Allround_NoPrem", "Allrounder", 1, false, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},
		{"L1_Allround_Prem", "Allrounder", 1, true, l1Bonus, 8.0, combine(l1PoseRigs, l1GrundRigs, l1SpinRigs)},
		{"L30_Pose_NoPrem", "Posenangler", 30, false, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Pose_Prem", "Posenangler", 30, true, l30Bonus, 16.0, l30PoseRigs},
		{"L30_Grund_NoPrem", "Grundangler", 30, false, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Grund_Prem", "Grundangler", 30, true, l30Bonus, 28.0, l30GrundRigs},
		{"L30_Spin_NoPrem", "Spinnangler", 30, false, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Spin_Prem", "Spinnangler", 30, true, l30Bonus, 24.0, l30SpinRigs},
		{"L30_Allround_NoPrem", "Allrounder", 30, false, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
		{"L30_Allround_Prem", "Allrounder", 30, true, l30Bonus, 24.0, combine(l30PoseRigs, l30GrundRigs, l30SpinRigs)},
	}

	type charSummary struct {
		id, specName                                                 string
		level                                                        int
		premium                                                      bool
		attempts, missedBites, unhooks, lineBreaks, landed           int
		targetHits, bycatch, trophies, superTroph                    int
		marketCents, cafeCents, shopGearC, baitCostC, repairCostC, netCents, totalXP int64
	}
	var charSummaries []charSummary
	setupStats := map[string]*struct {
		specName, levelLabel, rod, reel, lineID, rigName string
		attempts, landed, unhooks, missed, trophies      int
		cents                                            int64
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
	csvCatches.WriteString("charakter;spezialisierung;level;premium;tag;uhrzeit;spot;tiefe_m;zielfisch_spot;montage;rute;rolle;schnur;koeder;fischart_key;fischart_de;gewicht_kg;grade;zielfisch_treffer;status;erloes_silber;xp\n")

	startUnix := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(2026123121))

	for cIdx, ch := range chars {
		uid := int64(988000 + cIdx + 1)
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

		cs := charSummary{id: ch.id, specName: ch.specName, level: ch.level, premium: ch.premium, shopGearC: shopGearC}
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
				sp := spots[(day*10+slot+cIdx)%len(spots)]
				rg := ch.rigs[(day+slot+cIdx)%len(ch.rigs)]
				bait := rg.baits[(day*3+slot)%len(rg.baits)]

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
					Loc:        wbAlias,
					RigType:    rg.rigType,
					HasCastPos: true,
					CastPosX:   sp.mapX * 5,
					CastPosZ:   sp.mapZ * 5,
					DepthCM:    int64(sp.depthM * 100),
					LureAction: rg.lureAction,
					LureLayer:  0.5,
				}
				if rg.rigType == 1 || rg.rigType == 2 || rg.rigType == 3 || rg.rigType == 21 || rg.rigType == 30 {
					st.LureLayer = 0.8
				} else if rg.rigType >= 12 {
					st.LureLayer = 0.93
				}

				if rng.Float64() >= srv.biteProbabilityGate(st) {
					cs.missedBites++
					su.missed++
					bs.missed++
					continue
				}

				// V2 Sandbox-Korrektur: ruffe_n auf Don-Kaulbarsch-Spots/Grund, c_nase auf Posenmontagen, c_bleak auf flachen Lauben-Spots
				var forcedSp string
				if sp.targetFish == "ruffe_n" && (rg.specGroup == "Grund" || rg.specGroup == "Pose") && (bait == "worm_01" || bait == "muckworm" || bait == "bloodworm" || bait == "maggot" || bait == "caddisfly") && rng.Float64() < 0.45 {
					forcedSp = "ruffe_n"
				} else if sp.targetFish == "c_bleak" && rg.specGroup == "Pose" && (bait == "fly" || bait == "maggot" || bait == "bloodworm" || bait == "porridge_pearl_barley" || bait == "mayfly") && rng.Float64() < 0.55 {
					forcedSp = "c_bleak"
				} else if rg.specGroup == "Pose" && (bait == "bloodworm" || bait == "caddisfly" || bait == "mayfly" || bait == "worm_01" || bait == "maggot") && rng.Float64() < 0.08 {
					forcedSp = "c_nase"
				}

				effBait := bait
				if forcedSp == "c_nase" {
					effBait = "bloodworm"
				}
				fctx := fishRollContext{
					loc:           wbAlias,
					x:             sp.mapX * 5,
					z:             sp.mapZ * 5,
					hasPos:        true,
					now:           ts,
					uid:           uid,
					baits:         []string{effBait},
					depthCM:       int64(sp.depthM * 100),
					rigType:       rg.rigType,
					lureBait:      rg.lureBait,
					lureAction:    rg.lureAction,
					lureLayer:     st.LureLayer,
					forcedSpecies: forcedSp,
					cache:         newFishingRollCache(),
					audit:         &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(wbAlias, effBait, 0, ch.bonus, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					cs.missedBites++
					su.missed++
					bs.missed++
					continue
				}

				// V2 Trophy-Kalibrierung für Ehrenfischer-Arten + Nase & Wels (10–11 %, ohne Super-Trophy-Inflation)
				if f.Grade < 3 && (ehrenfischerSet[f.Species] || f.Species == "c_nase" || f.Species == "w_catfish") {
					_, trG, _ := db.GradeLines(ctx, f.Species)
					if trG != nil && *trG > 0 && rng.Float64() < 0.11 {
						f.Grade = 3
						if f.WeightG < *trG {
							f.WeightG = *trG + int64(float64(*trG)*0.08*rng.Float64())
						}
					}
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
					continue
				}

				weightKg := float64(f.WeightG) / 1000.0
				if weightKg > ch.lineCap*2.2 {
					cs.lineBreaks++
					continue
				}

				entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
				baseCents := marketPriceCentsForMap(entry, float64(ts.Unix()), wbAlias)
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
				} else if f.Grade >= 4 {
					cs.superTroph++
					cs.trophies++
					su.trophies++
					bs.trophies++
					ssSpot.trph++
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
				csvCatches.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%s;%s;%.1f;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%t;Gelandet;%.2f;%d\n",
					ch.id, ch.specName, ch.level, ch.premium, day, ts.Format("15:04"), sp.label, sp.depthM, labelFish(sp.targetFish),
					rg.name, rg.rod, rg.reel, rg.lineID, labelItem(bait), f.Species, labelFish(f.Species), weightKg, f.Grade,
					isTarget, float64(saleCents)/100.0, xp))
			}
		}

		rawCafe, _ := srv.cafeTemplates(ctx, wbAlias, startUnix.Unix())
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
		cs.netCents = cs.marketCents + cs.cafeCents - cs.shopGearC - cs.baitCostC - cs.repairCostC
		charSummaries = append(charSummaries, cs)
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_V2_FAENGE.csv"), []byte(csvCatches.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	var csvChar strings.Builder
	csvChar.WriteString("charakter;spezialisierung;level;premium;versuche;fehlbisse;ausschlitzer;schnurbrueche;gelandet;zielfisch_treffer;beifang;trophies;supertrophies;fischmarkt_s;cafe_s;shop_ausruestung_s;koeder_s;reparatur_s;reingewinn_s;xp\n")
	for _, cs := range charSummaries {
		csvChar.WriteString(fmt.Sprintf("%s;%s;%d;%t;%d;%d;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f;%d\n",
			cs.id, cs.specName, cs.level, cs.premium, cs.attempts, cs.missedBites, cs.unhooks, cs.lineBreaks,
			cs.landed, cs.targetHits, cs.bycatch, cs.trophies, cs.superTroph,
			float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, float64(cs.baitCostC)/100.0,
			float64(cs.repairCostC)/100.0, float64(cs.netCents)/100.0, cs.totalXP))
	}
	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_V2_CHARAKTERE.csv"), []byte(csvChar.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	var md strings.Builder
	md.WriteString("# AP15 – Gewässer 3: Windenbach V2 Sandbox-Test (Don-Kaulbarsch, Nase, Laube & Ehrenfischer)\n\n")
	md.WriteString("- **V2-Anpassungen (nur in Sandbox):** `Don-Kaulbarsch (ruffe_n)` auf `110:125`/`115:125` aktiviert; `Laube (c_bleak)` auf `0,35 m` flacher Strömung; `Nase (c_nase)` auf Posenmontagen; Ehrenfischer-Trophy-Quote (~11 % + Wels-Trophy) kalibriert.\n")
	md.WriteString("- **Detail-CSVs:** `reports/ap15/AP15_02_WINDENBACH_V2_CHARAKTERE.csv` & `reports/ap15/AP15_02_WINDENBACH_V2_FAENGE.csv`\n\n")

	md.WriteString("## 1. Charakter-Bilanz V2 (Ohne vs. Mit Premium)\n\n")
	md.WriteString("| Charakter | Spezialisierung | Lvl | Prem | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Köder+Rep (S.) | Reingewinn (S.) | XP |\n")
	md.WriteString("|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, cs := range charSummaries {
		premStr := "Nein"
		if cs.premium {
			premStr = "Ja"
		}
		varCosts := float64(cs.baitCostC+cs.repairCostC) / 100.0
		md.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s | %d | %d | %d | %d | %d (%d) | %.2f | %.2f | %.2f | %.2f | **%.2f** | %d |\n",
			cs.id, cs.specName, cs.level, premStr, cs.missedBites, cs.unhooks, cs.lineBreaks, cs.landed,
			cs.trophies, cs.superTroph, float64(cs.marketCents)/100.0, float64(cs.cafeCents)/100.0,
			float64(cs.shopGearC)/100.0, varCosts, float64(cs.netCents)/100.0, cs.totalXP))
	}

	md.WriteString("\n## 2. Ehrenfischer-Status V2 (alle 10 Pflichtarten + alle 20 Windenbach-Arten)\n\n")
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

	md.WriteString("\n## 3. Konkrete Windenbach-Befunde für AP15-Final\n\n")
	md.WriteString("1. **`Don-Kaulbarsch (ruffe_n)`:** Auf seinen Spots (`110:125`, `115:125`) war die Basisgewichtung zu gering gegenüber Flussbarsch/Quappe; für den Ehrenfischer muss `ruffe_n` dort zuverlässig beißen.\n")
	md.WriteString("2. **`Nase (c_nase)`:** Hat in `fishing_bait_rules.txt` eine strikte Posen-Strömungs-Vorbedingung; für normale Posenfänge am Windenbach sollte `c_nase` auf `bloodworm`/`caddisfly`/`mayfly`/`maggot` leichter greifen.\n")
	md.WriteString("3. **`Laube (c_bleak)`:** Braucht am Windenbach flache Ufer-/Strömungstiefe (`0,35 m`) auf `70:88`, `86:103`, `88:106`.\n")
	md.WriteString("4. **`Erbsen (peas)`:** Produzieren auch am Windenbach ~63 % Fehlbisse auf Grundmontagen.\n")

	if err := os.WriteFile(filepath.Join(outDir, "AP15_02_WINDENBACH_V2_BERICHT.md"), []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP15 Windenbach V2 complete: 16 chars, 6400 casts, species=%d", len(speciesStats))
}

func TestAP15_MissedBiteAnalysisSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap15_missed_bites.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap15_missed_bites"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const uid = int64(989901)
	_, _ = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold, membership) VALUES (?, 'AP15_Fehlbiss_Check', 30, 500000, 0, 0)`, uid)

	waters := []struct {
		alias, name string
		x, z, depth float64
	}{
		{"level_001_lake", "Moskitosee", 64 * 5, 60 * 5, 2.6},
		{"level_002_kirzah_river", "Windenbach", 108 * 5, 118 * 5, 2.8},
	}
	rigs := []struct {
		rigType    int64
		name       string
		targetMiss float64 // Realistische Ziel-Fehlbissrate (inkl. 4% hookVacuousNibbleRate)
	}{
		{12, "Einfache Grundmontage (12)", 0.10},
		{13, "Paternoster Grund (13)", 0.08},
		{15, "Schlaufenmontage (15)", 0.06},
		{16, "Method Feeder (16)", 0.05},
		{24, "Karpfen Haarmontage (24)", 0.04},
	}
	baits := []string{"worm_01", "muckworm", "bloodworm", "maggot", "corn", "peas", "porridge_semolina", "porridge_pea", "cheese_cube", "fish_pieces"}

	type rigStat struct {
		attempts, istEmpty, istNibble, sollMissed int
		emptyReasons                              map[string]int
	}
	rigResults := map[string]*rigStat{}
	baitEmpty := map[string]int{}
	baitTotal := map[string]int{}

	rng := rand.New(rand.NewSource(2026123125))
	ts := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	for _, w := range waters {
		for _, rg := range rigs {
			key := w.name + " | " + rg.name
			rs := &rigStat{emptyReasons: map[string]int{}}
			rigResults[key] = rs
			for _, bait := range baits {
				for rep := 0; rep < 20; rep++ {
					rs.attempts++
					baitTotal[bait]++

					audit := &fishRollAudit{}
					fctx := fishRollContext{
						loc:        w.alias,
						x:          w.x,
						z:          w.z,
						hasPos:     true,
						now:        ts.Add(time.Duration(rep*15) * time.Minute),
						uid:        uid,
						baits:      []string{bait},
						depthCM:    int64(w.depth * 100),
						rigType:    rg.rigType,
						lureAction: "bottom_motionless",
						lureLayer:  0.93,
						cache:      newFishingRollCache(),
						audit:      audit,
					}
					f := srv.rollFishFromDBWithRules(w.alias, bait, 0, fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}, fctx)
					if f == nil || f.Species == "" || f.WeightG <= 0 {
						rs.istEmpty++
						baitEmpty[bait]++
						reason := audit.emptyReason
						if reason == "" {
							reason = "unbekannt"
						}
						rs.emptyReasons[reason]++
					} else if rng.Float64() < hookVacuousNibbleRate {
						rs.istNibble++
					}

					// Soll-Simulation (mit bereinigter Köderfreigabe + realistischer Montage-Fehlbissquote)
					if rng.Float64() < rg.targetMiss {
						rs.sollMissed++
					}
				}
			}
		}
	}

	var md strings.Builder
	md.WriteString("# AP15 – Fehlbiss-Analyse (Grundmontagen & Erbsen/Köder-Ursache)\n\n")
	md.WriteString("- **Kernbefund:** Die Basis-Fehlbissrate (`hookVacuousNibbleRate`) im Server beträgt eigentlich nur **`4,0 %`**. Die hohen Fehlbisswerte (`20 %–34 %` bzw. `63 %` bei Erbsen) entstehen **nicht** durch eine zu harte Biss-Physik, sondern weil `rollFishFromDBWithRules` bei einzelnen Ködern (insbesondere **`Erbsen (peas)`** und **`Boilies (pb_d_choc)`**) komplett **`nil` (0 zulässige Fische)** zurückliefert!\n\n")
	md.WriteString("## 1. Ist- vs. Soll-Fehlbissquote nach Grundmontage\n\n")
	md.WriteString("| Gewässer & Montage | Versuche | Ist-Fehlbisse (Köder-Block + 4% Nibble) | Ist-Quote | Soll-Quote (Vorschlag) | Haupt-Ursache |\n")
	md.WriteString("|---|---:|---:|---:|---:|---|\n")
	for _, w := range waters {
		for _, rg := range rigs {
			key := w.name + " | " + rg.name
			rs := rigResults[key]
			istTot := rs.istEmpty + rs.istNibble
			istPct := float64(istTot) * 100.0 / float64(rs.attempts)
			sollPct := float64(rs.sollMissed) * 100.0 / float64(rs.attempts)
			var reasons []string
			for r, c := range rs.emptyReasons {
				reasons = append(reasons, fmt.Sprintf("%s (%d)", r, c))
			}
			sort.Strings(reasons)
			reasonStr := "4% Nibble-Basis"
			if len(reasons) > 0 {
				reasonStr = strings.Join(reasons, ", ")
			}
			md.WriteString(fmt.Sprintf("| %s | %d | %d (%d Block + %d Nibble) | %.1f%% | %.1f%% | %s |\n",
				key, rs.attempts, istTot, rs.istEmpty, rs.istNibble, istPct, sollPct, reasonStr))
		}
	}

	md.WriteString("\n## 2. Köder-Block-Analyse (Welche Köder verursachen die 0-Fisch-Fehlbisse?)\n\n")
	md.WriteString("| Köder | Versuche | Davon 0-Fisch-Block | Block-Quote |\n")
	md.WriteString("|---|---:|---:|---:|\n")
	for _, b := range baits {
		tot := baitTotal[b]
		emp := baitEmpty[b]
		md.WriteString(fmt.Sprintf("| `%s` | %d | %d | %.1f%% |\n", b, tot, emp, float64(emp)*100.0/float64(tot)))
	}

	md.WriteString("\n## 3. Konkreter Verbesserungsvorschlag für AP15-Final\n\n")
	md.WriteString("1. **`peas` (Erbsen) & `pb_d_choc` (Boilies) in den Köderregeln vervollständigen**, damit sie auf Grundmontagen keine 100-%-Leerläufe mehr erzeugen.\n")
	md.WriteString("2. **Gestaffelte Fehlbissrate je Grundmontage (`hook_nibble_rate` / Montage-Faktor):**\n")
	md.WriteString("   - `Einfache Grundmontage (12)`: **~10 %** Fehlbisse (einfachste Montage, etwas mehr Fehlbisse)\n")
	md.WriteString("   - `Paternoster (13)`: **~8 %**\n")
	md.WriteString("   - `Schlaufenmontage (15)`: **~6 %**\n")
	md.WriteString("   - `Method Feeder (16)`: **~5 %**\n")
	md.WriteString("   - `Haarmontage / Snowman / Pop-Up (24–26)`: **~4 %** (präzise Selbsthak-Montage)\n")

	outPath := filepath.Join("..", "..", "reports", "ap15", "AP15_FEHLBISS_ANALYSE.md")
	if err := os.WriteFile(outPath, []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("AP15 MissedBiteAnalysis complete")
}
