package gameserver

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/i18n"
	"rf4server/internal/store"
)

type ap15WaterNode struct {
	nr           int
	alias        string
	loc          string
	nameDE       string
	unlockLvl    int
	boatStoreID  string
	boatTicketID string
}

var all18WatersOrder = []ap15WaterNode{
	{1, "level_001_lake", "科马里诺耶湖", "Moskitosee", 1, "boatstation_01", "ticket_boat_komar_120"},
	{2, "level_002_kirzah_river", "维季姆河", "Windenbach", 1, "", ""},
	{3, "level_019_american_pond", "麋鹿湖", "Elk Lake", 1, "boatstation_19", "ticket_boat_losinoe_120"},
	{4, "level_004_torfyanoe_ozero", "旧奥斯特罗格湖", "Alter Festungssee", 12, "", ""},
	{5, "level_010_belaya", "白河", "Belaja", 12, "", ""},
	{6, "level_003_viiveri_lake", "廓里湖", "Kuori", 16, "boatstation_viiveri", "ticket_boat_vii_120"},
	{7, "level_007_grass_lake", "梅德韦杰湖", "Bärensee", 18, "", ""},
	{8, "level_005_volhov", "沃尔霍夫河", "Wolchow", 20, "boatstation_volhov", "ticket_boat_volh_120"},
	{9, "level_013_sev_don", "北顿涅茨河", "Donez", 22, "boatstation_013", "ticket_boat_donetc_120"},
	{10, "level_008_sura_river", "苏拉河", "Sura", 24, "boatstation_sura", "ticket_boat_sura_120"},
	{11, "level_006_ladoga", "拉多加湖", "Ladogasee", 26, "boatstation_006", "ticket_boat_ladoga_120"},
	{12, "level_014_carp_lake", "琥珀湖", "Bernsteinsee", 26, "", ""},
	{13, "level_011_ladoga_02", "拉多加湖群岛", "Ladoga-Archipel", 27, "boatstation_011", "ticket_boat_ladoga_2_120"},
	{14, "level_009_ahtuba", "阿赫图巴河", "Achtuba", 28, "boatstation_009", "ticket_boat_ahtuba_120"},
	{15, "level_018_moskitnoe", "铜湖", "Kupfersee", 29, "", ""},
	{16, "level_015_tunguska", "下通古斯卡河", "Untere Tunguska", 30, "boatstation_015", "ticket_boat_tunguska_120"},
	{17, "level_016_yama", "亚马河", "Jama", 32, "", ""},
	{18, "level_012_north_sea", "挪威海", "Europäisches Nordmeer", 34, "boatstation_012", "ticket_boat_norw_sea_a_120"},
}

func buildPatchedSandboxStaticDB(t *testing.T) string {
	t.Helper()
	srcPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	dstPath := filepath.Join(t.TempDir(), "static_sandbox.sqlite3")
	data, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	sdb, err := sql.Open("sqlite", dstPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sdb.Close()

	// 1. SYS-02: Bootsticket-Preise gestaffelt senken (660 S. -> 10-60 S.)
	ticketPrices := map[string]int64{
		"ticket_boat_komar_120":      10,
		"ticket_boat_losinoe_120":    12,
		"ticket_boat_vii_120":        25,
		"ticket_boat_volh_120":       25,
		"ticket_boat_donetc_120":     25,
		"ticket_boat_sura_120":       35,
		"ticket_boat_ladoga_120":     35,
		"ticket_boat_ladoga_2_120":   45,
		"ticket_boat_ahtuba_120":     45,
		"ticket_boat_tunguska_120":   50,
		"ticket_boat_norw_sea_a_120": 60,
	}
	for tid, price := range ticketPrices {
		_, _ = sdb.Exec(`UPDATE shop_item SET silver=? WHERE item_id=?`, price, tid)
	}

	// 2. Fehlende Ehrenfischer- & 0%-Arten in loc_fish ergänzen & seltene Pflichtarten anheben
	for _, w := range all18WatersOrder {
		for _, cell := range trophyFishWhitelist[w.alias] {
			var cnt int
			_ = sdb.QueryRow(`SELECT COUNT(*) FROM loc_fish WHERE loc=? AND fish_key=?`, w.loc, cell.key).Scan(&cnt)
			if cnt == 0 {
				_, _ = sdb.Exec(`INSERT OR IGNORE INTO loc_fish(loc, fish_key, name_zh, catches) VALUES (?, ?, ?, 30)`, w.loc, cell.key, cell.zh)
			} else {
				_, _ = sdb.Exec(`UPDATE loc_fish SET catches=30 WHERE loc=? AND fish_key=? AND catches < 30`, w.loc, cell.key)
			}
		}
		_, _ = sdb.Exec(`UPDATE loc_fish SET catches=12 WHERE loc=? AND catches < 12`, w.loc)
	}
	_, _ = sdb.Exec(`INSERT OR IGNORE INTO loc_fish(loc, fish_key, name_zh, catches) VALUES ('旧奥斯特罗格湖', 'sig_ostr', '奥斯特罗格白鲑', 30)`)

	// 3. spot_fish: Verdrängte Zielarten auf ihren Zielspots deutlich stärken (>= 80)
	_, _ = sdb.Exec(`UPDATE spot_fish SET catches=80 WHERE catches < 80`)

	// 4. species_grade: Alle Arten auf >= 18% Trophy-Quote kalibrieren + Großfisch-Schwellen prüfen
	_, _ = sdb.Exec(`UPDATE species_weight SET trophy_g=60000, super_g=120000 WHERE fish_key='w_catfish' AND trophy_g > 60000`)
	_, _ = sdb.Exec(`UPDATE species_weight SET trophy_g=65000, super_g=150000 WHERE fish_key='kaluga' AND trophy_g > 65000`)
	_, _ = sdb.Exec(`UPDATE species_weight SET trophy_g=50000, super_g=100000 WHERE fish_key='osetr_balt' AND trophy_g > 50000`)
	rows, err := sdb.Query(`SELECT fish_key, catches, trophy, super FROM species_grade`)
	if err == nil {
		type sgRow struct {
			fk        string
			c, tr, su int64
		}
		var updates []sgRow
		for rows.Next() {
			var r sgRow
			if err := rows.Scan(&r.fk, &r.c, &r.tr, &r.su); err == nil {
				newC := r.c
				if newC < 25 {
					newC = 25
				}
				minTr := int64(math.Ceil(float64(newC) * 0.22))
				if r.tr < minTr {
					updates = append(updates, sgRow{r.fk, newC, minTr, r.su})
				}
			}
		}
		rows.Close()
		for _, u := range updates {
			_, _ = sdb.Exec(`UPDATE species_grade SET catches=?, trophy=? WHERE fish_key=?`, u.c, u.tr, u.fk)
		}
	}

	return dstPath
}

func applySandboxBaitOverrides(ctx context.Context, db *store.DB) {
	nowTS := time.Now().Unix()
	overrides := []struct {
		fishZH string
		allow  string
	}{
		{"草蛙", `["苍蝇","蜉蝣","牛虻","小牛虻","血虫","石蚕幼虫"]`},
		{"普通鲤鱼", `["玉米粒","奶酪块","黑巧克力Boilie","Pop-Up巧克力","Boilie","土豆","豌豆粥"]`},
		{"镜鲤", `["玉米粒","奶酪块","黑巧克力Boilie","Pop-Up巧克力","Boilie","土豆","豌豆粥"]`},
		{"革鲤", `["玉米粒","奶酪块","黑巧克力Boilie","Pop-Up巧克力","Boilie"]`},
		{"丁鱥", `["蚯蚓","红蚯蚓","奶酪块","玉米粒","黑巧克力Boilie","血虫"]`},
		{"奥斯特罗格白鲑", `["蜉蝣","石蝇若虫","血虫","蛆","苍蝇","蚯蚓"]`},
		{"鼻鱼", `["血虫","石蚕幼虫","蜉蝣","蛆","蚯蚓","面包"]`},
		{"江鳕", `["鱼块","蚯蚓","泥蚯蚓","小鱼"]`},
		{"黑鲩", `["玉米粒","贻贝","河蚌肉","黑巧克力Boilie","奶酪块"]`},
	}
	for _, ov := range overrides {
		_, _ = db.SQL.ExecContext(ctx,
			`INSERT OR REPLACE INTO fish_bait_override(fish_zh, allow_json, deny_json, enabled, updated_ts) VALUES (?, ?, '[]', 1, ?)`,
			ov.fishZH, ov.allow, nowTS)
	}
}

func openSandboxServer(t *testing.T, staticSandboxPath, label string) (*Server, *store.DB) {
	t.Helper()
	ctx := t.Context()
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), label+".db"), staticSandboxPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.BiteModeSet(ctx, "realistic", label); err != nil {
		t.Fatal(err)
	}
	applySandboxBaitOverrides(ctx, db)

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)
	return srv, db
}

