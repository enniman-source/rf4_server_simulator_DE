# AP14 – Diagnosebericht & Korrekturvorschlag: Nordmeer 34-m-Bank & Trolling-Tiefenmodell

**Datum:** 2026-12-31  
**Status:** Reine Ursachenanalyse & reproduzierbare Diagnosetests (`internal/gameserver/ap14_audit_test.go`) — **keine Änderungen an produktiven Fischdaten, Fangwahrscheinlichkeiten oder Balancewerten**.

---

## TEIL A – 34-m-Bank (`挪威海`, `guideSpot=34`)

### 1. Rekonstruktion & Standort-Nachweis
- **Gewässer:** Europäisches Nordmeer (`loc="挪威海"`, `level="level_012_north_sea"` / `"level_016_sea"`).
- **Kartenmarkierung (`assets/sea_chart_marks.json`):** `depth=34 m` bei Pixel `(u=968, v=1331)` → Weltkoordinate **`x=2342.1, z=-275.4`**.
- **Bestand laut `rf4stat_sea_bank_fish` (`loc='挪威海', spot='34'`):** `15` Arten (`690` Referenzeinträge, u. a. `s_saurus`, `zoarces_v`, `atl_cod`, `atl_herring`, `piksha`, `makrel`, `coalfish`, `turbot`, `pollachius`, `sea_kambala`, `lh_kambala`, `m_scorpius`, `katran`, `merlang`).
- **Logs (`logs/gameserver.log`):** In den aktuellen Server-Logs (`09:12`–`12:57`) war keine aktive Nordmeer-Session protokolliert (`gameserver.log` enthält nur den Profil-Snapshot um `09:22:23` mit ausgerüsteten Meeresruten `rig_type=50`, `51`, `53` sowie `rig_type=5`). Die Ursache wurde daher über reproduzierbare Tests direkt gegen die aktive Server-Logik (`bite_mode=realistic`, `marine_layer_enabled=1`, `fish_bait_rules_enabled=1`) nachgestellt.

### 2. Reproduzierbare Vergleichstests (`TestAP14_PartA_34mBankVsComparison`)

| Bank | Montage / Setup | `gateP` | `marineP` | Treffer / 60 | Ausschlussgrund / Befund |
|---|---|---:|---:|---:|---|
| **34m-Bank** (`x=2342.1, z=-275.4`) | `Pilker(50)@bottom` (`pilkerlures_2667`, `MarineLayer=0.93`) | `1.000` | `0.930` | **60 / 60** | `sea_kambala:10, coalfish:9, m_scorpius:7, turbot:5, merlang:5, ...` |
| **34m-Bank** | `Pilker(50)@fresh(0.05)` (`MarineLayer=0.05`) | `1.000` | **`0.050`** | 60 / 60 *(im Roll)* | **95 % der Timer-Runden verworfen**, bevor `rollFish` läuft (`makrel:59, merlang:1`) |
| **34m-Bank** | `MarineJig(51)@bottom` (`softplastic_m_1953 + okt_21089_3`) | `1.000` | **`0.465`** | **60 / 60** | `marineP` durch `baitCount=2` halbiert |
| **34m-Bank** | `MarineBottom(55)@bottom` (`fish_pieces`) | `1.000` | `0.930` | **60 / 60** | `sea_kambala:35, coalfish:11, m_zubatka:7, hippoglos_p:4` |
| **34m-Bank** | **`TrollingLure(5)@shad`** (`shad_2571`, `lureAction="trolling"`) | `1.000` | `1.000` | **0 / 60** | **`100 %` geblockt durch `饵料规则（strict）`** |
| **55m-Bank** (`x=3710.5, z=-25.4`) | identische 5 Setups | `1.000` | `0.050–1.000` | 60 / 60 *(50/51/55)* · **0 / 60 *(5)*** | gleiches Verhalten (`TrollingLure(5)` 0/60 `饵料规则（strict）`) |
| **80m-Bank** (`x=3281.6, z=-925.4`) | identische 5 Setups | `1.000` | `0.050–1.000` | 60 / 60 *(50/51/55)* · **0 / 60 *(5)*** | gleiches Verhalten (`TrollingLure(5)` 0/60 `饵料规则（strict）`) |

### 3. Ursachen für „~10 Minuten ohne Biss“ an der 34-m-Bank
1. **Harte Ködersperre bei Süßwasser-/Trolling-Wobblern (`rig_type=5`, z. B. `shad_2571`):**
   - Läuft auf dem Nordmeer sofort in **`饵料规则（strict）` → `0 / 60` Fische**.
2. **Starke Biss-Drosselung durch `marine_layer_enabled = 1` (`marineLayerBiteProbability`):**
   - Bei `rig_type = 50..60` wird die Bisswahrscheinlichkeit pro Runde mit `st.MarineLayer` (`0.05` an der Oberfläche bis `0.93` am Grund) multipliziert **und zusätzlich durch `baitCount` geteilt** (`marine_layer.go:88`).
   - Bei einer 3- oder 4-Haken-Montage im Mittelwasser (`MarineLayer = 0.05..0.20`) sinkt `marineP` auf **`1,25 % – 6,6 %`** pro Timer-Runde — über 10 Minuten entstehen so leicht lange Nullrunden.
3. **Unterscheidung Bank vs. Setup:**
   - Die **34-m-Bank selbst (`guideSpot=34`) ist funktionsfähig** (bei `MarineLayer=0.93` und zugelassenen Meeresködern 60/60 Treffer in `rollFishFromDBWithRules`), reagiert aber genauso empfindlich auf `饵料规则（strict）` und niedrige `marineP` wie die 55-m- und 80-m-Bank.

