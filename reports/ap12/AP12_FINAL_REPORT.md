# AP12 – Abschlussbericht (Phase 1 bis Phase 5)

**Datum:** 2026-12-30  
**Basis-Commit / Arbeitsbaum:** Uncommittete Änderungen im Working Tree (kein Git-Commit erstellt)  
**Historische Baseline:** `reports/ap10/*` (AP11) wurde **nicht** verändert.

---

## 1. Umgesetzte Korrekturen (AP12-01 bis AP12-07)

| Bereich | Ursache / Problem | Umsetzung | Nachweis-Test |
|---|---|---|---|
| **AP12-01** Spot Finder & Kartenfilter | `getFilteredSpotsForMap()` filterte über `s.method_code !== state.methodFilter` (bei Stippe leer/abweichend), während die Spotliste `s.suitable_methods.includes(state.methodFilter)` nutzte. | Gemeinsame Helper-Funktion `spotMatchesFilter(s, methodFilter, query)` in `cmd/launcher/ui/index.html` eingeführt; beide Ansichten (`renderFilteredWaterSpots()` und `getFilteredSpotsForMap()`) verwenden dieselbe Logik ohne `method_code`-Fallback. | `TestAP12SpotFinderMapAndMethodFilterParity` (`cmd/launcher/master_launcher_test.go`) |
| **AP12-02** Levelgeschenke & Duplikate | Unbrauchbare/doppelte Ausrüstung in Levelgeschenken, fehlender Besitz-Check in `item`, Level 17–50 nicht abgestimmt. | `internal/gameserver/level_gifts.go`: Spezialisierungen `float`, `bottom`, `spin`, `allrounder` für L2–L16 und Meilensteine L18–L50 (alle `<= 3` Items/Level); `effectiveGiftSkillCat`, `isUniqueEquipmentGiftCategory` (`3, 6, 35, 40, 41, 55`) und `substituteConsumableForGift` mit `SELECT COUNT(*) FROM item WHERE uid=? AND item_id=?`. | `TestAP12LevelGiftsNoDuplicateEquipmentAndL1To50Plan`, `TestCommunityLevelUpSetsAndStaggeredPremiumVouchers`, `TestAnglerTypeOverridesRigSkillCatForLevelGifts` |
| **AP12-03** Spinnköder & Ködererkennung | `rigType = 16` ist laut `rigmeta.go` `rig_BottomMethod`, während `rig_Lure` (Spinner/Blinker/Wobbler) `rigType = 5` ist; außerdem fehlender Testköder `"spinner_2101"`. | Test-Fallback in `cmd/launcher/ap10_playtest_career_test.go` auf realen Köder `"spinnerbaits_2240"` korrigiert; vollständige Matrix-Verifikation auf `RigType: 5` für Spinner (`spinnerbaits_2240`, `spinnerbaits_2238`), Blinker (`spoon_lures_2058`) und Wobbler (`crank_s_1911`) über Moskitosee, Belaja, Kuori und Wolchow (`48/48` Fänge je Zeile). | `TestAP12SpinningRig16RealLuresCatchability` (`reports/ap12/ap12_spinning_matrix.csv`) |
| **AP12-04** Fangquoten & Testmethodik | Reines Zählen fertiger Fänge vermischte Nicht-Bisse, Fehlbisse, Aussteiger und Schnurbrüche. | `PlaytestCastAttemptResult` und `PlaytestSimulateCastAttempt` in `internal/gameserver/playtest_bridge.go` getrennt nach `Cast`, `Bite`, `NoBite`, `MissBite`, `Hooked`, `Escaped`, `LineBreak`, `Landed`. | `TestAP12EndToEndCareerAndVerification` (`reports/ap12/ap12_method_stats.csv`) |
| **AP12-05** Spinnquests | Tagesquests hatten keinen ausgewogenen Spinn-Pool (`SkillCat: 2, TackleCat: 2`). | 3 Spinn-Tagesquests (`dq1_spin_8`, `dq2_spin_10`, `dq2_spin_pred_5`) in `cmd/launcher/daily_quests.go` ergänzt. | `TestArbeitspaket1DailyQuests` |
| **AP12-06 & AP12-07** Shop, Startsilber, Café, Skillknoten & Exporte | Shop/Bundle/Admin-Queue/Café/Skillknoten wurden im AP11-Lauf teils nicht real ausgeführt; Exporte waren unvollständig. | `PlaytestDrainAdminQueue(ctx)` in `internal/gameserver/playtest_bridge.go`; neuer End-to-End-Test `TestAP12EndToEndCareerAndVerification` (`cmd/launcher/ap12_e2e_career_test.go`) prüft reales `5000` Cents (`50.00` Silber) Startguthaben, expliziten Fehler bei ungültiger Bundle-ID `"happy_hour_1h"`, reale `RedeemShopItem`- & `RedeemShopBundle("gold_bait_10")`-Käufe inkl. Inventarbuchung, reale `cafe_order_completion`-Aufträge und `skill_node`-Writes mit vollständigen, ungekürzten CSV-Exporten. | `TestAP12EndToEndCareerAndVerification` (`reports/ap12/ap12_*.csv`, `ap12_export_manifest.json`) |

