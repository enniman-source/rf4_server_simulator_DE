# AP15 – Gewässer 7: Bärensee (`level_007_grass_lake`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Bärensee) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_07_baerensee_karriere_summary.csv`, `ap15_07_baerensee_setups.csv`, `ap15_07_baerensee_species_ehrenfischer.csv`, `ap15_07_baerensee_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 18

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 129 | 1545 | 450053 | 15566.06 | 334.00 | **15732.06** | 9/9 passend (L2-L18) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 98 | 1173 | 450174 | 13752.45 | 233.64 | **14018.81** | 9/9 passend (L2-L18) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 83 | 994 | 450642 | 16364.18 | 1424.10 | **15440.08** | 9/9 passend (L2-L18) |
| `Career_Grund_Prem` | Windenbach (3 Gew.) | Ja | 44 | 526 | 452179 | 13207.45 | 1197.45 | **12510.00** | 9/9 passend (L2-L18) |
| `Career_Spin_NoPrem` | Windenbach (3 Gew.) | Nein | 23 | 275 | 451220 | 11312.52 | 794.80 | **11017.72** | 9/9 passend (L2-L18) |
| `Career_Spin_Prem` | Windenbach (3 Gew.) | Ja | 29 | 345 | 451246 | 10609.90 | 715.32 | **10394.58** | 9/9 passend (L2-L18) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 73 | 872 | 451132 | 15895.18 | 1391.50 | **15003.68** | 9/9 passend (L2-L18) |
| `Career_Allround_Prem` | Moskitosee (3 Gew.) | Ja | 37 | 442 | 450252 | 9525.44 | 1200.87 | **8824.57** | 9/9 passend (L2-L18) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Bärensee

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 18 | Nein | 400 | 382 | 18 (4.5%) | 22 | 0 | 360 | 19 | 32 (0) | 3999.61 | 0.00 | 0.00 | 1510.70 | **2488.91** | 1628.8 |
| `Career_Pose_Prem` | Karriere | 18 | Ja | 400 | 384 | 16 (4.0%) | 17 | 0 | 367 | 19 | 31 (2) | 6805.90 | 0.00 | 0.00 | 1363.14 | **5442.76** | 2309.5 |
| `Career_Grund_NoPrem` | Karriere | 18 | Nein | 400 | 376 | 24 (6.0%) | 22 | 0 | 354 | 15 | 33 (5) | 6867.71 | 0.00 | 0.00 | 3933.36 | **2934.35** | 3487.8 |
| `Career_Grund_Prem` | Karriere | 18 | Ja | 400 | 378 | 22 (5.5%) | 20 | 0 | 358 | 18 | 26 (1) | 7540.08 | 0.00 | 0.00 | 3542.88 | **3997.20** | 5059.3 |
| `Career_Spin_NoPrem` | Karriere | 18 | Nein | 400 | 381 | 19 (4.8%) | 22 | 0 | 359 | 5 | 35 (0) | 8128.95 | 0.00 | 0.00 | 900.46 | **7228.49** | 1848.1 |
| `Career_Spin_Prem` | Karriere | 18 | Ja | 400 | 384 | 16 (4.0%) | 31 | 0 | 353 | 5 | 33 (1) | 11150.85 | 0.00 | 0.00 | 809.11 | **10341.74** | 2824.2 |
| `Career_Allround_NoPrem` | Karriere | 18 | Nein | 400 | 384 | 16 (4.0%) | 21 | 0 | 363 | 22 | 36 (1) | 7028.23 | 0.00 | 0.00 | 4447.27 | **2580.96** | 2463.4 |
| `Career_Allround_Prem` | Karriere | 18 | Ja | 400 | 389 | 11 (2.8%) | 21 | 0 | 368 | 21 | 33 (2) | 7568.59 | 0.00 | 0.00 | 4004.94 | **3563.65** | 3660.7 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 309 | 91 (22.8%) | 16 | 0 | 293 | 15 | 17 (2) | 5477.34 | 0.00 | 0.00 | 5135.24 | **342.10** | 2772.6 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 301 | 99 (24.8%) | 11 | 0 | 290 | 14 | 32 (2) | 8151.63 | 0.00 | 0.00 | 4622.85 | **3528.78** | 4391.1 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 307 | 93 (23.2%) | 5 | 0 | 302 | 13 | 28 (4) | 9519.59 | 0.00 | 0.00 | 14260.35 | **-4740.76** | 4753.0 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 309 | 91 (22.8%) | 8 | 0 | 301 | 13 | 32 (2) | 11120.69 | 0.00 | 0.00 | 12836.02 | **-1715.33** | 6852.3 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 389 | 11 (2.8%) | 21 | 0 | 368 | 5 | 30 (1) | 7997.55 | 0.00 | 0.00 | 4208.36 | **3789.19** | 2242.9 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 385 | 15 (3.8%) | 23 | 0 | 362 | 5 | 35 (1) | 10274.72 | 0.00 | 0.00 | 3785.79 | **6488.93** | 3211.3 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 341 | 59 (14.8%) | 12 | 0 | 329 | 18 | 30 (0) | 7298.52 | 0.00 | 0.00 | 21193.32 | **-13894.80** | 3163.0 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 334 | 66 (16.5%) | 11 | 0 | 323 | 16 | 27 (2) | 9857.11 | 0.00 | 0.00 | 19073.68 | **-9216.57** | 4389.0 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `91.06 S.` vs. **Mit Premium:** `2803.89 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 18 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 14 | 25 | 361 | 30 | 1.726 kg | 4847.16 |
| Lvl 18 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 20 | 14 | 366 | 33 | 2.108 kg | 5958.35 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 96 | 14 | 290 | 27 | 4.832 kg | 7986.40 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 94 | 13 | 293 | 22 | 4.210 kg | 5642.57 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 18 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 19 | 19 | 362 | 36 | 4.669 kg | 7514.85 |
| Lvl 18 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 27 | 23 | 350 | 23 | 4.227 kg | 6892.94 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 267 | 63 | 4 | 200 | 17 | 7.401 kg | 6800.70 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 62 | 4 | 200 | 20 | 6.842 kg | 6650.92 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 59 | 5 | 203 | 23 | 7.492 kg | 7188.66 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 18 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 18 | 22 | 360 | 39 | 2.463 kg | 10544.17 |
| Lvl 18 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 17 | 31 | 352 | 29 | 2.217 kg | 8735.63 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 4 | 12 | 184 | 15 | 3.001 kg | 4700.43 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 200 | 6 | 8 | 186 | 21 | 2.424 kg | 4936.06 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 8 | 12 | 180 | 15 | 2.456 kg | 3969.48 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 8 | 12 | 180 | 14 | 2.957 kg | 4666.30 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 18 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 8 | 119 | 6 | 1.849 kg | 1372.42 |
| Lvl 18 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 4 | 7 | 121 | 16 | 5.778 kg | 3219.72 |
| Lvl 18 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 2 | 7 | 124 | 18 | 4.841 kg | 3560.54 |
| Lvl 18 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 5 | 8 | 122 | 6 | 1.946 kg | 1818.18 |
| Lvl 18 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 6 | 8 | 121 | 12 | 2.235 kg | 3058.31 |
| Lvl 18 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 5 | 4 | 124 | 11 | 1.610 kg | 1567.65 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 25 | 3 | 62 | 4 | 4.134 kg | 1113.42 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 90 | 7 | 5 | 78 | 7 | 3.299 kg | 2740.60 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 90 | 4 | 2 | 84 | 11 | 2.994 kg | 3260.96 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 88 | 21 | 2 | 65 | 6 | 6.550 kg | 1546.69 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 23 | 2 | 64 | 4 | 3.155 kg | 848.04 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 19 | 0 | 69 | 7 | 5.986 kg | 1517.69 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 22 | 1 | 65 | 8 | 8.538 kg | 2509.33 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 89 | 1 | 1 | 87 | 6 | 2.951 kg | 2208.13 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 88 | 3 | 7 | 78 | 4 | 2.462 kg | 1410.77 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer).

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Bärensee)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Schwarzer Amur (`b_carp`) | **Ja** | Ja | 3 | 8 | 2 (0) | 0 / 1000 (0.00%) | boils_cb_bg20 (5) | 50:66 (3) | ✅ Machbar |
| 2 | Karausche (`c.carp`) | **Ja** | Ja | 246 | 122 | 36 (1) | 48 / 1000 (12.50%) | Maiskörner (197) | 253:139 (15) | ✅ Machbar |
| 3 | Barbe (`c_barbel`) | **Ja** | Ja | 91 | 107 | 13 (2) | 10 / 1000 (0.00%) | boils_cb_bg20 (56) | 41:60 (17) | ✅ Machbar |
| 4 | Laube (`c_bleak`) | **Ja** | Ja | 17 | 0 | 1 (0) | 5 / 1000 (0.00%) | Graupenbrei (13) | 262:162 (2) | ✅ Machbar (L12) |
| 5 | Schuppenkarpfen (`carp`) | **Ja** | Ja | 157 | 223 | 31 (3) | 27 / 1000 (18.52%) | Käsewürfel (114) | 53:40 (15) | ✅ Machbar |
| 6 | Giebel (`crucian`) | **Ja** | Ja | 219 | 132 | 34 (2) | 43 / 1000 (9.30%) | Maiskörner (191) | 202:244 (11) | ✅ Machbar |
| 7 | Weißer Amur (`g_carp`) | **Ja** | Ja | 103 | 167 | 27 (3) | 11 / 1000 (18.18%) | boils_cb_bg20 (85) | 388:372 (11) | ✅ Machbar |
| 8 | Goldschleie (`g_tench`) | **Ja** | Ja | 6 | 3 | 1 (0) | 0 / 1000 (0.00%) | Käsewürfel (4) | 55:63 (2) | ✅ Machbar (L12) |
| 9 | Spiegelkarpfen (`m_carp`) | **Ja** | Ja | 118 | 193 | 36 (3) | 45 / 1000 (11.11%) | Maiskörner (94) | 59:28 (11) | ✅ Machbar |
| 10 | Lederkarpfen (`n_carp`) | **Ja** | Ja | 46 | 86 | 11 (1) | 13 / 1000 (7.69%) | boils_cb_bg20 (41) | 236:90 (7) | ✅ Machbar |
| 11 | Güster (`s.bream`) | **Ja** | Ja | 195 | 109 | 27 (2) | 48 / 1000 (12.50%) | Käsewürfel (167) | 50:66 (11) | ✅ Machbar |
| 12 | Schleie (`tench`) | **Ja** | Ja | 3 | 6 | 0 (0) | 66 / 1000 (13.64%) | Käsewürfel (3) | Loch_5m_Mitte_55_33 (9) | ⚠️ 0 Trophies |
| 13 | Albino-Barbe (`alb_barbel`) | Nein | Ja | 0 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (1) | 259:97 (1) | ⚠️ 0 Trophies |
| 14 | Albino-Graskarpfen (`g_carp_albino`) | Nein | Ja | 2 | 1 | 0 (0) | 1 / 1000 (0.00%) | Käsewürfel (2) | 204:244 (1) | ⚠️ 0 Trophies |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: Schleie (`tench`: 9 Fänge, Audit 66/1000, 13.6% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Maiskörner (`corn`) | Pose | 888 | 825 | 92.9% | 4.2% | 2.9% | 77 | Karausche (197), Giebel (191), Spiegelkarpfen (94) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 888 | 802 | 90.3% | 3.7% | 6.0% | 67 | Rotauge (261), Güster (167), Schuppenkarpfen (114) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 883 | 798 | 90.4% | 4.4% | 5.2% | 65 | Aland (234), Döbel (233), Flussbarsch (223) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 534 | 470 | 88.0% | 4.5% | 7.5% | 48 | Flussbarsch (270), Hecht (101), Quappe (99) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 483 | 441 | 91.3% | 4.8% | 3.9% | 42 | Karausche (70), Güster (53), Kaulbarsch (46) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 463 | 424 | 91.6% | 3.2% | 5.2% | 42 | Hecht (272), Flussbarsch (105), Döbel (31) | ✅ Funktioniert |
| boils_cb_bg20 (`boils_cb_bg20`) | Pose | 408 | 374 | 91.7% | 5.1% | 3.2% | 39 | Schuppenkarpfen (93), Spiegelkarpfen (93), Weißer Amur (85) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 347 | 320 | 92.2% | 2.6% | 5.2% | 24 | Flussbarsch (174), Quappe (109), Hecht (37) | ✅ Funktioniert |
| boils_cb_bg16 (`boils_cb_bg16`) | Grund | 266 | 234 | 88.0% | 7.1% | 4.9% | 27 | Spiegelkarpfen (63), Weißer Amur (55), Schuppenkarpfen (48) | ✅ Funktioniert |
| boils_cb_bg_pu16 (`boils_cb_bg_pu16`) | Grund | 213 | 200 | 93.9% | 5.2% | 0.9% | 16 | Spiegelkarpfen (54), Weißer Amur (50), Schuppenkarpfen (32) | ✅ Funktioniert |
| Graupenbrei (`porridge_pearl_barley`) | Pose | 211 | 192 | 91.0% | 3.8% | 5.2% | 16 | Giebel (28), Rotauge (28), Karausche (25) | ✅ Funktioniert |
| Nasses Brot (`bread`) | Pose | 212 | 189 | 89.2% | 5.7% | 5.2% | 11 | Giebel (47), Rotauge (41), Karausche (38) | ✅ Funktioniert |
| Erbsenbrei (`porridge_pea`) | Pose | 196 | 181 | 92.3% | 4.1% | 3.6% | 16 | Giebel (42), Rotauge (40), Karausche (33) | ✅ Funktioniert |
| pb_d_choc (`pb_d_choc`) | Pose | 408 | 0 | 0.0% | 100.0% | 0.0% | 0 |  | ❌ Tot (0 %) |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 188:236 | Spot (2.4 m) | Lederkarpfen | 96 | 77 | 5 (6.5%) | 72 | 2 | Hecht (11), Flussbarsch (10), Schuppenkarpfen (8) | ✅ OK |
| 202:244 | Spot (0.8 m) | Laube | 96 | 80 | 1 (1.2%) | 79 | 8 | Flussbarsch (14), Weißer Amur (11), Giebel (11) | ✅ OK |
| 204:244 | Spot (2.4 m) | Schuppenkarpfen | 96 | 79 | 4 (5.1%) | 75 | 4 | Hecht (9), Flussbarsch (8), Karausche (7) | ✅ OK |
| 208:263 | Spot (2.4 m) | Schleie | 96 | 81 | 0 (0.0%) | 81 | 5 | Flussbarsch (12), Rotauge (8), Hecht (8) | ⚠️ 0 % Zielfisch |
| 209:312 | Spot (0.8 m) | Laube | 96 | 85 | 0 (0.0%) | 85 | 7 | Flussbarsch (12), Hecht (11), Rotauge (10) | ⚠️ 0 % Zielfisch |
| 210:231 | Spot (2.4 m) | Spiegelkarpfen | 96 | 82 | 4 (4.9%) | 78 | 5 | Flussbarsch (15), Döbel (8), Güster (8) | ✅ OK |
| 210:232 | Spot (2.4 m) | Güster | 96 | 78 | 7 (9.0%) | 71 | 5 | Karausche (11), Flussbarsch (9), Güster (7) | ✅ OK |
| 212:292 | Spot (2.4 m) | Schleie | 96 | 88 | 0 (0.0%) | 88 | 10 | Hecht (11), Spiegelkarpfen (9), Flussbarsch (9) | ⚠️ 0 % Zielfisch |
| 220:228 | Spot (2.4 m) | Schuppenkarpfen | 95 | 85 | 11 (12.9%) | 74 | 3 | Flussbarsch (13), Schuppenkarpfen (11), Hecht (8) | ✅ OK |
| 220:236 | Spot (2.4 m) | Schleie | 94 | 80 | 0 (0.0%) | 80 | 6 | Flussbarsch (9), Döbel (9), Spiegelkarpfen (9) | ⚠️ 0 % Zielfisch |
| 228:212 | Spot (2.4 m) | Schuppenkarpfen | 94 | 77 | 10 (13.0%) | 67 | 9 | Aland (12), Flussbarsch (12), Schuppenkarpfen (10) | ✅ OK |
| 228:76 | Spot (2.4 m) | Spiegelkarpfen | 94 | 81 | 6 (7.4%) | 75 | 9 | Flussbarsch (14), Güster (10), Aland (8) | ✅ OK |
| 236:90 | Spot (2.4 m) | Lederkarpfen | 94 | 81 | 7 (8.6%) | 74 | 7 | Flussbarsch (12), Döbel (9), Aland (7) | ✅ OK |
| 238:87 | Spot (2.4 m) | Güster | 94 | 78 | 5 (6.4%) | 73 | 11 | Flussbarsch (12), Hecht (9), Rotauge (8) | ✅ OK |
| 244:308 | Spot (0.8 m) | Laube | 94 | 72 | 0 (0.0%) | 72 | 5 | Aland (10), Weißer Amur (9), Döbel (8) | ⚠️ 0 % Zielfisch |
| 246:78 | Spot (2.4 m) | Giebel | 94 | 80 | 5 (6.2%) | 75 | 8 | Hecht (11), Flussbarsch (9), Döbel (8) | ✅ OK |
| 248:140 | Spot (2.4 m) | Güster | 94 | 77 | 3 (3.9%) | 74 | 7 | Flussbarsch (13), Aland (9), Hecht (9) | ✅ OK |
| 251:142 | Spot (2.4 m) | Güster | 94 | 80 | 6 (7.5%) | 74 | 7 | Hecht (10), Flussbarsch (9), Rotauge (8) | ✅ OK |
| 252:156 | Spot (2.4 m) | Schleie | 94 | 83 | 0 (0.0%) | 83 | 5 | Flussbarsch (15), Hecht (9), Weißer Amur (9) | ⚠️ 0 % Zielfisch |
| 252:212 | Spot (2.4 m) | Schuppenkarpfen | 94 | 77 | 3 (3.9%) | 74 | 4 | Flussbarsch (15), Karausche (11), Aland (10) | ✅ OK |
| 253:139 | Spot (0.8 m) | Laube | 94 | 84 | 0 (0.0%) | 84 | 7 | Karausche (15), Rotauge (10), Quappe (9) | ⚠️ 0 % Zielfisch |
| 259:97 | Spot (2.4 m) | Schleie | 94 | 81 | 0 (0.0%) | 81 | 6 | Giebel (10), Hecht (9), Karausche (8) | ⚠️ 0 % Zielfisch |
| 260:124 | Spot (2.4 m) | Spiegelkarpfen | 94 | 83 | 8 (9.6%) | 75 | 11 | Flussbarsch (15), Schuppenkarpfen (11), Spiegelkarpfen (8) | ✅ OK |
| 260:140 | Spot (2.4 m) | Spiegelkarpfen | 94 | 85 | 7 (8.2%) | 78 | 4 | Flussbarsch (18), Rotauge (8), Schuppenkarpfen (7) | ✅ OK |
| 260:316 | Spot (2.4 m) | Schuppenkarpfen | 95 | 77 | 4 (5.2%) | 73 | 13 | Hecht (9), Rotauge (9), Flussbarsch (7) | ✅ OK |
| 260:332 | Spot (2.4 m) | Giebel | 96 | 83 | 7 (8.4%) | 76 | 10 | Flussbarsch (14), Aland (8), Hecht (8) | ✅ OK |
| 260:335 | Spot (2.4 m) | Güster | 96 | 85 | 8 (9.4%) | 77 | 5 | Flussbarsch (11), Spiegelkarpfen (10), Güster (8) | ✅ OK |
| 262:162 | Spot (2.4 m) | Schuppenkarpfen | 96 | 82 | 7 (8.5%) | 75 | 7 | Flussbarsch (10), Hecht (10), Aland (7) | ✅ OK |
| 268:180 | Spot (2.4 m) | Schuppenkarpfen | 96 | 75 | 10 (13.3%) | 65 | 5 | Flussbarsch (14), Schuppenkarpfen (10), Döbel (7) | ✅ OK |
| 268:332 | Spot (2.4 m) | Schleie | 96 | 74 | 0 (0.0%) | 74 | 11 | Flussbarsch (14), Aland (11), Döbel (7) | ⚠️ 0 % Zielfisch |
| 271:338 | Spot (2.4 m) | Lederkarpfen | 96 | 76 | 2 (2.6%) | 74 | 5 | Flussbarsch (11), Döbel (10), Hecht (8) | ✅ OK |
| 272:333 | Spot (0.8 m) | Laube | 96 | 76 | 0 (0.0%) | 76 | 7 | Rotauge (10), Barbe (9), Weißer Amur (9) | ⚠️ 0 % Zielfisch |
| 272:337 | Spot (2.4 m) | Schuppenkarpfen | 96 | 81 | 6 (7.4%) | 75 | 6 | Flussbarsch (16), Aland (11), Döbel (9) | ✅ OK |
| 275:169 | Spot (2.4 m) | Giebel | 96 | 78 | 2 (2.6%) | 76 | 8 | Flussbarsch (16), Rotauge (8), Hecht (7) | ✅ OK |
| 276:172 | Spot (2.4 m) | Spiegelkarpfen | 96 | 83 | 7 (8.4%) | 76 | 6 | Flussbarsch (16), Giebel (9), Spiegelkarpfen (7) | ✅ OK |
| 278:181 | Spot (0.8 m) | Laube | 96 | 86 | 0 (0.0%) | 86 | 9 | Flussbarsch (13), Giebel (10), Barbe (9) | ⚠️ 0 % Zielfisch |
| 284:316 | Spot (0.8 m) | Laube | 96 | 84 | 0 (0.0%) | 84 | 6 | Flussbarsch (14), Rotauge (11), Giebel (10) | ⚠️ 0 % Zielfisch |
| 290:325 | Spot (2.4 m) | Schuppenkarpfen | 96 | 83 | 2 (2.4%) | 81 | 9 | Rotauge (14), Flussbarsch (12), Hecht (10) | ✅ OK |
| 300:324 | Spot (0.8 m) | Laube | 96 | 82 | 0 (0.0%) | 82 | 8 | Flussbarsch (13), Rotauge (11), Karausche (10) | ⚠️ 0 % Zielfisch |
| 324:308 | Spot (2.4 m) | Giebel | 96 | 86 | 7 (8.1%) | 79 | 9 | Flussbarsch (12), Döbel (11), Karausche (9) | ✅ OK |
| 348:310 | Spot (2.4 m) | Giebel | 96 | 82 | 6 (7.3%) | 76 | 5 | Flussbarsch (19), Brachse (8), Rotauge (7) | ✅ OK |
| 36:52 | Spot (2.4 m) | Schwarzer Amur | 96 | 81 | 0 (0.0%) | 81 | 9 | Hecht (10), Flussbarsch (9), Weißer Amur (9) | ⚠️ 0 % Zielfisch |
| 374:390 | Spot (2.4 m) | Güster | 96 | 84 | 2 (2.4%) | 82 | 7 | Flussbarsch (11), Schuppenkarpfen (9), Weißer Amur (7) | ✅ OK |
| 380:380 | Spot (2.4 m) | Güster | 96 | 81 | 3 (3.7%) | 78 | 4 | Flussbarsch (13), Spiegelkarpfen (8), Rotauge (8) | ✅ OK |
| 388:372 | Spot (0.8 m) | Laube | 96 | 82 | 0 (0.0%) | 82 | 9 | Flussbarsch (12), Weißer Amur (11), Hecht (9) | ⚠️ 0 % Zielfisch |
| 38:44 | Spot (2.4 m) | Schwarzer Amur | 96 | 84 | 1 (1.2%) | 83 | 9 | Flussbarsch (14), Brachse (8), Döbel (8) | ✅ OK |
| 41:60 | Spot (2.4 m) | Schwarzer Amur | 96 | 84 | 0 (0.0%) | 84 | 4 | Barbe (17), Flussbarsch (11), Hecht (9) | ⚠️ 0 % Zielfisch |
| 43:32 | Spot (2.4 m) | Albino-Barbe | 96 | 75 | 0 (0.0%) | 75 | 9 | Hecht (10), Rotauge (8), Flussbarsch (7) | ⚠️ 0 % Zielfisch |
| 44:50 | Spot (2.4 m) | Schwarzer Amur | 96 | 76 | 0 (0.0%) | 76 | 5 | Hecht (10), Schuppenkarpfen (8), Giebel (7) | ⚠️ 0 % Zielfisch |
| 46:54 | Spot (2.4 m) | Albino-Barbe | 96 | 78 | 0 (0.0%) | 78 | 8 | Flussbarsch (12), Hecht (12), Spiegelkarpfen (9) | ⚠️ 0 % Zielfisch |
| 47:70 | Spot (2.4 m) | Karausche | 96 | 82 | 4 (4.9%) | 78 | 10 | Hecht (13), Flussbarsch (10), Döbel (8) | ✅ OK |
| 48:58 | Spot (2.4 m) | Schwarzer Amur | 96 | 83 | 0 (0.0%) | 83 | 4 | Flussbarsch (11), Hecht (11), Rotauge (11) | ⚠️ 0 % Zielfisch |
| 49:38 | Spot (2.4 m) | Schwarzer Amur | 96 | 88 | 0 (0.0%) | 88 | 8 | Flussbarsch (14), Schuppenkarpfen (12), Giebel (10) | ⚠️ 0 % Zielfisch |
| 50:66 | Spot (2.4 m) | Albino-Barbe | 96 | 89 | 0 (0.0%) | 89 | 9 | Hecht (15), Karausche (15), Güster (11) | ⚠️ 0 % Zielfisch |
| 52:46 | Spot (2.4 m) | Schwarzer Amur | 96 | 85 | 0 (0.0%) | 85 | 8 | Flussbarsch (14), Rotauge (10), Güster (8) | ⚠️ 0 % Zielfisch |
| 53:40 | Spot (2.4 m) | Albino-Barbe | 96 | 81 | 0 (0.0%) | 81 | 9 | Schuppenkarpfen (15), Flussbarsch (13), Hecht (9) | ⚠️ 0 % Zielfisch |
| 55:31 | Spot (2.4 m) | Albino-Barbe | 96 | 85 | 0 (0.0%) | 85 | 4 | Flussbarsch (15), Rotauge (11), Hecht (9) | ⚠️ 0 % Zielfisch |
| 55:63 | Spot (2.4 m) | Albino-Barbe | 96 | 85 | 0 (0.0%) | 85 | 5 | Flussbarsch (22), Schuppenkarpfen (11), Rotauge (11) | ⚠️ 0 % Zielfisch |
| 57:44 | Spot (2.4 m) | Schwarzer Amur | 96 | 82 | 0 (0.0%) | 82 | 9 | Flussbarsch (13), Schuppenkarpfen (11), Rotauge (11) | ⚠️ 0 % Zielfisch |
| 58:62 | Spot (2.4 m) | Schwarzer Amur | 96 | 88 | 0 (0.0%) | 88 | 16 | Rotauge (14), Flussbarsch (12), Schuppenkarpfen (11) | ⚠️ 0 % Zielfisch |
| 59:28 | Spot (2.4 m) | Schwarzer Amur | 96 | 84 | 0 (0.0%) | 84 | 5 | Schuppenkarpfen (12), Spiegelkarpfen (11), Flussbarsch (10) | ⚠️ 0 % Zielfisch |
| 61:48 | Spot (2.4 m) | Albino-Barbe | 96 | 85 | 0 (0.0%) | 85 | 8 | Flussbarsch (16), Hecht (11), Rotauge (10) | ⚠️ 0 % Zielfisch |
| 62:54 | Spot (2.4 m) | Schwarzer Amur | 96 | 79 | 0 (0.0%) | 79 | 12 | Flussbarsch (15), Hecht (9), Aland (6) | ⚠️ 0 % Zielfisch |
| 64:42 | Spot (2.4 m) | Albino-Barbe | 96 | 83 | 0 (0.0%) | 83 | 12 | Flussbarsch (10), Aland (9), Rotauge (8) | ⚠️ 0 % Zielfisch |
| 66:36 | Spot (2.4 m) | Schwarzer Amur | 96 | 80 | 0 (0.0%) | 80 | 8 | Flussbarsch (13), Hecht (11), Spiegelkarpfen (8) | ⚠️ 0 % Zielfisch |
| Loch_5m_Mitte_55_33 | Tiefes Loch (5.0 m) | Schuppenkarpfen | 96 | 79 | 4 (5.1%) | 75 | 8 | Aland (10), Schleie (9), Karausche (9) | ✅ OK |
| Grundrauschen_48_40 | Grundrauschen (2.2 m) |  | 96 | 80 | 0 (0.0%) | 0 | 7 | Flussbarsch (12), Schuppenkarpfen (10), Aland (8) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- Keine kompletten 0 %-Arten in diesem Lauf.
- **Ehrenfischer-Arten ohne Trophy:** Schleie (`tench`: 9 Fänge, Audit 66/1000, 13.6% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- **Auffällige Köder (>15 % Fehlbisse oder 0 %):** pb_d_choc (`pb_d_choc`) → Köderregeln in `AP15-Final` prüfen.

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (33 Spots):** 208:263 (Schleie), 209:312 (Laube), 212:292 (Schleie), 220:236 (Schleie), 244:308 (Laube), 252:156 (Schleie), 253:139 (Laube), 259:97 (Schleie), 268:332 (Schleie), 272:333 (Laube), 278:181 (Laube), 284:316 (Laube), 300:324 (Laube), 36:52 (Schwarzer Amur), 388:372 (Laube), 41:60 (Schwarzer Amur), 43:32 (Albino-Barbe), 44:50 (Schwarzer Amur), 46:54 (Albino-Barbe), 48:58 (Schwarzer Amur), 49:38 (Schwarzer Amur), 50:66 (Albino-Barbe), 52:46 (Schwarzer Amur), 53:40 (Albino-Barbe), 55:31 (Albino-Barbe), 55:63 (Albino-Barbe), 57:44 (Schwarzer Amur), 58:62 (Schwarzer Amur), 59:28 (Schwarzer Amur), 61:48 (Albino-Barbe), 62:54 (Schwarzer Amur), 64:42 (Albino-Barbe), 66:36 (Schwarzer Amur) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