---

## TEIL B – Trolling-Tiefenmodell (`5, 12, 20, 35, 70, 80 m` in `34–300 m` Wasser)

### 1. Beobachtete Tiefenmatrix (`TestAP14_PartB_TrollingDepthMatrix`)

| Wassertiefe | Eingestellt (`17/12`) | `rig=5` ohne `f1` (`effectiveBaitDepthCM`) | `rig=5` mit `14/7 f1` (`LureDepthCM` / `layer`) | `rig=50` ohne `f1` (`marineCatchDepthCM`) |
|---:|---:|---:|---:|---:|
| `34 m` | `5 m` | **`310 cm`** | `500 cm` (`layer=0.147`) | `500 cm` (`marineL=0.50`) |
| `34 m` | `12 m` | **`310 cm`** | `1200 cm` (`layer=0.353`) | `1200 cm` (`marineL=0.50`) |
| `34 m` | `20 m` | **`310 cm`** | `2000 cm` (`layer=0.588`) | `2000 cm` (`marineL=0.50`) |
| `34 m` | `35 m` | **`310 cm`** | `3500 cm` (`layer=1.000`) | `3500 cm` (`marineL=0.50`) |
| `34 m` | `70 m` | **`310 cm`** | `3580 cm` (`layer=1.000`, Clamp `34*1.05+0.1`) | `7000 cm` (`marineL=0.50`) |
| `34 m` | `80 m` | **`310 cm`** | `3580 cm` (`layer=1.000`, Clamp `34*1.05+0.1`) | `8000 cm` (`marineL=0.50`) |
| `300 m` | `5..80 m` | **`310 cm`** | `500..8000 cm` (`layer=0.017..0.267`) | `500..8000 cm` (`marineL=0.50`) |

### 2. Konkrete Fehler & Verwechslungen im Tiefenfluss
1. **`rig_type=5` (`rigTypeLureFamily`) ignoriert `17/12` (`st.DepthCM`) komplett (`fishing.go:220-237`):**
   - Fehlt `14/7 f1` (`LureDepthCM == 0`), fällt `effectiveBaitDepthCMLocked` auf `LureLayer * 500` oder `LureDive * 500` zurück (`310 cm` bzw. `250 cm` Default) — die vom Spieler eingestellte Tiefe wird ignoriert.
2. **Skalen-Kollision in `fishLureWeight` (`fish_bite_environment.go:344, 835`):**
   - `lure.DiveDepth` wird fest über `lureLayerFullScaleM = 5.0 m` (`designM / 5.0`) normiert (`crank_2603` mit `designM=2.0 m` → `0.400`, jeder Tiefläufer `>= 5 m` → `1.000`).
   - `targetLayer` (`lureLayerFromDepth`) wird dagegen über `-y / waterDepthM` normiert (bei `35 m` in `300 m` Wasser = `0.117`).
   - `fishLureWeight` bildet `math.Abs(targetLayer - diveDepth)` und vergleicht damit eine **`300 m`-Wasserquote** direkt mit einer **`5 m`-Vollskala**.
3. **`rig=50..60` trennt `DepthCM` (`17/12`) von `MarineLayer` (`fish_hunt.go:341`):**
   - `marineDepthMatch` und `fishWaterConditions` lesen für `rig 50..60` ausschließlich `c.marineLayer` (`0.05..0.93`), unabhängig davon, ob der Spieler per `17/12` `5 m`, `35 m` oder `80 m` eingestellt hat.
4. **Hashed `spotEnv.DepthM` im Nordmeer (`fish_bite_environment.go:177`):**
   - `fishSpotEnvironmentFor` erzeugt eine gehashte Pseudotiefe `18 + h*210 m` statt der realen Seekartentiefe (`seaGuideSpotForPoint`).

---

## Korrekturvorschlag (noch NICHT umgesetzt — wartet auf Freigabe)

1. **Trolling- & Kunstköder-Tiefenmodell sauber trennen:**
   - In `effectiveBaitDepthCMLocked` (`fishing.go`): Wenn `LureDepthCM == 0`, für Trolling/Lure optional `st.DepthCM` (`17/12`) respektieren, bevor auf `LureDive * 500` zurückgefallen wird.
   - In `fishLureWeight` (`fish_bite_environment.go`): Auf Tiefwasser-Maps (`waterDepthM > 15 m` / Nordmeer) oder beim Trolling `diveDepth` und `targetLayer` nicht über eine `5 m`-Skala gegen `-y / waterDepthM` vergleichen, sondern in realen Metern (`designM` bzw. `depthCM/100` vs. reale Lauftiefe) bzw. bei `marineLayerKnown` `marineLayer` konsistent verwenden.
2. **Marine-Bisswahrscheinlichkeit bei Mehrhaken-Montagen (`marine_layer.go:88`):**
   - Prüfen, ob `marineLayerBiteProbability` den Faktor `1 / baitCount` abschwächen oder entfernen soll, da `1.25 %–5 %` im Mittelwasser bei Pilker/Beifänger-Montagen sonst zu langen Nullrunden führt.
3. **Echte Kartentiefe für `spotEnv.DepthM` im Nordmeer:**
   - Wenn `seaGuideSpotForPoint(x, z) > 0`, diese echte Kartentiefe (z. B. `34 m`) statt `18 + h*210 m` verwenden.

Ich stoppe hier gemäß Auftrag und warte auf deine Freigabe, welche dieser Korrekturen wir umsetzen sollen.
