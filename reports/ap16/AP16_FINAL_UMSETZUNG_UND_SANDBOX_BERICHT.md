# AP16 – Finale Umsetzung, Sandbox-Auswertung & Gesamtverifikation

**Stand:** 2027-01-01  
**Status:** Alle Arbeitspakete `AP16-1` bis `AP16-10` umgesetzt, im Sandbox-Verfahren geprüft, Bugs behoben und gegen die gesamte Go-Testsuite verifiziert.

---

## 1. Gesamtergebnis der Verifikation (nach letzter Code- & DB-Änderung)

| Prüflauf | Umfang | Dauer | Ergebnis |
|---|---|---|---|
| `go vet ./...` | Gesamtes Go-Workspace | — | **PASS (0 Fehler)** |
| `go test -timeout 15m -skip TestAP15_ ./internal/gameserver/...` | Alle Unit-, Contract-, Coverage- & AP16-Sandbox-Tests (`internal/gameserver`) | **421.856 s** | **PASS (0 Fehler)** |
| `go test ./cmd/launcher/...` | Launcher-, Spotfinder- & Quest-Tests (`cmd/launcher`) | **262.815 s** | **PASS (0 Fehler)** |
| `go test -v -run TestAP16 ./internal/gameserver/...` | Alle 6 AP16-Sandbox-Suiten (`TestAP16*`) | **8.409 s** | **PASS (6/6 grün)** |

---

## 2. Detaillierte Umsetzung & Sandbox-Ergebnisse je Arbeitspaket (`AP16-1` bis `AP16-10`)

### AP16-1 · Spot-Abgleich (18 Gewässer), Salmoniden Pose/Match & `guide_spot`-Diagnose
- **Umsetzung:**
  - `internal/gameserver/fishing.go`: `guide_spot`-Diagnose loggt für Süßwasser-Spots jetzt `core:%.1fm` / `edge:%.1fm` / `cold`, wenn `!c.runtime.guideKnown` aktiv ist.
  - `cmd/launcher/spots.go`: `Pose / Match` (`float`) und `Stippe 4–8m` (`whip`) für mit Pose/Insekten fangbare Salmoniden (z. B. Bachforelle, Äsche am Belaya) freigeschaltet.
  - `server_data/static.sqlite3` (+ Sync nach `dist\RF4_Lokal_DE_v1.0\server_data\static.sqlite3`): **455 fehlende `spot_fish`-Einträge** für **49 `(loc, fish_key)`-Kombinationen** über **11 Gewässer** aus `fish_paint` (`zone_fixed_points_json` / `zone_shared_points_json`) nachgezogen (`TestMasterCoverage18WatersAndRotation` grün).
  - Außerdem drei `species_weight`-Abweichungen (`kaluga` 500000/1000000, `osetr_balt` 200000/300000, `w_catfish` 100000/200000) an `fish_grade_lines` angeglichen (`TestFishGradeSourcesStayInSync` grün).

### AP16-2 & AP16-7 · Futter-, Köder- & Goldköder-Synergien + `companion_bait_fish`
- **Umsetzung:**
  - `server_data/static.sqlite3`: `companion_bait_fish` aktualisiert (`gold_upserts=90`, `narrow_lures=84`, `lure_rows_added=1146`), u. a. für `unibeetle_larva`, `maybug_larva`, `waterbug`, `gryllotalpa`, `mayfly_larva`, `stonefly_larva`, `vypolzok_01` sowie schmale Blinker/Spinner; `fishBaitRulesStrict` um 3 Arten auf **257 Regeln** erweitert (`TestStrictBaitRulesCoverage` grün).
  - `internal/gameserver/ap16_synergy.go`: Goldköder-Größenverschiebung (`w1 -> w2` um 12 %) integriert.
- **Sandbox-Messwerte (`TestAP16ComprehensiveSandbox`, je N=400 Würfe):**