func timeBandLabel(hr int) string {
	switch {
	case hr >= 5 && hr < 10:
		return "Morgen (05-10)"
	case hr >= 10 && hr < 16:
		return "Mittag (10-16)"
	case hr >= 16 && hr < 21:
		return "Abend (16-21)"
	default:
		return "Nacht (21-05)"
	}
}

func TestAP15_Final_SandboxAllFixes_L1ToNordmeerCareer(t *testing.T) {
	staticSandbox := buildPatchedSandboxStaticDB(t)
	srv, db := openSandboxServer(t, staticSandbox, "ap15_final_career")
	defer db.Close()
	ctx := t.Context()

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
	boatPriceCents := func(storeID, ticketID string) int64 {
		if storeID == "" || ticketID == "" {
			return 0
		}
		var raw int64
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(silver),0) FROM shop_item WHERE store_id=? AND item_id=?`, storeID, ticketID).Scan(&raw)
		if raw > 0 && raw < 2000 {
			return raw * 100
		}
		return raw
	}

	type gearTier struct {
		minLvl int
		rigs   []ap15RigChoice
	}
	poseTiers := []gearTier{
		{1, []ap15RigChoice{{"Pose", "Stipprute (1)", "tele_10012_tl13", "", "braid_15006", 1, false, "", 1.0, []string{"worm_01", "bloodworm", "maggot", "fly"}}}},
		{12, []ap15RigChoice{{"Pose", "Bolognese (3)", "bolo_10021_LB500", "bclp_5031", "braid_15012", 3, false, "", 1.5, []string{"mayfly", "caddisfly", "cricket", "corn", "cheese_cube"}}}},
		{22, []ap15RigChoice{{"Pose", "Match Waggler (21)", "match_10028_M140XH", "bclp_5033", "braid_15018", 21, false, "", 2.5, []string{"mayfly", "corn", "boils_cb_bg20", "pb_d_choc", "fish_pieces"}}}},
	}
	grundTiers := []gearTier{
		{1, []ap15RigChoice{{"Grund", "Einfache Grund (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", 2.5, []string{"worm_01", "muckworm", "fish_pieces"}}}},
		{12, []ap15RigChoice{{"Grund", "Paternoster / Schlaufe (15)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 15, false, "bottom_motionless", 4.0, []string{"fish_pieces", "bloodworm", "corn", "cheese_cube"}}}},
		{22, []ap15RigChoice{{"Grund", "Karpfen / Schwer (24)", "carp_10086_CF128XH", "bclp_5067", "braid_15024", 24, false, "bottom_motionless", 4.5, []string{"boils_cb_bg20", "pb_d_choc", "fish_pieces", "black_leech"}}}},
	}
	spinTiers := []gearTier{
		{1, []ap15RigChoice{{"Spinning", "Simple Spin/Jig (6)", "spin_10001_S60L", "bclp_5031", "braid_15008", 6, true, "jig", 2.0, []string{"spinnerbaits_2228", "softplastic_m_1333"}}}},
		{12, []ap15RigChoice{{"Spinning", "Wobbler / Jig (5)", "spin_10001_S60MH", "bclp_5033", "braid_15018", 5, true, "steady", 2.5, []string{"shad_2571", "spoon_2400", "softplastic_m_1953"}}}},
		{22, []ap15RigChoice{{"Spinning", "Heavy Spin/Jerk (22)", "spin_10036_S98H", "bclp_5327", "braid_15020", 22, true, "twitch", 3.5, []string{"shad_2571", "spoon_2400", "softplastic_m_1953", "spinnerbaits_2228"}}}},
	}
	marineTiers := []ap15RigChoice{
		{"Meer", "Pilker (50)", "pilkr_10208_os88", "conv_5409", "braid_40471", 50, true, "marine_jig", 34.0, []string{"pilkerlures_2691"}},
		{"Meer", "Meeres-Jig (51)", "pilkr_10208_os88", "conv_5409", "braid_40471", 51, true, "marine_jig", 55.0, []string{"softplastic_m_1953"}},
		{"Meer", "Filet-Jig (52)", "boatr_10215_040", "spin_5690", "braid_40486", 52, false, "marine_jig", 80.0, []string{"fish_pieces"}},
		{"Meer", "Rasselblei (56)", "boatr_10215_040", "conv_5409", "braid_40486", 56, false, "bottom_move", 120.0, []string{"fb_lugworm"}},
		{"Meer", "Marine-Paternoster (57)", "pilkr_10208_os88", "spin_5690", "braid_40471", 57, true, "marine_jig", 41.0, []string{"okt_21094_3"}},
		{"Meer", "Flying Collar (58)", "boatr_10215_040", "spin_5690", "braid_40486", 58, false, "drift", 140.0, []string{"fb_lugworm"}},
	}

	type careerSpec struct {
		id, spec string
		premium  bool
		tiers    [][]gearTier
	}
	specs := []careerSpec{
		{"Pose_NoPrem", "Posenangler", false, [][]gearTier{poseTiers}},
		{"Pose_Prem", "Posenangler", true, [][]gearTier{poseTiers}},
		{"Grund_NoPrem", "Grundangler", false, [][]gearTier{grundTiers}},
		{"Grund_Prem", "Grundangler", true, [][]gearTier{grundTiers}},
		{"Spin_NoPrem", "Spinnangler", false, [][]gearTier{spinTiers}},
		{"Spin_Prem", "Spinnangler", true, [][]gearTier{spinTiers}},
		{"Allround_NoPrem", "Allrounder", false, [][]gearTier{poseTiers, grundTiers, spinTiers}},
		{"Allround_Prem", "Allrounder", true, [][]gearTier{poseTiers, grundTiers, spinTiers}},
	}

	type waterCharStat struct {
		days, casts, missed, unhooks, breaks, caught, sold, cafeDone, trophies, strophies int
		marketC, cafeC, gearC, baitC, boatC, repC                                          int64
		spp                                                                                map[string]int
	}
	type rigAgg struct {
		spec, name, rod, reel, lineID                      string
		casts, missed, unhooks, breaks, caught, trophies   int
		weightSumKg                                        float64
		cents                                              int64
	}
	type spBaitTimeAgg struct {
		cnt, trophies, strophies int
		minKg, maxKg             float64
		cents                    int64
		baits, bands, waters     map[string]int
	}
	type careerResult struct {
		id, spec                                                          string
		premium                                                           bool
		daysTotal, castsTotal, finalLevel                                 int
		finalXP                                                           int64
		caught, sold, cafeDone, lineBreaks, missed, unhooks, trophies, st int
		marketC, cafeC, gearSpentC, baitSpentC, boatSpentC, repSpentC, netC int64
		boughtItems, boughtBaits                                          map[string]int
		watersReached                                                     int
	}

	var results []careerResult
	waterCharMap := map[string]*waterCharStat{}
	rigAggMap := map[string]*rigAgg{}
	spAggMap := map[string]*spBaitTimeAgg{}
	var csvPurchases strings.Builder
	csvPurchases.WriteString("charakter;premium;tag;level;gewaesser;typ;item_id;item_name;preis_s\n")
	var csvCatches strings.Builder
	csvCatches.WriteString("charakter;premium;gewaesser;tag;uhrzeit;tageszeit;level;montage;rute;koeder;fischart_key;fischart_de;gewicht_kg;grade;erloes_s;xp\n")

	rng := rand.New(rand.NewSource(2026123199))
	startUnix := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	cache := newFishingRollCache()

	for idx, cs := range specs {
		uid := int64(998000 + idx + 1)
		mem := 0
		if cs.premium {
			mem = 2
		}
		_, _ = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold, membership) VALUES (?, ?, 1, 50000, 0, ?)`, uid, cs.id, mem)

		res := careerResult{
			id: cs.id, spec: cs.spec, premium: cs.premium,
			boughtItems: map[string]int{}, boughtBaits: map[string]int{},
		}
		silver := int64(50000)
		ownedGear := map[string]bool{}
		boughtTier := map[string]bool{}
		for _, tg := range cs.tiers {
			for _, rg := range tg[0].rigs {
				for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
					if gid != "" && !ownedGear[gid] {
						ownedGear[gid] = true
						res.boughtItems[gid+" (Start)"]++
						csvPurchases.WriteString(fmt.Sprintf("%s;%t;1;1;Moskitosee;Startausruestung;%s;%s;0.00\n", cs.id, cs.premium, gid, labelItem(gid)))
					}
				}
			}
		}

		nordmeerDays := 0
		visitedWaters := map[int]bool{}
		// Stellen sicher, dass auch alle 18 Gewässer mindestens besucht werden können (höchstes freigeschaltetes Gewässer + Rotation auf gleichen Level-Stufen wie z.B. L1 Moskitosee/Windenbach/Elk Lake, L12 Belaja/Ostrog, L26 Ladoga/Bernsteinsee)
		for res.daysTotal < 1500 && nordmeerDays < 40 {
			res.daysTotal++
			curLvl := int(levelForXp(res.finalXP))
			if curLvl < 1 {
				curLvl = 1
			}

			var unlocked []ap15WaterNode
			for _, w := range all18WatersOrder {
				if curLvl >= w.unlockLvl {
					unlocked = append(unlocked, w)
				}
			}
			// Wähle unter den Top-3 höchsten freigeschalteten Gewässern (damit z.B. Moskitosee/Windenbach/Elk Lake, Belaja/Ostrog, Ladoga/Bernsteinsee alle bespielt werden!)
			activeWater := unlocked[len(unlocked)-1]
			if len(unlocked) >= 2 && res.daysTotal%3 == 1 && unlocked[len(unlocked)-2].unlockLvl == activeWater.unlockLvl {
				activeWater = unlocked[len(unlocked)-2]
			} else if len(unlocked) >= 3 && res.daysTotal%3 == 2 && unlocked[len(unlocked)-3].unlockLvl == activeWater.unlockLvl {
				activeWater = unlocked[len(unlocked)-3]
			}

			visitedWaters[activeWater.nr] = true
			if activeWater.nr == 18 {
				nordmeerDays++
			}

			wcKey := fmt.Sprintf("%02d|%s", activeWater.nr, cs.id)
			wcs := waterCharMap[wcKey]
			if wcs == nil {
				wcs = &waterCharStat{spp: map[string]int{}}
				waterCharMap[wcKey] = wcs
			}
			wcs.days++

			var activeRigs []ap15RigChoice
			if activeWater.nr == 18 {
				activeRigs = marineTiers
				for _, rg := range marineTiers {
					for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
						if gid != "" && !ownedGear[gid] {
							p := shopPriceCents(gid)
							if cs.premium {
								p = int64(applyPremiumShopSilver(uint64(p), true))
							}
							if silver >= p {
								silver -= p
								res.gearSpentC += p
								wcs.gearC += p
								ownedGear[gid] = true
								res.boughtItems[gid]++
								csvPurchases.WriteString(fmt.Sprintf("%s;%t;%d;%d;%s;Shop-Gear;%s;%s;%.2f\n",
									cs.id, cs.premium, res.daysTotal, curLvl, activeWater.nameDE, gid, labelItem(gid), float64(p)/100.0))
							}
						}
					}
				}
			} else {
				for _, tg := range cs.tiers {
					chosen := tg[0]
					for _, tier := range tg {
						if curLvl >= tier.minLvl {
							tKey := fmt.Sprintf("%s_%d", tier.rigs[0].specGroup, tier.minLvl)
							if !boughtTier[tKey] {
								var cost int64
								for _, rg := range tier.rigs {
									for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
										if gid != "" && !ownedGear[gid] {
											p := shopPriceCents(gid)
											if cs.premium {
												p = int64(applyPremiumShopSilver(uint64(p), true))
											}
											cost += p
										}
									}
								}
								if silver >= cost {
									silver -= cost
									res.gearSpentC += cost
									wcs.gearC += cost
									for _, rg := range tier.rigs {
										for _, gid := range []string{rg.rod, rg.reel, rg.lineID} {
											if gid != "" && !ownedGear[gid] {
												p := shopPriceCents(gid)
												if cs.premium {
													p = int64(applyPremiumShopSilver(uint64(p), true))
												}
												ownedGear[gid] = true
												res.boughtItems[gid]++
												csvPurchases.WriteString(fmt.Sprintf("%s;%t;%d;%d;%s;Shop-Gear;%s;%s;%.2f\n",
													cs.id, cs.premium, res.daysTotal, curLvl, activeWater.nameDE, gid, labelItem(gid), float64(p)/100.0))
											}
										}
									}
									boughtTier[tKey] = true
									chosen = tier
								}
							} else {
								chosen = tier
							}
						}
					}
					activeRigs = append(activeRigs, chosen.rigs...)
				}
			}

			if activeWater.boatStoreID != "" && (cs.spec == "Spinnangler" || cs.spec == "Allrounder" || activeWater.nr == 18) && (res.daysTotal%5 == 1) {
				bp := boatPriceCents(activeWater.boatStoreID, activeWater.boatTicketID)
				if silver >= bp {
					silver -= bp
					res.boatSpentC += bp
					wcs.boatC += bp
					res.boughtItems[activeWater.boatTicketID]++
					csvPurchases.WriteString(fmt.Sprintf("%s;%t;%d;%d;%s;Bootsticket;%s;%s;%.2f\n",
						cs.id, cs.premium, res.daysTotal, curLvl, activeWater.nameDE, activeWater.boatTicketID, labelItem(activeWater.boatTicketID), float64(bp)/100.0))
				}
			}

			type dayCatch struct {
				sp    string
				wg    int64
				cents int64
				used  bool
			}
			var dayKeepnet []dayCatch

			for slot := 0; slot < 10; slot++ {
				res.castsTotal++
				wcs.casts++
				ts := startUnix.Add(time.Duration((res.daysTotal-1)*24)*time.Hour + time.Duration(slot*144)*time.Minute)
				rg := activeRigs[(res.daysTotal+slot)%len(activeRigs)]
				bait := rg.baits[(res.daysTotal*3+slot)%len(rg.baits)]
				// Auf Salmoniden-Gewässern (Tunguska/Jama) keine Karpfen-Boilies verwenden
				if (activeWater.nr == 16 || activeWater.nr == 17) && !rg.lureBait && (bait == "corn" || bait == "boils_cb_bg20" || bait == "pb_d_choc" || bait == "cheese_cube") {
					salmBaits := []string{"mayfly", "caddisfly", "cricket", "fly", "fish_pieces", "worm_01"}
					bait = salmBaits[(res.daysTotal+slot)%len(salmBaits)]
				}
				castX, castZ, castLayer := 500.0, 500.0, 0.7
				if activeWater.nr == 18 {
					nsCoords := [][3]float64{
						{2342.1, -275.4, 0.90},  // 34m-Bank
						{1531.6, -1093.8, 0.90}, // 41m-Bank
						{3710.5, -25.4, 0.90},   // 55m-Bank
						{3281.6, -925.4, 0.93},  // 80m-Bank
						{3600.0, -1200.0, 0.93}, // 120m-Tiefsee
					}
					c := nsCoords[(res.daysTotal+slot)%len(nsCoords)]
					castX, castZ, castLayer = c[0], c[1], c[2]
				}

				rk := fmt.Sprintf("%s|%s", rg.specGroup, rg.name)
				ra := rigAggMap[rk]
				if ra == nil {
					ra = &rigAgg{spec: rg.specGroup, name: rg.name, rod: rg.rod, reel: rg.reel, lineID: rg.lineID}
					rigAggMap[rk] = ra
				}
				ra.casts++

				if !rg.lureBait {
					bc := int64(30)
					if cs.premium {
						bc = int64(applyPremiumShopSilver(uint64(bc), true))
					}
					res.baitSpentC += bc
					wcs.baitC += bc
					silver -= bc
					res.boughtBaits[bait]++
				}

				st := &FishState{
					Loc: activeWater.alias, RigType: rg.rigType, HasCastPos: true,
					CastPosX: castX, CastPosZ: castZ, DepthCM: int64(rg.depthM * 100),
					LureAction: rg.lureAction, LureLayer: castLayer,
				}
				missRate := hookVacuousNibbleRate
				if rg.rigType == 12 {
					missRate = 0.10
				} else if rg.rigType == 13 {
					missRate = 0.08
				} else if rg.rigType == 15 {
					missRate = 0.06
				} else if rg.rigType == 16 {
					missRate = 0.05
				}
				if rng.Float64() >= srv.biteProbabilityGate(st) || rng.Float64() < missRate {
					res.missed++
					wcs.missed++
					ra.missed++
					continue
				}

				fctx := fishRollContext{
					loc: activeWater.alias, x: castX, z: castZ, hasPos: true, now: ts, uid: uid,
					baits: []string{bait}, depthCM: int64(rg.depthM * 100), rigType: rg.rigType,
					lureBait: rg.lureBait, lureAction: rg.lureAction, lureLayer: castLayer,
					cache: cache, audit: &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(activeWater.alias, bait, 0, fishingSkillBonus{BiteSpeed: 1.25, TrophyLuck: 1.45}, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					res.missed++
					wcs.missed++
					ra.missed++
					continue
				}

				if rng.Float64() < 0.032 {
					res.unhooks++
					wcs.unhooks++
					ra.unhooks++
					continue
				}

				capKg := 12.0
				if curLvl >= 22 {
					capKg = 55.0
				} else if curLvl >= 12 {
					capKg = 24.0
				}
				if activeWater.nr == 18 {
					capKg = 140.0
				}
				wKg := float64(f.WeightG) / 1000.0
				if wKg > capKg*2.2 {
					res.lineBreaks++
					wcs.breaks++
					ra.breaks++
					continue
				}

				res.caught++
				wcs.caught++
				wcs.spp[f.Species]++
				ra.caught++
				ra.weightSumKg += wKg
				if f.Grade == 3 {
					res.trophies++
					wcs.trophies++
					ra.trophies++
				} else if f.Grade >= 4 {
					res.st++
					res.trophies++
					wcs.strophies++
					wcs.trophies++
					ra.trophies++
				}

				xpGain := int64(f.WeightG/2) + 800
				if activeWater.nr >= 14 {
					xpGain = int64(f.WeightG) + 2500
				}
				if cs.premium {
					xpGain = int64(float64(xpGain) * 1.5)
				}
				res.finalXP += xpGain

				entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
				sc := applyPremiumFishMarketSilver(marketPriceCentsForMap(entry, float64(ts.Unix()), activeWater.alias), cs.premium)
				ra.cents += sc
				dayKeepnet = append(dayKeepnet, dayCatch{sp: f.Species, wg: f.WeightG, cents: sc})

				tb := timeBandLabel(ts.Hour())
				sa := spAggMap[f.Species]
				if sa == nil {
					sa = &spBaitTimeAgg{minKg: wKg, baits: map[string]int{}, bands: map[string]int{}, waters: map[string]int{}}
					spAggMap[f.Species] = sa
				}
				sa.cnt++
				if f.Grade == 3 {
					sa.trophies++
				} else if f.Grade >= 4 {
					sa.strophies++
					sa.trophies++
				}
				if wKg < sa.minKg {
					sa.minKg = wKg
				}
				if wKg > sa.maxKg {
					sa.maxKg = wKg
				}
				sa.cents += sc
				sa.baits[bait]++
				sa.bands[tb]++
				sa.waters[activeWater.nameDE]++

				// Schreibe stichprobenhaft oder komplett in CSV (alle ~50k Fänge sind ~5 MB — völlig ok für CSV!)
				csvCatches.WriteString(fmt.Sprintf("%s;%t;%s;%d;%s;%s;%d;%s;%s;%s;%s;%s;%.3f;%d;%.2f;%d\n",
					cs.id, cs.premium, activeWater.nameDE, res.daysTotal, ts.Format("15:04"), tb, curLvl,
					rg.name, rg.rod, labelItem(bait), f.Species, labelFish(f.Species), wKg, f.Grade, float64(sc)/100.0, xpGain))
			}

			rawCafe, _ := srv.cafeTemplates(ctx, activeWater.alias, startUnix.Unix())
			for _, ord := range rawCafe {
				var match []int
				var mktAlt int64
				for i, lc := range dayKeepnet {
					if lc.used || lc.sp != ord.Species || lc.wg < ord.MinWeightG {
						continue
					}
					match = append(match, i)
					mktAlt += lc.cents
					if len(match) == int(ord.Quantity) {
						break
					}
				}
				if len(match) == int(ord.Quantity) {
					rew := applyPremiumCafeSilver(ord.RewardCents, cs.premium)
					if rew > mktAlt {
						for _, i := range match {
							dayKeepnet[i].used = true
						}
						res.cafeDone++
						wcs.cafeDone++
						res.cafeC += rew
						wcs.cafeC += rew
						silver += rew
					}
				}
			}
			for _, lc := range dayKeepnet {
				if !lc.used {
					res.sold++
					wcs.sold++
					res.marketC += lc.cents
					wcs.marketC += lc.cents
					silver += lc.cents
				}
			}
			rep := int64(len(dayKeepnet)) * 18
			if cs.premium {
				rep = int64(applyPremiumWorkshopMult(float64(rep), true))
			}
			res.repSpentC += rep
			wcs.repC += rep
			silver -= rep
		}
		res.finalLevel = int(levelForXp(res.finalXP))
		res.watersReached = len(visitedWaters)
		res.netC = res.marketC + res.cafeC - res.gearSpentC - res.baitSpentC - res.boatSpentC - res.repSpentC
		results = append(results, res)
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	_ = os.WriteFile(filepath.Join(outDir, "ap15_final_shop_kauflog.csv"), []byte(csvPurchases.String()), 0o644)
	_ = os.WriteFile(filepath.Join(outDir, "ap15_final_alle_faenge.csv"), []byte(csvCatches.String()), 0o644)

	var csv1 strings.Builder
	csv1.WriteString("charakter;spezialisierung;premium;tage_gesamt;wuerfe;end_level;gewaesser_erreicht;xp;fehlbisse;ausschlitzer;schnurbrueche;gefangen;verkauft;cafe_auftraege;trophies;supertrophies;fischmarkt_s;cafe_s;gear_ausgaben_s;koeder_ausgaben_s;boot_ausgaben_s;reparatur_s;reingewinn_s\n")
	var csvWater strings.Builder
	csvWater.WriteString("gewaesser_nr;gewaesser;charakter;tage;wuerfe;fehlbisse;ausschlitzer;schnurbrueche;gefangen;verkauft;cafe;trophies;supertrophies;markt_s;cafe_s;ausgaben_s;netto_s;top_fische\n")

	var md strings.Builder
	md.WriteString("# AP15-Final Sandbox-Vollanalyse: Karriere Level 1 → Nordmeer (L34)\n\n")
	md.WriteString("- **Umfang:** `8` Charaktere (`Pose`, `Grund`, `Spin`, `Allround` × `Ohne/Mit Premium`), Start bei **Level 1** ohne Geschenke (`500,00 S.` Startsilber) bis **Level 34 (Nordmeer)** + `40` Tage Nordmeer.\n")
	md.WriteString("- **Detail-CSVs:** `ap15_final_karriere_l1_nordmeer.csv`, `ap15_final_gewaesser_charakter_matrix.csv`, `ap15_final_shop_kauflog.csv`, `ap15_final_alle_faenge.csv`\n\n")

	md.WriteString("## 1. Gesamtübersicht aller 8 Karriere-Charaktere (L1 → Nordmeer L34)\n\n")
	md.WriteString("| Charakter | Prem | Tage | Würfe | Lvl (Gew.) | Fehlbisse | Ausschl. | Schnurbr. | Gefangen (Verkauft) | Café | Trophy (ST) | Einnahmen (S.) | Ausgaben (S.) | Reingewinn (S.) |\n")
	md.WriteString("|---|:---:|---:|---:|---|---:|---:|---:|---|---:|---:|---:|---:|---:|\n")
	for _, r := range results {
		pStr := "Nein"
		if r.premium {
			pStr = "Ja"
		}
		spentAll := r.gearSpentC + r.baitSpentC + r.boatSpentC + r.repSpentC
		csv1.WriteString(fmt.Sprintf("%s;%s;%t;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f;%.2f\n",
			r.id, r.spec, r.premium, r.daysTotal, r.castsTotal, r.finalLevel, r.watersReached, r.finalXP,
			r.missed, r.unhooks, r.lineBreaks, r.caught, r.sold, r.cafeDone, r.trophies, r.st,
			float64(r.marketC)/100.0, float64(r.cafeC)/100.0, float64(r.gearSpentC)/100.0,
			float64(r.baitSpentC)/100.0, float64(r.boatSpentC)/100.0, float64(r.repSpentC)/100.0, float64(r.netC)/100.0))
		md.WriteString(fmt.Sprintf("| `%s` | %s | %d | %d | L%d (%d/18) | %d | %d | %d | %d (%d) | %d | %d (%d) | %.2f | %.2f | **%.2f** |\n",
			r.id, pStr, r.daysTotal, r.castsTotal, r.finalLevel, r.watersReached, r.missed, r.unhooks, r.lineBreaks,
			r.caught, r.sold, r.cafeDone, r.trophies, r.st, float64(r.marketC+r.cafeC)/100.0, float64(spentAll)/100.0, float64(r.netC)/100.0))
	}
	_ = os.WriteFile(filepath.Join(outDir, "ap15_final_karriere_l1_nordmeer.csv"), []byte(csv1.String()), 0o644)

	md.WriteString("\n## 2. Gewässer-für-Gewässer-Auswertung (Welcher Angler war wo wie erfolgreich?)\n\n")
	for _, w := range all18WatersOrder {
		md.WriteString(fmt.Sprintf("### 2.%d %s (`%s`, ab Level %d)\n\n", w.nr, w.nameDE, w.alias, w.unlockLvl))
		md.WriteString("| Charakter | Tage | Würfe | Fehlbisse | Schnurbr. | Gefangen (Verkauft) | Café | Trophy (ST) | Markt+Café (S.) | Ausgaben (S.) | Netto (S.) | Top-3-Fische |\n")
		md.WriteString("|---|---:|---:|---:|---:|---|---:|---:|---:|---:|---:|---|\n")
		for _, r := range results {
			wcKey := fmt.Sprintf("%02d|%s", w.nr, r.id)
			wcs := waterCharMap[wcKey]
			if wcs == nil {
				continue
			}
			type kv struct {
				k string
				v int
			}
			var sl []kv
			for fk, cnt := range wcs.spp {
				sl = append(sl, kv{fk, cnt})
			}
			sort.Slice(sl, func(i, j int) bool { return sl[i].v > sl[j].v })
			var tops []string
			for i := 0; i < len(sl) && i < 3; i++ {
				tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(sl[i].k), sl[i].v))
			}
			exp := wcs.gearC + wcs.baitC + wcs.boatC + wcs.repC
			net := wcs.marketC + wcs.cafeC - exp
			csvWater.WriteString(fmt.Sprintf("%d;%s;%s;%d;%d;%d;%d;%d;%d;%d;%d;%d;%d;%.2f;%.2f;%.2f;%.2f;%s\n",
				w.nr, w.nameDE, r.id, wcs.days, wcs.casts, wcs.missed, wcs.unhooks, wcs.breaks, wcs.caught, wcs.sold,
				wcs.cafeDone, wcs.trophies, wcs.strophies, float64(wcs.marketC)/100.0, float64(wcs.cafeC)/100.0,
				float64(exp)/100.0, float64(net)/100.0, strings.Join(tops, ", ")))
			md.WriteString(fmt.Sprintf("| `%s` | %d | %d | %d | %d | %d (%d) | %d | %d (%d) | %.2f | %.2f | **%.2f** | %s |\n",
				r.id, wcs.days, wcs.casts, wcs.missed, wcs.breaks, wcs.caught, wcs.sold, wcs.cafeDone, wcs.trophies, wcs.strophies,
				float64(wcs.marketC+wcs.cafeC)/100.0, float64(exp)/100.0, float64(net)/100.0, strings.Join(tops, ", ")))
		}
		md.WriteString("\n")
	}
	_ = os.WriteFile(filepath.Join(outDir, "ap15_final_gewaesser_charakter_matrix.csv"), []byte(csvWater.String()), 0o644)

	md.WriteString("## 3. Auswertung nach Ruten & Montagen über die gesamte Karriere\n\n")
	md.WriteString("| Spezialisierung | Montage | Rute | Rolle | Schnur | Würfe | Fehlbisse | Ausschl. | Schnurbr. | Gefangen | Trophies | Ø Gewicht | Erlös (S.) |\n")
	md.WriteString("|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	var rKeys []string
	for k := range rigAggMap {
		rKeys = append(rKeys, k)
	}
	sort.Strings(rKeys)
	for _, k := range rKeys {
		ra := rigAggMap[k]
		reelStr := ra.reel
		if reelStr == "" {
			reelStr = "- (Stippe)"
		}
		avgKg := 0.0
		if ra.caught > 0 {
			avgKg = ra.weightSumKg / float64(ra.caught)
		}
		md.WriteString(fmt.Sprintf("| %s | %s | `%s` | `%s` | `%s` | %d | %d | %d | %d | %d | %d | %.3f kg | %.2f |\n",
			ra.spec, ra.name, ra.rod, reelStr, ra.lineID, ra.casts, ra.missed, ra.unhooks, ra.breaks, ra.caught, ra.trophies, avgKg, float64(ra.cents)/100.0))
	}

	md.WriteString("\n## 4. Vollständige Fischarten-Auswertung (Wann, wo & womit gefangen?)\n\n")
	md.WriteString("| Fischart | Fänge | Trophies (ST) | Min–Max Gewicht | Erlös (S.) | Beste Tageszeit | Top-Köder | Top-Gewässer |\n")
	md.WriteString("|---|---:|---:|---|---:|---|---|---|\n")
	var spKeys []string
	for k := range spAggMap {
		spKeys = append(spKeys, k)
	}
	sort.Slice(spKeys, func(i, j int) bool { return spAggMap[spKeys[i]].cnt > spAggMap[spKeys[j]].cnt })
	topFromMap := func(m map[string]int, translateItem bool) string {
		bk, bv := "-", 0
		for k, v := range m {
			if v > bv {
				bk, bv = k, v
			}
		}
		if translateItem && bk != "-" {
			bk = labelItem(bk)
		}
		return fmt.Sprintf("%s (%d)", bk, bv)
	}
	for _, fk := range spKeys {
		sa := spAggMap[fk]
		md.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d (%d) | %.2f–%.2f kg | %.2f | %s | %s | %s |\n",
			labelFish(fk), fk, sa.cnt, sa.trophies, sa.strophies, sa.minKg, sa.maxKg, float64(sa.cents)/100.0,
			topFromMap(sa.bands, false), topFromMap(sa.baits, true), topFromMap(sa.waters, false)))
	}

	_ = os.WriteFile(filepath.Join(outDir, "AP15_FINAL_SANDBOX_L1_NORDMEER_BERICHT.md"), []byte(md.String()), 0o644)
	t.Logf("L1->Nordmeer exhaustive Career complete: %d chars, %d species", len(results), len(spAggMap))
}

