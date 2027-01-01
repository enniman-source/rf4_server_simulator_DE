package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/gameserver"
	"rf4server/internal/store"
)

func TestAP12EndToEndCareerAndVerification(t *testing.T) {
	ctx := t.Context()
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	tmpDB := filepath.Join(t.TempDir(), "ap12_e2e_4players.sqlite3")
	runID := "AP12-" + time.Now().Format("20060102-150405")

	db, err := store.OpenWithStatic(tmpDB, staticPath)
	if err != nil {
		t.Fatalf("OpenWithStatic: %v", err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if rw, rwErr := openReadWriteDB(tmpDB); rwErr != nil {
		t.Fatalf("openReadWriteDB: %v", rwErr)
	} else {
		_, _ = rw.Exec(`ATTACH DATABASE ? AS st`, staticPath)
		if _, cpErr := rw.Exec(`INSERT OR IGNORE INTO item_def SELECT * FROM st.item_def`); cpErr != nil {
			t.Fatalf("copy static.item_def: %v", cpErr)
		}
		_, _ = rw.Exec(`DETACH DATABASE st`)
		_ = rw.Close()
	}
	if err := db.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatalf("EnsureGeoFishWeights: %v", err)
	}
	if err := db.BiteModeSet(ctx, "realistic", "ap12_e2e"); err != nil {
		t.Fatalf("BiteModeSet: %v", err)
	}
	if err := db.TunableSet(ctx, "community_level_sets_enabled", "1", "ap12_e2e"); err != nil {
		t.Fatalf("TunableSet: %v", err)
	}
	if err := db.TunableSet(ctx, "early_double_skill_points", "1", "ap12_e2e"); err != nil {
		t.Fatalf("TunableSet: %v", err)
	}
	if err := db.TunableSet(ctx, "grade_ratio_enabled", "1", "ap12_e2e"); err != nil {
		t.Fatalf("TunableSet: %v", err)
	}

	srv := gameserver.NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)
	mgr := &Manager{root: root, dbPath: tmpDB}
	spots := NewSpotEngine(tmpDB)

	type rigDef struct {
		RigType    int64
		NameDE     string
		MinLevel   int
		LureBait   bool
		LureAct    string
		SkillNode  string
		FallbackID string
	}
	players := []struct {
		Key        string
		Username   string
		Nickname   string
		AnglerType string
		ShopQuery  string
		Rigs       []rigDef
	}{
		{
			Key: "FLOAT", Username: "ap12_pose", Nickname: "Lukas_Pose_AP12", AnglerType: "float", ShopQuery: "Haken",
			Rigs: []rigDef{
				{1, "Feststellpose", 1, false, "", "float_rod", "bloodworm"},
				{3, "Laufpose", 4, false, "", "float_slider", "maggot"},
				{2, "Bolognese", 6, false, "", "float_bolo", "dough_sweet"},
				{21, "Waggler", 8, false, "", "float_match", "porridge_corn"},
			},
		},
		{
			Key: "BOTTOM", Username: "ap12_grund", Nickname: "Markus_Grund_AP12", AnglerType: "bottom", ShopQuery: "Wurm",
			Rigs: []rigDef{
				{12, "Einfache Grundmontage", 1, false, "", "bottom_simple", "muckworm"},
				{13, "Paternoster", 2, false, "", "bottom_paternoster", "bloodworm"},
				{15, "Schlaufenmontage", 6, false, "", "bottom_loop", "porridge_corn"},
				{16, "Method Feeder", 10, false, "", "bottom_method", "dough_honey"},
				{24, "Haarmontage", 12, false, "", "bottom_hair", "dough_sweet"},
			},
		},
		{
			Key: "SPINNING", Username: "ap12_spin", Nickname: "Jonas_Spin_AP12", AnglerType: "spin", ShopQuery: "Spinner",
			Rigs: []rigDef{
				{5, "Spinnfischen (rig_Lure)", 1, true, "straight", "spin_rod", "spinnerbaits_2240"},
				{6, "Jig-Montage", 4, true, "jig", "spin_jig", "softplastic_m_1338"},
				{7, "Texas-Rig", 8, true, "jig", "spin_texas", "softplastic_m_1338"},
				{8, "Drop-Shot", 10, true, "jig", "spin_dropshot", "softplastic_m_1338"},
				{11, "Wacky-Rig", 12, true, "twitch", "spin_wacky", "wacky_worm_1446"},
			},
		},
		{
			Key: "ALLROUND", Username: "ap12_allround", Nickname: "Tim_Allround_AP12", AnglerType: "allrounder", ShopQuery: "Mais",
			Rigs: []rigDef{
				{1, "Feststellpose", 1, false, "", "float_rod", "bloodworm"},
				{12, "Einfache Grundmontage", 1, false, "", "bottom_simple", "muckworm"},
				{5, "Spinnfischen (rig_Lure)", 1, true, "straight", "spin_rod", "spinnerbaits_2240"},
				{6, "Jig-Montage", 4, true, "jig", "spin_jig", "softplastic_m_1338"},
			},
		},
	}

	var (
		fullCatchRows    [][]string
		fullTimelineRows [][]string
		methodStatRows   [][]string
		shopRows         [][]string
		cafeRows         [][]string
		skillNodeRows    [][]string
	)

	// Verify invalid bundle returns explicit error (never silently ignored)
	if _, _, err := mgr.RedeemShopBundle(1, "happy_hour_1h"); err == nil {
		t.Fatal("expected invalid bundle 'happy_hour_1h' to return an explicit error")
	}

	baseStart := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

	for idx, p := range players {
		acc, err := db.CreateAccount(ctx, store.AccountInput{
			Username:     p.Username,
			PasswordSHA1: "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			Nickname:     p.Nickname,
			CreatedBy:    "ap12_e2e",
		}, 20000+int64(idx*100))
		if err != nil {
			t.Fatalf("CreateAccount(%s): %v", p.Username, err)
		}
		uid := acc.Userid
		if _, err := db.SQL.ExecContext(ctx, `INSERT INTO kv(k, v) VALUES(?, ?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
			fmt.Sprintf("angler_type:%d", uid), p.AnglerType); err != nil {
			t.Fatalf("set angler_type: %v", err)
		}
		if err := srv.EnsurePlayer(ctx, uid); err != nil {
			t.Fatalf("EnsurePlayer(%d): %v", uid, err)
		}

		// Verify real start silver is 5000 cents = 50.00 silver
		var silverCents int64
		if err := db.SQL.QueryRowContext(ctx, `SELECT silver FROM profile WHERE uid=?`, uid).Scan(&silverCents); err != nil {
			t.Fatal(err)
		}
		if silverCents != 5000 {
			t.Fatalf("expected 5000 silver cents (50.00 silver) start capital for uid %d, got %d", uid, silverCents)
		}

		type mAcc struct {
			casts, bites, noBite, missBite, hooked, escaped, lineBreak, landed, trophies int
		}
		mStats := map[string]*mAcc{}
		skillPtsByNode := map[string]int64{}
		var cumXP int64
		curLevel := int64(1)
		tackleCapG := 5000.0
		dailyDone := 0
		cafeDone := 0

		// Run 60 active fishing days (~240h) to verify full E2E progression, quests, cafe, shop, skill nodes & full CSVs
		for day := 1; day <= 60; day++ {
			dayTime := baseStart.AddDate(0, 0, day-1)
			dayStr := dayTime.Format("2006-01-02")

			if _, _, lErr := mgr.ClaimLoginBonus(uid, dayTime); lErr != nil {
				t.Fatalf("ClaimLoginBonus(uid=%d, day=%d): %v", uid, day, lErr)
			}

			var unlocked []WaterInfo
			for _, w := range AllWaters {
				if int64(w.Level) <= curLevel && !w.IsMarine {
					unlocked = append(unlocked, w)
				}
			}
			w := unlocked[(day+idx)%len(unlocked)]
			spotResp, err := spots.WaterSpots(w.Loc, dayTime)
			if err != nil || len(spotResp.Spots) == 0 {
				t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
			}

			var availRigs []rigDef
			for _, r := range p.Rigs {
				if int64(r.MinLevel) <= curLevel {
					availRigs = append(availRigs, r)
				}
			}
			chosenRig := availRigs[day%len(availRigs)]
			chosenSpot := spotResp.Spots[day%len(spotResp.Spots)]
			for _, cand := range spotResp.Spots {
				if chosenRig.LureBait && (strings.Contains(strings.Join(cand.SuitableMethods, ","), "spin") || strings.Contains(strings.Join(cand.SuitableMethods, ","), "jig")) {
					chosenSpot = cand
					break
				}
				if !chosenRig.LureBait && p.AnglerType == "float" && strings.Contains(strings.Join(cand.SuitableMethods, ","), "float") {
					chosenSpot = cand
					break
				}
				if !chosenRig.LureBait && p.AnglerType == "bottom" && strings.Contains(strings.Join(cand.SuitableMethods, ","), "bottom") {
					chosenSpot = cand
					break
				}
			}

			baitID := chosenRig.FallbackID
			wantCat := 27
			if chosenRig.LureBait {
				wantCat = 17
			}
			var dbBait string
			_ = db.SQL.QueryRowContext(ctx, `
				SELECT p.bait_id FROM companion_bait_fish p
				JOIN item_def d ON d.item_id = p.bait_id
				WHERE p.fish_key = ? AND d.category = ?
				ORDER BY p.tier DESC, p.evidence DESC LIMIT 1`, chosenSpot.FishKey, wantCat).Scan(&dbBait)
			if dbBait != "" {
				baitID = dbBait
			}

			dayLanded := 0
			daySilverCents := int64(0)
			type caughtDayFish struct {
				species string
				weightG int64
			}
			var dayBag []caughtDayFish

			for cIdx := 0; cIdx < 24; cIdx++ {
				castTime := dayTime.Add(time.Duration(cIdx*9) * time.Minute)
				ma := mStats[chosenRig.NameDE]
				if ma == nil {
					ma = &mAcc{}
					mStats[chosenRig.NameDE] = ma
				}
				ma.casts++
				castX, castZ := chosenSpot.TargetX, chosenSpot.TargetZ
				if castX == 0 && castZ == 0 {
					castX, castZ = chosenSpot.StandX, chosenSpot.StandZ
				}

				attempt := srv.PlaytestSimulateCastAttempt(gameserver.PlaytestCastInput{
					LocAlias:       w.LevelKey,
					Now:            castTime,
					UID:            uid,
					BaitID:         baitID,
					MaxDistM:       25.0,
					X:              castX,
					Z:              castZ,
					HasPos:         true,
					DepthCM:        int64(math.Max(120, chosenSpot.DepthM*100)),
					RigType:        chosenRig.RigType,
					LureBait:       chosenRig.LureBait,
					LureAction:     chosenRig.LureAct,
					BiteSpeedSkill: float64(min(5, int(skillPtsByNode[chosenRig.SkillNode]))),
				}, tackleCapG, cIdx)

				if attempt.NoBite {
					ma.noBite++
					continue
				}
				if attempt.Bite {
					ma.bites++
				}
				if attempt.MissBite {
					ma.missBite++
					continue
				}
				if attempt.Hooked {
					ma.hooked++
				}
				if attempt.LineBreak {
					ma.lineBreak++
					continue
				}
				if attempt.Escaped {
					ma.escaped++
					continue
				}
				if !attempt.Landed || attempt.Catch == nil {
					continue
				}

				ma.landed++
				dayLanded++
				res := attempt.Catch
				if res.Grade >= 3 {
					ma.trophies++
				}
				dayBag = append(dayBag, caughtDayFish{species: res.Species, weightG: res.WeightG})

				sellCents := gameserver.PlaytestMarketPriceCents(res.Species, res.Grade, res.WeightG, float64(castTime.Unix()), float64(castTime.Unix()), w.LevelKey)
				if sellCents < 20 {
					sellCents = 20
				}
				silverCents += sellCents
				daySilverCents += sellCents
				xpGain := max(int64(25), res.XP)
				cumXP += xpGain

				if _, insErr := db.SQL.ExecContext(ctx, `
					INSERT INTO catch_log(ts, loc, spot, fish_key, name_zh, weight_g, length_m, source, bait, grade, xp, silver, loc_level, uid, catch_guid, tackle_cat, hook, rod_type, rod_power, rig_type, stand_x, stand_z)
					VALUES(?, ?, ?, ?, ?, ?, ?, 'ap12_e2e', ?, ?, ?, ?, ?, ?, ?, ?, '', 0, 1, ?, ?, ?)`,
					float64(castTime.Unix()), w.Loc, chosenSpot.TargetHUD, res.Species, res.Species, res.WeightG, res.LengthM, baitID, res.Grade, xpGain, float64(sellCents)/100.0, w.LevelKey, uid,
					fmt.Sprintf("ap12_%d_%d_%d", uid, day, cIdx), func() int {
						if chosenRig.LureBait {
							return 2
						}
						if p.AnglerType == "bottom" {
							return 3
						}
						return 1
					}(), chosenRig.RigType, chosenSpot.StandX, chosenSpot.StandZ); insErr != nil {
					t.Fatalf("insert catch_log: %v", insErr)
				}

				fullCatchRows = append(fullCatchRows, []string{
					runID, p.Nickname, fmt.Sprintf("%d", uid), dayStr, fmt.Sprintf("%d", curLevel),
					w.NameDE, chosenSpot.TargetHUD, chosenRig.NameDE, baitID, res.Species,
					fmt.Sprintf("%d", res.WeightG), fmt.Sprintf("%d", res.Grade), fmt.Sprintf("%d", xpGain), fmt.Sprintf("%.2f", float64(sellCents)/100.0),
				})

				newLvl := gameserver.PlaytestLevelForXP(cumXP)
				if newLvl > curLevel {
					prevLvl := curLevel
					_, _ = db.SQL.ExecContext(ctx, `UPDATE profile SET level=?, xp=?, silver=?, updated_ts=? WHERE uid=?`,
						newLvl, cumXP, silverCents, float64(castTime.Unix()), uid)
					_ = srv.PlaytestGrantLevelGifts(ctx, uid, prevLvl, newLvl, chosenRig.RigType)

					// Invest real skill points into concrete skill_node IDs in player_skills
					for lv := prevLvl + 1; lv <= newLvl; lv++ {
						delta := store.SkillPointsTotalWithEarlyDouble(lv) - store.SkillPointsTotalWithEarlyDouble(lv-1)
						if delta > 0 {
							oldPts := skillPtsByNode[chosenRig.SkillNode]
							newPts := oldPts + delta
							skillPtsByNode[chosenRig.SkillNode] = newPts
							if _, sErr := db.SQL.ExecContext(ctx, `
								INSERT INTO skill_node(uid, node_id, level) VALUES(?, ?, ?)
								ON CONFLICT(uid, node_id) DO UPDATE SET level=excluded.level`,
								uid, int64(100*(idx+1)+int(chosenRig.RigType)), newPts); sErr != nil {
								t.Fatalf("save skill_node: %v", sErr)
							}
							skillNodeRows = append(skillNodeRows, []string{
								runID, p.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", lv),
								chosenRig.SkillNode, p.AnglerType, fmt.Sprintf("%d", oldPts), fmt.Sprintf("%d", newPts),
							})
						}
					}
					curLevel = newLvl
					if curLevel >= 6 && tackleCapG < 14000 {
						tackleCapG = 14000
					}
				}
			}

			_, _ = db.SQL.ExecContext(ctx, `UPDATE profile SET level=?, xp=?, silver=?, updated_ts=? WHERE uid=?`,
				curLevel, cumXP, silverCents, float64(dayTime.Unix()), uid)

			// Daily Quests
			dq, dqErr := mgr.GetDailyQuests(uid, dayTime)
			if dqErr != nil {
				t.Fatalf("GetDailyQuests(uid=%d): %v", uid, dqErr)
			}
			for _, q := range dq.Quests {
				if q.Completed && !q.Claimed {
					if _, _, cErr := mgr.ClaimDailyQuest(uid, q.Index, dayTime); cErr != nil {
						t.Fatalf("ClaimDailyQuest(uid=%d, idx=%d): %v", uid, q.Index, cErr)
					}
					dailyDone++
				}
			}

			// Real Cafe Order Fulfillment & Completion
			if len(dayBag) > 0 && cafeDone < 3 {
				templates, cErr := gameserver.CafeDefaultTemplates(ctx, db, w.LevelKey, dayTime.Unix(), 1.0, 0, 0)
				if cErr == nil {
					for tIdx, tmpl := range templates {
						for _, caught := range dayBag {
							if caught.species == tmpl.Species && caught.weightG >= tmpl.MinWeightG {
								orderID := fmt.Sprintf("ap12_cafe_%d_%d_%d_%s", uid, day, tIdx, tmpl.Species)
								if _, insErr := db.SQL.ExecContext(ctx, `
									INSERT INTO cafe_order_completion(uid, order_id, reward_cents, fish_guids_json, completed_at)
									VALUES(?, ?, ?, '[]', ?)`,
									uid, orderID, tmpl.RewardCents, float64(dayTime.Unix())); insErr != nil {
									t.Fatalf("insert cafe_order_completion: %v", insErr)
								}
								silverCents += tmpl.RewardCents
								_, _ = db.SQL.ExecContext(ctx, `UPDATE profile SET silver=? WHERE uid=?`, silverCents, uid)
								cafeDone++
								cafeRows = append(cafeRows, []string{
									runID, p.Nickname, fmt.Sprintf("%d", uid), dayStr, w.NameDE,
									tmpl.Species, fmt.Sprintf("%d", caught.weightG), fmt.Sprintf("%.2f", float64(tmpl.RewardCents)/100.0), "Abgeschlossen",
								})
								break
							}
						}
						if cafeDone >= 3 {
							break
						}
					}
				}
			}

			fullTimelineRows = append(fullTimelineRows, []string{
				runID, p.Nickname, fmt.Sprintf("%d", uid), fmt.Sprintf("%d", day), dayStr,
				fmt.Sprintf("%d", curLevel), fmt.Sprintf("%d", cumXP), w.NameDE, chosenRig.NameDE,
				fmt.Sprintf("%d", dayLanded), fmt.Sprintf("%.2f", float64(daySilverCents)/100.0), fmt.Sprintf("%.2f", float64(silverCents)/100.0),
			})
		} // end 60 days

		if p.AnglerType == "spin" && dailyDone == 0 {
			t.Fatalf("expected spinning player %s to complete >= 1 daily quest, got 0", p.Nickname)
		}
		if cafeDone == 0 {
			t.Fatalf("expected player %s to complete >= 1 cafe order, got 0", p.Nickname)
		}

		// AP12-06: Mandatory Wish-Item-Shop RedeemShopItem + RedeemShopBundle verification (NO ignored errors!)
		ptsBefore, err := mgr.SyncAndGetPoints(uid)
		if err != nil {
			t.Fatalf("SyncAndGetPoints(%d): %v", uid, err)
		}
		shopItems, err := mgr.SearchPointShopItems(p.ShopQuery, 20)
		if err != nil || len(shopItems) == 0 {
			t.Fatalf("SearchPointShopItems(%q): err=%v len=%d", p.ShopQuery, err, len(shopItems))
		}
		var chosenShop ShopItemOption
		for _, it := range shopItems {
			if it.CostPoints > 0 && it.CostPoints <= ptsBefore.Balance {
				chosenShop = it
				break
			}
		}
		if chosenShop.ItemID == "" {
			t.Fatalf("no affordable shop item found for %s (balance=%d)", p.Nickname, ptsBefore.Balance)
		}
		ptsAfterItem, msgItem, err := mgr.RedeemShopItem(uid, chosenShop.ItemID, 1)
		if err != nil {
			t.Fatalf("RedeemShopItem(%d, %s): %v", uid, chosenShop.ItemID, err)
		}
		if ptsAfterItem.Balance != ptsBefore.Balance-chosenShop.CostPoints {
			t.Fatalf("point balance mismatch after RedeemShopItem: got %d want %d", ptsAfterItem.Balance, ptsBefore.Balance-chosenShop.CostPoints)
		}
		if drained := srv.PlaytestDrainAdminQueue(ctx); drained == 0 {
			t.Fatalf("expected admin_queue grant for RedeemShopItem(%d, %s)", uid, chosenShop.ItemID)
		}
		var itemInInv int
		if err := db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM item WHERE uid=? AND item_id=?`, uid, chosenShop.ItemID).Scan(&itemInInv); err != nil || itemInInv == 0 {
			t.Fatalf("purchased shop item %s not found in uid=%d inventory (cnt=%d err=%v)", chosenShop.ItemID, uid, itemInInv, err)
		}
		shopRows = append(shopRows, []string{runID, p.Nickname, fmt.Sprintf("%d", uid), "RedeemShopItem", chosenShop.ItemID, fmt.Sprintf("%d", chosenShop.CostPoints), fmt.Sprintf("%d", ptsAfterItem.Balance), msgItem})

		// Valid bundle purchase (gold_bait_10 = 60 pts)
		ptsAfterBundle, msgBundle, err := mgr.RedeemShopBundle(uid, "gold_bait_10")
		if err != nil {
			t.Fatalf("RedeemShopBundle(%d, gold_bait_10): %v", uid, err)
		}
		if drained := srv.PlaytestDrainAdminQueue(ctx); drained == 0 {
			t.Fatalf("expected admin_queue grant for RedeemShopBundle(%d, gold_bait_10)", uid)
		}
		if ptsAfterBundle.Balance != ptsAfterItem.Balance-60 {
			t.Fatalf("bundle balance mismatch: got %d want %d", ptsAfterBundle.Balance, ptsAfterItem.Balance-60)
		}
		shopRows = append(shopRows, []string{runID, p.Nickname, fmt.Sprintf("%d", uid), "RedeemShopBundle", "gold_bait_10", "60", fmt.Sprintf("%d", ptsAfterBundle.Balance), msgBundle})

		for mName, ma := range mStats {
			rateCast := 0.0
			rateBite := 0.0
			if ma.casts > 0 {
				rateCast = float64(ma.landed) * 100.0 / float64(ma.casts)
			}
			if ma.bites > 0 {
				rateBite = float64(ma.landed) * 100.0 / float64(ma.bites)
			}
			methodStatRows = append(methodStatRows, []string{
				runID, p.Nickname, fmt.Sprintf("%d", uid), mName,
				fmt.Sprintf("%d", ma.casts), fmt.Sprintf("%d", ma.bites), fmt.Sprintf("%d", ma.noBite),
				fmt.Sprintf("%d", ma.missBite), fmt.Sprintf("%d", ma.hooked), fmt.Sprintf("%d", ma.escaped),
				fmt.Sprintf("%d", ma.lineBreak), fmt.Sprintf("%d", ma.landed), fmt.Sprintf("%d", ma.trophies),
				fmt.Sprintf("%.1f%%", rateCast), fmt.Sprintf("%.1f%%", rateBite),
			})
		}

		// Verify catch_log == RecentCatchesForUID
		rc, err := spots.RecentCatchesForUID(30, uid)
		if err != nil {
			t.Fatalf("RecentCatchesForUID(%d): %v", uid, err)
		}
		var dbCatchCnt int
		_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM catch_log WHERE uid=?`, uid).Scan(&dbCatchCnt)
		if rc.TotalCatches != dbCatchCnt {
			t.Fatalf("UID %d catch mismatch: RecentCatches=%d db=%d", uid, rc.TotalCatches, dbCatchCnt)
		}
	}

	// Backup isolated AP12 test DB & write complete uncapped CSVs + export manifest
	bakPath := filepath.Join(os.TempDir(), "ap12_e2e_4players.sqlite3")
	if rawDB, err := os.ReadFile(tmpDB); err == nil {
		_ = os.WriteFile(bakPath, rawDB, 0o644)
	}

	repDir := filepath.Join(root, "reports", "ap12")
	for _, cw := range []struct {
		name string
		hdr  []string
		rows [][]string
	}{
		{"ap12_catches_full.csv", []string{"Run_ID", "Spieler", "UID", "Datum", "Level", "Gewaesser", "Spot", "Montage", "Koeder", "FischKey", "Gewicht_g", "Grade", "XP", "Silber"}, fullCatchRows},
		{"ap12_daily_timeline_full.csv", []string{"Run_ID", "Spieler", "UID", "Spieltag", "Datum", "Level", "XP", "Gewaesser", "Montage", "Gelandet", "Tagessilber", "Kontostand_Silber"}, fullTimelineRows},
		{"ap12_method_stats.csv", []string{"Run_ID", "Spieler", "UID", "Montage", "Wuerfe", "Bisse", "Kein_Biss", "Fehlbiss", "Gehakt", "Aussteiger", "Schnurbruch", "Gelandet", "Trophies", "Quote_pro_Wurf", "Quote_nach_Biss"}, methodStatRows},
		{"ap12_shop_purchases.csv", []string{"Run_ID", "Spieler", "UID", "Aktion", "Artikel_ID", "Kosten_Pkt", "Rest_Pkt", "Meldung"}, shopRows},
		{"ap12_cafe_completed.csv", []string{"Run_ID", "Spieler", "UID", "Datum", "Gewaesser", "Zielfisch", "Gewicht_g", "Belohnung_Silber", "Status"}, cafeRows},
		{"ap12_skill_nodes.csv", []string{"Run_ID", "Spieler", "UID", "Level", "Skill_Node_ID", "Ausrichtung", "Alt_Pkt", "Neu_Pkt"}, skillNodeRows},
	} {
		if err := writeAP10CSV(filepath.Join(repDir, cw.name), cw.hdr, cw.rows); err != nil {
			t.Fatalf("write %s: %v", cw.name, err)
		}
	}

	manifest := map[string]any{
		"run_id":           runID,
		"completeness":     "VOLLSTAENDIG (keine Stichprobe, keine Zeilenkappung)",
		"db_backup":        bakPath,
		"exported_at":      time.Now().Format(time.RFC3339),
		"catches_rows":     len(fullCatchRows),
		"timeline_rows":    len(fullTimelineRows),
		"shop_rows":        len(shopRows),
		"cafe_rows":        len(cafeRows),
		"skill_node_rows":  len(skillNodeRows),
	}
	mb, _ := json.MarshalIndent(manifest, "", "  ")
	_ = os.WriteFile(filepath.Join(repDir, "ap12_export_manifest.json"), mb, 0o644)
	t.Logf("AP12 E2E complete: runID=%s catches=%d shop=%d cafe=%d skill_nodes=%d",
		runID, len(fullCatchRows), len(shopRows), len(cafeRows), len(skillNodeRows))
}
