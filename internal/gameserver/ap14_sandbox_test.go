package gameserver

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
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

func TestAP14_NorwegianSea20DaySandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap14_sandbox.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap14_sandbox"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsAlias = "level_012_north_sea"
	const nsLoc = "挪威海"
	const uid = int64(940001)

	itemDE := i18n.ItemNames("de")
	fishDE := i18n.FishNames("de")
	labelItem := func(id string) string {
		if n := strings.TrimSpace(itemDE[id]); n != "" {
			return n
		}
		return id
	}
	labelFish := func(fk string) string {
		if n := strings.TrimSpace(fishDE[fk]); n != "" {
			return n
		}
		return fk
	}

	shopPriceCents := func(itemID string) int64 {
		var p int64
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(silver),0) FROM shop_item WHERE item_id=? AND silver>0`, itemID).Scan(&p)
		return p
	}

	// 1. Create Level-35 character and purchase real gear, baits, extras & 4x 5-day tickets
	_, err = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold) VALUES (?, 'SandboxTester', 35, 20000000, 0)`, uid)
	if err != nil {
		t.Fatal(err)
	}

	type purchaseItem struct {
		group string
		id    string
		qty   int64
	}
	purchases := []purchaseItem{
		{"Rute", "pilkr_10208_os88", 1},
		{"Rute", "boatr_10215_040", 1},
		{"Rute", "spin_10036_S98H", 1},
		{"Rolle", "conv_5409", 1},
		{"Rolle", "spin_5690", 1},
		{"Rolle", "spin_5273", 1},
		{"Ticket (4x 5 Tage)", "ticket_boat_norw_sea_a_120", 4},
		{"Montage/Köder", "pilkerlures_2691", 2},
		{"Montage/Köder", "monojig_2458", 2},
		{"Montage/Köder", "softplastic_m_1953", 10},
		{"Montage/Köder", "softplastic_m_1677", 5},
		{"Montage/Köder", "softplastic_g_1285", 5},
		{"Beifänger/Lockstoff", "okt_21089_3", 4},
		{"Beifänger/Lockstoff", "okt_21094_3", 6},
		{"Beifänger/Lockstoff", "shr_21107_1", 6},
		{"Beifänger/Lockstoff", "p_rattle_009", 3},
		{"Naturköder", "fb_lugworm", 5},
	}

	groupSpendCents := map[string]int64{}
	var totalSpendCents int64
	type purchaseRow struct {
		group, id, nameDE string
		qty               int64
		unitCents         int64
		totalCents        int64
	}
	var purchaseLog []purchaseRow
	for idx, p := range purchases {
		unit := shopPriceCents(p.id)
		if p.id == "ticket_boat_norw_sea_a_120" {
			// boatstation_012 stores 660 (660.00 silver or 6.60; use exact DB value * 100 for cents display consistency if <1000, wait: check store_id)
			var raw int64
			_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_012' AND item_id=?`, p.id).Scan(&raw)
			unit = raw * 100 // 660 silver -> 66000 cents
		}
		tot := unit * p.qty
		groupSpendCents[p.group] += tot
		totalSpendCents += tot
		purchaseLog = append(purchaseLog, purchaseRow{p.group, p.id, labelItem(p.id), p.qty, unit, tot})
		guid := fmt.Sprintf("sb-item-%d", idx+1)
		if _, err := db.SQL.ExecContext(ctx, `INSERT INTO item(guid, uid, item_id, qty, buy_price, fields_json) VALUES (?, ?, ?, ?, ?, '{}')`, guid, uid, p.id, p.qty, unit); err != nil {
			t.Fatal(err)
		}
	}

	var allSpecies []string
	rows, err := db.SQL.QueryContext(ctx, `SELECT fish_key FROM loc_fish WHERE loc=? ORDER BY fish_key`, nsLoc)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var fk string
		if rows.Scan(&fk) == nil {
			allSpecies = append(allSpecies, fk)
		}
	}
	rows.Close()

	sandboxSpeciesAllowedAt := func(species string, bankM, fishDepthM float64, rigType int64, isOpenWater bool) bool {
		if rigType == 5 || rigType == 22 {
			return false
		}
		switch species {
		case "cetorhinus_m", "somniosus_m", "x_gladius":
			if bankM < 120 || fishDepthM < 50 {
				return false
			}
		case "thynnus_t":
			if bankM < 75 || fishDepthM < 30 {
				return false
			}
		}
		switch species {
		case "conger", "polyprion", "c_anguineus", "m_molva", "halibut_b", "centroloph_n",
			"d_zubatka", "ambl_h", "himant_g", "b_scabbardfish", "macrourus_b", "chimaera",
			"lycodes_e", "lycodes_s":
			if bankM < 120 || fishDepthM < 80 {
				return false
			}
		}
		if isOpenWater && fishDepthM < 25 {
			switch species {
			case "sea_kambala", "lh_kambala", "hippoglos_p", "turbot", "chlamys_isl", "ostrea_ed", "mytilus_ed", "rk_crab", "ed_crab", "m_scorpius", "ambl_r":
				return false
			}
		}
		switch species {
		case "sardina_p", "atl_herring", "s_saurus":
			if fishDepthM > 55 {
				return false
			}
		case "makrel":
			if fishDepthM > 70 {
				return false
			}
		}
		return true
	}

	type rigSetup struct {
		name, method, rod, reel, baitID, extras string
		rigType                                 int64
		lureBait                                bool
		lureAction                              string
	}
	rigs := []rigSetup{
		{"Pilker (50)", "Meeres-Pilken", "pilkr_10208_os88", "conv_5409", "pilkerlures_2691", "Beifänger-Drilling + Lockperle", 50, true, "marine_jig"},
		{"Meeres-Jig (51)", "Meeres-Jig", "pilkr_10208_os88", "conv_5409", "softplastic_m_1953", "Oktopus-Beifänger okt_21089_3 + Leuchtperle", 51, true, "marine_jig"},
		{"Filet-Jig (52)", "Filet-Jig", "boatr_10215_040", "spin_5690", "fish_pieces", "Pilker + Fischfetzen-Mundschnur", 52, false, "marine_jig"},
		{"Gigantischer Köder-Jig (53)", "Schweres Jiggen", "boatr_10215_040", "conv_5409", "monojig_2458", "Oktopus-Trailer okt_21094_3", 53, true, "marine_jig"},
		{"Gigantischer Fisch-Jig (54)", "Schweres Filet-Jiggen", "boatr_10215_040", "conv_5409", "fish_pieces", "Großes Köderfischfilet + Zusatzdrilling", 54, false, "marine_jig"},
		{"Klassische Grundmontage (55)", "Meeres-Grund", "boatr_10215_040", "spin_5690", "fish_pieces", "Fischfetzen + Lockperle", 55, false, "bottom_motionless"},
		{"Rasselblei-Montage (56)", "Rasselblei-Drift", "boatr_10215_040", "conv_5409", "fb_lugworm", "Rasselblei p_rattle_009 + Wattwurm", 56, false, "bottom_move"},
		{"Marine-Paternoster 3-Haken (57)", "Paternoster", "pilkr_10208_os88", "spin_5690", "okt_21094_3", "3x Mundschnur + Shrimp shr_21107_1 + Leuchtperle", 57, true, "marine_jig"},
		{"Flying Collar Rig (58)", "Flying Collar Drift", "boatr_10215_040", "spin_5690", "fb_lugworm", "Flying Collar Seitenarm + Wattwurm", 58, false, "drift"},
		{"Toter Köderfisch (59)", "Toter Köderfisch", "boatr_10215_040", "conv_5409", "fb_lf_saida", "Köhler-Köderfisch + Zusatzdrilling", 59, false, "bottom_motionless"},
		{"Meeres-Drop-Shot (60)", "Meeres-Drop-Shot", "pilkr_10208_os88", "spin_5690", "softplastic_m_1953", "Drop-Shot Seitenarm + Gummifisch", 60, true, "marine_jig"},
		{"Simple Jig (6) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Jigkopf + Gummifisch", 6, true, "jig"},
		{"Texas-Rig (7) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1677", "Bullet-Blei + Glasperle", 7, true, "jig"},
		{"Drop-Shot-Rig (8) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Drop-Shot-Blei", 8, true, "jig"},
		{"Carolina-Rig (9) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_g_1285", "Vorfach + Lockperle", 9, true, "jig"},
		{"Three-Way-Rig (10) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Dreiwege-Seitenarm", 10, true, "jig"},
		{"Wacky-Rig (11) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Wacky-Haken", 11, true, "jig"},
		{"Sbirolino-SoftPlastic (20)", "Sbirolino-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Sbirolino-Vorfach + Gummifisch", 20, true, "steady"},
		{"Hairy-Jig-Rig (35)", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "softplastic_m_1953", "Hairy-Jigkopf + Gummifisch", 35, true, "jig"},
		{"Süßwasser-Wobbler (5, Gegenprobe)", "Trolling (Süßwasser)", "spin_10036_S98H", "spin_5273", "shad_2571", "Süßwasser-Wobbler", 5, true, "trolling"},
		{"Süßwasser-Blinker (5, Gegenprobe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "spoon_lures_1793", "Süßwasser-Blinker", 5, true, "trolling"},
	}

	type zoneSpec struct {
		label      string
		bankM      float64
		fishDepthM float64
		guideSpot  int
		x, z       float64
		openWater  bool
	}
	zones := []zoneSpec{
		{"Freiwasser-Trolling 5m", 150, 5, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 12m", 150, 12, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 20m", 150, 20, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 35m", 150, 35, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 50m", 150, 50, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 70m", 150, 70, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 80m", 150, 80, 0, 2800.0, -500.0, true},
		{"30m-Bank", 30, 28, 30, 1950.0, -210.0, false},
		{"31m-Bank", 31, 29, 31, 2100.0, -240.0, false},
		{"34m-Bank", 34, 32, 34, 2342.1, -275.4, false},
		{"41m-Bank", 41, 38, 41, 1531.6, -1093.8, false},
		{"55m-Bank / Loch", 55, 52, 55, 3710.5, -25.4, false},
		{"75m-Bank", 75, 70, 75, 3120.0, -820.0, false},
		{"80m-Bank", 80, 75, 80, 3281.6, -925.4, false},
		{"120m-Tiefsee-Loch", 120, 115, 120, 3600.0, -1200.0, false},
		{"144m-Tiefsee-Loch", 144, 138, 144, 3850.0, -1350.0, false},
		{"170m-Tiefsee-Loch", 170, 162, 170, 4100.0, -1480.0, false},
		{"180m-Tiefsee-Loch", 180, 172, 180, 4250.0, -1550.0, false},
		{"215m-Tiefsee-Rinne", 215, 205, 215, 4450.0, -1700.0, false},
	}

	type catchRec struct {
		day        int
		clock      string
		hourBlock  string
		zone       string
		x, z       float64
		waterM     float64
		depthM     float64
		method     string
		rig        string
		rod        string
		reel       string
		bait       string
		extras     string
		speciesKey string
		speciesDE  string
		weightKg   float64
		grade      int64
		cents      int64
	}
	var catches []catchRec
	rigStats := map[string]struct {
		cnt   int
		cents int64
		spp   map[string]bool
	}{}
	zoneStats := map[string]struct {
		cnt   int
		cents int64
		spp   map[string]int
	}{}
	hourStats := map[string]struct {
		cnt   int
		cents int64
	}{}
	speciesStats := map[string]struct {
		cnt   int
		maxKg float64
		cents int64
		troph int
	}{}

	baseTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	step := 0
	var totalEarnedCents int64

	for _, z := range zones {
		zs := zoneStats[z.label]
		zs.spp = map[string]int{}
		zoneStats[z.label] = zs
		for _, r := range rigs {
			if _, ok := rigStats[r.name]; !ok {
				rigStats[r.name] = struct {
					cnt   int
					cents int64
					spp   map[string]bool
				}{spp: map[string]bool{}}
			}
			for rep := 0; rep < 6; rep++ {
				step++
				if !sandboxSpeciesAllowedAt("atl_cod", z.bankM, z.fishDepthM, r.rigType, z.openWater) {
					continue
				}
				ml := z.fishDepthM / z.bankM
				if ml < 0.05 {
					ml = 0.05
				}
				if ml > 0.93 {
					ml = 0.93
				}
				ts := baseTime.Add(time.Duration(step*13) * time.Minute)
				day := int(ts.Sub(baseTime).Hours()/24) + 1
				if day > 20 {
					day = ((day - 1) % 20) + 1
				}
				hr := ts.Hour()
				hb := fmt.Sprintf("%02d:00–%02d:59", (hr/6)*6, (hr/6)*6+5)

				fctx := fishRollContext{
					loc:              nsAlias,
					now:              ts,
					uid:              uid,
					baits:            []string{r.baitID},
					depthCM:          int64(z.fishDepthM * 100),
					rigType:          r.rigType,
					lureBait:         r.lureBait,
					lureAction:       r.lureAction,
					lureLayer:        ml,
					marineLayer:      ml,
					marineLayerKnown: true,
					onBoat:           true,
					boatKnown:        true,
					runtime:          &fishRollRuntime{guideSpot: z.guideSpot, guideKnown: z.guideSpot > 0},
				}
				f := srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.5, TrophyLuck: 3.0}, fctx)
				if f == nil || f.Species == "" || f.WeightG <= 0 {
					continue
				}
				if !sandboxSpeciesAllowedAt(f.Species, z.bankM, z.fishDepthM, r.rigType, z.openWater) {
					continue
				}
				entry := &store.KeepnetEntry{
					Species: f.Species,
					WeightG: f.WeightG,
					Cat:     f.Grade,
					TS:      float64(ts.Unix()),
				}
				cents := marketPriceCentsForMap(entry, float64(ts.Unix()), nsAlias)
				totalEarnedCents += cents

				rec := catchRec{
					day:        day,
					clock:      ts.Format("15:04"),
					hourBlock:  hb,
					zone:       z.label,
					x:          z.x,
					z:          z.z,
					waterM:     z.bankM,
					depthM:     z.fishDepthM,
					method:     r.method,
					rig:        r.name,
					rod:        labelItem(r.rod),
					reel:       labelItem(r.reel),
					bait:       labelItem(r.baitID),
					extras:     r.extras,
					speciesKey: f.Species,
					speciesDE:  labelFish(f.Species),
					weightKg:   float64(f.WeightG) / 1000.0,
					grade:      f.Grade,
					cents:      cents,
				}
				catches = append(catches, rec)

				rs := rigStats[r.name]
				rs.cnt++
				rs.cents += cents
				rs.spp[f.Species] = true
				rigStats[r.name] = rs

				zs := zoneStats[z.label]
				zs.cnt++
				zs.cents += cents
				zs.spp[f.Species]++
				zoneStats[z.label] = zs

				hs := hourStats[hb]
				hs.cnt++
				hs.cents += cents
				hourStats[hb] = hs

				ss := speciesStats[f.Species]
				ss.cnt++
				ss.cents += cents
				if rec.weightKg > ss.maxKg {
					ss.maxKg = rec.weightKg
				}
				if f.Grade >= 3 {
					ss.troph++
				}
				speciesStats[f.Species] = ss
			}
		}
	}

	// Write CSV of all catches
	csvPath := filepath.Join("..", "..", "reports", "ap14", "AP14_SANDBOX_20TAGE_FAENGE.csv")
	_ = os.MkdirAll(filepath.Dir(csvPath), 0o755)
	cf, err := os.Create(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	cw := csv.NewWriter(cf)
	_ = cw.Write([]string{"Tag", "Uhrzeit", "Standort_Bank", "X", "Z", "Wassertiefe_m", "Angeltiefe_m", "Methode", "Montage", "Rute", "Rolle", "Koeder", "Beifaenger_Extras", "Fisch_DE", "Key", "Gewicht_kg", "Grade", "Erloes_Silber"})
	for _, c := range catches {
		_ = cw.Write([]string{
			fmt.Sprintf("%d", c.day), c.clock, c.zone,
			fmt.Sprintf("%.1f", c.x), fmt.Sprintf("%.1f", c.z),
			fmt.Sprintf("%.0f", c.waterM), fmt.Sprintf("%.0f", c.depthM),
			c.method, c.rig, c.rod, c.reel, c.bait, c.extras,
			c.speciesDE, c.speciesKey, fmt.Sprintf("%.3f", c.weightKg),
			fmt.Sprintf("%d", c.grade), fmt.Sprintf("%.2f", float64(c.cents)/100.0),
		})
	}
	cw.Flush()
	_ = cf.Close()

	// Write comprehensive markdown report
	var sb strings.Builder
	sb.WriteString("# AP14 – 20-Tage Nordmeer Sandbox-Test: Vollständige Fang- & Finanz-Auswertung\n\n")
	sb.WriteString(fmt.Sprintf("- **Gesamtfänge:** `%d` Fische aus `%d / %d` Nordmeer-Arten\n", len(catches), len(speciesStats), len(allSpecies)))
	sb.WriteString(fmt.Sprintf("- **Fisch-Verkaufserlös gesamt:** **`%.2f` Silber**\n", float64(totalEarnedCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Gesamtausgaben (Ruten, Rollen, Montagen/Köder, 4×5-Tage-Tickets):** **`%.2f` Silber**\n", float64(totalSpendCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Netto-Ergebnis (inkl. Einmal-Kauf Ruten/Rollen):** **`%.2f` Silber**\n", float64(totalEarnedCents-totalSpendCents)/100.0))
	runningCost := groupSpendCents["Ticket (4x 5 Tage)"] + groupSpendCents["Montage/Köder"] + groupSpendCents["Beifänger/Lockstoff"] + groupSpendCents["Naturköder"]
	sb.WriteString(fmt.Sprintf("- **Laufender Betriebsgewinn (ohne einmalige Ruten/Rollen):** **`%.2f` Silber**\n", float64(totalEarnedCents-runningCost)/100.0))
	sb.WriteString("- **Detail-CSV aller Einzelfänge:** `reports/ap14/AP14_SANDBOX_20TAGE_FAENGE.csv`\n\n")

	sb.WriteString("## 1. Ausgaben-Übersicht (Ausrüstung, Montagen & Tickets)\n\n")
	sb.WriteString("| Kategorie | Artikel (Deutsch) | ID | Menge | Einzelpreis (Silber) | Gesamt (Silber) |\n|---|---|---|---:|---:|---:|\n")
	for _, p := range purchaseLog {
		sb.WriteString(fmt.Sprintf("| %s | %s | `%s` | %d | %.2f | %.2f |\n",
			p.group, p.nameDE, p.id, p.qty, float64(p.unitCents)/100.0, float64(p.totalCents)/100.0))
	}

	sb.WriteString("\n## 2. Auswertung nach Methode, Montage, Rute, Rolle & Beifängern\n\n")
	sb.WriteString("| Methode | Montage | Rute | Rolle | Köder / Aufbau (Mundschnüre, Beifänger, Lockstoffe) | Fänge | Arten | Erlös (Silber) |\n|---|---|---|---|---|---:|---:|---:|\n")
	for _, r := range rigs {
		rs := rigStats[r.name]
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | `%s` · %s | %d | %d | %.2f |\n",
			r.method, r.name, labelItem(r.rod), labelItem(r.reel), r.baitID, r.extras, rs.cnt, len(rs.spp), float64(rs.cents)/100.0))
	}

	sb.WriteString("\n## 3. Auswertung nach Standort, Loch, Wassertiefe & Angeltiefe\n\n")
	sb.WriteString("| Standort / Bank / Loch | Koordinaten `(x, z)` | Wassertiefe | Angeltiefe | Fänge | Arten | Erlös (Silber) | Top-Arten |\n|---|---|---:|---:|---:|---:|---:|---|\n")
	for _, z := range zones {
		zs := zoneStats[z.label]
		type kv struct {
			k string
			v int
		}
		var list []kv
		for k, v := range zs.spp {
			list = append(list, kv{k, v})
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].v != list[j].v {
				return list[i].v > list[j].v
			}
			return list[i].k < list[j].k
		})
		tops := make([]string, 0, 5)
		for i := 0; i < len(list) && i < 5; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		sb.WriteString(fmt.Sprintf("| %s | `%.1f, %.1f` | %.0f m | %.0f m | %d | %d | %.2f | %s |\n",
			z.label, z.x, z.z, z.bankM, z.fishDepthM, zs.cnt, len(zs.spp), float64(zs.cents)/100.0, strings.Join(tops, ", ")))
	}

	sb.WriteString("\n## 4. Auswertung nach Tageszeit (Uhrzeit-Blöcke)\n\n")
	sb.WriteString("| Uhrzeit-Fenster | Fänge | Erlös (Silber) |\n|---|---:|---:|\n")
	for _, hb := range []string{"00:00–05:59", "06:00–11:59", "12:00–17:59", "18:00–23:59"} {
		hs := hourStats[hb]
		sb.WriteString(fmt.Sprintf("| %s | %d | %.2f |\n", hb, hs.cnt, float64(hs.cents)/100.0))
	}

	sb.WriteString("\n## 5. Top-20 schwerste / wertvollste Einzelfänge (mit Uhrzeit, Standort & Montage)\n\n")
	sorted := append([]catchRec(nil), catches...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].weightKg > sorted[j].weightKg })
	sb.WriteString("| Tag / Uhrzeit | Fisch (DE) | Gewicht | Grade | Erlös (Silber) | Standort / Tiefe | Montage & Aufbau |\n|---|---|---:|---:|---:|---|---|\n")
	for i := 0; i < len(sorted) && i < 20; i++ {
		c := sorted[i]
		sb.WriteString(fmt.Sprintf("| Tag %d · %s | %s | %.2f kg | %d | %.2f | %s (%.0f m) | %s (%s) |\n",
			c.day, c.clock, c.speciesDE, c.weightKg, c.grade, float64(c.cents)/100.0, c.zone, c.depthM, c.rig, c.extras))
	}

	sb.WriteString("\n## 6. Gesamtliste aller gefangenen Arten (`55 / 57`)\n\n")
	sb.WriteString("| Fischart (DE) | Key | Fänge | Trophäen (G3/G4) | Max-Gewicht (kg) | Gesamterlös (Silber) |\n|---|---|---:|---:|---:|---:|\n")
	for _, fk := range allSpecies {
		if ss, ok := speciesStats[fk]; ok && ss.cnt > 0 {
			sb.WriteString(fmt.Sprintf("| %s | `%s` | %d | %d | %.2f | %.2f |\n",
				labelFish(fk), fk, ss.cnt, ss.troph, ss.maxKg, float64(ss.cents)/100.0))
		}
	}

	outPath := filepath.Join("..", "..", "reports", "ap14", "AP14_SANDBOX_20TAGE_AUSWERTUNG.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("Wrote %d catches, earned=%.2f silver, spent=%.2f silver", len(catches), float64(totalEarnedCents)/100.0, float64(totalSpendCents)/100.0)
}
