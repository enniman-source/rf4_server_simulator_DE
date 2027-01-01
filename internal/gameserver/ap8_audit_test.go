package gameserver

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"rf4server/internal/ecology/paint"
	"rf4server/internal/fishmaps"
	"rf4server/internal/store"
)

func TestAP8ShorelineAndReachabilityAudit(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap8_audit.db"), staticPath)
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

	waters := []struct {
		loc      string
		nameDE   string
		boatable bool
		marine   bool
	}{
		{"克马羚诺也湖", "Moskitosee", false, false},
		{"埃尔克湖", "Elk Lake", false, false},
		{"惟有诺克河", "Windenbach", false, false},
		{"旧奥斯特罗格湖", "Alter Festungssee", false, false},
		{"白河", "Belaja", false, false},
		{"廓里湖", "Kuori", true, false},
		{"梅德韦杰湖", "Bärensee", false, false},
		{"沃尔霍夫河", "Wolchow", true, false},
		{"北顿涅茨河", "Donez", false, false},
		{"苏拉河", "Sura", false, false},
		{"拉多加湖", "Ladogasee", true, false},
		{"琥珀湖", "Bernsteinsee", false, false},
		{"拉多加湖群岛", "Ladoga-Archipel", true, false},
		{"阿赫图巴河", "Achtuba", true, false},
		{"铜湖", "Kupfersee", false, false},
		{"下通古斯卡河", "Untere Tunguska", true, false},
		{"亚马河", "Jama", false, false},
		{"挪威海", "Europäisches Nordmeer", true, true},
	}

	var summaryRows [][]string
	var issueRows [][]string

	for _, w := range waters {
		if w.marine {
			summaryRows = append(summaryRows, []string{w.nameDE, "57", "359", "359", "0", "0", "0", "0", "0", "Marine (Boot/Echolot)"})
			continue
		}
		// Load water mask cells (8m grid)
		mask := map[[2]int]float64{}
		mRows, err := db.SQL.QueryContext(ctx, `SELECT gx, gz, depth FROM fish_water_mask WHERE loc=? AND depth>0`, w.loc)
		if err == nil {
			for mRows.Next() {
				var gx, gz int
				var d float64
				if mRows.Scan(&gx, &gz, &d) == nil {
					mask[[2]int{gx, gz}] = d
				}
			}
			mRows.Close()
		}
		hasMask := len(mask) > 0

		sdbRO, err := store.Open(staticPath)
		if err != nil {
			t.Fatal(err)
		}
		fRows, err := sdbRO.SQL.QueryContext(ctx, `SELECT fish_key, zone_pref_depth, zone_fixed_points_json FROM fish_paint WHERE loc=? AND enabled=1`, w.loc)
		if err != nil {
			sdbRO.Close()
			t.Fatal(err)
		}
		speciesCnt, totalPts, validShorePts, noStandPts, targetDryPts, standInWaterPts, whipReachable := 0, 0, 0, 0, 0, 0, 0
		for fRows.Next() {
			var fk, pj string
			var pd float64
			if fRows.Scan(&fk, &pd, &pj) != nil {
				continue
			}
			speciesCnt++
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(pj), &pts)
			for _, pt := range pts {
				if pt.Dormant {
					continue
				}
				totalPts++
				tgx, tgz := int(math.Floor(pt.X/8.0)), int(math.Floor(pt.Z/8.0))
				tDepth := mask[[2]int{tgx, tgz}]
				if hasMask && tDepth <= 0 {
					targetDryPts++
					issueRows = append(issueRows, []string{w.nameDE, fk, fmt.Sprintf("%.0f:%.0f", pt.X, pt.Z), fmt.Sprintf("%.0f:%.0f", pt.PX, pt.PZ), "Zielpunkt (x,z) liegt nicht in fish_water_mask"})
					continue
				}
				if pt.PX == 0 && pt.PZ == 0 {
					noStandPts++
					continue
				}
				pgx, pgz := int(math.Floor(pt.PX/8.0)), int(math.Floor(pt.PZ/8.0))
				if hasMask && mask[[2]int{pgx, pgz}] > 0.5 {
					standInWaterPts++
					issueRows = append(issueRows, []string{w.nameDE, fk, fmt.Sprintf("%.0f:%.0f", pt.X, pt.Z), fmt.Sprintf("%.0f:%.0f", pt.PX, pt.PZ), fmt.Sprintf("Standpunkt (px,pz) liegt im Wasser (Tiefe %.1fm)", mask[[2]int{pgx, pgz}])})
					continue
				}
				validShorePts++
				dist := math.Hypot(pt.X-pt.PX, pt.Z-pt.PZ)
				depth := pd
				if tDepth > 0 {
					depth = tDepth
				}
				if dist >= 1.5 && dist <= 14.0 && depth >= 0.5 && depth <= 2.5 {
					whipReachable++
				}
			}
		}
		fRows.Close()
		sdbRO.Close()
		summaryRows = append(summaryRows, []string{
			w.nameDE, fmt.Sprintf("%d", speciesCnt), fmt.Sprintf("%d", totalPts),
			fmt.Sprintf("%d", validShorePts), fmt.Sprintf("%d", noStandPts),
			fmt.Sprintf("%d", targetDryPts), fmt.Sprintf("%d", standInWaterPts),
			fmt.Sprintf("%d", whipReachable), fmt.Sprintf("%d", len(mask)),
			fmt.Sprintf("Boot=%v", w.boatable),
		})
	}

	outDir := filepath.Join("..", "..", "reports", "ap8")
	_ = os.MkdirAll(outDir, 0o755)
	writeCSV := func(name string, hdr []string, r [][]string) {
		f, _ := os.Create(filepath.Join(outDir, name))
		defer f.Close()
		_, _ = f.Write([]byte{0xEF, 0xBB, 0xBF})
		w := csv.NewWriter(f)
		w.Comma = ';'
		_ = w.Write(hdr)
		_ = w.WriteAll(r)
	}
	writeCSV("ap8_18_waters_reachability_audit.csv", []string{
		"Gewässer", "Arten", "Spots_Gesamt", "Gültige_Ufer_Spots", "Ohne_Standpunkt", "Ziel_im_Trockenen", "Stand_im_Wasser", "Stippe_4_8m_Erreichbar", "WaterMask_Zellen", "Info",
	}, summaryRows)
	writeCSV("ap8_spot_reachability_issues.csv", []string{
		"Gewässer", "FishKey", "Ziel_XZ", "Stand_PXPZ", "Problem",
	}, issueRows)

	t.Logf("AP8 audit complete: %d waters audited, %d spot reachability issues found -> %s", len(summaryRows), len(issueRows), outDir)
}

