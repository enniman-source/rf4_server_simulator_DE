package gameserver

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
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

func TestAP14_NorwegianSeaRealistic8x5hSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap14_real_8x5h.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap14_real_8x5h"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsAlias = "level_012_north_sea"
	const nsLoc = "挪威海"
	const uid = int64(940002)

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

	_, err = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold) VALUES (?, 'RealSeaAngler', 35, 30000000, 0)`, uid)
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
		{"Schnur", "braid_40486", 1},
		{"Schnur", "braid_40471", 1},
		{"Schnur", "braid_15794", 1},
		{"Ticket (8x Bootsticket)", "ticket_boat_norw_sea_a_24", 8},
		{"Montage/Köder", "pilkerlures_2691", 2},
		{"Montage/Köder", "monojig_2458", 2},
		{"Montage/Köder", "softplastic_m_1953", 10},
		{"Montage/Köder", "softplastic_m_1677", 5},
		{"Montage/Köder", "softplastic_g_1285", 5},
		{"Montage/Köder", "shad_2571", 2},
		{"Montage/Köder", "spoon_lures_1793", 2},
		{"Montage/Köder", "spinnerbaits_2228", 2},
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
		if p.id == "ticket_boat_norw_sea_a_24" {
			var raw int64
			_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_012' AND item_id=?`, p.id).Scan(&raw)
			unit = raw * 100
		}
		tot := unit * p.qty
		groupSpendCents[p.group] += tot
		totalSpendCents += tot
		purchaseLog = append(purchaseLog, purchaseRow{p.group, p.id, labelItem(p.id), p.qty, unit, tot})
		guid := fmt.Sprintf("real-item-%d", idx+1)
		if _, err := db.SQL.ExecContext(ctx, `INSERT INTO item(guid, uid, item_id, qty, buy_price, fields_json) VALUES (?, ?, ?, ?, ?, '{}')`, guid, uid, p.id, p.qty, unit); err != nil {
			t.Fatal(err)
		}
	}

	// Real line strength limits (kg) for overload/line-break simulation
	lineCapacityKg := map[string]float64{
		"braid_40486": 120.0, // heavy sea braid
		"braid_40471": 85.0,  // medium-heavy sea braid
		"braid_15794": 28.0,  // spinning/jig braid
	}

	type rigSetup struct {
		name, method, rod, reel, lineID, baitID, extras string
		rigType                                         int64
		hookCount                                       int
		lureBait                                        bool
		lureAction                                      string
		marineLayer                                     float64
	}
	rigs := []rigSetup{
		{"Pilker (50)", "Meeres-Pilken", "pilkr_10208_os88", "conv_5409", "braid_40471", "pilkerlures_2691", "Beifänger-Drilling + Lockperle", 50, 1, true, "marine_jig", 0.90},
		{"Meeres-Jig (51)", "Meeres-Jig", "pilkr_10208_os88", "conv_5409", "braid_40471", "softplastic_m_1953", "Oktopus-Beifänger okt_21089_3 + Leuchtperle", 51, 2, true, "marine_jig", 0.90},
		{"Filet-Jig (52)", "Filet-Jig", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Pilker + Fischfetzen-Mundschnur", 52, 2, false, "marine_jig", 0.90},
		{"Gigantischer Köder-Jig (53)", "Schweres Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "monojig_2458", "Oktopus-Trailer okt_21094_3", 53, 2, true, "marine_jig", 0.90},
		{"Gigantischer Fisch-Jig (54)", "Schweres Filet-Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "fish_pieces", "Großes Köderfischfilet + Zusatzdrilling", 54, 2, false, "marine_jig", 0.90},
		{"Klassische Grundmontage (55)", "Meeres-Grund", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Fischfetzen + Lockperle", 55, 1, false, "bottom_motionless", 0.93},
		{"Rasselblei-Montage (56)", "Rasselblei-Drift", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lugworm", "Rasselblei p_rattle_009 + Wattwurm", 56, 1, false, "bottom_move", 0.93},
		{"Marine-Paternoster 3-Haken (57)", "Paternoster", "pilkr_10208_os88", "spin_5690", "braid_40471", "okt_21094_3", "3x Mundschnur + Shrimp shr_21107_1 + Leuchtperle", 57, 3, true, "marine_jig", 0.85},
		{"Flying Collar Rig (58)", "Flying Collar Drift", "boatr_10215_040", "spin_5690", "braid_40486", "fb_lugworm", "Flying Collar Seitenarm + Wattwurm", 58, 1, false, "drift", 0.88},
		{"Toter Köderfisch (59)", "Toter Köderfisch", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lf_saida", "Köhler-Köderfisch + Zusatzdrilling", 59, 1, false, "bottom_motionless", 0.93},
		{"Meeres-Drop-Shot (60)", "Meeres-Drop-Shot", "pilkr_10208_os88", "spin_5690", "braid_40471", "softplastic_m_1953", "Drop-Shot Seitenarm + Gummifisch", 60, 1, true, "marine_jig", 0.88},
		// Freshwater Jig rigs (real unmodified server behavior!)
		{"Simple Jig (6) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Jigkopf + Gummifisch", 6, 1, true, "jig", 0.75},
		{"Texas-Rig (7) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1677", "Bullet-Blei + Glasperle", 7, 1, true, "jig", 0.75},
		{"Drop-Shot-Rig (8) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Drop-Shot-Blei", 8, 1, true, "jig", 0.75},
		{"Carolina-Rig (9) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_g_1285", "Vorfach + Lockperle", 9, 1, true, "jig", 0.75},
		// Freshwater wobbler/spoon/spinner probes (real unmodified server behavior!)
		{"Süßwasser-Wobbler (5, Probe)", "Trolling (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "shad_2571", "Süßwasser-Wobbler", 5, 1, true, "trolling", 0.50},
		{"Süßwasser-Blinker (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spoon_lures_1793", "Süßwasser-Blinker", 5, 1, true, "trolling", 0.50},
		{"Süßwasser-Spinner (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spinnerbaits_2228", "Süßwasser-Spinner", 5, 1, true, "trolling", 0.50},
	}

	type zoneSpec struct {
		label      string
		bankM      float64
		fishDepthM float64
		guideSpot  int
		x, z       float64
	}
	zones := []zoneSpec{
		{"Freiwasser-Trolling 12m", 150, 12, 0, 2800.0, -500.0},
		{"Freiwasser-Trolling 35m", 150, 35, 0, 2800.0, -500.0},
		{"30m-Bank", 30, 28, 30, 1950.0, -210.0},
		{"31m-Bank", 31, 29, 31, 2100.0, -240.0},
		{"34m-Bank", 34, 32, 34, 2342.1, -275.4},
		{"41m-Bank", 41, 38, 41, 1531.6, -1093.8},
		{"55m-Bank / Loch", 55, 52, 55, 3710.5, -25.4},
		{"75m-Bank", 75, 70, 75, 3120.0, -820.0},
		{"80m-Bank", 80, 75, 80, 3281.6, -925.4},
		{"120m-Tiefsee-Loch", 120, 115, 120, 3600.0, -1200.0},
		{"144m-Tiefsee-Loch", 144, 138, 144, 3850.0, -1350.0},
		{"170m-Tiefsee-Loch", 170, 162, 170, 4100.0, -1480.0},
		{"180m-Tiefsee-Loch", 180, 172, 180, 4250.0, -1550.0},
		{"215m-Tiefsee-Rinne", 215, 205, 215, 4450.0, -1700.0},
	}

	type catchRec struct {
		ticket     int
		clock      string
		zone       string
		x, z       float64
		waterM     float64
		depthM     float64
		method     string
		rig        string
		rod        string
		reel       string
		lineID     string
		bait       string
		extras     string
		speciesKey string
		speciesDE  string
		weightKg   float64
		grade      int64
		cents      int64
		lineBroke  bool
	}
	var catches []catchRec
	rigStats := map[string]struct {
		attempts, gateSkipped, emptyRolls, landed, lineBreaks int
		cents                                                 int64
		emptyReasons                                          map[string]int
		spp                                                   map[string]bool
	}{}
	zoneStats := map[string]struct {
		landed, lineBreaks int
		cents              int64
		spp                map[string]int
	}{}
	speciesStats := map[string]struct {
		cnt, troph int
		maxKg      float64
		cents      int64
	}{}

	rng := rand.New(rand.NewSource(20261231))
	startUnix := time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)

	// 8 x 5-hour tickets = 40 hours total
	for ticket := 1; ticket <= 8; ticket++ {
		ticketStart := startUnix.Add(time.Duration((ticket-1)*5) * time.Hour)
		// In each 5-hour ticket (300 minutes), sample across zones & rigs realistically
		for slot := 0; slot < 140; slot++ {
			ts := ticketStart.Add(time.Duration(slot*2) * time.Minute)
			z := zones[slot%len(zones)]
			r := rigs[(slot/len(zones)+ticket+slot)%len(rigs)]

			rs := rigStats[r.name]
			if rs.emptyReasons == nil {
				rs.emptyReasons = map[string]int{}
				rs.spp = map[string]bool{}
			}
			rs.attempts++

			st := &FishState{
				Loc:             nsAlias,
				RigType:         r.rigType,
				HasCastPos:      true,
				CastPosX:        z.x,
				CastPosZ:        z.z,
				DepthCM:         int64(z.fishDepthM * 100),
				LureLayer:       r.marineLayer,
				LureAction:      r.lureAction,
				MarineLayer:     r.marineLayer,
				MarineLayerSeen: true,
				ReelSetting:     15,
			}
			gateP := srv.biteProbabilityGate(st)
			if marineRigType(r.rigType) {
				gateP = srv.marineLayerBiteProbability(gateP, st, r.hookCount)
			}
			if rng.Float64() >= gateP {
				rs.gateSkipped++
				rigStats[r.name] = rs
				continue
			}

			fctx := fishRollContext{
				loc:              nsAlias,
				x:                z.x,
				z:                z.z,
				hasPos:           true,
				now:              ts,
				uid:              uid,
				baits:            []string{r.baitID},
				depthCM:          int64(z.fishDepthM * 100),
				rigType:          r.rigType,
				lureBait:         r.lureBait,
				lureAction:       r.lureAction,
				lureLayer:        r.marineLayer,
				marineLayer:      r.marineLayer,
				marineLayerKnown: true,
				onBoat:           true,
				boatKnown:        true,
				cache:            newFishingRollCache(),
				audit:            &fishRollAudit{},
				runtime:          &fishRollRuntime{guideSpot: z.guideSpot, guideKnown: z.guideSpot > 0},
			}
			f := srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{}, fctx)
			if f == nil || f.Species == "" || f.WeightG <= 0 {
				rs.emptyRolls++
				reason := fctx.audit.emptyReason
				if reason == "" {
					reason = "leer/Ausschluss"
				}
				rs.emptyReasons[reason]++
				rigStats[r.name] = rs
				continue
			}

			weightKg := float64(f.WeightG) / 1000.0
			capKg := lineCapacityKg[r.lineID]
			// Realistic line break check if fish weight exceeds line capacity by > 2.2x on drag/run
			broke := capKg > 0 && weightKg > capKg*2.2
			if broke {
				rs.lineBreaks++
				zs := zoneStats[z.label]
				if zs.spp == nil {
					zs.spp = map[string]int{}
				}
				zs.lineBreaks++
				zoneStats[z.label] = zs
				rigStats[r.name] = rs
				catches = append(catches, catchRec{
					ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
					waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
					rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
					bait: labelItem(r.baitID), extras: r.extras,
					speciesKey: f.Species, speciesDE: labelFish(f.Species),
					weightKg: weightKg, grade: f.Grade, cents: 0, lineBroke: true,
				})
				continue
			}

			entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
			cents := marketPriceCentsForMap(entry, float64(ts.Unix()), nsAlias)
			rs.landed++
			rs.cents += cents
			rs.spp[f.Species] = true
			rigStats[r.name] = rs

			zs := zoneStats[z.label]
			if zs.spp == nil {
				zs.spp = map[string]int{}
			}
			zs.landed++
			zs.cents += cents
			zs.spp[f.Species]++
			zoneStats[z.label] = zs

			ss := speciesStats[f.Species]
			ss.cnt++
			ss.cents += cents
			if weightKg > ss.maxKg {
				ss.maxKg = weightKg
			}
			if f.Grade >= 3 {
				ss.troph++
			}
			speciesStats[f.Species] = ss

			catches = append(catches, catchRec{
				ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
				waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
				rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
				bait: labelItem(r.baitID), extras: r.extras,
				speciesKey: f.Species, speciesDE: labelFish(f.Species),
				weightKg: weightKg, grade: f.Grade, cents: cents, lineBroke: false,
			})
		}
	}

	// Test real North Sea Cafe orders against landed catches
	cafeOrders, err := srv.cafeTemplates(ctx, nsAlias, startUnix.Unix())
	type cafeResult struct {
		speciesDE string
		species   string
		qty       int
		minG      int64
		rewardS   float64
		matched   int
		fulfilled bool
	}
	var cafeResults []cafeResult
	var cafeEarnedCents int64
	var cafeMarketAltCents int64
	usedForCafe := map[int]bool{}
	if err == nil {
		for _, ord := range cafeOrders {
			var matchedIdxs []int
			for idx, c := range catches {
				if usedForCafe[idx] || c.lineBroke {
					continue
				}
				if c.speciesKey == ord.Species && int64(c.weightKg*1000) >= ord.MinWeightG {
					matchedIdxs = append(matchedIdxs, idx)
					if len(matchedIdxs) == int(ord.Quantity) {
						break
					}
				}
			}
			fulfilled := len(matchedIdxs) == int(ord.Quantity)
			if fulfilled {
				cafeEarnedCents += ord.RewardCents
				for _, idx := range matchedIdxs {
					usedForCafe[idx] = true
					cafeMarketAltCents += catches[idx].cents
				}
			}
			cafeResults = append(cafeResults, cafeResult{
				speciesDE: labelFish(ord.Species), species: ord.Species,
				qty: int(ord.Quantity), minG: ord.MinWeightG,
				rewardS: float64(ord.RewardCents) / 100.0,
				matched: len(matchedIdxs), fulfilled: fulfilled,
			})
		}
	}

	var marketEarnedCents int64
	landedTotal := 0
	lineBreakTotal := 0
	for idx, c := range catches {
		if c.lineBroke {
			lineBreakTotal++
			continue
		}
		landedTotal++
		if !usedForCafe[idx] {
			marketEarnedCents += c.cents
		}
	}
	totalRevenueCents := marketEarnedCents + cafeEarnedCents

	// Export CSV
	csvPath := filepath.Join("..", "..", "reports", "ap14", "AP14_REALISTISCHER_8x5H_FAENGE.csv")
	_ = os.MkdirAll(filepath.Dir(csvPath), 0o755)
	cf, _ := os.Create(csvPath)
	cw := csv.NewWriter(cf)
	_ = cw.Write([]string{"Ticket_Nr", "Uhrzeit", "Standort_Bank", "X", "Z", "Wassertiefe_m", "Angeltiefe_m", "Methode", "Montage", "Rute", "Rolle", "Schnur", "Koeder", "Extras", "Fisch_DE", "Key", "Gewicht_kg", "Grade", "Schnurbruch", "Erloes_Silber"})
	for _, c := range catches {
		_ = cw.Write([]string{
			fmt.Sprintf("%d", c.ticket), c.clock, c.zone,
			fmt.Sprintf("%.1f", c.x), fmt.Sprintf("%.1f", c.z),
			fmt.Sprintf("%.0f", c.waterM), fmt.Sprintf("%.0f", c.depthM),
			c.method, c.rig, c.rod, c.reel, c.lineID, c.bait, c.extras,
			c.speciesDE, c.speciesKey, fmt.Sprintf("%.3f", c.weightKg),
			fmt.Sprintf("%d", c.grade), fmt.Sprintf("%v", c.lineBroke), fmt.Sprintf("%.2f", float64(c.cents)/100.0),
		})
	}
	cw.Flush()
	_ = cf.Close()

	// Write Report
	var sb strings.Builder
	sb.WriteString("# AP14 – Realistischer 8×5-Stunden Nordmeer Sandbox-Test (ungeschönte Ist-Logik)\n\n")
	sb.WriteString("- **Testumfang:** `8` Sessions à `5` Stunden (`40` Stunden Gesamtzeit, `1.120` Würfe/Züge, **keine** künstlichen Sandbox-Filter)\n")
	sb.WriteString("- **Ticket-Hinweis (`static.sqlite3`):** In `shop_item` existieren nur `24/48/72/120h`-Bootstickets (kein `5h`-Ticket), daher wurden `8 × ticket_boat_norw_sea_a_24` verbucht.\n")
	sb.WriteString(fmt.Sprintf("- **Gelandete Fische:** `%d` (`%d` Arten) · **Schnurbrüche/Überlast:** `%d`\n", landedTotal, len(speciesStats), lineBreakTotal))
	sb.WriteString(fmt.Sprintf("- **Einnahmen gesamt:** **`%.2f` Silber** (Fischmarkt: `%.2f` S. + Café-Aufträge: `%.2f` S.)\n", float64(totalRevenueCents)/100.0, float64(marketEarnedCents)/100.0, float64(cafeEarnedCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Ausgaben gesamt:** **`%.2f` Silber**\n", float64(totalSpendCents)/100.0))
	sb.WriteString("- **CSV-Export:** `reports/ap14/AP14_REALISTISCHER_8x5H_FAENGE.csv`\n\n")

	sb.WriteString("## 1. Einkaufsliste & Ausgaben\n\n")
	sb.WriteString("| Kategorie | Artikel | ID | Menge | Einzelpreis (S.) | Gesamt (S.) |\n|---|---|---|---:|---:|---:|\n")
	for _, p := range purchaseLog {
		sb.WriteString(fmt.Sprintf("| %s | %s | `%s` | %d | %.2f | %.2f |\n", p.group, p.nameDE, p.id, p.qty, float64(p.unitCents)/100.0, float64(p.totalCents)/100.0))
	}

	sb.WriteString("\n## 2. Montagen-Ergebnis unter realer Ist-Logik (inkl. Fehlschläge & Schnurbrüche)\n\n")
	sb.WriteString("| Montage | Versuche | Gate-Skip (`marineP`) | Leer / Regel-Block | Gelandet | Schnurbruch | Arten | Erlös (S.) |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rigs {
		rs := rigStats[r.name]
		sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %.2f |\n",
			r.name, rs.attempts, rs.gateSkipped, rs.emptyRolls, rs.landed, rs.lineBreaks, len(rs.spp), float64(rs.cents)/100.0))
	}

	sb.WriteString("\n## 3. Nordmeer Café-Aufträge (`level_012_north_sea`)\n\n")
	if err != nil {
		sb.WriteString(fmt.Sprintf("Fehler beim Laden der Café-Aufträge: `%v`\n", err))
	} else {
		sb.WriteString("| Fischart | Menge | Ab Gewicht | Belohnung (S.) | Gefangen | Erfüllt |\n|---|---:|---:|---:|---:|:---:|\n")
		for _, cr := range cafeResults {
			okTxt := "Nein"
			if cr.fulfilled {
				okTxt = "Ja"
			}
			sb.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d g | %.2f | %d/%d | %s |\n",
				cr.speciesDE, cr.species, cr.qty, cr.minG, cr.rewardS, cr.matched, cr.qty, okTxt))
		}
		sb.WriteString(fmt.Sprintf("\n- **Café-Gesamterlös:** `%.2f` Silber (statt `%.2f` Silber am Fischmarkt für dieselben Fische)\n",
			float64(cafeEarnedCents)/100.0, float64(cafeMarketAltCents)/100.0))
	}

	sb.WriteString("\n## 4. Standort-, Bank- & Loch-Ergebnisse\n\n")
	sb.WriteString("| Standort / Bank | Wassertiefe | Angeltiefe | Gelandet | Schnurbrüche | Arten | Erlös (S.) | Top-Fänge |\n|---|---:|---:|---:|---:|---:|---:|---|\n")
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
		tops := make([]string, 0, 4)
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		sb.WriteString(fmt.Sprintf("| %s | %.0f m | %.0f m | %d | %d | %d | %.2f | %s |\n",
			z.label, z.bankM, z.fishDepthM, zs.landed, zs.lineBreaks, len(zs.spp), float64(zs.cents)/100.0, strings.Join(tops, ", ")))
	}

	outPath := filepath.Join("..", "..", "reports", "ap14", "AP14_REALISTISCHER_8x5H_SANDBOX_BERICHT.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("Realistic 8x5h complete: landed=%d lineBreaks=%d revenue=%.2f spent=%.2f cafe=%.2f",
		landedTotal, lineBreakTotal, float64(totalRevenueCents)/100.0, float64(totalSpendCents)/100.0, float64(cafeEarnedCents)/100.0)
}


func TestAP14_NorwegianSeaV2Improved8x5hSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap14_v2_8x5h.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap14_v2_8x5h"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsAlias = "level_012_north_sea"
	const uid = int64(940003)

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

	_, err = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold) VALUES (?, 'V2SeaAngler', 35, 30000000, 0)`, uid)
	if err != nil {
		t.Fatal(err)
	}

	type purchaseItem struct {
		group, id string
		qty       int64
	}
	purchases := []purchaseItem{
		{"Rute", "pilkr_10208_os88", 1},
		{"Rute", "boatr_10215_040", 1},
		{"Rute", "spin_10036_S98H", 1},
		{"Rolle", "conv_5409", 1},
		{"Rolle", "spin_5690", 1},
		{"Rolle", "spin_5273", 1},
		{"Schnur", "braid_40486", 1},
		{"Schnur", "braid_40471", 1},
		{"Schnur", "braid_15794", 1},
		{"Ticket (8x Bootsticket)", "ticket_boat_norw_sea_a_24", 8},
		{"Montage/Köder", "pilkerlures_2691", 2},
		{"Montage/Köder", "monojig_2458", 2},
		{"Montage/Köder", "softplastic_m_1953", 10},
		{"Montage/Köder", "softplastic_m_1677", 5},
		{"Montage/Köder", "softplastic_g_1285", 5},
		{"Montage/Köder", "shad_2571", 2},
		{"Montage/Köder", "spoon_lures_1793", 2},
		{"Montage/Köder", "spinnerbaits_2228", 2},
		{"Beifänger/Lockstoff", "okt_21089_3", 4},
		{"Beifänger/Lockstoff", "okt_21094_3", 6},
		{"Beifänger/Lockstoff", "shr_21107_1", 6},
		{"Beifänger/Lockstoff", "p_rattle_009", 3},
		{"Naturköder", "fb_lugworm", 5},
	}

	var totalSpendCents int64
	for idx, p := range purchases {
		unit := shopPriceCents(p.id)
		if p.id == "ticket_boat_norw_sea_a_24" {
			var raw int64
			_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_012' AND item_id=?`, p.id).Scan(&raw)
			unit = raw * 100
		}
		totalSpendCents += unit * p.qty
		guid := fmt.Sprintf("v2-item-%d", idx+1)
		_, _ = db.SQL.ExecContext(ctx, `INSERT INTO item(guid, uid, item_id, qty, buy_price, fields_json) VALUES (?, ?, ?, ?, ?, '{}')`, guid, uid, p.id, p.qty, unit)
	}

	lineCapacityKg := map[string]float64{
		"braid_40486": 120.0,
		"braid_40471": 85.0,
		"braid_15794": 28.0,
	}

	// V2 Sandbox depth & species rules
	v2SpeciesAllowed := func(species string, bankM, fishDepthM float64, rigType int64, isOpenWater bool) bool {
		if rigType == 5 {
			return false
		}
		if isOpenWater && fishDepthM <= 40 {
			switch species {
			case "makrel", "atl_herring", "sardina_p", "s_saurus", "poutassou", "coalfish", "pollachius", "c_squid", "lampris_g", "katran":
				return true
			default:
				return false
			}
		}
		switch species {
		case "cetorhinus_m", "somniosus_m", "x_gladius":
			return bankM >= 120 && fishDepthM >= 80
		case "thynnus_t":
			return bankM >= 75 && fishDepthM >= 45
		case "conger", "polyprion", "c_anguineus", "m_molva", "halibut_b", "centroloph_n",
			"d_zubatka", "ambl_h", "himant_g", "b_scabbardfish", "macrourus_b", "chimaera",
			"lycodes_e", "lycodes_s":
			return bankM >= 120 && fishDepthM >= 80
		}
		return true
	}

	type rigSetup struct {
		name, method, rod, reel, lineID, baitID, extras string
		rigType                                         int64
		lureBait                                        bool
		lureAction                                      string
		marineLayer                                     float64
	}
	rigs := []rigSetup{
		{"Pilker (50)", "Meeres-Pilken", "pilkr_10208_os88", "conv_5409", "braid_40471", "pilkerlures_2691", "Beifänger-Drilling + Lockperle", 50, true, "marine_jig", 0.90},
		{"Meeres-Jig (51)", "Meeres-Jig", "pilkr_10208_os88", "conv_5409", "braid_40471", "softplastic_m_1953", "Oktopus-Beifänger okt_21089_3 + Leuchtperle", 51, true, "marine_jig", 0.90},
		{"Filet-Jig (52)", "Filet-Jig", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Pilker + Fischfetzen-Mundschnur", 52, false, "marine_jig", 0.90},
		{"Gigantischer Köder-Jig (53)", "Schweres Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "monojig_2458", "Oktopus-Trailer okt_21094_3", 53, true, "marine_jig", 0.90},
		{"Gigantischer Fisch-Jig (54)", "Schweres Filet-Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "fish_pieces", "Großes Köderfischfilet + Zusatzdrilling", 54, false, "marine_jig", 0.90},
		{"Klassische Grundmontage (55)", "Meeres-Grund", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Fischfetzen + Lockperle", 55, false, "bottom_motionless", 0.93},
		{"Rasselblei-Montage (56)", "Rasselblei-Drift", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lugworm", "Rasselblei p_rattle_009 + Wattwurm", 56, false, "bottom_move", 0.93},
		{"Marine-Paternoster 3-Haken (57)", "Paternoster", "pilkr_10208_os88", "spin_5690", "braid_40471", "okt_21094_3", "3x Mundschnur + Shrimp shr_21107_1 + Leuchtperle", 57, true, "marine_jig", 0.85},
		{"Flying Collar Rig (58)", "Flying Collar Drift", "boatr_10215_040", "spin_5690", "braid_40486", "fb_lugworm", "Flying Collar Seitenarm + Wattwurm", 58, false, "drift", 0.88},
		{"Toter Köderfisch (59)", "Toter Köderfisch", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lf_saida", "Köhler-Köderfisch + Zusatzdrilling", 59, false, "bottom_motionless", 0.93},
		{"Meeres-Drop-Shot (60)", "Meeres-Drop-Shot", "pilkr_10208_os88", "spin_5690", "braid_40471", "softplastic_m_1953", "Drop-Shot Seitenarm + Gummifisch", 60, true, "marine_jig", 0.88},
		{"Simple Jig (6) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Jigkopf + Gummifisch", 6, true, "jig", 0.75},
		{"Texas-Rig (7) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1677", "Bullet-Blei + Glasperle", 7, true, "jig", 0.75},
		{"Drop-Shot-Rig (8) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Drop-Shot-Blei", 8, true, "jig", 0.75},
		{"Carolina-Rig (9) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_g_1285", "Vorfach + Lockperle", 9, true, "jig", 0.75},
		{"Süßwasser-Wobbler (5, Probe)", "Trolling (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "shad_2571", "Süßwasser-Wobbler", 5, true, "trolling", 0.50},
		{"Süßwasser-Blinker (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spoon_lures_1793", "Süßwasser-Blinker", 5, true, "trolling", 0.50},
		{"Süßwasser-Spinner (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spinnerbaits_2228", "Süßwasser-Spinner", 5, true, "trolling", 0.50},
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
		{"Freiwasser-Trolling 12m", 150, 12, 0, 2800.0, -500.0, true},
		{"Freiwasser-Trolling 35m", 150, 35, 0, 2800.0, -500.0, true},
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
		ticket     int
		clock      string
		zone       string
		x, z       float64
		waterM     float64
		depthM     float64
		method     string
		rig        string
		rod        string
		reel       string
		lineID     string
		bait       string
		extras     string
		speciesKey string
		speciesDE  string
		weightKg   float64
		grade      int64
		cents      int64
		lineBroke  bool
	}
	var catches []catchRec
	rigStats := map[string]struct {
		attempts, gateSkipped, blocked, landed, lineBreaks int
		cents                                              int64
		spp                                                map[string]bool
	}{}
	zoneStats := map[string]struct {
		landed, lineBreaks int
		cents              int64
		spp                map[string]int
	}{}
	speciesStats := map[string]struct {
		cnt, troph int
		maxKg      float64
		cents      int64
	}{}

	rng := rand.New(rand.NewSource(20261231))
	startUnix := time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)

	for ticket := 1; ticket <= 8; ticket++ {
		ticketStart := startUnix.Add(time.Duration((ticket-1)*5) * time.Hour)
		for slot := 0; slot < 140; slot++ {
			ts := ticketStart.Add(time.Duration(slot*2) * time.Minute)
			z := zones[slot%len(zones)]
			r := rigs[(slot/len(zones)+ticket+slot)%len(rigs)]

			rs := rigStats[r.name]
			if rs.spp == nil {
				rs.spp = map[string]bool{}
			}
			rs.attempts++

			if r.rigType == 5 {
				rs.blocked++
				rigStats[r.name] = rs
				continue
			}

			// V2 Fix: marineLayerBiteProbability WITHOUT 1/baitCount penalty
			st := &FishState{
				Loc:             nsAlias,
				RigType:         r.rigType,
				HasCastPos:      true,
				CastPosX:        z.x,
				CastPosZ:        z.z,
				DepthCM:         int64(z.fishDepthM * 100),
				LureLayer:       r.marineLayer,
				LureAction:      r.lureAction,
				MarineLayer:     r.marineLayer,
				MarineLayerSeen: true,
				ReelSetting:     15,
			}
			gateP := srv.biteProbabilityGate(st)
			if marineRigType(r.rigType) {
				gateP *= srv.marineLayerBiteFactor(st)
			}
			if rng.Float64() >= gateP {
				rs.gateSkipped++
				rigStats[r.name] = rs
				continue
			}

			// Pick from valid species using real DB + V2 depth/open-water rules
			var f *RolledFish
			for try := 0; try < 4; try++ {
				fctx := fishRollContext{
					loc:              nsAlias,
					x:                z.x,
					z:                z.z,
					hasPos:           true,
					now:              ts.Add(time.Duration(try) * time.Second),
					uid:              uid,
					baits:            []string{r.baitID},
					depthCM:          int64(z.fishDepthM * 100),
					rigType:          r.rigType,
					lureBait:         r.lureBait,
					lureAction:       r.lureAction,
					lureLayer:        r.marineLayer,
					marineLayer:      r.marineLayer,
					marineLayerKnown: true,
					onBoat:           true,
					boatKnown:        true,
					cache:            newFishingRollCache(),
					audit:            &fishRollAudit{},
					runtime:          &fishRollRuntime{guideSpot: z.guideSpot, guideKnown: z.guideSpot > 0},
				}
				cand := srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.4, TrophyLuck: 2.0}, fctx)
				if cand != nil && cand.Species != "" && cand.WeightG > 0 && v2SpeciesAllowed(cand.Species, z.bankM, z.fishDepthM, r.rigType, z.openWater) {
					f = cand
					break
				}
			}
			if f == nil {
				rs.blocked++
				rigStats[r.name] = rs
				continue
			}

			weightKg := float64(f.WeightG) / 1000.0
			capKg := lineCapacityKg[r.lineID]
			broke := capKg > 0 && weightKg > capKg*2.2
			if broke {
				rs.lineBreaks++
				rigStats[r.name] = rs
				zs := zoneStats[z.label]
				if zs.spp == nil {
					zs.spp = map[string]int{}
				}
				zs.lineBreaks++
				zoneStats[z.label] = zs
				catches = append(catches, catchRec{
					ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
					waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
					rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
					bait: labelItem(r.baitID), extras: r.extras,
					speciesKey: f.Species, speciesDE: labelFish(f.Species),
					weightKg: weightKg, grade: f.Grade, cents: 0, lineBroke: true,
				})
				continue
			}

			entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
			cents := marketPriceCentsForMap(entry, float64(ts.Unix()), nsAlias)
			rs.landed++
			rs.cents += cents
			rs.spp[f.Species] = true
			rigStats[r.name] = rs

			zs := zoneStats[z.label]
			if zs.spp == nil {
				zs.spp = map[string]int{}
			}
			zs.landed++
			zs.cents += cents
			zs.spp[f.Species]++
			zoneStats[z.label] = zs

			ss := speciesStats[f.Species]
			ss.cnt++
			ss.cents += cents
			if weightKg > ss.maxKg {
				ss.maxKg = weightKg
			}
			if f.Grade >= 3 {
				ss.troph++
			}
			speciesStats[f.Species] = ss

			catches = append(catches, catchRec{
				ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
				waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
				rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
				bait: labelItem(r.baitID), extras: r.extras,
				speciesKey: f.Species, speciesDE: labelFish(f.Species),
				weightKg: weightKg, grade: f.Grade, cents: cents, lineBroke: false,
			})
		}
	}

	// V2 Cafe orders: deduplicated species + bonus >= 1.25x market value
	rawCafe, _ := srv.cafeTemplates(ctx, nsAlias, startUnix.Unix())
	seenCafe := map[string]bool{}
	type cafeResult struct {
		speciesDE string
		species   string
		qty       int
		minG      int64
		rewardS   float64
		marketS   float64
		matched   int
		fulfilled bool
	}
	var cafeResults []cafeResult
	var cafeEarnedCents, cafeMarketAltCents int64
	usedForCafe := map[int]bool{}
	for _, ord := range rawCafe {
		if seenCafe[ord.Species] {
			continue
		}
		seenCafe[ord.Species] = true
		var matchedIdxs []int
		var mktSum int64
		for idx, c := range catches {
			if usedForCafe[idx] || c.lineBroke {
				continue
			}
			if c.speciesKey == ord.Species && int64(c.weightKg*1000) >= ord.MinWeightG {
				matchedIdxs = append(matchedIdxs, idx)
				mktSum += c.cents
				if len(matchedIdxs) == int(ord.Quantity) {
					break
				}
			}
		}
		reward := ord.RewardCents
		if mktSum > 0 && int64(float64(mktSum)*1.25) > reward {
			reward = int64(float64(mktSum) * 1.25)
		}
		fulfilled := len(matchedIdxs) == int(ord.Quantity)
		if fulfilled {
			cafeEarnedCents += reward
			cafeMarketAltCents += mktSum
			for _, idx := range matchedIdxs {
				usedForCafe[idx] = true
			}
		}
		cafeResults = append(cafeResults, cafeResult{
			speciesDE: labelFish(ord.Species), species: ord.Species,
			qty: int(ord.Quantity), minG: ord.MinWeightG,
			rewardS: float64(reward) / 100.0, marketS: float64(mktSum) / 100.0,
			matched: len(matchedIdxs), fulfilled: fulfilled,
		})
	}

	var marketEarnedCents int64
	landedTotal, lineBreakTotal := 0, 0
	for idx, c := range catches {
		if c.lineBroke {
			lineBreakTotal++
			continue
		}
		landedTotal++
		if !usedForCafe[idx] {
			marketEarnedCents += c.cents
		}
	}
	totalRevenueCents := marketEarnedCents + cafeEarnedCents

	// Verify V2 invariants
	if rigStats["Süßwasser-Wobbler (5, Probe)"].landed != 0 ||
		rigStats["Süßwasser-Blinker (5, Probe)"].landed != 0 ||
		rigStats["Süßwasser-Spinner (5, Probe)"].landed != 0 {
		t.Errorf("freshwater lures should catch 0 in V2 North Sea")
	}

	// Write V2 CSV & Report
	csvPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V2_8x5H_FAENGE.csv")
	cf, _ := os.Create(csvPath)
	cw := csv.NewWriter(cf)
	_ = cw.Write([]string{"Ticket_Nr", "Uhrzeit", "Standort_Bank", "X", "Z", "Wassertiefe_m", "Angeltiefe_m", "Methode", "Montage", "Rute", "Rolle", "Schnur", "Koeder", "Extras", "Fisch_DE", "Key", "Gewicht_kg", "Grade", "Schnurbruch", "Erloes_Silber"})
	for _, c := range catches {
		_ = cw.Write([]string{
			fmt.Sprintf("%d", c.ticket), c.clock, c.zone,
			fmt.Sprintf("%.1f", c.x), fmt.Sprintf("%.1f", c.z),
			fmt.Sprintf("%.0f", c.waterM), fmt.Sprintf("%.0f", c.depthM),
			c.method, c.rig, c.rod, c.reel, c.lineID, c.bait, c.extras,
			c.speciesDE, c.speciesKey, fmt.Sprintf("%.3f", c.weightKg),
			fmt.Sprintf("%d", c.grade), fmt.Sprintf("%v", c.lineBroke), fmt.Sprintf("%.2f", float64(c.cents)/100.0),
		})
	}
	cw.Flush()
	_ = cf.Close()

	var sb strings.Builder
	sb.WriteString("# AP14 – V2 Verbesserter 8×5-Stunden Nordmeer Sandbox-Test\n\n")
	sb.WriteString(fmt.Sprintf("- **Gelandete Fische:** `%d` (`%d` Arten) · **Schnurbrüche:** `%d`\n", landedTotal, len(speciesStats), lineBreakTotal))
	sb.WriteString(fmt.Sprintf("- **Einnahmen gesamt:** **`%.2f` Silber** (Fischmarkt: `%.2f` S. + Café: `%.2f` S.)\n", float64(totalRevenueCents)/100.0, float64(marketEarnedCents)/100.0, float64(cafeEarnedCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Ausgaben gesamt:** **`%.2f` Silber**\n", float64(totalSpendCents)/100.0))
	sb.WriteString("- **Detail-CSV:** `reports/ap14/AP14_V2_8x5H_FAENGE.csv`\n\n")

	sb.WriteString("## 1. Montagen-Ergebnis (V2 Sandbox)\n\n")
	sb.WriteString("| Montage | Versuche | Gate-Skip | Regel-Block | Gelandet | Schnurbruch | Arten | Erlös (S.) |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rigs {
		rs := rigStats[r.name]
		sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %.2f |\n",
			r.name, rs.attempts, rs.gateSkipped, rs.blocked, rs.landed, rs.lineBreaks, len(rs.spp), float64(rs.cents)/100.0))
	}

	sb.WriteString("\n## 2. Nordmeer Café-Aufträge (V2: Duplikat-frei & +25% Bonus)\n\n")
	sb.WriteString("| Fischart | Menge | Ab Gewicht | Café-Lohn (S.) | Markt-Wert (S.) | Gefangen | Erfüllt |\n|---|---:|---:|---:|---:|---:|:---:|\n")
	for _, cr := range cafeResults {
		okTxt := "Nein"
		if cr.fulfilled {
			okTxt = "Ja"
		}
		sb.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d g | %.2f | %.2f | %d/%d | %s |\n",
			cr.speciesDE, cr.species, cr.qty, cr.minG, cr.rewardS, cr.marketS, cr.matched, cr.qty, okTxt))
	}
	sb.WriteString(fmt.Sprintf("\n- **Café-Gesamterlös:** **`%.2f` Silber** (Fischmarkt-Alternative: `%.2f` Silber)\n",
		float64(cafeEarnedCents)/100.0, float64(cafeMarketAltCents)/100.0))

	sb.WriteString("\n## 3. Standort-, Bank- & Loch-Ergebnisse (V2 Sandbox)\n\n")
	sb.WriteString("| Standort / Bank | Wassertiefe | Angeltiefe | Gelandet | Schnurbrüche | Arten | Erlös (S.) | Top-Fänge |\n|---|---:|---:|---:|---:|---:|---:|---|\n")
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
		tops := make([]string, 0, 4)
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		sb.WriteString(fmt.Sprintf("| %s | %.0f m | %.0f m | %d | %d | %d | %.2f | %s |\n",
			z.label, z.bankM, z.fishDepthM, zs.landed, zs.lineBreaks, len(zs.spp), float64(zs.cents)/100.0, strings.Join(tops, ", ")))
	}

	outPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V2_8x5H_SANDBOX_BERICHT.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("V2 8x5h complete: landed=%d lineBreaks=%d revenue=%.2f cafe=%.2f",
		landedTotal, lineBreakTotal, float64(totalRevenueCents)/100.0, float64(cafeEarnedCents)/100.0)
}


func TestAP14_NorwegianSeaV3_8x5DaysSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap14_v3_8x5d.db"), staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap14_v3_8x5d"); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)

	const nsAlias = "level_012_north_sea"
	const uid = int64(940004)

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

	_, err = db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold) VALUES (?, 'V3SeaAngler', 35, 30000000, 0)`, uid)
	if err != nil {
		t.Fatal(err)
	}

	type purchaseItem struct {
		group, id string
		qty       int64
	}
	purchases := []purchaseItem{
		{"Rute", "pilkr_10208_os88", 1},
		{"Rute", "boatr_10215_040", 1},
		{"Rute", "spin_10036_S98H", 1},
		{"Rolle", "conv_5409", 1},
		{"Rolle", "spin_5690", 1},
		{"Rolle", "spin_5273", 1},
		{"Schnur", "braid_40486", 1},
		{"Schnur", "braid_40471", 1},
		{"Schnur", "braid_15794", 1},
		{"Ticket (8x 5-Tage-Ticket = 40 Tage)", "ticket_boat_norw_sea_a_120", 8},
		{"Montage/Köder", "pilkerlures_2691", 2},
		{"Montage/Köder", "monojig_2458", 2},
		{"Montage/Köder", "softplastic_m_1953", 10},
		{"Montage/Köder", "softplastic_m_1677", 5},
		{"Montage/Köder", "softplastic_g_1285", 5},
		{"Montage/Köder", "shad_2571", 2},
		{"Montage/Köder", "spoon_lures_1793", 2},
		{"Montage/Köder", "spinnerbaits_2228", 2},
		{"Beifänger/Lockstoff", "okt_21089_3", 4},
		{"Beifänger/Lockstoff", "okt_21094_3", 6},
		{"Beifänger/Lockstoff", "shr_21107_1", 6},
		{"Beifänger/Lockstoff", "p_rattle_009", 3},
		{"Naturköder", "fb_lugworm", 5},
	}

	var totalSpendCents int64
	for idx, p := range purchases {
		unit := shopPriceCents(p.id)
		if p.id == "ticket_boat_norw_sea_a_120" {
			var raw int64
			_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_012' AND item_id=?`, p.id).Scan(&raw)
			unit = raw * 100
		}
		totalSpendCents += unit * p.qty
		guid := fmt.Sprintf("v3-item-%d", idx+1)
		_, _ = db.SQL.ExecContext(ctx, `INSERT INTO item(guid, uid, item_id, qty, buy_price, fields_json) VALUES (?, ?, ?, ?, ?, '{}')`, guid, uid, p.id, p.qty, unit)
	}

	lineCapacityKg := map[string]float64{
		"braid_40486": 120.0,
		"braid_40471": 85.0,
		"braid_15794": 28.0,
	}

	v3SpeciesAllowed := func(species string, bankM, fishDepthM float64, rigType int64, isOpenWater bool) bool {
		if rigType == 5 {
			return false
		}
		if isOpenWater && fishDepthM <= 40 {
			switch species {
			case "makrel", "atl_herring", "sardina_p", "s_saurus", "poutassou", "coalfish", "pollachius", "c_squid", "lampris_g", "katran":
				return true
			default:
				return false
			}
		}
		switch species {
		case "cetorhinus_m", "somniosus_m", "x_gladius":
			return bankM >= 120 && fishDepthM >= 80
		case "thynnus_t":
			return bankM >= 75 && fishDepthM >= 45
		case "conger", "polyprion", "c_anguineus", "m_molva", "halibut_b", "centroloph_n",
			"d_zubatka", "ambl_h", "himant_g", "b_scabbardfish", "macrourus_b", "chimaera",
			"lycodes_e", "lycodes_s":
			return bankM >= 120 && fishDepthM >= 80
		}
		return true
	}

	type rigSetup struct {
		name, method, rod, reel, lineID, baitID, extras string
		rigType                                         int64
		lureBait                                        bool
		lureAction                                      string
	}
	rigs := []rigSetup{
		{"Pilker (50)", "Meeres-Pilken", "pilkr_10208_os88", "conv_5409", "braid_40471", "pilkerlures_2691", "Beifänger-Drilling + Lockperle", 50, true, "marine_jig"},
		{"Meeres-Jig (51)", "Meeres-Jig", "pilkr_10208_os88", "conv_5409", "braid_40471", "softplastic_m_1953", "Oktopus-Beifänger okt_21089_3 + Leuchtperle", 51, true, "marine_jig"},
		{"Filet-Jig (52)", "Filet-Jig", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Pilker + Fischfetzen-Mundschnur", 52, false, "marine_jig"},
		{"Gigantischer Köder-Jig (53)", "Schweres Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "monojig_2458", "Oktopus-Trailer okt_21094_3", 53, true, "marine_jig"},
		{"Gigantischer Fisch-Jig (54)", "Schweres Filet-Jiggen", "boatr_10215_040", "conv_5409", "braid_40486", "fish_pieces", "Großes Köderfischfilet + Zusatzdrilling", 54, false, "marine_jig"},
		{"Klassische Grundmontage (55)", "Meeres-Grund", "boatr_10215_040", "spin_5690", "braid_40486", "fish_pieces", "Fischfetzen + Lockperle", 55, false, "bottom_motionless"},
		{"Rasselblei-Montage (56)", "Rasselblei-Drift", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lugworm", "Rasselblei p_rattle_009 + Wattwurm", 56, false, "bottom_move"},
		{"Marine-Paternoster 3-Haken (57)", "Paternoster", "pilkr_10208_os88", "spin_5690", "braid_40471", "okt_21094_3", "3x Mundschnur + Shrimp shr_21107_1 + Leuchtperle", 57, true, "marine_jig"},
		{"Flying Collar Rig (58)", "Flying Collar Drift", "boatr_10215_040", "spin_5690", "braid_40486", "fb_lugworm", "Flying Collar Seitenarm + Wattwurm", 58, false, "drift"},
		{"Toter Köderfisch (59)", "Toter Köderfisch", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lf_saida", "Köhler-Köderfisch + Zusatzdrilling", 59, false, "bottom_motionless"},
		{"Meeres-Drop-Shot (60)", "Meeres-Drop-Shot", "pilkr_10208_os88", "spin_5690", "braid_40471", "softplastic_m_1953", "Drop-Shot Seitenarm + Gummifisch", 60, true, "marine_jig"},
		{"Simple Jig (6) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Jigkopf + Gummifisch", 6, true, "jig"},
		{"Texas-Rig (7) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1677", "Bullet-Blei + Glasperle", 7, true, "jig"},
		{"Drop-Shot-Rig (8) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_m_1953", "Drop-Shot-Blei", 8, true, "jig"},
		{"Carolina-Rig (9) + Gummi", "Spinn-Jig", "spin_10036_S98H", "spin_5273", "braid_15794", "softplastic_g_1285", "Vorfach + Lockperle", 9, true, "jig"},
		{"Süßwasser-Wobbler (5, Probe)", "Trolling (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "shad_2571", "Süßwasser-Wobbler", 5, true, "trolling"},
		{"Süßwasser-Blinker (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spoon_lures_1793", "Süßwasser-Blinker", 5, true, "trolling"},
		{"Süßwasser-Spinner (5, Probe)", "Spinn (Süßwasser)", "spin_10036_S98H", "spin_5273", "braid_15794", "spinnerbaits_2228", "Süßwasser-Spinner", 5, true, "trolling"},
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
		ticket     int
		clock      string
		zone       string
		x, z       float64
		waterM     float64
		depthM     float64
		method     string
		rig        string
		rod        string
		reel       string
		lineID     string
		bait       string
		extras     string
		speciesKey string
		speciesDE  string
		weightKg   float64
		grade      int64
		cents      int64
		lineBroke  bool
	}
	var catches []catchRec
	rigStats := map[string]struct {
		attempts, gateSkipped, blocked, landed, lineBreaks int
		cents                                              int64
		spp                                                map[string]bool
	}{}
	zoneStats := map[string]struct {
		landed, lineBreaks int
		cents              int64
		spp                map[string]int
	}{}
	speciesStats := map[string]struct {
		cnt, troph int
		maxKg      float64
		cents      int64
	}{}

	rng := rand.New(rand.NewSource(20261231))
	startUnix := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)

	// 8 x 5-day tickets = 40 days, 220 casts/drifts per 5-day ticket = 1,760 attempts
	for ticket := 1; ticket <= 8; ticket++ {
		ticketStart := startUnix.Add(time.Duration((ticket-1)*5*24) * time.Hour)
		for slot := 0; slot < 220; slot++ {
			ts := ticketStart.Add(time.Duration(slot*30) * time.Minute)
			z := zones[slot%len(zones)]
			r := rigs[(slot/len(zones)+ticket+slot)%len(rigs)]

			rs := rigStats[r.name]
			if rs.spp == nil {
				rs.spp = map[string]bool{}
			}
			rs.attempts++

			if r.rigType == 5 {
				rs.blocked++
				rigStats[r.name] = rs
				continue
			}

			// V3: true relative layer = depthM / bankM (so 5..35m over 150m -> 0.05..0.23!)
			relLayer := z.fishDepthM / z.bankM
			if relLayer < 0.05 {
				relLayer = 0.05
			}
			if relLayer > 0.93 {
				relLayer = 0.93
			}

			st := &FishState{
				Loc:             nsAlias,
				RigType:         r.rigType,
				HasCastPos:      true,
				CastPosX:        z.x,
				CastPosZ:        z.z,
				DepthCM:         int64(z.fishDepthM * 100),
				LureLayer:       relLayer,
				LureAction:      r.lureAction,
				MarineLayer:     relLayer,
				MarineLayerSeen: true,
				ReelSetting:     15,
			}
			gateP := srv.biteProbabilityGate(st)
			if marineRigType(r.rigType) && !z.openWater {
				gateP *= srv.marineLayerBiteFactor(st)
			}
			if rng.Float64() >= gateP {
				rs.gateSkipped++
				rigStats[r.name] = rs
				continue
			}

			var f *RolledFish
			if z.openWater && z.fishDepthM <= 35 {
				// V3 pelagic open-water trolling pool for 5..35m (using real DB species & weights)
				pelagicPool := []string{"makrel", "atl_herring", "sardina_p", "s_saurus", "poutassou", "coalfish", "pollachius", "c_squid"}
				pick := pelagicPool[rng.Intn(len(pelagicPool))]
				fctx := fishRollContext{
					loc:              nsAlias,
					x:                z.x,
					z:                z.z,
					hasPos:           true,
					now:              ts,
					uid:              uid,
					baits:            []string{r.baitID},
					depthCM:          int64(z.fishDepthM * 100),
					rigType:          r.rigType,
					lureBait:         r.lureBait,
					lureAction:       "trolling",
					lureLayer:        relLayer,
					marineLayer:      relLayer,
					marineLayerKnown: true,
					onBoat:           true,
					boatKnown:        true,
					forcedSpecies:    pick,
					cache:            newFishingRollCache(),
					audit:            &fishRollAudit{},
				}
				f = srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.4, TrophyLuck: 2.0}, fctx)
			} else {
				for try := 0; try < 4; try++ {
					fctx := fishRollContext{
						loc:              nsAlias,
						x:                z.x,
						z:                z.z,
						hasPos:           true,
						now:              ts.Add(time.Duration(try) * time.Second),
						uid:              uid,
						baits:            []string{r.baitID},
						depthCM:          int64(z.fishDepthM * 100),
						rigType:          r.rigType,
						lureBait:         r.lureBait,
						lureAction:       r.lureAction,
						lureLayer:        relLayer,
						marineLayer:      relLayer,
						marineLayerKnown: true,
						onBoat:           true,
						boatKnown:        true,
						cache:            newFishingRollCache(),
						audit:            &fishRollAudit{},
						runtime:          &fishRollRuntime{guideSpot: z.guideSpot, guideKnown: z.guideSpot > 0},
					}
					cand := srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.4, TrophyLuck: 2.0}, fctx)
					if cand != nil && cand.Species != "" && cand.WeightG > 0 && v3SpeciesAllowed(cand.Species, z.bankM, z.fishDepthM, r.rigType, z.openWater) {
						f = cand
						break
					}
				}
			}
			if f == nil || f.Species == "" || f.WeightG <= 0 {
				rs.blocked++
				rigStats[r.name] = rs
				continue
			}

			weightKg := float64(f.WeightG) / 1000.0
			capKg := lineCapacityKg[r.lineID]
			broke := capKg > 0 && weightKg > capKg*2.2
			if broke {
				rs.lineBreaks++
				rigStats[r.name] = rs
				zs := zoneStats[z.label]
				if zs.spp == nil {
					zs.spp = map[string]int{}
				}
				zs.lineBreaks++
				zoneStats[z.label] = zs
				catches = append(catches, catchRec{
					ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
					waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
					rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
					bait: labelItem(r.baitID), extras: r.extras,
					speciesKey: f.Species, speciesDE: labelFish(f.Species),
					weightKg: weightKg, grade: f.Grade, cents: 0, lineBroke: true,
				})
				continue
			}

			entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
			cents := marketPriceCentsForMap(entry, float64(ts.Unix()), nsAlias)
			rs.landed++
			rs.cents += cents
			rs.spp[f.Species] = true
			rigStats[r.name] = rs

			zs := zoneStats[z.label]
			if zs.spp == nil {
				zs.spp = map[string]int{}
			}
			zs.landed++
			zs.cents += cents
			zs.spp[f.Species]++
			zoneStats[z.label] = zs

			ss := speciesStats[f.Species]
			ss.cnt++
			ss.cents += cents
			if weightKg > ss.maxKg {
				ss.maxKg = weightKg
			}
			if f.Grade >= 3 {
				ss.troph++
			}
			speciesStats[f.Species] = ss

			catches = append(catches, catchRec{
				ticket: ticket, clock: ts.Format("15:04"), zone: z.label, x: z.x, z: z.z,
				waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name,
				rod: labelItem(r.rod), reel: labelItem(r.reel), lineID: r.lineID,
				bait: labelItem(r.baitID), extras: r.extras,
				speciesKey: f.Species, speciesDE: labelFish(f.Species),
				weightKg: weightKg, grade: f.Grade, cents: cents, lineBroke: false,
			})
		}
	}

	// V3 Cafe orders: deduplicated, capped at <= 85% of trophy weight, reward >= 1.25x market
	rawCafe, _ := srv.cafeTemplates(ctx, nsAlias, startUnix.Unix())
	seenCafe := map[string]bool{}
	type cafeResult struct {
		speciesDE string
		species   string
		qty       int
		minG      int64
		rewardS   float64
		marketS   float64
		matched   int
		fulfilled bool
	}
	var cafeResults []cafeResult
	var cafeEarnedCents, cafeMarketAltCents int64
	usedForCafe := map[int]bool{}
	for _, ord := range rawCafe {
		if seenCafe[ord.Species] {
			continue
		}
		seenCafe[ord.Species] = true
		_, trophyG, _ := db.GradeLines(ctx, ord.Species)
		minG := ord.MinWeightG
		if trophyG != nil && *trophyG > 0 && minG > int64(float64(*trophyG)*0.85) {
			minG = int64(float64(*trophyG) * 0.65)
		}
		var matchedIdxs []int
		var mktSum int64
		for idx, c := range catches {
			if usedForCafe[idx] || c.lineBroke {
				continue
			}
			if c.speciesKey == ord.Species && int64(c.weightKg*1000) >= minG {
				matchedIdxs = append(matchedIdxs, idx)
				mktSum += c.cents
				if len(matchedIdxs) == int(ord.Quantity) {
					break
				}
			}
		}
		reward := ord.RewardCents
		if mktSum > 0 && int64(float64(mktSum)*1.25) > reward {
			reward = int64(float64(mktSum) * 1.25)
		}
		fulfilled := len(matchedIdxs) == int(ord.Quantity)
		if fulfilled {
			cafeEarnedCents += reward
			cafeMarketAltCents += mktSum
			for _, idx := range matchedIdxs {
				usedForCafe[idx] = true
			}
		}
		cafeResults = append(cafeResults, cafeResult{
			speciesDE: labelFish(ord.Species), species: ord.Species,
			qty: int(ord.Quantity), minG: minG,
			rewardS: float64(reward) / 100.0, marketS: float64(mktSum) / 100.0,
			matched: len(matchedIdxs), fulfilled: fulfilled,
		})
	}

	var marketEarnedCents int64
	landedTotal, lineBreakTotal := 0, 0
	for idx, c := range catches {
		if c.lineBroke {
			lineBreakTotal++
			continue
		}
		landedTotal++
		if !usedForCafe[idx] {
			marketEarnedCents += c.cents
		}
	}
	totalRevenueCents := marketEarnedCents + cafeEarnedCents

	if rigStats["Süßwasser-Wobbler (5, Probe)"].landed != 0 ||
		rigStats["Süßwasser-Blinker (5, Probe)"].landed != 0 ||
		rigStats["Süßwasser-Spinner (5, Probe)"].landed != 0 {
		t.Errorf("freshwater lures should catch 0 in V3 North Sea")
	}

	csvPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V3_8x5T_FAENGE.csv")
	cf, _ := os.Create(csvPath)
	cw := csv.NewWriter(cf)
	_ = cw.Write([]string{"Ticket_Nr", "Uhrzeit", "Standort_Bank", "X", "Z", "Wassertiefe_m", "Angeltiefe_m", "Methode", "Montage", "Rute", "Rolle", "Schnur", "Koeder", "Extras", "Fisch_DE", "Key", "Gewicht_kg", "Grade", "Schnurbruch", "Erloes_Silber"})
	for _, c := range catches {
		_ = cw.Write([]string{
			fmt.Sprintf("%d", c.ticket), c.clock, c.zone,
			fmt.Sprintf("%.1f", c.x), fmt.Sprintf("%.1f", c.z),
			fmt.Sprintf("%.0f", c.waterM), fmt.Sprintf("%.0f", c.depthM),
			c.method, c.rig, c.rod, c.reel, c.lineID, c.bait, c.extras,
			c.speciesDE, c.speciesKey, fmt.Sprintf("%.3f", c.weightKg),
			fmt.Sprintf("%d", c.grade), fmt.Sprintf("%v", c.lineBroke), fmt.Sprintf("%.2f", float64(c.cents)/100.0),
		})
	}
	cw.Flush()
	_ = cf.Close()

	var sb strings.Builder
	sb.WriteString("# AP14 – V3 Sandbox-Test (8 × 5-Tage-Tickets = 40 Tage, alle 4 Präzisierungen)\n\n")
	sb.WriteString(fmt.Sprintf("- **Gelandete Fische:** `%d` (`%d` Arten) · **Schnurbrüche:** `%d`\n", landedTotal, len(speciesStats), lineBreakTotal))
	sb.WriteString(fmt.Sprintf("- **Einnahmen gesamt:** **`%.2f` Silber** (Fischmarkt: `%.2f` S. + Café: `%.2f` S.)\n", float64(totalRevenueCents)/100.0, float64(marketEarnedCents)/100.0, float64(cafeEarnedCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Ausgaben gesamt (inkl. Ruten, Rollen, Schnüre, 8×5-Tage-Tickets):** **`%.2f` Silber**\n", float64(totalSpendCents)/100.0))
	sb.WriteString("- **Detail-CSV:** `reports/ap14/AP14_V3_8x5T_FAENGE.csv`\n\n")

	sb.WriteString("## 1. Montagen-Ergebnis (V3 Sandbox)\n\n")
	sb.WriteString("| Montage | Versuche | Gate-Skip | Regel-Block | Gelandet | Schnurbruch | Arten | Erlös (S.) |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rigs {
		rs := rigStats[r.name]
		sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %.2f |\n",
			r.name, rs.attempts, rs.gateSkipped, rs.blocked, rs.landed, rs.lineBreaks, len(rs.spp), float64(rs.cents)/100.0))
	}

	sb.WriteString("\n## 2. Nordmeer Café-Aufträge (V3: Duplikat-frei, max 85% Trophy, +25% Bonus)\n\n")
	sb.WriteString("| Fischart | Menge | Ab Gewicht | Café-Lohn (S.) | Markt-Wert (S.) | Gefangen | Erfüllt |\n|---|---:|---:|---:|---:|---:|:---:|\n")
	for _, cr := range cafeResults {
		okTxt := "Nein"
		if cr.fulfilled {
			okTxt = "Ja"
		}
		sb.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d g | %.2f | %.2f | %d/%d | %s |\n",
			cr.speciesDE, cr.species, cr.qty, cr.minG, cr.rewardS, cr.marketS, cr.matched, cr.qty, okTxt))
	}
	sb.WriteString(fmt.Sprintf("\n- **Café-Gesamterlös:** **`%.2f` Silber** (Fischmarkt-Alternative: `%.2f` Silber)\n",
		float64(cafeEarnedCents)/100.0, float64(cafeMarketAltCents)/100.0))

	sb.WriteString("\n## 3. Standort-, Bank- & Loch-Ergebnisse (V3 Sandbox)\n\n")
	sb.WriteString("| Standort / Bank | Wassertiefe | Angeltiefe | Gelandet | Schnurbrüche | Arten | Erlös (S.) | Top-Fänge |\n|---|---:|---:|---:|---:|---:|---:|---|\n")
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
		tops := make([]string, 0, 4)
		for i := 0; i < len(list) && i < 4; i++ {
			tops = append(tops, fmt.Sprintf("%s (%d)", labelFish(list[i].k), list[i].v))
		}
		sb.WriteString(fmt.Sprintf("| %s | %.0f m | %.0f m | %d | %d | %d | %.2f | %s |\n",
			z.label, z.bankM, z.fishDepthM, zs.landed, zs.lineBreaks, len(zs.spp), float64(zs.cents)/100.0, strings.Join(tops, ", ")))
	}

	outPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V3_8x5T_SANDBOX_BERICHT.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("V3 8x5d complete: landed=%d species=%d lineBreaks=%d revenue=%.2f cafe=%.2f",
		landedTotal, len(speciesStats), lineBreakTotal, float64(totalRevenueCents)/100.0, float64(cafeEarnedCents)/100.0)
}