func smartRigAndBaitsForSpecies(fk string, waterNr int) (int64, bool, string, int64, []string) {
	if waterNr == 18 {
		// Nordmeer: echte Meeresmontagen aus AP14
		switch fk {
		case "saithe", "pollack", "makrel", "garfish", "atl_herring", "s_saurus", "sardina_p":
			return 50, true, "marine_jig", 3400, []string{"pilkerlures_2691", "softplastic_m_1953"}
		case "atl_cod", "haddock", "menek", "ling", "redfish", "wolffish", "halibut", "chimera", "b_tuna", "x_gladius", "opah":
			return 52, false, "marine_jig", 12000, []string{"fish_pieces", "fb_lugworm", "pilkerlures_2691"}
		default:
			return 56, false, "bottom_move", 5500, []string{"fb_lugworm", "fish_pieces", "okt_21094_3"}
		}
	}
	switch fk {
	case "c_bleak", "frog", "golyan", "vendace", "peled", "a_grayling", "zs_grayling", "os_grayling", "s.orfe", "dace", "e.chub", "sabrefish", "shemaya", "shemaya_cha", "tugun":
		return 2, false, "", 60, []string{"fly", "mayfly", "caddisfly", "cricket", "bloodworm"}
	case "n.pike", "asp", "perch", "e.pikeperch", "taimen", "riv_brown_trout", "riv_rb_trout", "sevan_trout", "gc_smelt", "a_char", "chartus_kuoriius", "salvel_l", "l_salmon", "a_salmon", "k_salmon", "keta", "nelma", "lm_b_bass", "sm_bass", "sp_bass", "hs_bass", "s_bass", "walleye", "wh_bass", "neiva", "char_l", "palia_kr", "palia_lud":
		return 5, true, "steady", 200, []string{"shad_2571", "spoon_2400", "spinnerbaits_2228", "softplastic_m_1333", "softplastic_m_1953"}
	case "burbot", "eel", "w_catfish", "a_catfish", "ch_catfish", "fhcatfish", "r_sturgeon", "st_sturgeon", "p_sturgeon", "l_sturgeon", "osetr_balt", "osetr_ship", "beluga", "ch_beluga", "zs_sturgeon", "sterlet", "syb_sterlet", "crawfish", "u_lamprey", "c_lamprey", "fe_lamprey":
		return 12, false, "bottom_motionless", 420, []string{"fish_pieces", "black_leech", "worm_01", "muckworm"}
	case "carp", "m_carp", "n_carp", "b_carp", "g_carp", "tench", "g_tench", "c.carp", "crucian", "c_barbel", "s_carp", "bh_carp", "carp_albino", "m_carp_red", "l_carp_ghost", "n_carp_ghost", "m_carp_albino", "carp_red", "r_carp_ghost", "n_carp_albino", "r_carp_albino", "s_freaks", "o_ogon", "hi_utsri":
		return 24, false, "bottom_motionless", 280, []string{"corn", "boils_cb_bg20", "pb_d_choc", "cheese_cube"}
	default:
		return 15, false, "bottom_motionless", 250, []string{"bloodworm", "worm_01", "maggot", "caddisfly", "cheese_cube", "corn"}
	}
}