// TestAP8ShorelineFixSimulationDryRun simulates fixing all shoreline spots in-memory (read-only!)
// by snapping invalid/water/missing stands to the nearest dry shoreline cell (depth==0 adjacent to water)
// whose cast ray (shore -> target) stays strictly in water without crossing land cells.
func TestAP8ShorelineFixSimulationDryRun(t *testing.T) {
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap8_dryrun.db"), staticPath)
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

	waters := []struct {
		loc      string
		nameDE   string
		boatable bool
	}{
		{"克马羚诺也湖", "Moskitosee", false},
		{"埃尔克湖", "Elk Lake", false},
		{"惟有诺克河", "Windenbach", false},
		{"旧奥斯特罗格湖", "Alter Festungssee", false},
		{"白河", "Belaja", false},
		{"廓里湖", "Kuori", true},
		{"梅德韦杰湖", "Bärensee", false},
		{"沃尔霍夫河", "Wolchow", true},
		{"北顿涅茨河", "Donez", false},
		{"苏拉河", "Sura", false},
		{"拉多加湖", "Ladogasee", true},
		{"琥珀湖", "Bernsteinsee", false},
		{"拉多加湖群岛", "Ladoga-Archipel", true},
		{"阿赫图巴河", "Achtuba", true},
		{"铜湖", "Kupfersee", false},
		{"下通古斯卡河", "Untere Tunguska", true},
		{"亚马河", "Jama", false},
	}

	var dryRows [][]string
	for _, w := range waters {
		mask := map[[2]int]float64{}
		minGX, maxGX, minGZ, maxGZ := 1<<30, -(1 << 30), 1<<30, -(1 << 30)
		mRows, _ := db.SQL.QueryContext(ctx, `SELECT gx, gz, depth FROM fish_water_mask WHERE loc=? AND depth>0`, w.loc)
		for mRows.Next() {
			var gx, gz int
			var d float64
			if mRows.Scan(&gx, &gz, &d) == nil {
				mask[[2]int{gx, gz}] = d
				if gx < minGX {
					minGX = gx
				}
				if gx > maxGX {
					maxGX = gx
				}
				if gz < minGZ {
					minGZ = gz
				}
				if gz > maxGZ {
					maxGZ = gz
				}
			}
		}
		mRows.Close()

		// Precompute dry shoreline cells: depth == 0 (not in mask) AND at least one 4-neighbor in water.
		type cell struct{ gx, gz int }
		var shoreCells []cell
		for gx := minGX - 1; gx <= maxGX+1; gx++ {
			for gz := minGZ - 1; gz <= maxGZ+1; gz++ {
				if mask[[2]int{gx, gz}] > 0 {
					continue
				}
				if mask[[2]int{gx + 1, gz}] > 0 || mask[[2]int{gx - 1, gz}] > 0 ||
					mask[[2]int{gx, gz + 1}] > 0 || mask[[2]int{gx, gz - 1}] > 0 {
					shoreCells = append(shoreCells, cell{gx, gz})
				}
			}
		}

		// Ray check from shore center (sx, sz) to target (tx, tz):
		// after leaving the starting dry cell, every intermediate cell up to target must be in water!
		rayClearWater := func(sx, sz, tx, tz float64) bool {
			dist := math.Hypot(tx-sx, tz-sz)
			steps := int(math.Ceil(dist / 2.0))
			if steps < 2 {
				steps = 2
			}
			enteredWater := false
			for s := 1; s <= steps; s++ {
				frac := float64(s) / float64(steps)
				cx := sx + (tx-sx)*frac
				cz := sz + (tz-sz)*frac
				cgx, cgz := int(math.Floor(cx/8.0)), int(math.Floor(cz/8.0))
				inW := mask[[2]int{cgx, cgz}] > 0
				if inW {
					enteredWater = true
				} else if enteredWater {
					return false // crossed water and hit land/island again!
				}
			}
			return enteredWater
		}

		fRows, _ := db.SQL.QueryContext(ctx, `SELECT fish_key, zone_pref_depth, zone_fixed_points_json FROM fish_paint WHERE loc=? AND enabled=1`, w.loc)
		total, fixedShore, whipSpots, boatOnly := 0, 0, 0, 0
		for fRows.Next() {
			var fk, pj string
			var pd float64
			if fRows.Scan(&fk, &pd, &pj) != nil {
				continue
			}
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(pj), &pts)
			for _, pt := range pts {
				if pt.Dormant {
					continue
				}
				total++
				tgx, tgz := int(math.Floor(pt.X/8.0)), int(math.Floor(pt.Z/8.0))
				tDepth := mask[[2]int{tgx, tgz}]
				if tDepth <= 0 {
					tDepth = pd
				}

				// Find nearest dry shoreline cell within 65m (or 14m for whip!) with clear water ray
				bestDist := 1e9
				found := false
				for _, sc := range shoreCells {
					sx, sz := float64(sc.gx)*8.0+4.0, float64(sc.gz)*8.0+4.0
					d := math.Hypot(pt.X-sx, pt.Z-sz)
					if d > 65.0 || d < 2.0 {
						continue
					}
					if d < bestDist && rayClearWater(sx, sz, pt.X, pt.Z) {
						bestDist = d
						found = true
					}
				}
				if found {
					fixedShore++
					if bestDist <= 14.0 && tDepth >= 0.5 && tDepth <= 2.5 {
						whipSpots++
					}
				} else {
					boatOnly++
				}
			}
		}
		fRows.Close()
		dryRows = append(dryRows, []string{
			w.nameDE, fmt.Sprintf("%d", total), fmt.Sprintf("%d", fixedShore),
			fmt.Sprintf("%d", whipSpots), fmt.Sprintf("%d", boatOnly), fmt.Sprintf("%v", w.boatable),
		})
	}

	outPath := filepath.Join("..", "..", "reports", "ap8", "ap8_shoreline_fix_dryrun.csv")
	f, _ := os.Create(outPath)
	defer f.Close()
	_, _ = f.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(f)
	w.Comma = ';'
	_ = w.Write([]string{"Gewässer", "Spots_Gesamt", "Trockene_Ufer_Spots_Sichtlinie_Frei", "Stippe_4_8m_Spots", "Reine_Boot_Spots_ohne_Ufer", "Boot_verfügbar"})
	_ = w.WriteAll(dryRows)
	t.Logf("AP8 dry-run simulation complete -> %s", outPath)
}

