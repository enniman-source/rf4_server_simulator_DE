# AP6-Diagnose: Europäisches Nordmeer als vollständiges Gewässer modellieren

**Status:** Reine Diagnose, Datenabgleich und Korrekturvorschlag. Es wurden **keine** Änderungen an `static.sqlite3`, `fish_paint`, `spot_fish`, `loc_fish`, Fangwahrscheinlichkeiten, produktiven Köderregeln oder AP7 vorgenommen.

---

## 1. Warum betrachtete die bisherige Analyse nur 31 Positionen?
1. **`spot_fish` enthält nur 31 unterschiedliche Spot-Namen** (`挪威海`, insgesamt 160 Zeilen), die historische Einzel-Fangmeldungen abbilden — nicht die gesamte Karte.
2. **Die tatsächliche Seekarte (`sea_chart_marks.json` + `sea_chart_regions.png`, 2048×2048 Pixel, 4.4 km × 3.7 km)** enthält jedoch **52 offizielle Tiefenmarken über 45 unterschiedliche Tiefenstufen von 5 m bis 215 m**:
   `5, 9, 10, 11, 12, 13, 30, 34, 35, 38, 41, 43, 45, 48, 55, 58, 60, 66, 69, 70, 72, 75, 79, 80, 83, 86, 88, 90, 92, 97, 99, 100, 103, 108, 113, 115, 119, 120, 126, 160, 170, 180, 190, 200, 215 m`.
3. **36 von 45 Tiefenstufen** der Seekarte besitzen aktuell **keinen einzigen `spot_fish`-Eintrag** (dokumentiert in [northsea_chart_coverage_gaps.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_chart_coverage_gaps.csv)):
   - **Hafen / Flachwasser (`5, 9, 10, 11, 12, 13 m`):** 0 `spot_fish`-Einträge.
   - **Mittlere Bänke & Kanten (`35, 38, 43, 45, 48, 58, 60, 66, 69, 70, 72, 79, 83, 86, 88, 90, 92, 97, 99, 100, 103, 108, 113, 115 m`):** 0 `spot_fish`-Einträge.
   - **Tiefe Löcher / Rinnen (`126, 160, 180, 190, 200, 215 m`):** 0 `spot_fish`-Einträge.
4. **29 von 57 Fischarten in `fish_paint`** besitzen `0` Koordinaten (`zone_fixed_points_json=[]`), während die übrigen 28 Arten insgesamt **214** nicht-dormante Koordinaten besitzen.

---

## 2. Abgleich Datenbank vs. RF4-Spots.de (56 Arten & 30 Spots)
- **Fischarten:** `RF4-Spots.de` listet **56** Nordmeer-Arten; `loc_fish` und `fish_paint` (`挪威海`) enthalten **alle 57** Arten (vollständige Abdeckung in `fish_def` / `loc_fish` / `fish_paint` / `companion_bait_fish` / `fishing_bait_rules.txt`). Es fehlen keine Arten im Katalog; die Lücke liegt ausschließlich in den **fehlenden Koordinaten in `fish_paint` (29 Arten)** und der **unvollständigen Spot-Abdeckung in `spot_fish` (nur 9 von 45 Kartentiefen)**.
- **Externe Daten vs. Projekt-Datenbank:**
  - *Veröffentlichte Community-Empfehlungen (`rf4-spots.de`, `rf4game.com`, `steamcommunity.com`):* ~30 Spots rund um Hafen/Hafeneinfahrt und äußere Bänke (`30, 34, 41, 55, 75, 80, 100–144, 170 m`); Pilker/Lurker/Quicker/Gummimax/Stor Fisk und Naturköder (Fischfetzen, Seeringelwurm, Kalmar) für Dorsch, Köhler, Lumb, Heilbutt, Rotbarsch, Seewolf.
  - *Projekt-Datenbank (`sea_chart_marks.json`, `spot_fish`, `fish_paint`):* Liefert die exakten 52 Weltkoordinaten `(World_X, World_Z)` für alle 45 Tiefenstufen (`5–215 m`), aufgeteilt nach Strukturtypen in [northsea_full_map_matrix.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_full_map_matrix.csv).

---

## 3. Vollständige Positions-/Tiefen-/Arten-Matrix & Lückenübersicht
- [northsea_full_map_matrix.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_full_map_matrix.csv) — Alle **52** offiziellen Seekarten-Positionen (`5 m` bis `215 m`) mit `World_X`, `World_Z`, Strukturtyp, `spot_fish`-Arten, typischem Grundrauschen, seltenen Arten, Methoden, Montagen und Datenherkunft.
- [northsea_chart_coverage_gaps.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_chart_coverage_gaps.csv) — Alle **45** Tiefenstufen (`9` belegt, `36` ohne `spot_fish`-Eintrag).

---

## 4. Konkreter Korrekturvorschlag (wartet auf Freigabe)
1. **Spot Finder (`cmd/launcher/spots.go` – `loadMarineBanks`):**
   - Statt nur 11 numerischer `spot_fish`-Einträge sollen alle **realen Strukturzonen aus `sea_chart_marks.json`** (Hafen/Flachwasser `5–13 m`, Bänke `30–55 m`, Kanten `58–115 m`, tiefe Löcher/Rinnen `119–215 m`) sowie die eindeutig belegten `spot_fish`-Bänke (`30, 34, 41, 55, 75, 80, 120, 170 m` inkl. `30m-Bank..41m-Bank`) mit ihren jeweiligen Tiefenbereichen, Grundrauschen-Arten und tiefen Zielfischen abgebildet werden.
2. **Gameserver-Grundrauschen (`internal/gameserver/fish_bite_environment.go` / `static.sqlite3`):**
   - Im Gameserver sorgt die Tiefen-/Temperatur- und `fish_paint`-/`zone_pref_depth`-Logik bereits dafür, dass an `sea_chart_marks`-Tiefen ein natürliches Grundrauschen (21–29 Arten je 50 Würfe) beißt — **ohne** dass künstliche Artenquoten nötig sind.
   - Optional (nur nach deiner Freigabe): Die **29 `fish_paint`-Arten mit `[]`** in `static.sqlite3` mit ihren realen `sea_chart_marks`-Bankkoordinaten (passend zu `zone_pref_depth` und `spot_fish`) vervollständigen, damit auch räumliche Punkt-Checks im Gameserver & Spot Finder für alle 57 Arten konsistent sind.
