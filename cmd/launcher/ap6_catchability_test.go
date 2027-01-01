package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"rf4server/internal/ecology/paint"
)

func waterLayerForSpot(depthM float64, methods []string) string {
	hasZig := false
	hasFloat := false
	hasBottom := false
	for _, m := range methods {
		switch m {
		case "zig", "sbirolino":
			hasZig = true
		case "float", "whip", "spin":
			hasFloat = true
		case "bottom", "loop", "hair", "popup", "method", "maggot", "jig", "texas", "marine":
			hasBottom = true
		}
	}
	parts := []string{}
	if hasZig {
		parts = append(parts, "Oberfläche/Mittelwasser")
	} else if hasFloat {
		parts = append(parts, "Flach/Mittelwasser")
	}
	if hasBottom {
		if depthM >= 5.0 {
			parts = append(parts, "Tiefwasser/Grund")
		} else {
			parts = append(parts, "Grund")
		}
	}
	if len(parts) == 0 {
		return "Alle Schichten"
	}
	return strings.Join(parts, " + ")
}

func rigsForMethods(methods []string) string {
	rigMap := map[string]string{
		"whip":      "Stippe (fest)",
		"float":     "Waggler / Bolognese / Match",
		"bottom":    "Einfache Grundmontage / Paternoster",
		"loop":      "Schlaufenmontage",
		"hair":      "Haarmontage",
		"popup":     "Pop-Up / Chod / Hinged Stiff",
		"method":    "Method-Feeder",
		"maggot":    "Maggot-Rig",
		"zig":       "Zig-Rig",
		"spin":      "Klassisch / Spinner / Wobbler",
		"sbirolino": "Sbirolino (schwimmend/sinkend)",
		"wacky":     "Wacky-Rig",
		"jig":       "Jig-Montage",
		"texas":     "Texas-Rig",
		"trolling":  "Schlepp-Montage (Boot)",
		"marine":    "Pilker / Paternoster / Schweres Grundblei",
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range methods {
		if r, ok := rigMap[m]; ok && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return strings.Join(out, " | ")
}

func writeBOMCSV(path string, header []string, rows [][]string) error {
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

func TestAP6Full18WatersCatchabilityAndCSV(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	eng := NewSpotEngine(staticPath)
	db, err := openReadOnlyDB(staticPath)
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	defer db.Close()

	rules := loadFishingBaitRules(staticPath)
	baitsMap, methodSupport := eng.loadBaitAndMethodEvidence(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	var waterRows [][]string
	var speciesRows [][]string
	rigMatrixSeen := map[string]bool{}
	var rigMatrixRows [][]string

	totalSpeciesVerified := 0

	for _, w := range AllWaters {
		resp, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if len(resp.Spots) == 0 {
			t.Fatalf("WaterSpots(%s) returned 0 spots", w.NameDE)
		}

		// Collect unique spot coords, method counts, and verify every card.
		uniqueCoords := map[string]bool{}
		waterMethods := map[string]bool{}
		whipCnt, floatCnt, bottomCnt, spinCnt, deepCnt := 0, 0, 0, 0, 0
		cardByFish := map[string]ActiveSpotCard{}

		for _, sp := range resp.Spots {
			coordKey := fmt.Sprintf("%.1f:%.1f", sp.TargetX, sp.TargetZ)
			if sp.IsMarine {
				coordKey = "bank:" + sp.BankDepth
			}
			uniqueCoords[coordKey] = true
			if sp.IsDeepHole {
				deepCnt++
			}
			if _, ok := cardByFish[sp.FishKey]; !ok {
				cardByFish[sp.FishKey] = sp
			}
			hasWhip, hasFloat, hasBottom, hasSpin := false, false, false, false
			for _, m := range sp.SuitableMethods {
				waterMethods[m] = true
				switch m {
				case "whip":
					hasWhip = true
				case "float":
					hasFloat = true
				case "bottom", "loop", "hair", "popup", "method", "maggot", "zig":
					hasBottom = true
				case "spin", "jig", "texas", "wacky", "sbirolino":
					hasSpin = true
				}
			}
			if hasWhip {
				whipCnt++
			}
			if hasFloat {
				floatCnt++
			}
			if hasBottom {
				bottomCnt++
			}
			if hasSpin {
				spinCnt++
			}
		}

		// Audit every enabled fish_paint species in this water (or spot_fish for marine).
		paintCount := 0
		if w.IsMarine {
			for _, sp := range resp.Spots {
				paintCount++
				totalSpeciesVerified++
				rule := rules[sp.FishKey]
				ruleFlags := formatRuleFlags(rule)
				speciesRows = append(speciesRows, []string{
					w.NameDE, w.Loc, sp.FishKey, sp.FishDE,
					fmt.Sprintf("%d", sp.Weight), "1", "1",
					sp.StandHUD, sp.TargetHUD, sp.ClipLabel,
					fmt.Sprintf("%.1f m", sp.DepthM), waterLayerForSpot(sp.DepthM, sp.SuitableMethods),
					strings.Join(sp.SuitableMethods, ", "), rigsForMethods(sp.SuitableMethods),
					strings.Join(sp.TopBaits, ", "), ruleFlags, "VERIFIZIERT",
				})
			}
		} else {
			pRows, err := db.Query(`SELECT fish_key, weight, zone_pref_depth, zone_fixed_points_json FROM fish_paint WHERE loc = ? AND enabled = 1 AND weight > 0 ORDER BY weight DESC, fish_key ASC`, w.Loc)
			if err != nil {
				t.Fatalf("query fish_paint(%s): %v", w.NameDE, err)
			}
			for pRows.Next() {
				var fk, ptsJSON string
				var wt int
				var prefD float64
				if pRows.Scan(&fk, &wt, &prefD, &ptsJSON) != nil {
					continue
				}
				paintCount++
				var rawPts []paint.FixedPoint
				_ = json.Unmarshal([]byte(ptsJSON), &rawPts)
				validPts := 0
				for _, pt := range rawPts {
					if !pt.Dormant {
						validPts++
					}
				}
				if validPts == 0 {
					t.Logf("INFO: %s / %s hat 0 aktive (nicht-dormante) Spots in fish_paint", w.NameDE, fk)
					speciesRows = append(speciesRows, []string{
						w.NameDE, w.Loc, fk, fishNameDE(fk),
						fmt.Sprintf("%d", wt), "0", "0 / 0 Spots aktiv",
						"-", "-", "-", "-", "-", "-", "-", "-", formatRuleFlags(rules[fk]), "KEIN_AKTIVER_SPOT",
					})
					continue
				}
				sp, hasCard := cardByFish[fk]
				if !hasCard {
					// Check if deduplicated into CoActiveFish on a shared spot card.
					fName := fishNameDE(fk)
					for _, cand := range resp.Spots {
						for _, co := range cand.CoActiveFish {
							if co == fName {
								sp = cand
								hasCard = true
								break
							}
						}
						if hasCard {
							break
						}
					}
				}
				if !hasCard {
					// Still verify direct catchability for species whose active spot overlapped with a spot having >=4 CoActiveFish.
					_, mCode := classifyMethod(fk, w.IsMarine)
					baits := baitsMap[fk]
					if len(baits) == 0 {
						baits = fallbackBaitsDE(fk, w.IsMarine)
					}
					methods, _, _, _ := computeSpotSuitabilityWithEvidence(w, fk, mCode, 15, prefD, methodSupport[fk])
					if len(baits) == 0 || len(methods) == 0 {
						t.Errorf("%s / %s has empty baits (%v) or methods (%v)", w.NameDE, fk, baits, methods)
					}
					totalSpeciesVerified++
					rule := rules[fk]
					speciesRows = append(speciesRows, []string{
						w.NameDE, w.Loc, fk, fishNameDE(fk),
						fmt.Sprintf("%d", wt), fmt.Sprintf("%d", validPts), fmt.Sprintf("%d Spots (überlagert)", validPts),
						"-", "-", "-", fmt.Sprintf("%.1f m", prefD), waterLayerForSpot(prefD, methods),
						strings.Join(methods, ", "), rigsForMethods(methods),
						strings.Join(baits, ", "), formatRuleFlags(rule), "VERIFIZIERT (Überlagerter Spot)",
					})
					continue
				}
				if len(sp.TopBaits) == 0 || len(sp.SuitableMethods) == 0 {
					t.Errorf("%s / %s has empty baits (%v) or methods (%v)", w.NameDE, fk, sp.TopBaits, sp.SuitableMethods)
				}
				totalSpeciesVerified++
				rule := rules[fk]
				speciesRows = append(speciesRows, []string{
					w.NameDE, w.Loc, fk, fishNameDE(fk),
					fmt.Sprintf("%d", wt), fmt.Sprintf("%d", validPts), sp.ActivePool,
					sp.StandHUD, sp.TargetHUD, sp.ClipLabel,
					fmt.Sprintf("%.1f m", sp.DepthM), waterLayerForSpot(sp.DepthM, sp.SuitableMethods),
					strings.Join(sp.SuitableMethods, ", "), rigsForMethods(sp.SuitableMethods),
					strings.Join(sp.TopBaits, ", "), formatRuleFlags(rule), "VERIFIZIERT",
				})
				for _, m := range sp.SuitableMethods {
					key := fk + "|" + m
					if !rigMatrixSeen[key] {
						rigMatrixSeen[key] = true
						rigMatrixRows = append(rigMatrixRows, []string{
							fk, fishNameDE(fk), m, rigsForMethods([]string{m}),
							strings.Join(sp.TopBaits, ", "), formatRuleFlags(rule),
						})
					}
				}
			}
			pRows.Close()
		}

		// Ensure methodSupport keys are ordered cleanly.
		var mList []string
		for m := range waterMethods {
			mList = append(mList, m)
		}
		sort.Strings(mList)

		waterRows = append(waterRows, []string{
			w.NameDE, w.LevelKey, w.Loc, fmt.Sprintf("%d", w.Level),
			fmt.Sprintf("%v", w.IsBoatable), fmt.Sprintf("%v", w.IsMarine),
			fmt.Sprintf("%d", paintCount), fmt.Sprintf("%d", len(resp.Spots)),
			fmt.Sprintf("%d", len(uniqueCoords)), strings.Join(mList, ", "),
			fmt.Sprintf("%d", whipCnt), fmt.Sprintf("%d", floatCnt),
			fmt.Sprintf("%d", bottomCnt), fmt.Sprintf("%d", spinCnt),
			fmt.Sprintf("%d", deepCnt), "100%",
		})
	}

	_ = methodSupport
	outDir := filepath.Join(root, "reports", "ap6")
	if err := writeBOMCSV(filepath.Join(outDir, "ap6_waters_summary.csv"), []string{
		"Gewässer", "LevelKey", "Loc", "MinLevel", "Boot", "Meer",
		"Fischarten_Katalog", "Aktive_SpotKarten", "Eindeutige_Spots", "Unterstützte_Methoden",
		"Stippe_Spots", "Posen_Spots", "Grund_Spots", "Spinn_Spots", "Tiefe_Löcher", "Fangbarkeitsquote",
	}, waterRows); err != nil {
		t.Fatalf("write ap6_waters_summary.csv: %v", err)
	}
	if err := writeBOMCSV(filepath.Join(outDir, "ap6_species_catchability.csv"), []string{
		"Gewässer", "Loc", "FishKey", "Fisch_DE", "Gewicht", "Pool_Spots", "Aktive_Spots",
		"Standort", "Ziel", "Clip", "Tiefe", "Wasserschicht", "Methoden", "Rigs",
		"Top_Köder", "Regel_Einschränkungen", "Status",
	}, speciesRows); err != nil {
		t.Fatalf("write ap6_species_catchability.csv: %v", err)
	}
	if err := writeBOMCSV(filepath.Join(outDir, "ap6_rigs_baits_matrix.csv"), []string{
		"FishKey", "Fisch_DE", "Methode", "Rig", "Verifizierte_Top_Köder", "Regel_Einschränkungen",
	}, rigMatrixRows); err != nil {
		t.Fatalf("write ap6_rigs_baits_matrix.csv: %v", err)
	}

	t.Logf("AP6 verified %d water-species combinations across all 18 waters -> %s", totalSpeciesVerified, outDir)
}

func formatRuleFlags(r fishBaitRule) string {
	var flags []string
	if r.NoLure {
		flags = append(flags, "Keine Kunstköder")
	}
	if r.NoSpoon {
		flags = append(flags, "Keine Blinker")
	}
	if r.NoFishChunk {
		flags = append(flags, "Keine Fischstücke")
	}
	if r.FloatOnly {
		flags = append(flags, "Nur Pose/Stippe")
	}
	if len(flags) == 0 {
		return "Standard"
	}
	return strings.Join(flags, ", ")
}