---

## 2. Exportierte AP12-Nachweise (`reports/ap12/`)

Letzter reproduzierbarer Testlauf (`Run-ID: AP12-20261230-184725`, `exported_at: 2026-12-30T18:48:02+01:00`):
- `reports/ap12/ap12_catches_full.csv`: **3.427** Fangzeilen (vollständig, ohne Zeilenkappung)
- `reports/ap12/ap12_daily_timeline_full.csv`: **240** Tages-Timeline-Zeilen (4 Spieler × 60 Tage)
- `reports/ap12/ap12_method_stats.csv`: **15** Methoden-Zeilen (getrennt nach Wurf, Biss, Kein Biss, Fehlbiss, Gehakt, Aussteiger, Schnurbruch, Gelandet, Trophies)
- `reports/ap12/ap12_shop_purchases.csv`: **8** reale Shop-/Bundle-Käufe (inkl. Inventarprüfung)
- `reports/ap12/ap12_cafe_completed.csv`: **12** abgeschlossene Café-Aufträge
- `reports/ap12/ap12_skill_nodes.csv`: **35** gesetzte Skillknoten in `skill_node`
- `reports/ap12/ap12_spinning_matrix.csv`: **6** Spinn-Szenarien (`48/48` Fänge pro Szenario)
- Isolierte Test-DB-Sicherung: `C:\Users\ennim\AppData\Local\Temp\ap12_e2e_4players.sqlite3`

---

## 3. Verifikation: Gesamttest, Vet, Build & Binaries

Alle Prüfungen liefen nach der letzten Codeänderung mit **Exit-Code 0**:

- `go test ./...`: **PASS (Exit 0)**
  - `rf4server/cmd/launcher`: `ok` (`215.674s`)
  - `rf4server/internal/admin`: `ok` (`15.320s`)
  - `rf4server/internal/gamehost`: `ok` (`11.411s`)
  - `rf4server/internal/gameserver`: `ok` (`309.162s`)
  - `rf4server/internal/metrics`: `ok` (`0.128s`)
  - alle übrigen Pakete mit Tests: `ok (cached)`
- `go vet ./...`: **PASS (Exit 0)**
- `go build ./...`: **PASS (Exit 0)**
- **Alle 5 Binaries neu gebaut (Exit 0):**
  - `bin\seed.exe`
  - `bin\gameserver.exe`
  - `bin\gateway.exe`
  - `bin\admin.exe`
  - `RF4_Launcher.exe` (gebaut mit `-ldflags "-H=windowsgui"`)

---

## 4. Trennung nach Prüfebenen (A / B / C)

- **Ebene A (Automatisierte Go-Unit- & Integrationstests):** Alle Paket-Tests in `go test ./...` inkl. `TestAP12SpotFinderMapAndMethodFilterParity`, `TestAP12LevelGiftsNoDuplicateEquipmentAndL1To50Plan`, `TestAP12SpinningRig16RealLuresCatchability`, `TestArbeitspaket1DailyQuests` und `TestAP12EndToEndCareerAndVerification` bestanden (`Exit 0`).
- **Ebene B (API-/DB-End-to-End-Verifikation):** Reale SQLite-Writes für Startsilber (`5000` Cents), Shop- & Bundle-Einlösung inkl. Admin-Queue-Drain in `item`, `cafe_order_completion` und `skill_node` in `TestAP12EndToEndCareerAndVerification` nachgewiesen.
- **Ebene C (Manuelle GUI-Prüfung im gestarteten `RF4_Launcher.exe` – noch durch Nutzer zu prüfen):**
  1. `RF4_Launcher.exe` starten, neuen Charakter anlegen und prüfen, ob Serverstart ohne `seed.exe`-Fehler durchläuft.
  2. Im Spot-Finder „Stippe“ wählen und prüfen, ob Kartenpunkte auf der Karte exakt mit der gefilterten Spotliste übereinstimmen.
  3. Level-Up-Geschenke bis L16+ im Spiel/Launcher prüfen (max. 3 Geschenke pro Level, keine doppelten Ruten/Rollen/Kescher).
  4. Im Punkte-Shop einen Artikel sowie `gold_bait_10` einlösen und den Zugang im Inventar prüfen.