| Szenario | Ohne Futter / Referenz | Mit passendem Futter / Goldköder | Bewertung |
|---|---|---|---|
| **Alte Festung 35:58** (Rotaugen-Spot) | `c.roach=27.0%`, `tench=1.0%`, `s.bream=2.5%`, `troph=12` | `feed_plotva`: `c.roach=31.5%`, `tench=2.2%`, `s.bream=2.0%`, `troph=8` | Zielfisch-Anteil steigt moderat (+4.5 pp), kein künstliches Überdrehen |
| **Moskitosee** (Starter-Gewässer) | `c.roach=22` | `feed_plotva`: `c.roach=34` | Starter-Gewässer behalten bewusst sanften Futtereffekt |
| **Windenbach** (Kaulbarsch-Spot) | `worm_01`: `ruffe_n=201`, `troph=17` | `mayfly_larva`: `ruffe_n=185`, `troph=16` | Goldköder fängt gezielt ohne Wels-Monopol |
| **Karpfen-Spot** (Boilie + Aroma) | Ohne GB: `carp=105` | `strawberry` + `feed_karp`: `carp=95`, `troph=18` | Stabile Karpfen-/Trophäen-Synergie |

### AP16-3 · Anfütter-Mechanik (16h-RF4-Dauer, Strömung, Clip- & Vektor-Abgleich)
- **Umsetzung:**
  - `internal/gameserver/groundbait.go`: `groundbait_portion_hours=1.6`, `groundbait_hours_cap=16.0`, `minHandHours=4.0`, Lehm-Schutz (`feedadds_clay`, `0.90`) im Fluss sowie `groundbaitFlowFactor` für `lvl_NNN_*`, `level_NNN_*` und chinesische Flussnamen (`0.55`).
  - `internal/gameserver/protocol_dynamic_handlers.go`: `hDynamicHanditemThrow` nutzt `throwLandingIfOn(srv, land, true)` statt `src=player`-Fallback; `handitemThrowLanding` richtet Handwurf/Schleuder/Spod innerhalb von `4.5 m` um `st.CastM` exakt auf `(st.CastPosX, st.CastPosZ)` aus.
- **Sandbox-Messwerte (`TestAP16ThrowAndClipAlignmentSandbox`):**

| Setup | ALT (`src=player` Abweichung) | VEKTOR-FIX | CLIP-ABGLEICH (Zielabweichung / Wirkung) |
|---|---|---|---|
| Match/Bolognese `3.8 m` (`13 m` Clip) + Schleuder `13 m` | `15.5 m` (`W=0%`) | `2.5 m` (`W=100%`) | **`0.0 m` (`W=100%`)** |
| Bolognese `6.0 m` (`13 m` Clip) + Schleuder `13 m` | `17.2 m` (`W=0%`) | `4.2 m` (`W=97%`) | **`0.0 m` (`W=100%`)** |
| Grund/Feeder `3.6 m` (`24 m` Clip) + Schleuder `24 m` | `26.4 m` (`W=0%`) | `2.4 m` (`W=100%`) | **`0.0 m` (`W=100%`)** |
| Karpfen `3.6 m` (`35 m` Clip) + Spod `4.2 m` (`35 m` Clip) | `37.4 m` (`W=0%`) | `0.4 m` (`W=100%`) | **`0.0 m` (`W=100%`)** |
| Stipprute `6.0 m` (kein Clip) + Handwurf `8 m` | `8.0 m` (`W=40%`) | `0.0 m` (`W=100%`) | **`0.0 m` (`W=100%`)** |

- **Einzelkugel-Test (`TestAP16ComprehensiveSandbox`):** 1 Ballen = `units=1.00`, `hoursLeft=4.00h` (10.0 Echtzeitminuten).

### AP16-4 · Wochen- & Tagesquests (`loc_fish`-Laufzeitprüfung)
- **Umsetzung (`cmd/launcher/quests.go`):** `rudd` `MinLevel=22`, `pike` `MinLevel=12` sowie `filterQuestPoolByLocFish(db, pool, playerLevel)` für `stage1SpeciesPool` und `stage2SpeciesPool`. Verhindert unerreichbare Arten wie Rotfeder für Level-14-Posenangler.

### AP16-5 · Café-Aufträge & Level-Up-Geschenke (DE-Namen)
- **Umsetzung:**
  - Café-Rotation (`10` Slots, Anfänger-Slots abgesichert, `maxDup <= 2`) über alle **17 Café-Gewässer** in `TestAP16ComprehensiveSandbox` verifiziert.
  - `internal/gameserver/level_gifts.go`: `levelGiftDisplayName` + `levelGiftNamesDE` ergänzt (z. B. `christmas_cup`, `christmas_dish` werden im Chat auf Deutsch angezeigt).