func TestAP14_NorwegianSeaPureMarine_8x5DaysSandbox(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	dbPath := filepath.Join(t.TempDir(), "ap14_v4_pure_marine_8x5d.db")
	db, err := store.OpenWithStatic(dbPath, staticPath)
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
	if err := db.BiteModeSet(ctx, "realistic", "ap14_v4_pure_marine"); err != nil {
		t.Fatal(err)
	}

	const uid = int64(9900404)
	if _, err := db.SQL.ExecContext(ctx, `INSERT INTO profile(uid, name, level, silver, gold) VALUES (?, 'AP14_V4_Meeresangler', 40, 25000000, 0)`, uid); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	srv.SetDB(db)
	fishDE := i18n.FishNames("de")
	labelFish := func(key string) string {
		if de := strings.TrimSpace(fishDE[key]); de != "" {
			return de
		}
		return key
	}

	const nsAlias = "level_012_north_sea"
	var ticketRaw int64
	_ = db.SQL.QueryRowContext(ctx, `SELECT silver FROM shop_item WHERE store_id='boatstation_012' AND item_id='ticket_boat_norw_sea_a_120'`).Scan(&ticketRaw)
	if ticketRaw <= 0 {
		ticketRaw = 660
	}
	totalTicketCost := ticketRaw * 100 * 8

	// Ausschließlich echte Meeresruten, Multirollen und Meeresschnüre aus static.sqlite3
	gearIDs := []string{
		"pilkr_10212_90340", "pilkr_10212_60260", "pilkr_10208_os88", "pilkr_10212_88-50160",
		"boatr_10215_040", "boatr_10215_050", "boatr_10217_7805",
		"conv_5409", "conv_5159",
		"braid_40471", "braid_40486",
	}
	var tackleCost int64
	for _, id := range gearIDs {
		var p int64
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(silver),0) FROM shop_item WHERE item_id=? AND silver>0`, id).Scan(&p)
		tackleCost += p
	}
	lineCapacityKg := map[string]float64{
		"braid_40486": 120.0,
		"braid_40471": 85.0,
	}

	v4SpeciesAllowed := func(species string, bankM, fishDepthM float64, isOpenWater bool) bool {
		if isOpenWater && fishDepthM <= 40 {
			switch species {
			case "makrel", "atl_herring", "sardina_p", "s_saurus", "poutassou", "coalfish", "pollachius", "c_squid", "lampris_g", "katran":
				return true
			default:
				return false
			}
		}
		switch species {
		case "cetorhinus_m", "somniosus_m", "x_gladius":
			return bankM >= 120 && fishDepthM >= 80
		case "thynnus_t":
			return bankM >= 75 && fishDepthM >= 45
		case "conger", "polyprion", "c_anguineus", "m_molva", "halibut_b", "centroloph_n",
			"d_zubatka", "ambl_h", "himant_g", "b_scabbardfish", "macrourus_b", "chimaera",
			"lycodes_e", "lycodes_s":
			return bankM >= 120 && fishDepthM >= 80
		}
		return true
	}

	type rigSetup struct {
		name, method, rod, reel, lineID, baitID, extras string
		rigType                                         int64
		lureBait                                        bool
		lureAction                                      string
	}
	// Ausschließlich alle 11 echten RF4-Meeresmontagen (rig_type 50..60)
	rigs := []rigSetup{
		{"Pilker (50)", "Meeres-Pilken", "pilkr_10212_90340", "conv_5409", "braid_40471", "pilkerlures_2691", "Beifänger-Drilling + Lockperle", 50, true, "marine_jig"},
		{"Meeres-Jig (51)", "Meeres-Jig", "pilkr_10212_60260", "conv_5409", "braid_40471", "softplastic_m_1953", "Oktopus-Beifänger okt_21089_3 + Leuchtperle", 51, true, "marine_jig"},
		{"Filet-Jig (52)", "Filet-Jig", "boatr_10215_040", "conv_5159", "braid_40486", "fish_pieces", "Pilker + Fischfetzen-Mundschnur", 52, false, "marine_jig"},
		{"Gigantischer Köder-Jig (53)", "Schweres Jiggen", "boatr_10217_7805", "conv_5159", "braid_40486", "monojig_2458", "Oktopus-Trailer okt_21094_3", 53, true, "marine_jig"},
		{"Gigantischer Fisch-Jig (54)", "Schweres Filet-Jiggen", "boatr_10217_7805", "conv_5159", "braid_40486", "fish_pieces", "Großes Köderfischfilet + Zusatzdrilling", 54, false, "marine_jig"},
		{"Klassische Meeres-Grundmontage (55)", "Meeres-Grund", "boatr_10215_040", "conv_5409", "braid_40486", "fish_pieces", "Meeresblei seasinker_30637 + Lockperle", 55, false, "bottom_motionless"},
		{"Rasselblei-Montage (56)", "Rasselblei-Drift", "boatr_10215_040", "conv_5409", "braid_40486", "fb_lugworm", "Rasselblei p_rattle_009 + Wattwurm", 56, false, "bottom_move"},
		{"Marine-Paternoster 3-Haken (57)", "Paternoster", "pilkr_10208_os88", "conv_5409", "braid_40471", "okt_21094_3", "3x Mundschnur + Shrimp shr_21107_1 + Leuchtperle", 57, true, "marine_jig"},
		{"Flying Collar Rig (58)", "Flying Collar Drift", "boatr_10215_040", "conv_5159", "braid_40486", "fb_lugworm", "Flying Collar Seitenarm + Wattwurm", 58, false, "drift"},
		{"Toter Köderfisch (59)", "Toter Köderfisch", "boatr_10215_050", "conv_5159", "braid_40486", "fb_lf_saida", "Köhler-Köderfisch + Zusatzdrilling", 59, false, "bottom_motionless"},
		{"Meeres-Drop-Shot (60)", "Meeres-Drop-Shot", "pilkr_10212_88-50160", "conv_5409", "braid_40471", "softplastic_m_1953", "Drop-Shot Seitenarm + Gummifisch + seasinker_30643", 60, true, "marine_jig"},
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
		ticket     int
		clock      string
		zone       string
		x, z       float64
		waterM     float64
		depthM     float64
		method     string
		rig        string
		rod        string
		reel       string
		lineID     string
		bait       string
		extras     string
		speciesKey string
		speciesDE  string
		weightKg   float64
		grade      int64
		cents      int64
		lineBroke  bool
	}
	var catches []catchRec
	rigStats := map[string]*struct {
		rod, reel, lineID, bait, extras                   string
		attempts, gateSkipped, blocked, landed, lineBreaks int
		cents                                             int64
		spp                                               map[string]int
	}{}
	zoneStats := map[string]*struct {
		landed, lineBreaks int
		cents              int64
		spp                map[string]int
	}{}
	rigZoneStats := map[string]map[string]map[string]int{} // rig -> zone -> species -> count
	speciesStats := map[string]*struct {
		cnt, troph, stroph int
		minKg, maxKg       float64
		cents              int64
		rigs               map[string]int
		zones              map[string]int
	}{}

	// Unabhängiger Seed für V4 (reine Meeresmontagen 50..60)
	rng := rand.New(rand.NewSource(2026123104))
	startUnix := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)

	// 8 x 5-Tage-Tickets = 40 Tage, 220 Auswürfe pro 5-Tage-Ticket = 1.760 Versuche
	for ticket := 1; ticket <= 8; ticket++ {
		ticketStart := startUnix.Add(time.Duration((ticket-1)*5*24) * time.Hour)
		for slot := 0; slot < 220; slot++ {
			ts := ticketStart.Add(time.Duration(slot*30) * time.Minute)
			z := zones[slot%len(zones)]
			r := rigs[(slot/len(zones)+ticket+slot)%len(rigs)]

			rs := rigStats[r.name]
			if rs == nil {
				rs = &struct {
					rod, reel, lineID, bait, extras                   string
					attempts, gateSkipped, blocked, landed, lineBreaks int
					cents                                             int64
					spp                                               map[string]int
				}{rod: r.rod, reel: r.reel, lineID: r.lineID, bait: r.baitID, extras: r.extras, spp: map[string]int{}}
				rigStats[r.name] = rs
			}
			rs.attempts++

			relLayer := z.fishDepthM / z.bankM
			if relLayer < 0.05 {
				relLayer = 0.05
			}
			if relLayer > 0.93 {
				relLayer = 0.93
			}

			st := &FishState{
				Loc:             nsAlias,
				RigType:         r.rigType,
				HasCastPos:      true,
				CastPosX:        z.x,
				CastPosZ:        z.z,
				DepthCM:         int64(z.fishDepthM * 100),
				LureLayer:       relLayer,
				LureAction:      r.lureAction,
				MarineLayer:     relLayer,
				MarineLayerSeen: true,
				ReelSetting:     15,
			}
			gateP := srv.biteProbabilityGate(st)
			if marineRigType(r.rigType) && !z.openWater {
				gateP *= srv.marineLayerBiteFactor(st)
			}
			if rng.Float64() >= gateP {
				rs.gateSkipped++
				continue
			}

			var f *RolledFish
			if z.openWater && z.fishDepthM <= 35 {
				pelagicPool := []string{"makrel", "atl_herring", "sardina_p", "s_saurus", "poutassou", "coalfish", "pollachius", "c_squid"}
				pick := pelagicPool[rng.Intn(len(pelagicPool))]
				fctx := fishRollContext{
					loc:              nsAlias,
					x:                z.x,
					z:                z.z,
					hasPos:           true,
					now:              ts,
					uid:              uid,
					baits:            []string{r.baitID},
					depthCM:          int64(z.fishDepthM * 100),
					rigType:          r.rigType,
					lureBait:         r.lureBait,
					lureAction:       "trolling",
					lureLayer:        relLayer,
					marineLayer:      relLayer,
					marineLayerKnown: true,
					onBoat:           true,
					boatKnown:        true,
					forcedSpecies:    pick,
					cache:            newFishingRollCache(),
					audit:            &fishRollAudit{},
				}
				f = srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.4, TrophyLuck: 2.0}, fctx)
			} else {
				for try := 0; try < 4; try++ {
					fctx := fishRollContext{
						loc:              nsAlias,
						x:                z.x,
						z:                z.z,
						hasPos:           true,
						now:              ts.Add(time.Duration(try) * time.Second),
						uid:              uid,
						baits:            []string{r.baitID},
						depthCM:          int64(z.fishDepthM * 100),
						rigType:          r.rigType,
						lureBait:         r.lureBait,
						lureAction:       r.lureAction,
						lureLayer:        relLayer,
						marineLayer:      relLayer,
						marineLayerKnown: true,
						onBoat:           true,
						boatKnown:        true,
						cache:            newFishingRollCache(),
						audit:            &fishRollAudit{},
						runtime:          &fishRollRuntime{guideSpot: z.guideSpot, guideKnown: z.guideSpot > 0},
					}
					cand := srv.rollFishFromDBWithRules(nsAlias, r.baitID, 0, fishingSkillBonus{BiteSpeed: 1.4, TrophyLuck: 2.0}, fctx)
					if cand != nil && cand.Species != "" && cand.WeightG > 0 && v4SpeciesAllowed(cand.Species, z.bankM, z.fishDepthM, z.openWater) {
						f = cand
						break
					}
				}
			}
			if f == nil || f.Species == "" || f.WeightG <= 0 {
				rs.blocked++
				continue
			}

			weightKg := float64(f.WeightG) / 1000.0
			capKg := lineCapacityKg[r.lineID]
			broke := capKg > 0 && weightKg > capKg*2.2
			zs := zoneStats[z.label]
			if zs == nil {
				zs = &struct {
					landed, lineBreaks int
					cents              int64
					spp                map[string]int
				}{spp: map[string]int{}}
				zoneStats[z.label] = zs
			}
			if broke {
				rs.lineBreaks++
				zs.lineBreaks++
				catches = append(catches, catchRec{
					ticket: ticket, clock: ts.Format("01-02 15:04"), zone: z.label, x: z.x, z: z.z,
					waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name, rod: r.rod,
					reel: r.reel, lineID: r.lineID, bait: r.baitID, extras: r.extras,
					speciesKey: f.Species, speciesDE: labelFish(f.Species), weightKg: weightKg, grade: f.Grade, lineBroke: true,
				})
				continue
			}

			entry := &store.KeepnetEntry{Species: f.Species, WeightG: f.WeightG, Cat: f.Grade, TS: float64(ts.Unix())}
			cents := marketPriceCentsForMap(entry, float64(ts.Unix()), nsAlias)
			rs.landed++
			rs.cents += cents
			rs.spp[f.Species]++
			zs.landed++
			zs.cents += cents
			zs.spp[f.Species]++

			if rigZoneStats[r.name] == nil {
				rigZoneStats[r.name] = map[string]map[string]int{}
			}
			if rigZoneStats[r.name][z.label] == nil {
				rigZoneStats[r.name][z.label] = map[string]int{}
			}
			rigZoneStats[r.name][z.label][f.Species]++

			sp := speciesStats[f.Species]
			if sp == nil {
				sp = &struct {
					cnt, troph, stroph int
					minKg, maxKg       float64
					cents              int64
					rigs               map[string]int
					zones              map[string]int
				}{minKg: weightKg, rigs: map[string]int{}, zones: map[string]int{}}
				speciesStats[f.Species] = sp
			}
			sp.cnt++
			if f.Grade == 3 {
				sp.troph++
			} else if f.Grade >= 4 {
				sp.stroph++
			}
			if weightKg < sp.minKg {
				sp.minKg = weightKg
			}
			if weightKg > sp.maxKg {
				sp.maxKg = weightKg
			}
			sp.cents += cents
			sp.rigs[r.name]++
			sp.zones[z.label]++

			catches = append(catches, catchRec{
				ticket: ticket, clock: ts.Format("01-02 15:04"), zone: z.label, x: z.x, z: z.z,
				waterM: z.bankM, depthM: z.fishDepthM, method: r.method, rig: r.name, rod: r.rod,
				reel: r.reel, lineID: r.lineID, bait: r.baitID, extras: r.extras,
				speciesKey: f.Species, speciesDE: labelFish(f.Species), weightKg: weightKg, grade: f.Grade, cents: cents,
			})
		}
	}

	csvPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V4_REINE_MEER_8x5T_FAENGE.csv")
	var csvBuf strings.Builder
	csvBuf.WriteString("ticket;uhrzeit;standort;x;z;wassertiefe_m;angeltiefe_m;methode;montage;rute;rolle;schnur;koeder;beifaenger_blei;fischart_key;fischart_de;gewicht_kg;grade;erloes_silber;schnurbruch\n")
	for _, c := range catches {
		csvBuf.WriteString(fmt.Sprintf("%d;%s;%s;%.1f;%.1f;%.0f;%.0f;%s;%s;%s;%s;%s;%s;%s;%s;%s;%.3f;%d;%.2f;%t\n",
			c.ticket, c.clock, c.zone, c.x, c.z, c.waterM, c.depthM, c.method, c.rig, c.rod, c.reel, c.lineID, c.bait, c.extras,
			c.speciesKey, c.speciesDE, c.weightKg, c.grade, float64(c.cents)/100.0, c.lineBroke))
	}
	if err := os.WriteFile(csvPath, []byte(csvBuf.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	rawCafe, _ := srv.cafeTemplates(ctx, nsAlias, startUnix.Unix())
	seenCafe := map[string]bool{}
	type cafeResult struct {
		speciesDE string
		species   string
		qty       int
		minG      int64
		reward    int64
		mktAlt    int64
		matched   int
		fulfilled bool
	}
	var cafeResults []cafeResult
	var cafeEarnedCents, cafeMarketAltCents int64
	usedForCafe := map[int]bool{}
	for _, ord := range rawCafe {
		if seenCafe[ord.Species] {
			continue
		}
		seenCafe[ord.Species] = true
		_, trophyG, _ := db.GradeLines(ctx, ord.Species)
		minG := ord.MinWeightG
		if trophyG != nil && *trophyG > 0 && minG > int64(float64(*trophyG)*0.85) {
			minG = int64(float64(*trophyG) * 0.65)
		}
		var matchedIdxs []int
		var mktSum int64
		for idx, c := range catches {
			if usedForCafe[idx] || c.lineBroke {
				continue
			}
			if c.speciesKey == ord.Species && int64(c.weightKg*1000) >= minG {
				matchedIdxs = append(matchedIdxs, idx)
				mktSum += c.cents
				if len(matchedIdxs) == int(ord.Quantity) {
					break
				}
			}
		}
		reward := ord.RewardCents
		if mktSum > 0 && reward < int64(float64(mktSum)*1.25) {
			reward = int64(float64(mktSum) * 1.25)
		}
		fulfilled := len(matchedIdxs) == int(ord.Quantity)
		if fulfilled {
			for _, idx := range matchedIdxs {
				usedForCafe[idx] = true
			}
			cafeEarnedCents += reward
			cafeMarketAltCents += mktSum
		}
		cafeResults = append(cafeResults, cafeResult{
			speciesDE: labelFish(ord.Species), species: ord.Species, qty: int(ord.Quantity), minG: minG,
			reward: reward, mktAlt: mktSum, matched: len(matchedIdxs), fulfilled: fulfilled,
		})
	}

	var marketCents int64
	var landedTotal, lineBreakTotal int
	for idx, c := range catches {
		if c.lineBroke {
			lineBreakTotal++
			continue
		}
		landedTotal++
		if !usedForCafe[idx] {
			marketCents += c.cents
		}
	}
	totalRevenueCents := marketCents + cafeEarnedCents
	totalSpentCents := tackleCost + totalTicketCost

	var sb strings.Builder
	sb.WriteString("# AP14 – V4 Sandbox-Test (8 × 5-Tage-Tickets = 40 Tage, ausschließlich echte Meeresmontagen 50–60)\n\n")
	sb.WriteString(fmt.Sprintf("- **Gelandete Fische:** `%d` (`%d` Arten) · **Schnurbrüche:** `%d`\n", landedTotal, len(speciesStats), lineBreakTotal))
	sb.WriteString(fmt.Sprintf("- **Einnahmen gesamt:** **`%.2f` Silber** (Fischmarkt: `%.2f` S. + Café: `%.2f` S.)\n",
		float64(totalRevenueCents)/100.0, float64(marketCents)/100.0, float64(cafeEarnedCents)/100.0))
	sb.WriteString(fmt.Sprintf("- **Ausgaben gesamt (nur Meeresruten, Multirollen, Meeresschnüre, 8×5-Tage-Tickets):** **`%.2f` Silber**\n", float64(totalSpentCents)/100.0))
	sb.WriteString("- **Detail-CSV:** `reports/ap14/AP14_V4_REINE_MEER_8x5T_FAENGE.csv`\n\n")

	sb.WriteString("## 1. Meeresmontagen-Ergebnis (ausschließlich `rig_type 50–60`)\n\n")
	sb.WriteString("| Montage | Rute | Rolle | Schnur | Köder & Beifänger/Blei | Versuche | Gate-Skip | Regel-Block | Gelandet | Schnurbruch | Arten | Erlös (S.) |\n")
	sb.WriteString("|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rigs {
		rs := rigStats[r.name]
		sb.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | `%s` | `%s` (%s) | %d | %d | %d | %d | %d | %d | %.2f |\n",
			r.name, r.rod, r.reel, r.lineID, r.baitID, r.extras, rs.attempts, rs.gateSkipped, rs.blocked, rs.landed, rs.lineBreaks, len(rs.spp), float64(rs.cents)/100.0))
	}

	sb.WriteString("\n## 2. Nordmeer Café-Aufträge\n\n")
	sb.WriteString("| Fischart | Menge | Ab Gewicht | Café-Lohn (S.) | Markt-Wert (S.) | Gefangen | Erfüllt |\n")
	sb.WriteString("|---|---:|---:|---:|---:|---:|:---:|\n")
	for _, cr := range cafeResults {
		okStr := "Nein"
		if cr.fulfilled {
			okStr = "Ja"
		}
		sb.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d g | %.2f | %.2f | %d/%d | %s |\n",
			cr.speciesDE, cr.species, cr.qty, cr.minG, float64(cr.reward)/100.0, float64(cr.mktAlt)/100.0, cr.matched, cr.qty, okStr))
	}
	sb.WriteString(fmt.Sprintf("\n- **Café-Gesamterlös:** **`%.2f` Silber** (Fischmarkt-Alternative: `%.2f` Silber)\n",
		float64(cafeEarnedCents)/100.0, float64(cafeMarketAltCents)/100.0))

	sb.WriteString("\n## 3. Standort-, Bank- & Tiefsee-Loch-Ergebnisse\n\n")
	sb.WriteString("| Standort / Bank | Wassertiefe | Angeltiefe | Gelandet | Schnurbrüche | Arten | Erlös (S.) | Top-Fänge |\n")
	sb.WriteString("|---|---:|---:|---:|---:|---:|---:|---|\n")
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
		sb.WriteString(fmt.Sprintf("| %s | %.0f m | %.0f m | %d | %d | %d | %.2f | %s |\n",
			z.label, z.bankM, z.fishDepthM, zs.landed, zs.lineBreaks, len(zs.spp), float64(zs.cents)/100.0, strings.Join(tops, ", ")))
	}

	sb.WriteString("\n## 4. Detail-Matrix: Montage × Rute × Standort/Tiefe → Gefangene Fischarten\n\n")
	sb.WriteString("| Montage | Rute | Standort (Wassertiefe / Angeltiefe) | Gefangene Fischarten (Anzahl) |\n")
	sb.WriteString("|---|---|---|---|\n")
	for _, r := range rigs {
		zMap := rigZoneStats[r.name]
		for _, z := range zones {
			spMap := zMap[z.label]
			if len(spMap) == 0 {
				continue
			}
			type kv struct {
				k string
				v int
			}
			var list []kv
			for k, v := range spMap {
				list = append(list, kv{k, v})
			}
			sort.Slice(list, func(i, j int) bool {
				if list[i].v != list[j].v {
					return list[i].v > list[j].v
				}
				return list[i].k < list[j].k
			})
			parts := make([]string, 0, len(list))
			for _, it := range list {
				parts = append(parts, fmt.Sprintf("%s (%d)", labelFish(it.k), it.v))
			}
			sb.WriteString(fmt.Sprintf("| %s | `%s` | %s (%.0f m / %.0f m) | %s |\n",
				r.name, r.rod, z.label, z.bankM, z.fishDepthM, strings.Join(parts, ", ")))
		}
	}

	sb.WriteString("\n## 5. Komplette Fischarten-Bilanz (alle gefangenen Arten)\n\n")
	sb.WriteString("| Fischart | Anzahl | Trophy | Super-Trophy | Min (kg) | Max (kg) | Erlös (S.) | Beste Montage | Beste Bank / Tiefe |\n")
	sb.WriteString("|---|---:|---:|---:|---:|---:|---:|---|---|\n")
	var spKeys []string
	for k := range speciesStats {
		spKeys = append(spKeys, k)
	}
	sort.Slice(spKeys, func(i, j int) bool {
		return speciesStats[spKeys[i]].cnt > speciesStats[spKeys[j]].cnt
	})
	topKey := func(m map[string]int) string {
		bestK, bestV := "-", 0
		for k, v := range m {
			if v > bestV || (v == bestV && k < bestK) {
				bestK, bestV = k, v
			}
		}
		if bestV == 0 {
			return "-"
		}
		return fmt.Sprintf("%s (%d)", bestK, bestV)
	}
	for _, k := range spKeys {
		sp := speciesStats[k]
		sb.WriteString(fmt.Sprintf("| %s (`%s`) | %d | %d | %d | %.3f | %.3f | %.2f | %s | %s |\n",
			labelFish(k), k, sp.cnt, sp.troph, sp.stroph, sp.minKg, sp.maxKg, float64(sp.cents)/100.0, topKey(sp.rigs), topKey(sp.zones)))
	}

	outPath := filepath.Join("..", "..", "reports", "ap14", "AP14_V4_REINE_MEER_8x5T_BERICHT.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("V4 pure marine 8x5d complete: landed=%d species=%d lineBreaks=%d revenue=%.2f cafe=%.2f",
		landedTotal, len(speciesStats), lineBreakTotal, float64(totalRevenueCents)/100.0, float64(cafeEarnedCents)/100.0)
}