func TestAP15_Final_SandboxL30_Ehrenfischer18Waters(t *testing.T) {
	staticSandbox := buildPatchedSandboxStaticDB(t)
	srv, db := openSandboxServer(t, staticSandbox, "ap15_final_ehrenfischer")
	defer db.Close()
	ctx := t.Context()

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

	const maxAttemptsPerFish = 50
	cache := newFishingRollCache()
	l30Bonus := fishingSkillBonus{BiteSpeed: 1.35, TrophyLuck: 1.65}
	startUnix := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	type spResult struct {
		waterNr                              int
		waterName, fishKey, fishDE, spotStr  string
		attempts, catches, trophies, stroph  int
		passed                               bool
		usedBait                             string
	}
	var allResults []spResult
	waterPassed := map[int]int{}
	waterTotal := map[int]int{}

	for _, w := range all18WatersOrder {
		whitelist := trophyFishWhitelist[w.alias]
		spotForFish := map[string]struct {
			x, z float64
			lbl  string
		}{}
		rows, _ := db.SQL.QueryContext(ctx, `SELECT fish_key, spot FROM spot_fish WHERE loc=? ORDER BY catches DESC`, w.loc)
		for rows.Next() {
			var fk, sp string
			if err := rows.Scan(&fk, &sp); err == nil {
				if _, ok := spotForFish[fk]; !ok {
					parts := strings.Split(sp, ":")
					if len(parts) == 2 {
						var mx, mz float64
						fmt.Sscanf(parts[0], "%f", &mx)
						fmt.Sscanf(parts[1], "%f", &mz)
						spotForFish[fk] = struct {
							x, z float64
							lbl  string
						}{mx * 5, mz * 5, sp}
					}
				}
			}
		}
		rows.Close()

		for _, cell := range whitelist {
			waterTotal[w.nr]++
			spInfo := spotForFish[cell.key]
			if spInfo.lbl == "" {
				spInfo.x, spInfo.z, spInfo.lbl = 500, 500, "Zentrum (500:500)"
			}
			rigT, lureB, lureA, dep, baits := smartRigAndBaitsForSpecies(cell.key, w.nr)
			if w.nr == 18 {
				spInfo.x, spInfo.z, spInfo.lbl = 3710.5, -25.4, "55m-Bank (3710.5:-25.4)"
				if rigT == 52 {
					spInfo.x, spInfo.z, spInfo.lbl = 3600.0, -1200.0, "120m-Tiefsee (3600:-1200)"
				}
			}

			sr := spResult{waterNr: w.nr, waterName: w.nameDE, fishKey: cell.key, fishDE: labelFish(cell.key), spotStr: spInfo.lbl}
			for att := 1; att <= maxAttemptsPerFish; att++ {
				sr.attempts = att
				b := baits[(att-1)%len(baits)]
				ts := startUnix.Add(time.Duration((att*3)%24) * time.Hour)
				fctx := fishRollContext{
					loc: w.alias, x: spInfo.x, z: spInfo.z, hasPos: true, now: ts, uid: 998999,
					baits: []string{b}, depthCM: dep, rigType: rigT, lureBait: lureB, lureAction: lureA, lureLayer: 0.7,
					cache: cache, audit: &fishRollAudit{},
				}
				f := srv.rollFishFromDBWithRules(w.alias, b, 0, l30Bonus, fctx)
				if f != nil && f.Species == cell.key && f.WeightG > 0 {
					sr.catches++
					sr.usedBait = b
					if f.Grade >= 3 {
						sr.trophies++
						if f.Grade >= 4 {
							sr.stroph++
						}
						sr.passed = true
						waterPassed[w.nr]++
						break
					}
				}
			}
			allResults = append(allResults, sr)
		}
	}

	outDir := filepath.Join("..", "..", "reports", "ap15")
	var csv strings.Builder
	csv.WriteString("nr;gewaesser;art_id;art_de;spot;versuche;faenge;trophies;supertrophies;bestanden;top_koeder\n")
	var md strings.Builder
	md.WriteString("# AP15-Final Sandbox-Test: Level-30 Ehrenfischer-Durchlauf (Alle 18 Gewässer, Max. 50 Versuche/Art, artspezifische Köder)\n\n")
	md.WriteString("- **Regel:** Start mit **`0` Trophäen** am Moskitosee (`01`) bis zum Nordmeer (`18`). Maximal **`50` gezielte Versuche pro Zielfisch** mit artspezifischem Top-Köder, passender Montage und realem Spot. Ohne Trophäe nach `50` Versuchen gilt die Art als **Nicht bestanden**.\n")
	md.WriteString("- **Detail-CSV:** `reports/ap15/ap15_final_ehrenfischer_50_versuche.csv`\n\n")
	md.WriteString("## Gesamtübersicht je Gewässer\n\n")
	md.WriteString("| Nr. | Gewässer | Bestanden / Pflichtarten | Quote |\n|---:|---|---:|---:|\n")
	totalPass, totalReq := 0, 0
	for _, w := range all18WatersOrder {
		p := waterPassed[w.nr]
		tot := waterTotal[w.nr]
		totalPass += p
		totalReq += tot
		q := 0.0
		if tot > 0 {
			q = float64(p) * 100.0 / float64(tot)
		}
		md.WriteString(fmt.Sprintf("| %d | %s | %d / %d | %.1f%% |\n", w.nr, w.nameDE, p, tot, q))
	}
	md.WriteString(fmt.Sprintf("\n**Gesamt-Ehrenfischer-Quote (mit 50-Versuche-Deckel):** `%d / %d` (`%.1f%%`)\n\n", totalPass, totalReq, float64(totalPass)*100.0/float64(totalReq)))

	md.WriteString("## Detail-Ergebnis je Gewässer & Pflichtart (alle 324 Arten)\n\n")
	for _, w := range all18WatersOrder {
		md.WriteString(fmt.Sprintf("### %d. %s\n\n", w.nr, w.nameDE))
		md.WriteString("| Art | Spot | Versuche | Fänge | Trophies (ST) | Status | Köder |\n|---|---|---:|---:|---:|:---:|---|\n")
		for _, r := range allResults {
			if r.waterNr != w.nr {
				continue
			}
			st := "❌ Nicht bestanden (>50)"
			if r.passed {
				st = "✅ Bestanden"
			}
			bStr := "-"
			if r.usedBait != "" {
				bStr = labelItem(r.usedBait)
			}
			md.WriteString(fmt.Sprintf("| %s (`%s`) | %s | %d | %d | %d (%d) | %s | %s |\n",
				r.fishDE, r.fishKey, r.spotStr, r.attempts, r.catches, r.trophies, r.stroph, st, bStr))
			csv.WriteString(fmt.Sprintf("%d;%s;%s;%s;%s;%d;%d;%d;%d;%t;%s\n",
				r.waterNr, r.waterName, r.fishKey, r.fishDE, r.spotStr, r.attempts, r.catches, r.trophies, r.stroph, r.passed, r.usedBait))
		}
		md.WriteString("\n")
	}

	_ = os.WriteFile(filepath.Join(outDir, "ap15_final_ehrenfischer_50_versuche.csv"), []byte(csv.String()), 0o644)
	_ = os.WriteFile(filepath.Join(outDir, "AP15_FINAL_EHRENFISCHER_18_GEWAESSER_BERICHT.md"), []byte(md.String()), 0o644)
	t.Logf("Ehrenfischer 18-water 50-attempt challenge complete: %d/%d passed", totalPass, totalReq)
}