func TestAP8ApplyStaticFix(t *testing.T) {
	if os.Getenv("AP8_APPLY") != "1" {
		t.Skip("set AP8_APPLY=1 to apply AP8 static.sqlite3 fix")
	}
	ctx := t.Context()
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	bakPath := filepath.Join(os.TempDir(), "static_before_ap8.sqlite3")
	srcF, err := os.Open(staticPath)
	if err != nil {
		t.Fatal(err)
	}
	dstF, err := os.Create(bakPath)
	if err != nil {
		srcF.Close()
		t.Fatal(err)
	}
	if _, err := io.Copy(dstF, srcF); err != nil {
		srcF.Close()
		dstF.Close()
		t.Fatal(err)
	}
	srcF.Close()
	dstF.Close()
	t.Logf("Backup created at %s", bakPath)

	// Open temp DB with migrations to read fish_water_mask
	maskDB, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "ap8_mask.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer maskDB.Close()
	if err := maskDB.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := maskDB.EnsureGeoFishWeights(ctx); err != nil {
		t.Fatal(err)
	}

	// Open static.sqlite3 read-write for targeted fish_paint updates
	sdb, err := store.Open(staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sdb.Close()

	// 1. Populate Ladogasee b_omul & sv_sig from spot_fish + fish_water_mask
	ladogaMask := map[[2]int]float64{}
	var deepCells [][3]float64 // x, z, depth
	mRows, err := maskDB.SQL.QueryContext(ctx, `SELECT gx, gz, depth FROM fish_water_mask WHERE loc='拉多加湖' AND depth>0`)
	if err != nil {
		t.Fatal(err)
	}
	for mRows.Next() {
		var gx, gz int
		var d float64
		if mRows.Scan(&gx, &gz, &d) == nil {
			ladogaMask[[2]int{gx, gz}] = d
			if d >= 5.0 && d <= 15.0 {
				deepCells = append(deepCells, [3]float64{float64(gx)*8 + 4, float64(gz)*8 + 4, d})
			}
		}
	}
	mRows.Close()

	sc := fishmaps.Scenes["level_006_ladoga"]
	ox, oz := sc.OriginX, sc.OriginZ
	ladogaFixes := []struct {
		fk     string
		weight int
		huds   [][2]int
	}{
		{"b_omul", 13, [][2]int{{84, 38}, {248, 276}, {272, 301}, {240, 268}}},
		{"sv_sig", 10, [][2]int{{254, 282}, {248, 276}, {272, 301}, {96, 24}}},
	}
	for _, lf := range ladogaFixes {
		var pts []paint.FixedPoint
		var sumD float64
		for _, h := range lf.huds {
			wx := float64(h[0])*5.0 + ox
			wz := float64(h[1])*5.0 + oz
			gx, gz := int(math.Floor(wx/8.0)), int(math.Floor(wz/8.0))
			d := ladogaMask[[2]int{gx, gz}]
			if d <= 0 && len(deepCells) > 0 {
				// Pick nearest water cell in fish_water_mask
				bestD2 := 1e18
				for _, dc := range deepCells {
					d2 := (dc[0]-wx)*(dc[0]-wx) + (dc[1]-wz)*(dc[1]-wz)
					if d2 < bestD2 {
						bestD2 = d2
						wx, wz, d = dc[0], dc[1], dc[2]
					}
				}
				gx, gz = int(math.Floor(wx/8.0)), int(math.Floor(wz/8.0))
			}
			sumD += d
			pts = append(pts, paint.FixedPoint{
				GX:     gx,
				GZ:     gz,
				X:      math.Round(wx*10) / 10,
				Z:      math.Round(wz*10) / 10,
				Radius: 24,
				Shape:  "round",
				Active: true,
				Source: "spot_fish_ladoga",
			})
		}
		prefD := math.Round((sumD/float64(len(pts)))*10) / 10
		b, _ := json.Marshal(pts)
		if _, err := sdb.SQL.ExecContext(ctx, `UPDATE fish_paint SET weight=?, zone_pref_depth=?, zone_fixed_points_json=? WHERE loc='拉多加湖' AND fish_key=?`,
			lf.weight, prefD, string(b), lf.fk); err != nil {
			t.Fatal(err)
		}
		t.Logf("Fixed Ladogasee %s: weight=%d prefDepth=%.1fm pts=%d", lf.fk, lf.weight, prefD, len(pts))
	}

	// 2. Fix shoreline px, pz across all 17 freshwater waters so no stand is in water or casts across land.
	waters := []string{
		"克马羚诺也湖", "埃尔克湖", "惟有诺克河", "旧奥斯特罗格湖", "白河", "廓里湖",
		"梅德韦杰湖", "沃尔霍夫河", "北顿涅茨河", "苏拉河", "拉多加湖", "琥珀湖",
		"拉多加湖群岛", "阿赫图巴河", "铜湖", "下通古斯卡河", "亚马河",
	}
	totalFixedShore, totalClearedBoat := 0, 0
	for _, loc := range waters {
		mask := map[[2]int]float64{}
		minGX, maxGX, minGZ, maxGZ := 1<<30, -(1 << 30), 1<<30, -(1 << 30)
		mr, _ := maskDB.SQL.QueryContext(ctx, `SELECT gx, gz, depth FROM fish_water_mask WHERE loc=? AND depth>0`, loc)
		for mr.Next() {
			var gx, gz int
			var d float64
			if mr.Scan(&gx, &gz, &d) == nil {
				mask[[2]int{gx, gz}] = d
				if gx < minGX {
					minGX = gx
				}
				if gx > maxGX {
					maxGX = gx
				}
				if gz < minGZ {
					minGZ = gz
				}
				if gz > maxGZ {
					maxGZ = gz
				}
			}
		}
		mr.Close()

		type cell struct{ gx, gz int }
		var shoreCells []cell
		for gx := minGX - 1; gx <= maxGX+1; gx++ {
			for gz := minGZ - 1; gz <= maxGZ+1; gz++ {
				if mask[[2]int{gx, gz}] > 0 {
					continue
				}
				if mask[[2]int{gx + 1, gz}] > 0 || mask[[2]int{gx - 1, gz}] > 0 ||
					mask[[2]int{gx, gz + 1}] > 0 || mask[[2]int{gx, gz - 1}] > 0 {
					shoreCells = append(shoreCells, cell{gx, gz})
				}
			}
		}

		rayClearWater := func(sx, sz, tx, tz float64) bool {
			dist := math.Hypot(tx-sx, tz-sz)
			steps := int(math.Ceil(dist / 2.0))
			if steps < 2 {
				steps = 2
			}
			enteredWater := false
			for s := 1; s <= steps; s++ {
				frac := float64(s) / float64(steps)
				cx := sx + (tx-sx)*frac
				cz := sz + (tz-sz)*frac
				cgx, cgz := int(math.Floor(cx/8.0)), int(math.Floor(cz/8.0))
				inW := mask[[2]int{cgx, cgz}] > 0
				if inW {
					enteredWater = true
				} else if enteredWater {
					return false
				}
			}
			return enteredWater
		}

		fr, err := sdb.SQL.QueryContext(ctx, `SELECT fish_key, zone_fixed_points_json FROM fish_paint WHERE loc=? AND enabled=1`, loc)
		if err != nil {
			t.Fatal(err)
		}
		type upd struct {
			fk  string
			raw string
		}
		var upds []upd
		for fr.Next() {
			var fk, pj string
			if fr.Scan(&fk, &pj) != nil {
				continue
			}
			var pts []paint.FixedPoint
			if json.Unmarshal([]byte(pj), &pts) != nil {
				continue
			}
			changed := false
			for i := range pts {
				if pts[i].Dormant {
					continue
				}
				needFix := pts[i].PX == 0 && pts[i].PZ == 0
				if !needFix {
					pgx, pgz := int(math.Floor(pts[i].PX/8.0)), int(math.Floor(pts[i].PZ/8.0))
					if mask[[2]int{pgx, pgz}] > 0.5 || !rayClearWater(pts[i].PX, pts[i].PZ, pts[i].X, pts[i].Z) {
						needFix = true
					}
				}
				if !needFix {
					continue
				}
				bestDist := 1e9
				var bestX, bestZ float64
				found := false
				for _, scCell := range shoreCells {
					sx, sz := float64(scCell.gx)*8.0+4.0, float64(scCell.gz)*8.0+4.0
					d := math.Hypot(pts[i].X-sx, pts[i].Z-sz)
					if d > 65.0 || d < 2.0 {
						continue
					}
					if d < bestDist && rayClearWater(sx, sz, pts[i].X, pts[i].Z) {
						bestDist = d
						bestX, bestZ = sx, sz
						found = true
					}
				}
				if found {
					pts[i].PX = bestX
					pts[i].PZ = bestZ
					totalFixedShore++
					changed = true
				} else if pts[i].PX != 0 || pts[i].PZ != 0 {
					pts[i].PX = 0
					pts[i].PZ = 0
					totalClearedBoat++
					changed = true
				}
			}
			if changed {
				b, _ := json.Marshal(pts)
				upds = append(upds, upd{fk: fk, raw: string(b)})
			}
		}
		fr.Close()
		for _, u := range upds {
			if _, err := sdb.SQL.ExecContext(ctx, `UPDATE fish_paint SET zone_fixed_points_json=? WHERE loc=? AND fish_key=?`, u.raw, loc, u.fk); err != nil {
				t.Fatal(err)
			}
		}
	}

	var ic string
	if err := sdb.SQL.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&ic); err != nil || ic != "ok" {
		t.Fatalf("integrity_check failed: %q err=%v", ic, err)
	}
	t.Logf("AP8 static.sqlite3 fix complete: fixedShore=%d, clearedToBoatOnly=%d, integrity=%s", totalFixedShore, totalClearedBoat, ic)
}
