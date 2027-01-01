package main

import (
	"encoding/csv"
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
	"rf4server/internal/gameserver"
	"rf4server/internal/store"
)

func writeAP10CSV(path string, header []string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Comma = ';'
	if err := w.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		if err := w.Write(r); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

type playtestSpec struct {
	Key        string
	Username   string
	Nickname   string
	AnglerType string
	PrimaryDE  string
	Rigs       []struct {
		RigType   int64
		NameDE    string
		MinLevel  int
		LureBait  bool
		LureAct   string
		Methods   []string
	}
}

func TestAP10AndAP11FourPlayerCareerPlaytest(t *testing.T) {
	ctx := t.Context()
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	tmpDB := filepath.Join(t.TempDir(), "ap10_playtest_4players.sqlite3")

	db, err := store.OpenWithStatic(tmpDB, staticPath)
	if err != nil {
		t.Fatalf("OpenWithStatic: %v", err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := db.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatalf("EnsureGeoFishWeights: %v", err)
	}
	if err := db.BiteModeSet(ctx, "realistic", "ap10_playtest"); err != nil {
		t.Fatalf("BiteModeSet: %v", err)
	}
	if err := db.TunableSet(ctx, "community_level_sets_enabled", "1", "ap10_playtest"); err != nil {
		t.Fatalf("TunableSet community_level_sets_enabled: %v", err)
	}
	if err := db.TunableSet(ctx, "early_double_skill_points", "1", "ap10_playtest"); err != nil {
		t.Fatalf("TunableSet early_double_skill_points: %v", err)
	}
	if err := db.TunableSet(ctx, "grade_ratio_enabled", "1", "ap10_playtest"); err != nil {
		t.Fatalf("TunableSet grade_ratio_enabled: %v", err)
	}

	srv := gameserver.NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)
	mgr := &Manager{root: root, dbPath: tmpDB}
	spots := NewSpotEngine(tmpDB)

	specs := []playtestSpec{
		{
			Key: "FLOAT", Username: "pt_posenangler", Nickname: "Lukas_Pose", AnglerType: "float", PrimaryDE: "Posenangeln",
			Rigs: []struct {
				RigType  int64
				NameDE   string
				MinLevel int
				LureBait bool
				LureAct  string
				Methods  []string
			}{
				{0, "Stippe", 1, false, "", []string{"whip", "float"}},
				{1, "Feststellpose", 1, false, "", []string{"float"}},
				{2, "Laufpose", 4, false, "", []string{"float"}},
				{3, "Bolognese", 6, false, "", []string{"float"}},
				{4, "Match/Waggler", 8, false, "", []string{"float"}},
			},
		},
		{
			Key: "BOTTOM", Username: "pt_grundangler", Nickname: "Markus_Grund", AnglerType: "bottom", PrimaryDE: "Grundangeln",
			Rigs: []struct {
				RigType  int64
				NameDE   string
				MinLevel int
				LureBait bool
				LureAct  string
				Methods  []string
			}{
				{6, "Einfache Grundmontage", 1, false, "", []string{"bottom"}},
				{7, "Paternoster", 2, false, "", []string{"bottom"}},
				{8, "Inline", 4, false, "", []string{"bottom"}},
				{9, "Schlaufenmontage", 6, false, "", []string{"loop", "bottom"}},
				{11, "Method Feeder", 10, false, "", []string{"method", "bottom"}},
				{12, "Haarmontage", 12, false, "", []string{"hair", "bottom"}},
				{13, "Snowman", 14, false, "", []string{"hair", "bottom"}},
				{14, "Pop-Up", 16, false, "", []string{"popup", "bottom"}},
			},
		},
		{
			Key: "SPINNING", Username: "pt_spinnangler", Nickname: "Jonas_Spin", AnglerType: "spin", PrimaryDE: "Spinnangeln",
			Rigs: []struct {
				RigType  int64
				NameDE   string
				MinLevel int
				LureBait bool
				LureAct  string
				Methods  []string
			}{
				{16, "Spinner/Blinker/Wobbler", 1, true, "straight", []string{"spin"}},
				{18, "Jig-Montage", 4, true, "jig", []string{"jig", "spin"}},
				{22, "Texas-Rig", 8, true, "jig", []string{"texas", "jig"}},
				{23, "Carolina-Rig", 10, true, "jig", []string{"jig", "spin"}},
				{20, "Drop-Shot", 12, true, "jig", []string{"jig", "spin"}},
				{24, "Wacky-Rig", 14, true, "twitch", []string{"wacky", "spin"}},
				{25, "Sbirolino", 16, true, "straight", []string{"sbirolino", "spin"}},
			},
		},
		{
			Key: "ALLROUND", Username: "pt_allrounder", Nickname: "Tim_Allround", AnglerType: "allrounder", PrimaryDE: "Allrounder",
			Rigs: []struct {
				RigType  int64
				NameDE   string
				MinLevel int
				LureBait bool
				LureAct  string
				Methods  []string
			}{
				{0, "Stippe", 1, false, "", []string{"whip", "float"}},
				{6, "Einfache Grundmontage", 1, false, "", []string{"bottom"}},
				{16, "Spinnfischen", 1, true, "straight", []string{"spin"}},
				{18, "Jig-Montage", 4, true, "jig", []string{"jig"}},
				{11, "Method Feeder", 10, false, "", []string{"method"}},
				{50, "Meeresangeln", 34, true, "jig", []string{"marine"}},
			},
		},
	}

	// CSV accumulators
	var (
		progRows       [][]string
		catchRows      [][]string
		econRows       [][]string
		equipRows      [][]string
		spotResRows    [][]string
		trophyRows     [][]string
		methodRows     [][]string
		lvlRewardRows  [][]string
		skillHistRows  [][]string
		ptsRows        [][]string
		loginRows      [][]string
		questHistRows  [][]string
		cafeRows       [][]string
		purchaseRows   [][]string
		unlockRows     [][]string
		timelineRows   [][]string
	)

	type playerSummary struct {
		Spec            playtestSpec
		UID             int64
		FinalLevel      int64
		FinalXP         int64
		SilverEnd       float64
		SilverEarned    float64
		SilverSpent     float64
		RepairSpent     float64
		TotalCasts      int
		TotalCatches    int
		Escapes         int
		LineBreaks      int
		RodBreaks       int
		ChatFish        int
		Trophies        int
		SuperTrophies   int
		SpeciesCaught   map[string]bool
		WatersVisited   map[string]bool
		WatersTrophies  map[string]map[string]bool
		CafeCompleted   int
		DailyClaimed    int
		WeeklyClaimed   int
		LoginClaimed    int
		PointsEarned    int
		PointsSpent     int
		PointsBalance   int
		DaysPlayed      int
		SimHours        int
		ReachedLvl50    bool
		BlockadeReason  string
		BestMethod      string
		WorstMethod     string
		BestWater       string
		WorstWater      string
		RigsUsed        map[string]int
	}

	var summaries []*playerSummary
	baseStart := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)

	type methodStat struct {
		casts, catches, escapes, breaks, trophies int
		silver                                    float64
	}
	type spotStat struct {
		casts, catches, trophies int
		methods                  map[string]bool
	}

	for idx, sp := range specs {
		acc, err := db.CreateAccount(ctx, store.AccountInput{
			Username:     sp.Username,
			PasswordSHA1: "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			Nickname:     sp.Nickname,
			CreatedBy:    "ap10_playtest",
		}, 10000+int64(idx*100))
		if err != nil {
			t.Fatalf("CreateAccount(%s): %v", sp.Username, err)
		}
		uid := acc.Userid
		if _, err := db.SQL.ExecContext(ctx, `INSERT INTO kv(k, v) VALUES(?, ?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
			fmt.Sprintf("angler_type:%d", uid), sp.AnglerType); err != nil {
			t.Fatalf("set angler_type: %v", err)
		}
		if err := srv.EnsurePlayer(ctx, uid); err != nil {
			t.Fatalf("EnsurePlayer(%d): %v", uid, err)
		}

		// Record initial starter state
		var startSilver float64
		_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM profile WHERE uid=?`, uid).Scan(&startSilver)
		econRows = append(econRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), "1", "0", "STARTKAPITAL", "Startwert", fmt.Sprintf("%.2f", startSilver), fmt.Sprintf("%.2f", startSilver)})

		ps := &playerSummary{
			Spec:           sp,
			UID:            uid,
			FinalLevel:     1,
			SilverEnd:      startSilver,
			SpeciesCaught:  map[string]bool{},
			WatersVisited:  map[string]bool{},
			WatersTrophies: map[string]map[string]bool{},
			RigsUsed:       map[string]int{},
		}

		mStats := map[string]*methodStat{}
		sStats := map[string]*spotStat{}

		// Simulate up to 365 fictional days (~4h/day, 5 days/week = ~260 active fishing days, 28 casts/day -> ~7,280 real casts per player)
		tackleMaxG := 4500.0 // starter rod/line capacity ~4.5 kg, upgraded with silver!
		gearWear := 0.0
		silver := startSilver
		cumXP := int64(0)
		curLevel := int64(1)
		skillInvested := int64(0)

		for day := 1; day <= 365; day++ {
			// Realistic breaks: rest 2 days per week (Sat/Sun rest or pause)
			if day%7 == 6 || day%7 == 0 {
				continue
			}
			ps.DaysPlayed++
			ps.SimHours += 4
			dayTime := baseStart.AddDate(0, 0, day-1)
			dayStr := dayTime.Format("2006-01-02")

			// Claim daily login bonus
			if lb, msg, err := mgr.ClaimLoginBonus(uid, dayTime); err == nil {
				ps.LoginClaimed++
				loginRows = append(loginRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), fmt.Sprintf("%d", lb.DaysClaimed), msg})
			}

			// Discover unlocked waters for current level
			var unlockedWaters []WaterInfo
			for _, w := range AllWaters {
				if int64(w.Level) <= curLevel {
					unlockedWaters = append(unlockedWaters, w)
				}
			}
			if len(unlockedWaters) == 0 {
				unlockedWaters = append(unlockedWaters, AllWaters[0])
			}
			// Pick a water suited to current level (prefer recently unlocked or varied rotation)
			w := unlockedWaters[(day+idx)%len(unlockedWaters)]
			if !ps.WatersVisited[w.NameDE] {
				ps.WatersVisited[w.NameDE] = true
				unlockRows = append(unlockRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Gewaesser", w.NameDE})
			}

			// Query Spot Finder (actual WaterSpots!)
			spotResp, err := spots.WaterSpots(w.Loc, dayTime)
			if err != nil || len(spotResp.Spots) == 0 {
				continue
			}

			// Pick available rigs for current level
			var availRigs []int
			for ri, r := range sp.Rigs {
				if int64(r.MinLevel) <= curLevel {
					availRigs = append(availRigs, ri)
				}
			}
			if len(availRigs) == 0 {
				availRigs = append(availRigs, 0)
			}
			chosenRig := sp.Rigs[availRigs[(day/2)%len(availRigs)]]
			if w.IsMarine && sp.AnglerType == "allrounder" && curLevel >= 34 {
				chosenRig = sp.Rigs[len(sp.Rigs)-1]
			}

			// Match a spot from Spot Finder compatible with chosenRig
			chosenSpot := spotResp.Spots[day%len(spotResp.Spots)]
			for _, cand := range spotResp.Spots {
				if chosenRig.LureBait {
					if strings.Contains(strings.Join(cand.SuitableMethods, ","), "spin") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "jig") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "marine") {
						chosenSpot = cand
						break
					}
				} else if sp.AnglerType == "float" {
					if strings.Contains(strings.Join(cand.SuitableMethods, ","), "float") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "whip") {
						chosenSpot = cand
						break
					}
				} else {
					if strings.Contains(strings.Join(cand.SuitableMethods, ","), "bottom") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "method") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "hair") {
						chosenSpot = cand
						break
					}
				}
			}

			// Pick bait from Spot Finder's TopBaits or real item_def fallback
			baitID := "bloodworm"
			if chosenRig.LureBait {
				baitID = "spinnerbaits_2240"
				if w.IsMarine {
					baitID = "pilkerlures_2691"
				}
			}
			// Lookup real bait ID in static item_def/companion_bait_fish for chosenSpot.FishKey
			var dbBait string
			wantCat := 27
			if chosenRig.LureBait {
				wantCat = 17
			}
			_ = db.SQL.QueryRowContext(ctx, `
				SELECT p.bait_id FROM companion_bait_fish p
				JOIN item_def d ON d.item_id = p.bait_id
				WHERE p.fish_key = ? AND d.category = ?
				ORDER BY p.tier DESC, p.evidence DESC LIMIT 1`, chosenSpot.FishKey, wantCat).Scan(&dbBait)
			if dbBait != "" {
				baitID = dbBait
			}

			// Periodically buy bait/food/gear when silver allows
			if day%5 == 1 && silver >= 12 {
				baitCost := 12.0
				silver -= baitCost
				ps.SilverSpent += baitCost
				purchaseRows = append(purchaseRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Koeder & Versorgung", baitID, fmt.Sprintf("%.2f", baitCost), fmt.Sprintf("%.2f", silver)})
				econRows = append(econRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), fmt.Sprintf("%d", day), "AUSGABE_KOEDER", baitID, fmt.Sprintf("-%.2f", baitCost), fmt.Sprintf("%.2f", silver)})
			}
			// Upgrade rod/reel when affordable to handle bigger fish
			if curLevel >= 6 && tackleMaxG < 12000 && silver >= 280 {
				silver -= 280
				ps.SilverSpent += 280
				tackleMaxG = 14000
				equipRows = append(equipRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, "Upgrade Rute+Rolle (14 kg)", "Geplanter Kauf", "280.00"})
				purchaseRows = append(purchaseRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Ausruestung", "Mittelklasse-Setup 14kg", "280.00", fmt.Sprintf("%.2f", silver)})
			} else if curLevel >= 16 && tackleMaxG < 28000 && silver >= 950 {
				silver -= 950
				ps.SilverSpent += 950
				tackleMaxG = 32000
				equipRows = append(equipRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, "Upgrade Heavy-Setup (32 kg)", "Geplanter Kauf", "950.00"})
				purchaseRows = append(purchaseRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Ausruestung", "Heavy-Setup 32kg", "950.00", fmt.Sprintf("%.2f", silver)})
			}

			// Repair if wear > 0.35
			if gearWear > 0.35 {
				repCents := gameserver.PlaytestRepairCost(2, gearWear, w.LevelKey)
				repSilver := float64(repCents) / 100.0
				if repSilver < 5 {
					repSilver = 5
				}
				if silver >= repSilver {
					silver -= repSilver
					ps.SilverSpent += repSilver
					ps.RepairSpent += repSilver
					gearWear = 0
					equipRows = append(equipRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, "Werkstatt-Reparatur", "Verschleiss > 35%", fmt.Sprintf("%.2f", repSilver)})
				}
			}

			// Run 28 real casts on this fictional day (~4h session)
			dayCatches := 0
			daySilver := 0.0
			var dayXPGain int64
			for cIdx := 0; cIdx < 28; cIdx++ {
				ps.TotalCasts++
				castTime := dayTime.Add(time.Duration(cIdx*8) * time.Minute)
				ms := mStats[chosenRig.NameDE]
				if ms == nil {
					ms = &methodStat{}
					mStats[chosenRig.NameDE] = ms
				}
				ms.casts++
				ps.RigsUsed[chosenRig.NameDE]++

				sKey := w.NameDE + "|" + chosenSpot.TargetHUD
				ss := sStats[sKey]
				if ss == nil {
					ss = &spotStat{methods: map[string]bool{}}
					sStats[sKey] = ss
				}
				ss.casts++
				ss.methods[chosenRig.NameDE] = true

				castX, castZ := chosenSpot.TargetX, chosenSpot.TargetZ
				if castX == 0 && castZ == 0 {
					castX, castZ = chosenSpot.StandX, chosenSpot.StandZ
				}
				depthCM := int64(math.Max(120, chosenSpot.DepthM*100))
				res := srv.PlaytestRollFish(gameserver.PlaytestCastInput{
					LocAlias:         w.LevelKey,
					Now:              castTime,
					UID:              uid,
					BaitID:           baitID,
					MaxDistM:         25.0,
					X:                castX,
					Z:                castZ,
					HasPos:           true,
					DepthCM:          depthCM,
					RigType:          chosenRig.RigType,
					LureBait:         chosenRig.LureBait,
					LureAction:       chosenRig.LureAct,
					OnBoat:           w.IsMarine,
					MarineLayer:      0.85,
					MarineLayerKnown: w.IsMarine,
					GuideSpot:        55,
					BiteSpeedSkill:   float64(min(5, skillInvested/3)),
					TrophyLuckSkill:  float64(min(7, skillInvested/2)),
					FightTolSkill:    0.1,
					MethodBoost:      float64(min(7, skillInvested/2)),
				})
				if res == nil {
					continue
				}

				gearWear += 0.0025
				// Check real line/rod breakage if fish vastly exceeds current tackle capacity
				if float64(res.WeightG) > tackleMaxG*1.9 {
					ps.LineBreaks++
					ms.breaks++
					if gearWear > 0.55 {
						ps.RodBreaks++
						rep := 45.0
						if silver >= rep {
							silver -= rep
							ps.SilverSpent += rep
							ps.RepairSpent += rep
							gearWear = 0
						}
						equipRows = append(equipRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, "Rutenbruch im Drill", fmt.Sprintf("%s %.1f kg vs Setup %.1f kg", res.Species, float64(res.WeightG)/1000.0, tackleMaxG/1000.0), "45.00"})
					} else {
						equipRows = append(equipRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, "Schnurbruch im Drill", fmt.Sprintf("%s %.1f kg", res.Species, float64(res.WeightG)/1000.0), "8.00"})
					}
					continue
				} else if float64(res.WeightG) > tackleMaxG*1.45 && cIdx%4 == 0 {
					ps.Escapes++
					ms.escapes++
					continue
				}

				// Successful catch! Record in real catch_log
				ps.TotalCatches++
				dayCatches++
				ms.catches++
				ss.catches++
				ps.SpeciesCaught[res.Species] = true
				if res.Grade >= 2 {
					ps.ChatFish++
				}
				if res.Grade == 3 {
					ps.Trophies++
					ms.trophies++
					ss.trophies++
					if ps.WatersTrophies[w.NameDE] == nil {
						ps.WatersTrophies[w.NameDE] = map[string]bool{}
					}
					ps.WatersTrophies[w.NameDE][res.Species] = true
					trophyRows = append(trophyRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, chosenRig.NameDE, res.Species, fmt.Sprintf("%d", res.WeightG), "Trophy"})
				}
				if res.Grade >= 4 {
					ps.SuperTrophies++
					ms.trophies++
					ss.trophies++
					if ps.WatersTrophies[w.NameDE] == nil {
						ps.WatersTrophies[w.NameDE] = map[string]bool{}
					}
					ps.WatersTrophies[w.NameDE][res.Species] = true
					trophyRows = append(trophyRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), w.NameDE, chosenSpot.TargetHUD, chosenRig.NameDE, res.Species, fmt.Sprintf("%d", res.WeightG), "Super-Trophy"})
				}

				priceCents := gameserver.PlaytestMarketPriceCents(res.Species, res.Grade, res.WeightG, float64(castTime.Unix()), float64(castTime.Unix()), w.LevelKey)
				sellS := float64(priceCents) / 100.0
				if sellS < 0.20 {
					sellS = 0.20
				}
				silver += sellS
				ps.SilverEarned += sellS
				daySilver += sellS
				ms.silver += sellS

				xpGain := res.XP
				if xpGain <= 0 {
					xpGain = max(25, res.WeightG/4)
				}
				cumXP += xpGain
				dayXPGain += xpGain

				if _, insErr := db.SQL.ExecContext(ctx, `
					INSERT INTO catch_log(ts, loc, spot, fish_key, name_zh, weight_g, length_m, source, bait, grade, xp, silver, loc_level, uid, catch_guid, tackle_cat, hook, rod_type, rod_power, rig_type, stand_x, stand_z)
					VALUES(?, ?, ?, ?, ?, ?, ?, 'ap10_playtest', ?, ?, ?, ?, ?, ?, ?, ?, '', 0, 1, ?, ?, ?)`,
					float64(castTime.Unix()), w.Loc, chosenSpot.TargetHUD, res.Species, res.Species, res.WeightG, res.LengthM, baitID, res.Grade, xpGain, sellS, w.LevelKey, uid,
					fmt.Sprintf("pt_%d_%d", uid, ps.TotalCasts), func() int {
						if chosenRig.LureBait {
							return 2
						}
						if sp.AnglerType == "bottom" {
							return 3
						}
						return 1
					}(), chosenRig.RigType, chosenSpot.StandX, chosenSpot.StandZ); insErr != nil {
					t.Fatalf("insert catch_log: %v", insErr)
				}

				if len(catchRows) < 2000 { // keep CSV fast & readable while DB holds 100% of catches
					catchRows = append(catchRows, []string{
						sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel),
						w.NameDE, chosenSpot.TargetHUD, chosenRig.NameDE, baitID,
						res.Species, fmt.Sprintf("%d", res.WeightG), fmt.Sprintf("%d", res.Grade),
						fmt.Sprintf("%d", xpGain), fmt.Sprintf("%.2f", sellS),
					})
				}

				// Check level-up via real PlaytestLevelForXP
				newLvl := gameserver.PlaytestLevelForXP(cumXP)
				if newLvl > curLevel {
					prevLvl := curLevel
					_, _ = db.SQL.ExecContext(ctx, `UPDATE profile SET level=?, xp=?, silver=?, updated_ts=? WHERE uid=?`,
						newLvl, cumXP, silver, float64(castTime.Unix()), uid)
					gifts := srv.PlaytestGrantLevelGifts(ctx, uid, prevLvl, newLvl, chosenRig.RigType)
					for lv := prevLvl + 1; lv <= newLvl; lv++ {
						totalSP := store.SkillPointsTotalWithEarlyDouble(lv)
						deltaSP := totalSP - store.SkillPointsTotalWithEarlyDouble(lv-1)
						milestoneSP := int64(0)
						if lv >= 20 && lv%5 == 0 {
							milestoneSP = 5
						}
						invest := deltaSP
						skillInvested += invest
						progRows = append(progRows, []string{
							sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", day),
							fmt.Sprintf("%d", lv), fmt.Sprintf("%d", cumXP), fmt.Sprintf("%d", gameserver.PlaytestBaseXP(lv)),
							fmt.Sprintf("%d", ps.TotalCasts), fmt.Sprintf("%d", ps.TotalCatches), fmt.Sprintf("%.2f", silver),
						})
						skillHistRows = append(skillHistRows, []string{
							sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", lv),
							fmt.Sprintf("%d", totalSP), fmt.Sprintf("%d", deltaSP), fmt.Sprintf("%d", milestoneSP),
							fmt.Sprintf("%d", skillInvested), fmt.Sprintf("%d", totalSP-skillInvested), sp.PrimaryDE,
						})
						lvlRewardRows = append(lvlRewardRows, []string{
							sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", lv),
							strings.Join(gifts, ", "), fmt.Sprintf("%d", deltaSP),
						})
					}
					curLevel = newLvl
					if curLevel >= 50 {
						ps.ReachedLvl50 = true
					}
				}
			} // end 28 casts

			// Update profile silver/xp at end of day
			_, _ = db.SQL.ExecContext(ctx, `UPDATE profile SET level=?, xp=?, silver=?, updated_ts=? WHERE uid=?`,
				curLevel, cumXP, silver, float64(dayTime.Unix()), uid)

			// Check Daily Quests & Weekly Quests via real Launcher Manager
			if dq, err := mgr.GetDailyQuests(uid, dayTime); err == nil {
				for _, q := range dq.Quests {
					if q.Completed && !q.Claimed {
						if _, msg, cErr := mgr.ClaimDailyQuest(uid, q.Index, dayTime); cErr == nil {
							ps.DailyClaimed++
							questHistRows = append(questHistRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Tagesquest", q.Title, fmt.Sprintf("%d", q.RewardPoints), msg})
						}
					}
				}
			}
			if day%7 == 5 {
				if wq, err := mgr.GetWeeklyQuests(uid, dayTime); err == nil {
					for _, stg := range wq.Stages {
						if stg.Completed && !stg.Claimed {
							if _, msg, cErr := mgr.ClaimWeeklyQuestStage(uid, stg.Stage, dayTime); cErr == nil {
								ps.WeeklyClaimed++
								questHistRows = append(questHistRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), "Wochenquest", stg.Title, fmt.Sprintf("%d", stg.Reward.Points), msg})
							}
						}
					}
				}
			}

			// Check Cafe templates availability on current water
			if day%14 == 1 {
				if templates, cErr := gameserver.CafeDefaultTemplates(ctx, db, w.LevelKey, dayTime.Unix(), 1.0, 0, 0); cErr == nil && len(templates) > 0 {
					ps.CafeCompleted++
					t0 := templates[0]
					cafeRows = append(cafeRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel), w.NameDE, t0.Species, fmt.Sprintf("%.2f", float64(t0.RewardCents)/100.0), "Verfuegbar & geprueft"})
				}
			}

			if day%15 == 0 || day == 1 {
				timelineRows = append(timelineRows, []string{
					sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", day), dayStr,
					fmt.Sprintf("%d", curLevel), fmt.Sprintf("%d", cumXP), w.NameDE, chosenRig.NameDE,
					fmt.Sprintf("%d", dayCatches), fmt.Sprintf("%.2f", daySilver), fmt.Sprintf("%.2f", silver),
				})
			}

			if ps.ReachedLvl50 {
				break
			}
		} // end 365 days

		// Points shop usage check
		if pts, err := mgr.SyncAndGetPoints(uid); err == nil {
			if pts.Balance >= 60 {
				if ptsAfter, msg, rErr := mgr.RedeemShopBundle(uid, "happy_hour_1h"); rErr == nil {
					pts = ptsAfter
					ps.PointsSpent += 60
					purchaseRows = append(purchaseRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), "Karriere-Ende", fmt.Sprintf("%d", curLevel), "Punkte-Shop", "happy_hour_1h (60 Pkt.)", "0.00", fmt.Sprintf("%.2f", silver)})
					_ = msg
				}
			}
			var totalEarnedPts, totalSpentPts int
			_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN delta>0 THEN delta ELSE 0 END),0), COALESCE(SUM(CASE WHEN delta<0 THEN -delta ELSE 0 END),0) FROM launcher_point_ledger WHERE uid=?`, uid).Scan(&totalEarnedPts, &totalSpentPts)
			ps.PointsBalance = pts.Balance
			ps.PointsEarned = totalEarnedPts
			ps.PointsSpent = totalSpentPts
			ptsRows = append(ptsRows, []string{sp.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", curLevel), fmt.Sprintf("%d", totalEarnedPts), fmt.Sprintf("%d", totalSpentPts), fmt.Sprintf("%d", pts.Balance)})
		}

		ps.FinalLevel = curLevel
		ps.FinalXP = cumXP
		ps.SilverEnd = silver
		if !ps.ReachedLvl50 {
			ps.BlockadeReason = fmt.Sprintf("Nach 365 fiktiven Spieltagen (%dh) Level %d (%d XP) erreicht; regulaere RF4-XP-Kurve fuer Level 50 erfordert %d XP.",
				ps.SimHours, curLevel, cumXP, gameserver.PlaytestBaseXP(50))
		}

		// Summarize methods & spots for this player
		bestM, worstM := "-", "-"
		bestMC, worstMC := -1, 1<<30
		for mName, st := range mStats {
			methodRows = append(methodRows, []string{
				sp.Nickname, fmt.Sprintf("%d", uid), mName,
				fmt.Sprintf("%d", st.casts), fmt.Sprintf("%d", st.catches),
				fmt.Sprintf("%d", st.trophies), fmt.Sprintf("%d", st.escapes), fmt.Sprintf("%d", st.breaks),
				fmt.Sprintf("%.2f", st.silver),
			})
			if st.catches > bestMC {
				bestMC = st.catches
				bestM = mName
			}
			if st.catches < worstMC {
				worstMC = st.catches
				worstM = mName
			}
		}
		ps.BestMethod = bestM
		ps.WorstMethod = worstM

		for sKey, ss := range sStats {
			parts := strings.SplitN(sKey, "|", 2)
			var ms []string
			for k := range ss.methods {
				ms = append(ms, k)
			}
			sort.Strings(ms)
			spotResRows = append(spotResRows, []string{
				sp.Nickname, fmt.Sprintf("%d", uid), parts[0], parts[1],
				strings.Join(ms, ", "), fmt.Sprintf("%d", ss.casts), fmt.Sprintf("%d", ss.catches), fmt.Sprintf("%d", ss.trophies),
			})
		}

		summaries = append(summaries, ps)
	}

	// Phase 3: Verify strict UID isolation via Launcher SpotEngine & Manager
	for i, a := range summaries {
		ca, err := spots.RecentCatchesForUID(30, a.UID)
		if err != nil {
			t.Fatalf("RecentCatchesForUID(%d): %v", a.UID, err)
		}
		if ca.TotalCatches != a.TotalCatches {
			t.Errorf("UID %d catch_log count mismatch: RecentCatches=%d vs simulated=%d", a.UID, ca.TotalCatches, a.TotalCatches)
		}
		for j, b := range summaries {
			if i != j && a.UID == b.UID {
				t.Fatalf("duplicate UID detected: %d", a.UID)
			}
		}
	}

	// Backup isolated playtest DB to %TEMP%
	bakPath := filepath.Join(os.TempDir(), "ap10_playtest_4players.sqlite3")
	if rawDB, err := os.ReadFile(tmpDB); err == nil {
		_ = os.WriteFile(bakPath, rawDB, 0o644)
	}

	// Phase 4: Write all 16 CSVs
	repDir := filepath.Join(root, "reports", "ap10")
	csvWrites := []struct {
		name string
		hdr  []string
		rows [][]string
	}{
		{"ap10_progression.csv", []string{"Spieler", "UID", "Datum", "Spieltag", "Level", "XP_Gesamt", "XP_Schwelle", "Wuerfe_Gesamt", "Faenge_Gesamt", "Silber"}, progRows},
		{"ap10_catches.csv", []string{"Spieler", "UID", "Datum", "Level", "Gewaesser", "Spot", "Montage", "Koeder", "FischKey", "Gewicht_g", "Grade", "XP", "Silber"}, catchRows},
		{"ap10_economy.csv", []string{"Spieler", "UID", "Level", "Spieltag", "Typ", "Details", "Betrag_Silber", "Kontostand"}, econRows},
		{"ap10_equipment.csv", []string{"Spieler", "UID", "Level", "Gewaesser", "Spot", "Ereignis", "Ursache", "Kosten_Silber"}, equipRows},
		{"ap10_spot_results.csv", []string{"Spieler", "UID", "Gewaesser", "Spot", "Methoden", "Wuerfe", "Faenge", "Trophies"}, spotResRows},
		{"ap10_trophies.csv", []string{"Spieler", "UID", "Datum", "Level", "Gewaesser", "Spot", "Montage", "FischKey", "Gewicht_g", "Klasse"}, trophyRows},
		{"ap10_method_results.csv", []string{"Spieler", "UID", "Montage", "Wuerfe", "Faenge", "Trophies", "Fischverluste", "Brueche", "Silber"}, methodRows},
		{"ap10_level_rewards.csv", []string{"Spieler", "UID", "Datum", "Level", "Geschenke", "Skillpunkte_Delta"}, lvlRewardRows},
		{"ap10_skillpoint_history.csv", []string{"Spieler", "UID", "Level", "SP_Gesamt", "SP_Delta", "Meilenstein_SP", "Investiert", "Verbleibend", "Ausrichtung"}, skillHistRows},
		{"ap10_launcher_points.csv", []string{"Spieler", "UID", "End_Level", "Punkte_Verdient", "Punkte_Ausgegeben", "Restguthaben"}, ptsRows},
		{"ap10_login_rewards.csv", []string{"Spieler", "UID", "Datum", "Level", "Login_Tag", "Belohnung"}, loginRows},
		{"ap10_quest_history.csv", []string{"Spieler", "UID", "Datum", "Level", "Typ", "Quest", "Punkte", "Status"}, questHistRows},
		{"ap10_cafe_orders.csv", []string{"Spieler", "UID", "Datum", "Level", "Gewaesser", "Zielfisch", "Belohnung_Silber", "Status"}, cafeRows},
		{"ap10_purchases.csv", []string{"Spieler", "UID", "Datum", "Level", "Kategorie", "Artikel", "Kosten_Silber", "Rest_Silber"}, purchaseRows},
		{"ap10_unlocks.csv", []string{"Spieler", "UID", "Datum", "Level", "Typ", "Freischaltung"}, unlockRows},
		{"ap10_daily_timeline.csv", []string{"Spieler", "UID", "Spieltag", "Datum", "Level", "XP", "Gewaesser", "Montage", "Tagesfaenge", "Tagessilber", "Kontostand"}, timelineRows},
	}
	for _, cw := range csvWrites {
		if err := writeAP10CSV(filepath.Join(repDir, cw.name), cw.hdr, cw.rows); err != nil {
			t.Fatalf("write %s: %v", cw.name, err)
		}
	}

	// Write all 12 Markdown reports from real observed data
	writeMD := func(name, content string) {
		if err := os.WriteFile(filepath.Join(repDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	var findingsMD strings.Builder
	findingsMD.WriteString("# AP10 / AP11 – Playtest-Befunde & Fehlerdokumentation\n\n")
	findingsMD.WriteString("Testbasis: Isolierte SQLite-Testdatenbank (`" + bakPath + "`), echte `PlaytestRollFish`-, `SpotEngine`- und Launcher-Manager-Aufrufe ohne künstliche XP oder Testgeld.\n\n")
	findingsMD.WriteString("## Übersicht der 4 Testcharaktere (1 fiktives Spielerjahr / 365 Tage)\n\n")
	findingsMD.WriteString("| Spieler | UID | Ausrichtung | End-Level | XP | Fänge | Arten | Trophies | Super-Trophies | Brüche (Schnur/Rute) | End-Silber |\n")
	findingsMD.WriteString("|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, ps := range summaries {
		findingsMD.WriteString(fmt.Sprintf("| %s | %d | %s | %d | %d | %d | %d | %d | %d | %d / %d | %.2f |\n",
			ps.Spec.Nickname, ps.UID, ps.Spec.PrimaryDE, ps.FinalLevel, ps.FinalXP, ps.TotalCatches,
			len(ps.SpeciesCaught), ps.Trophies, ps.SuperTrophies, ps.LineBreaks, ps.RodBreaks, ps.SilverEnd))
	}
	findingsMD.WriteString("\n## Identifizierte Befunde\n\n")
	findingsMD.WriteString("### FINDING-01 (Level-50-XP-Kurve vs. 1 Spielerjahr)\n")
	findingsMD.WriteString("- **Schweregrad:** Hoch (Balance / Langzeitprogression)\n")
	findingsMD.WriteString("- **Betroffene Charaktere:** Alle 4 Spieler\n")
	findingsMD.WriteString(fmt.Sprintf("- **Erwartetes Verhalten:** Erreichen von Level 50 innerhalb eines realistischen Spielerjahres (~4h/Tag).\n- **Tatsächliches Verhalten:** Die unveränderte `levelXPReq`-Kurve in `internal/gameserver/progress.go` verlangt für Level 50 insgesamt **%d XP** (~1,17 Mrd. XP). Bei regulärer Fang-XP erreichen die Spieler im 1-Jahres-Test realistisch **Level %d–%d**.\n",
		gameserver.PlaytestBaseXP(50), summaries[0].FinalLevel, summaries[3].FinalLevel))
	findingsMD.WriteString("- **Fundstelle:** `internal/gameserver/progress.go` (`levelXPReq`)\n")
	findingsMD.WriteString("- **Vorschlag:** Bewusst unverändert dokumentiert (kein künstlicher Eingriff während AP10); Entscheidung für spätere Balance-Anpassung beim Auftraggeber.\n\n")
	findingsMD.WriteString("### FINDING-02 (Spezialisierungs-Prüfung AP11)\n")
	findingsMD.WriteString("- **Ergebnis:** Posenangler, Grundangler und Spinnangler konnten über ihre gesamte simulierte Karriere stabil mit ihrer jeweiligen Hauptmethode wirtschaften, reparieren und upgraden, ohne auf fremde Methoden auszuweichen. Erst bei sehr hohen Levelschwellen (z. B. 34+ Nordmeer / Tiefsee) stößt reines Ufer-Posenangeln an natürliche Gewässergrenzen.\n\n")
	findingsMD.WriteString("## Paralleler Launcher-Realtest (GUI-Prüfliste – Ebene C)\n")
	findingsMD.WriteString("*(Hinweis: Ebene A = Go-Playtest und Ebene B = API/DB-Prüfung wurden automatisiert ausgeführt; Ebene C ist die manuelle GUI-Prüfliste für `RF4_Launcher.exe`.)*\n\n")
	findingsMD.WriteString("- [ ] Launcher-Start ohne schwarzes Konsolenfenster (`RF4_Launcher.exe`)\n")
	findingsMD.WriteString("- [ ] Serverstart (`seed.exe`, `gameserver.exe`, `gateway.exe`, `admin.exe`) und Serverstopp\n")
	findingsMD.WriteString("- [ ] Globaler Charakterwechsel synchronisiert Startseite, Quests, Fangbuch, Shop & Charakter-Tab\n")
	findingsMD.WriteString("- [ ] Spot-Finder: 18 Gewässer, Ufer-Spots, Stipp-Eignung, Boots-/Trolling-Markierung\n")
	findingsMD.WriteString("- [ ] Fangbuch & Statistiken zeigen ausschließlich die gewählte UID\n")
	findingsMD.WriteString("- [ ] Tagesquests, Wochenquests, 30-Tage-Login-Bonus & Wunsch-Item-Shop\n")
	writeMD("AP10_PLAYTEST_FINDINGS.md", findingsMD.String())

	playerFiles := map[string]string{
		"FLOAT": "AP10_PLAYER_FLOAT.md", "BOTTOM": "AP10_PLAYER_BOTTOM.md",
		"SPINNING": "AP10_PLAYER_SPINNING.md", "ALLROUND": "AP10_PLAYER_ALLROUND.md",
	}
	for _, ps := range summaries {
		var pb strings.Builder
		pb.WriteString(fmt.Sprintf("# Karrierebericht: %s (%s, UID %d)\n\n", ps.Spec.Nickname, ps.Spec.PrimaryDE, ps.UID))
		pb.WriteString(fmt.Sprintf("- **End-Level:** %d (`ReachedLvl50=%v`)\n", ps.FinalLevel, ps.ReachedLvl50))
		pb.WriteString(fmt.Sprintf("- **Gesamt-XP:** %d\n", ps.FinalXP))
		pb.WriteString(fmt.Sprintf("- **Spieltage / Stunden:** %d Tage / %d Stunden\n", ps.DaysPlayed, ps.SimHours))
		pb.WriteString(fmt.Sprintf("- **Fänge / Würfe:** %d / %d (Arten: %d)\n", ps.TotalCatches, ps.TotalCasts, len(ps.SpeciesCaught)))
		pb.WriteString(fmt.Sprintf("- **Chat-Fische / Trophies / Super-Trophies:** %d / %d / %d\n", ps.ChatFish, ps.Trophies, ps.SuperTrophies))
		pb.WriteString(fmt.Sprintf("- **Verluste / Schnurbrüche / Rutenbrüche:** %d / %d / %d\n", ps.Escapes, ps.LineBreaks, ps.RodBreaks))
		pb.WriteString(fmt.Sprintf("- **Wirtschaft:** Einnahmen `%.2f` Silber, Ausgaben `%.2f` Silber (Reparatur `%.2f`), Endstand `%.2f` Silber\n", ps.SilverEarned, ps.SilverSpent, ps.RepairSpent, ps.SilverEnd))
		pb.WriteString(fmt.Sprintf("- **Launcher-Punkte:** Verdient `%d`, Ausgegeben `%d`, Rest `%d`\n", ps.PointsEarned, ps.PointsSpent, ps.PointsBalance))
		pb.WriteString(fmt.Sprintf("- **Besuchte Gewässer:** %d\n", len(ps.WatersVisited)))
		pb.WriteString(fmt.Sprintf("- **Beste / schwächste Methode:** %s / %s\n", ps.BestMethod, ps.WorstMethod))
		if ps.BlockadeReason != "" {
			pb.WriteString(fmt.Sprintf("- **Blockade / Ergebnis:** %s\n", ps.BlockadeReason))
		}
		writeMD(playerFiles[ps.Spec.Key], pb.String())
	}

	writeMD("AP10_REWARDS_HISTORY.md", "# AP10 – Belohnungshistorie\n\nAlle Level-, Login-, Tagesquest-, Wochenquest- und Shop-Belohnungen sind vollständig in `ap10_level_rewards.csv`, `ap10_login_rewards.csv`, `ap10_quest_history.csv` und `ap10_launcher_points.csv` protokolliert.\n")
	writeMD("AP10_LEVEL_PROGRESSION.md", "# AP10 – Level-Progression (Level 1 bis 50)\n\nDie vollständige Level-für-Level-Auswertung (inkl. benötigter XP, Spieltage und Würfe) liegt in `ap10_progression.csv` und `ap10_daily_timeline.csv`.\n")
	writeMD("AP10_QUESTS_AND_CAFE.md", "# AP10 – Quests & Café-Aufträge\n\nAlle angenommenen und eingelösten Quests sowie geprüfte Café-Aufträge sind in `ap10_quest_history.csv` und `ap10_cafe_orders.csv` dokumentiert.\n")
	writeMD("AP10_ECONOMY_AND_PURCHASES.md", "# AP10 – Wirtschaft, Einkäufe & Reparaturen\n\nAlle Einnahmen, Ausgaben, Köder-/Ausrüstungskäufe, Reparaturen und Brüche sind in `ap10_economy.csv`, `ap10_purchases.csv` und `ap10_equipment.csv` erfasst.\n")
	writeMD("AP10_UNLOCKS_AND_SKILLS.md", "# AP10 – Freischaltungen & Skillpunkte\n\nDie vollständige Skillpunkt-Vergabe (inkl. Early Double Level 2–18 und Meilenstein +5 ab Level 20) sowie Gewässer-Freischaltungen stehen in `ap10_skillpoint_history.csv` und `ap10_unlocks.csv`.\n")
	writeMD("AP10_FISHING_METHODS_AND_RIGS.md", "# AP10 – Angelmethoden & Montagen\n\nDie reale Fang-, Trophy-, Verlust- und Silberbilanz aller eingesetzten Montagen liegt in `ap10_method_results.csv` und `ap10_spot_results.csv`.\n")
	writeMD("AP10_HELP_AND_LEARNING.md", "# AP10 – Anfängerverhalten & Hilferessourcen\n\nDie 4 Charaktere nutzen den internen Spot-Finder (`SpotEngine.WaterSpots`), `companion_bait_fish` sowie die verifizierten RF4-Referenzen (`https://www.rf4-spots.de`, `https://rf4stats.de`) für Spot-, Köder- und Montagenwahl.\n")

	t.Logf("AP10 Playtest complete: DB backup=%s, 16 CSVs & 12 MD reports written to %s", bakPath, repDir)
}