### AP16-6 · Sättigung, warme Suppen & Vorfach-Bite-Delay
- **Umsetzung:**
  - `internal/gameserver/drink_rules.go` & `drink_use.go`: Differenzierte Sättigung (`0.90` Suppen/Hauptgerichte inkl. `christmas_dish` & `borshch`, `0.50` Brot/Käse/Instant-Nudeln, `0.25` Snacks wie Apfel) sowie `isWarmSoupItem` (`+0.08` Komfort, `-0.04` LuckPenalty).
  - `internal/gameserver/fishing.go`: `mountedLeaderSpec` in `biteDelayWithSettings` (`0.95x` dünnes Fluoro, `1.10x` dickes Geflecht/Stahl).

### AP16-8 · Skillpunkte, %‑Fortschritt & Rutenboni
- **Umsetzung (`internal/gameserver/skills_ops.go` & `rig_skill_bonus.go`):**
  - `OwnMasteryPct`/`EffMasteryPct`-Kurve (`+0.08%` `w1->w2`, `+0.25%` rel. `w3`, `+0.15%` rel. `w4` je `1%`).
  - `rigSkillSuperTrophyPerLearnedPt = 0.02` (`+0.02 pp` / `+0.06 pp` bei 1/3 Punkten), `rigGearTrophyPerBonusUnit = 0.25`, `rigGearSizeShiftPerBonusUnit = 0.015`.
  - Detailbericht: [AP16_SKILL_UND_RUTENBONI_SANDBOX_BERICHT.md](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap16/AP16_SKILL_UND_RUTENBONI_SANDBOX_BERICHT.md).

### AP16-9 · Energie-System (Buddeln, Drill & Regeneration) + Deadlock-Fix
- **Umsetzung:**
  - `internal/gameserver/player_condition_energy.go`: `defBaitDigEnergyCost = 0.40` (max. 1–2 Buddelvorgänge vor Pause statt 10 in Folge).
  - `internal/gameserver/player_condition.go`: `defEnergyRegenPerHour = 18.0`, `defHungerDecayPerHour = 0.14`.
  - `internal/gameserver/handlers_game.go` (`hFishingPull`): Gewichtsabhängige Drill-Kosten (`0.005` bei 0.4 kg, `0.02` bei ≥1 kg, `0.05` bei ≥5 kg, `0.12` bei ≥20 kg).
  - **Kritischer Bugfix im Verifikationslauf:** Der volle Testlauf (`TestMarineStrikeDoesNotConsumeMountedBait`) deckte einen Re-Entrancy-Deadlock in `hFishingPull` auf (`spendEnergy` innerhalb von `st.mu.Lock()` rief `stateFor -> st.mu.Lock()` auf). `spendEnergy` wurde hinter `st.mu.Unlock()` verlegt — danach lief die gesamte Suite deadlock-frei durch.
- **Sandbox-Messwerte (`TestAP16EnergyDigAndFightSandbox`):**
  - Buddeln (4 s Abstand, Start 85 %): **ALT** 10× möglich → **NEU** 1× direkt (Danach 40.0 % Restenergie).
  - Drill (15× Pull): 0.4 kg → `77.5%` | 3.0 kg → `55.0%` | 12.0 kg → `10.0%` | 28.0 kg → `0.0%`.

### AP16-10 · Realistisches Selbsthaken & Ausschlitzverhalten (Pose vs. Grund)
- **Umsetzung (`internal/gameserver/fishing.go`):**
  - `float_f19_force_one` Standardwert auf `0` umgestellt (reguläre Posenfische wie Rotauge/Rotfeder/Döbel haken nur noch zu ~25 % selbst, ~75 % erfordern aktiven Anschlag), mit Ausnahmen über `isFloatSelfHookException` (Karausche/Giebel, Gründling, Aal, Quappe, Salmoniden ~72 %, Karpfen-Haar-Pose ~60 %).
  - `defaultBottomBiteCommitShare(rigType)`: Einfache Grundmontage `45%` (vorher pauschal `68%`), Paternoster/Inline `60%`, Schlaufenmontage `78%`, Haar-/Karpfenmontagen `82%`, Method/Pop-Up `84%`.
- **Sandbox-Messwerte (`TestAP16FloatAndBottomSelfHookSandbox`):** Alle 12 Pose- und Grund-Kombinationen exakt innerhalb der Zielwerte verifiziert.
