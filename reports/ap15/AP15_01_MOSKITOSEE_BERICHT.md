# AP15 – Gewässer 1: Moskitosee (`level_001_lake`) – Vollanalyse (Ufer, Boot/Schleppangeln & Ehrenfischer)

- **Testumfang:** `16` strikt getrennte Charaktere (`Posenangler`, `Grundangler`, `Spinnangler`, `Allrounder` × `Lvl 1` & `Lvl 30` × `Ohne/Mit Premium`), je `40` In-Game-Tage (`400` Auswürfe = `6.400` Auswürfe gesamt).
- **Boot & Schleppangeln:** Spinnangler und Allrounder nutzen reale `ticket_boat_komar_120` Bootstickets (`boatstation_01`) und schleppen über West-Becken (`3.5 m`), Tiefes Loch (`4.5 m`) und Ost-Kante (`2.8 m`).
- **Detail-CSVs:** `reports/ap15/AP15_01_MOSKITOSEE_CHARAKTERE.csv` & `reports/ap15/AP15_01_MOSKITOSEE_FAENGE.csv`

## 1. Wirtschafts- & Fangvergleich aller 16 Charaktere (Ohne vs. Mit Premium)

| Charakter | Spezialisierung | Lvl | Prem | Boot-Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Boot+Köder+Rep (S.) | Reingewinn (S.) | XP |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `L1_Pose_NoPrem` | Posenangler | 1 | Nein | 0 | 0 | 33 | 2 | 365 | 31 (1) | 2580.06 | 16.87 | 50.00 | 165.70 | **2381.23** | 40754 |
| `L1_Pose_Prem` | Posenangler | 1 | Ja | 0 | 0 | 18 | 5 | 377 | 29 (3) | 3962.68 | 45.24 | 45.00 | 153.07 | **3809.85** | 65010 |
| `L1_Grund_NoPrem` | Grundangler | 1 | Nein | 0 | 100 | 21 | 5 | 274 | 15 (2) | 1879.01 | 99.72 | 1703.30 | 149.32 | **126.11** | 40332 |
| `L1_Grund_Prem` | Grundangler | 1 | Ja | 0 | 0 | 18 | 2 | 380 | 31 (1) | 2835.88 | 33.04 | 1532.97 | 153.56 | **1182.39** | 62104 |
| `L1_Spin_NoPrem` | Spinnangler | 1 | Nein | 80 | 0 | 24 | 17 | 359 | 33 (1) | 5303.42 | 250.40 | 814.30 | 5344.62 | **-605.10** | 65618 |
| `L1_Spin_Prem` | Spinnangler | 1 | Ja | 80 | 0 | 32 | 12 | 356 | 29 (0) | 5977.58 | 268.56 | 732.87 | 4809.67 | **703.60** | 97935 |
| `L1_Allround_NoPrem` | Allrounder | 1 | Nein | 28 | 33 | 21 | 7 | 339 | 25 (1) | 2883.80 | 68.07 | 1797.80 | 5407.27 | **-4253.20** | 47416 |
| `L1_Allround_Prem` | Allrounder | 1 | Ja | 26 | 0 | 28 | 9 | 363 | 26 (0) | 3416.47 | 430.75 | 1618.02 | 4871.75 | **-2642.55** | 65945 |
| `L30_Pose_NoPrem` | Posenangler | 30 | Nein | 0 | 33 | 12 | 0 | 355 | 30 (4) | 3818.31 | 68.07 | 5051.40 | 213.60 | **-1378.62** | 64150 |
| `L30_Pose_Prem` | Posenangler | 30 | Ja | 0 | 33 | 6 | 1 | 360 | 33 (1) | 5134.98 | 173.40 | 4546.26 | 195.68 | **566.44** | 97342 |
| `L30_Grund_NoPrem` | Grundangler | 30 | Nein | 0 | 196 | 7 | 0 | 197 | 18 (0) | 2196.96 | 94.57 | 8616.00 | 163.04 | **-6487.51** | 37589 |
| `L30_Grund_Prem` | Grundangler | 30 | Ja | 0 | 196 | 4 | 0 | 200 | 16 (2) | 2833.59 | 75.72 | 7754.40 | 149.60 | **-4994.69** | 74683 |
| `L30_Spin_NoPrem` | Spinnangler | 30 | Nein | 64 | 0 | 18 | 4 | 378 | 33 (1) | 5283.30 | 340.69 | 4055.10 | 5400.96 | **-3832.07** | 86726 |
| `L30_Spin_Prem` | Spinnangler | 30 | Ja | 64 | 0 | 13 | 5 | 382 | 30 (0) | 5416.46 | 39.32 | 3649.59 | 4862.01 | **-3055.82** | 122894 |
| `L30_Allround_NoPrem` | Allrounder | 30 | Nein | 25 | 86 | 7 | 0 | 307 | 36 (2) | 4929.03 | 150.78 | 15717.40 | 5439.74 | **-16077.33** | 78430 |
| `L30_Allround_Prem` | Allrounder | 30 | Ja | 25 | 82 | 15 | 4 | 299 | 31 (1) | 4863.87 | 75.72 | 14145.66 | 4894.46 | **-14100.53** | 101475 |

## 2. Einzelauswertung nach Spezialisierung & eingesetzten Setups

### 2.1 Posenangler (Setups, Ruten, Rollen, Schnüre & Montagen)

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|
| Lvl 1 | Stipprute Feststellpose (1) | `tele_10012_tl13` | `- (Stippe)` | `braid_15006` | 400 | 0 | 31 | 363 | 30 | 3147.52 |
| Lvl 1 | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 0 | 20 | 379 | 30 | 3422.81 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 267 | 0 | 5 | 261 | 19 | 3325.76 |
| Lvl 30 | Matchrute Pose-Haarmontage (30) | `match_10025_M140H` | `bclp_5033` | `braid_15018` | 266 | 66 | 6 | 194 | 19 | 2739.28 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 267 | 0 | 7 | 260 | 25 | 3011.66 |

### 2.2 Grundangler (Setups, Ruten, Rollen, Schnüre & Montagen)

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|
| Lvl 1 | Einfache Grundmontage (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 0 | 20 | 377 | 24 | 2924.51 |
| Lvl 1 | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 400 | 100 | 19 | 277 | 22 | 1851.61 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10046_360H` | `bclp_5067` | `braid_15024` | 160 | 112 | 2 | 46 | 6 | 1090.30 |
| Lvl 30 | Karpfen Pop-Up (26) | `carp_10047_360H` | `bclp_5067` | `braid_15024` | 160 | 80 | 2 | 78 | 4 | 669.43 |
| Lvl 30 | Karpfen Snowman (25) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 160 | 80 | 2 | 78 | 5 | 919.58 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 160 | 120 | 0 | 40 | 6 | 710.27 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 160 | 0 | 5 | 155 | 13 | 1713.55 |

### 2.3 Spinnangler (Setups, Ruten, Rollen, Schnüre & Montagen)

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|
| Lvl 1 | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 0 | 27 | 358 | 27 | 4023.04 |
| Lvl 1 | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 0 | 29 | 357 | 35 | 7697.47 |
| Lvl 30 | Carolina-Rig (9) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 160 | 0 | 8 | 151 | 12 | 1908.44 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 160 | 0 | 7 | 148 | 12 | 1662.57 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 160 | 0 | 5 | 155 | 18 | 3179.48 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 160 | 0 | 4 | 153 | 11 | 1313.42 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 160 | 0 | 7 | 153 | 10 | 2923.80 |

### 2.4 Allrounder (Setups, Ruten, Rollen, Schnüre & Montagen)

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|
| Lvl 1 | Einfache Grundmontage (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 0 | 9 | 121 | 10 | 891.93 |
| Lvl 1 | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 133 | 33 | 7 | 93 | 8 | 681.80 |
| Lvl 1 | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 0 | 10 | 120 | 11 | 1121.03 |
| Lvl 1 | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 0 | 10 | 119 | 8 | 2379.29 |
| Lvl 1 | Stipprute Feststellpose (1) | `tele_10012_tl13` | `- (Stippe)` | `braid_15006` | 133 | 0 | 6 | 125 | 6 | 807.44 |
| Lvl 1 | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 132 | 0 | 7 | 124 | 8 | 788.99 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 60 | 0 | 2 | 58 | 6 | 1108.60 |
| Lvl 30 | Carolina-Rig (9) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 62 | 0 | 2 | 59 | 6 | 684.86 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 62 | 0 | 5 | 55 | 4 | 720.21 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 61 | 0 | 1 | 60 | 6 | 1427.88 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10046_360H` | `bclp_5067` | `braid_15024` | 62 | 44 | 0 | 18 | 3 | 212.19 |
| Lvl 30 | Karpfen Pop-Up (26) | `carp_10047_360H` | `bclp_5067` | `braid_15024` | 62 | 32 | 1 | 29 | 2 | 359.26 |
| Lvl 30 | Karpfen Snowman (25) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 62 | 30 | 1 | 31 | 1 | 253.53 |
| Lvl 30 | Matchrute Pose-Haarmontage (30) | `match_10025_M140H` | `bclp_5033` | `braid_15018` | 61 | 15 | 0 | 46 | 7 | 680.70 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 60 | 0 | 1 | 59 | 9 | 880.13 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 62 | 47 | 0 | 15 | 0 | 309.17 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 62 | 0 | 1 | 61 | 7 | 751.93 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 62 | 0 | 4 | 57 | 7 | 808.36 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 62 | 0 | 4 | 58 | 9 | 1706.89 |

## 3. Boot- & Schleppangeln vs. Ufer-Spinnfischen (Spinnangler & Allrounder)

| Modus | Montage | Köder | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Erlös (S.) | Top-Fischarten |
|---|---|---|---:|---:|---:|---:|---:|---:|---|
| Boot-Schleppangeln | Jerkbait-Rig (22) | shad_2571 (`shad_2571`) | 89 | 0 | 3 | 86 | 12 | 2028.27 | Flussbarsch (46), Hecht (40) |
| Boot-Schleppangeln | Spinner / Blinker (5) | spinnerbaits_2228 (`spinnerbaits_2228`) | 108 | 0 | 7 | 91 | 8 | 1511.80 | Aland (36), Flussbarsch (30), Wels (15), Döbel (9) |
| Boot-Schleppangeln | Spinner / Blinker (5) | spoon_lures_1793 (`spoon_lures_1793`) | 106 | 0 | 6 | 94 | 6 | 1718.95 | Aland (46), Flussbarsch (30), Wels (7), Döbel (6) |
| Boot-Schleppangeln | Wobbler / Blinker (5) | shad_2571 (`shad_2571`) | 89 | 0 | 5 | 84 | 8 | 1923.16 | Hecht (54), Flussbarsch (30) |
| Ufer-Spinnfischen | Carolina-Rig (9) | softplastic_g_1285 (`softplastic_g_1285`) | 112 | 0 | 4 | 108 | 8 | 1435.11 | Flussbarsch (83), Hecht (15), Wels (10) |
| Ufer-Spinnfischen | Carolina-Rig (9) | softplastic_m_1333 (`softplastic_m_1333`) | 110 | 0 | 6 | 102 | 10 | 1158.19 | Flussbarsch (82), Hecht (12), Wels (8) |
| Ufer-Spinnfischen | Drop-Shot-Rig (8) | softplastic_m_1953 (`softplastic_m_1953`) | 222 | 0 | 12 | 203 | 16 | 2382.78 | Flussbarsch (162), Hecht (26), Wels (15) |
| Ufer-Spinnfischen | Jerkbait-Rig (22) | shad_2571 (`shad_2571`) | 132 | 0 | 3 | 129 | 12 | 2579.09 | Flussbarsch (67), Hecht (62) |
| Ufer-Spinnfischen | Simple Jig (6) | softplastic_m_1333 (`softplastic_m_1333`) | 535 | 0 | 37 | 478 | 38 | 5144.07 | Flussbarsch (366), Hecht (80), Wels (32) |
| Ufer-Spinnfischen | Spinner / Blinker (5) | spinnerbaits_2228 (`spinnerbaits_2228`) | 160 | 0 | 9 | 147 | 15 | 3381.96 | Aland (85), Flussbarsch (39), Döbel (12), Hecht (8) |
| Ufer-Spinnfischen | Spinner / Blinker (5) | spoon_lures_1793 (`spoon_lures_1793`) | 161 | 0 | 17 | 144 | 14 | 3464.05 | Aland (87), Flussbarsch (37), Döbel (17), Hecht (3) |
| Ufer-Spinnfischen | Texas-Rig (7) | softplastic_g_1285 (`softplastic_g_1285`) | 110 | 0 | 4 | 104 | 7 | 1002.87 | Flussbarsch (87), Wels (11), Hecht (6) |
| Ufer-Spinnfischen | Texas-Rig (7) | softplastic_m_1953 (`softplastic_m_1953`) | 112 | 0 | 4 | 106 | 11 | 1118.91 | Flussbarsch (81), Hecht (18), Wels (7) |
| Ufer-Spinnfischen | Wobbler / Blinker (5) | spinnerbaits_2228 (`spinnerbaits_2228`) | 66 | 0 | 3 | 63 | 1 | 617.85 | Aland (31), Flussbarsch (23), Döbel (6), Hecht (2) |
| Ufer-Spinnfischen | Wobbler / Blinker (5) | spoon_lures_1793 (`spoon_lures_1793`) | 67 | 0 | 3 | 64 | 10 | 2089.68 | Aland (26), Flussbarsch (18), Döbel (11), Hecht (7) |

## 4. Ehrenfischer-Check am Moskitosee (Level-30 Trophy- & Super-Trophy-Status über alle 18 Arten)

| Nr. | Offizielle Moskitosee-Art | Gesamt-Fänge | Lvl-30 Trophies | Lvl-30 Super-Trophies | Ehrenfischer-Status | Top-Köder |
|---:|---|---:|---:|---:|:---:|---|
| 1 | Karausche (`c.carp`) | 516 | 12 | 2 | ✅ Trophy erreicht | Maiskörner (135) |
| 2 | Laube (`c_bleak`) | 5 | 0 | 0 | ⚠️ Nur Normalfänge | Made (3) |
| 3 | Midori goi (`midori_g`) | 4 | 0 | 0 | ⚠️ Nur Normalfänge | Maiskörner (4) |
| 4 | Schlammpeitzger (`vjun`) | 166 | 5 | 1 | ✅ Trophy erreicht | Made (52) |
| 5 | Goldschleie (`g_tench`) | 22 | 3 | 0 | ✅ Trophy erreicht | Maiskörner (11) |
| 6 | Schläfergrundel (`a.sleeper`) | 66 | 9 | 0 | ✅ Trophy erreicht | Fischstücke (53) |
| 7 | Flussbarsch (`perch`) | 1206 | 64 | 1 | ✅ Trophy erreicht | softplastic_m_1333 (448) |
| 8 | Rotauge (`c.roach`) | 325 | 10 | 2 | ✅ Trophy erreicht | Nasses Brot (57) |
| 9 | Giebel (`crucian`) | 499 | 22 | 1 | ✅ Trophy erreicht | Maiskörner (152) |
| 10 | Grasfrosch (`frog`) | 0 | 0 | 0 | ❌ Fehlt | - |
| 11 | Kaulbarsch (`ruffe`) | 247 | 3 | 1 | ✅ Trophy erreicht | Made (86) |
| 12 | Aland (`s.orfe`) | 426 | 10 | 1 | ✅ Trophy erreicht | spoon_lures_1793 (159) |
| 13 | Schleie (`tench`) | 353 | 19 | 0 | ✅ Trophy erreicht | Maiskörner (157) |
| 14 | Brachse (`bream`) | 364 | 11 | 1 | ✅ Trophy erreicht | Nasses Brot (74) |
| 15 | Schuppenkarpfen (`carp`) | 171 | 9 | 1 | ✅ Trophy erreicht | Maiskörner (54) |
| 16 | Döbel (`e.chub`) | 88 | 4 | 0 | ✅ Trophy erreicht | spoon_lures_1793 (34) |
| 17 | Spiegelkarpfen (`m_carp`) | 107 | 5 | 0 | ✅ Trophy erreicht | Maiskörner (65) |
| 18 | Wels (`w_catfish`) | 111 | 0 | 0 | ⚠️ Nur Normalfänge | softplastic_m_1333 (40) |

## 5. Fisch × Köder-Matrix (Was beißt worauf?)

| Köder | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Fangquote | Trophies | Erlös (S.) | Häufigste Fische |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| Maiskörner (`corn`) | 662 | 0 | 18 | 641 | 96.8% | 54 | 8093.47 | Schleie (157), Giebel (152), Karausche (135), Spiegelkarpfen (65) |
| softplastic_m_1333 (`softplastic_m_1333`) | 645 | 0 | 43 | 580 | 89.9% | 48 | 6302.26 | Flussbarsch (448), Hecht (92), Wels (40) |
| Wurm (`worm_01`) | 478 | 0 | 26 | 450 | 94.1% | 40 | 4647.54 | Kaulbarsch (78), Schleie (69), Güster (53), Brachse (50) |
| Made (`maggot`) | 410 | 0 | 22 | 385 | 93.9% | 23 | 3101.90 | Kaulbarsch (86), Schlammpeitzger (52), Karausche (51), Giebel (44) |
| Nasses Brot (`bread`) | 372 | 0 | 23 | 348 | 93.5% | 31 | 2448.91 | Brachse (74), Giebel (73), Karausche (68), Güster (65) |
| Blutwurm (`bloodworm`) | 360 | 0 | 17 | 333 | 92.5% | 26 | 2664.53 | Karausche (44), Güster (43), Giebel (43), Brachse (39) |
| softplastic_m_1953 (`softplastic_m_1953`) | 334 | 0 | 16 | 309 | 92.5% | 27 | 3501.69 | Flussbarsch (243), Hecht (44), Wels (22) |
| spoon_lures_1793 (`spoon_lures_1793`) | 334 | 0 | 26 | 302 | 90.4% | 30 | 7272.68 | Aland (159), Flussbarsch (85), Döbel (34), Hecht (15) |
| spinnerbaits_2228 (`spinnerbaits_2228`) | 334 | 0 | 19 | 301 | 90.1% | 24 | 5511.61 | Aland (152), Flussbarsch (92), Döbel (27), Wels (19) |
| shad_2571 (`shad_2571`) | 310 | 0 | 11 | 299 | 96.5% | 32 | 6530.52 | Hecht (156), Flussbarsch (143) |
| softplastic_g_1285 (`softplastic_g_1285`) | 222 | 0 | 8 | 212 | 95.5% | 15 | 2437.98 | Flussbarsch (170), Hecht (21), Wels (21) |
| Käsewürfel (`cheese_cube`) | 205 | 0 | 2 | 203 | 99.0% | 25 | 3265.11 | Schleie (53), Brachse (48), Rotauge (38), Güster (26) |
| Graupenbrei (`porridge_pearl_barley`) | 217 | 0 | 19 | 197 | 90.8% | 10 | 1144.82 | Giebel (45), Brachse (41), Rotauge (33), Karausche (32) |
| muckworm (`muckworm`) | 162 | 0 | 7 | 155 | 95.7% | 10 | 1227.27 | Schlammpeitzger (33), Kaulbarsch (29), Brachse (25), Güster (23) |
| Erbsen (`peas`) | 403 | 257 | 6 | 140 | 34.7% | 8 | 1351.22 | Giebel (25), Rotauge (22), Schleie (20), Karausche (18) |
| Köcherfliegenlarve (`caddisfly`) | 130 | 0 | 2 | 128 | 98.5% | 13 | 1333.72 | Kaulbarsch (33), Giebel (23), Karausche (21), Schlammpeitzger (19) |
| Grießbrei (`porridge_semolina`) | 188 | 55 | 8 | 125 | 66.5% | 8 | 476.54 | Karausche (69), Giebel (32), Brachse (24) |
| Erbsenbrei (`porridge_pea`) | 67 | 0 | 1 | 66 | 98.5% | 8 | 578.80 | Rotauge (16), Giebel (13), Karausche (12), Brachse (7) |
| Cricket (`cricket`) | 65 | 0 | 1 | 64 | 98.5% | 6 | 1918.16 | Aland (44), Döbel (20) |
| Fischstücke (`fish_pieces`) | 55 | 0 | 2 | 53 | 96.4% | 8 | 999.96 | Schläfergrundel (53) |
| pb_d_choc (`pb_d_choc`) | 447 | 447 | 0 | 0 | 0.0% | 0 | 0.00 |  |

## 6. Spot-Trefferquote vs. Beifang an allen Moskitosee-Spots

| Spot | Ausgewiesener Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Trefferquote | Beifang | Trophies | Top-Fänge am Spot |
|---|---|---:|---:|---:|---:|---:|---:|---|
| 48:79 | Giebel | 181 | 151 | 28 | 18.5% | 123 | 17 | Giebel (28), Flussbarsch (19), Rotauge (17), Hecht (14) |
| 50:84 | Giebel | 180 | 145 | 13 | 9.0% | 132 | 14 | Flussbarsch (35), Karausche (16), Güster (14), Giebel (13) |
| 52:87 | Flussbarsch | 177 | 153 | 36 | 23.5% | 117 | 8 | Flussbarsch (36), Giebel (22), Schleie (22), Brachse (16) |
| 52:89 | Karausche | 177 | 148 | 27 | 18.2% | 121 | 22 | Flussbarsch (38), Giebel (28), Karausche (27), Aland (12) |
| 53:74 | Kaulbarsch | 176 | 157 | 10 | 6.4% | 147 | 12 | Flussbarsch (32), Giebel (16), Hecht (14), Karausche (14) |
| 53:87 | Karausche | 179 | 152 | 18 | 11.8% | 134 | 11 | Flussbarsch (50), Giebel (19), Karausche (18), Schleie (18) |
| 53:89 | Giebel | 177 | 147 | 23 | 15.6% | 124 | 10 | Flussbarsch (37), Giebel (23), Karausche (22), Brachse (15) |
| 55:88 | Karausche | 176 | 153 | 21 | 13.7% | 132 | 6 | Flussbarsch (35), Karausche (21), Giebel (20), Schleie (17) |
| 57:64 | Brachse | 173 | 135 | 11 | 8.1% | 124 | 9 | Flussbarsch (18), Aland (16), Giebel (15), Karausche (12) |
| 58:85 | Schleie | 171 | 137 | 16 | 11.7% | 121 | 16 | Flussbarsch (27), Aland (18), Schleie (16), Spiegelkarpfen (10) |
| 59:90 | Schläfergrundel | 171 | 137 | 1 | 0.7% | 136 | 10 | Flussbarsch (36), Giebel (22), Karausche (11), Schleie (10) |
| 60:55 | Wels | 171 | 137 | 8 | 5.8% | 129 | 11 | Flussbarsch (23), Aland (18), Karausche (17), Giebel (12) |
| 61:70 | Flussbarsch | 173 | 129 | 26 | 20.2% | 103 | 17 | Flussbarsch (26), Karausche (14), Güster (12), Aland (12) |
| 62:82 | Karausche | 173 | 142 | 14 | 9.9% | 128 | 9 | Flussbarsch (37), Brachse (17), Schuppenkarpfen (16), Karausche (14) |
| 64:60 | Brachse | 173 | 136 | 10 | 7.4% | 126 | 12 | Flussbarsch (25), Rotauge (14), Karausche (14), Aland (13) |
| 66:62 | Flussbarsch | 173 | 136 | 25 | 18.4% | 111 | 9 | Flussbarsch (25), Karausche (20), Giebel (17), Güster (10) |
| 68:54 | Brachse | 172 | 138 | 10 | 7.2% | 128 | 8 | Flussbarsch (27), Rotauge (16), Karausche (12), Giebel (12) |
| 70:87 | Schläfergrundel | 172 | 140 | 1 | 0.7% | 139 | 8 | Flussbarsch (31), Karausche (31), Giebel (14), Rotauge (12) |
| 71:86 | Schläfergrundel | 173 | 146 | 4 | 2.7% | 142 | 9 | Flussbarsch (31), Karausche (20), Giebel (17), Rotauge (15) |
| 71:87 | Schläfergrundel | 176 | 142 | 3 | 2.1% | 139 | 11 | Flussbarsch (35), Karausche (14), Rotauge (13), Giebel (13) |
| 72:48 | Brachse | 175 | 144 | 8 | 5.6% | 136 | 12 | Flussbarsch (24), Güster (13), Rotauge (13), Wels (12) |
| 75:78 | Rotauge | 176 | 145 | 13 | 9.0% | 132 | 12 | Flussbarsch (41), Karausche (20), Rotauge (13), Giebel (13) |
| 79:68 | Flussbarsch | 176 | 146 | 30 | 20.5% | 116 | 13 | Flussbarsch (30), Karausche (16), Aland (14), Giebel (11) |
| 81:90 | Grasfrosch | 178 | 153 | 0 | 0.0% | 153 | 12 | Flussbarsch (29), Rotauge (22), Karausche (16), Giebel (13) |
| 82:72 | Döbel | 180 | 151 | 2 | 1.3% | 149 | 15 | Flussbarsch (36), Brachse (33), Karausche (15), Giebel (12) |
| 83:86 | Schläfergrundel | 183 | 157 | 4 | 2.5% | 153 | 19 | Flussbarsch (32), Brachse (20), Aland (15), Kaulbarsch (13) |
| 85:62 | Rotauge | 184 | 154 | 4 | 2.6% | 150 | 13 | Flussbarsch (36), Schleie (28), Brachse (22), Giebel (14) |
| 86:49 | Schlammpeitzger | 179 | 146 | 16 | 11.0% | 130 | 14 | Flussbarsch (27), Güster (18), Schlammpeitzger (16), Aland (14) |
| 87:87 | Brachse | 180 | 141 | 17 | 12.1% | 124 | 9 | Flussbarsch (36), Brachse (17), Schleie (16), Schuppenkarpfen (15) |
| 88:87 | Brachse | 177 | 143 | 21 | 14.7% | 122 | 16 | Flussbarsch (41), Brachse (21), Schleie (16), Aland (12) |
| 92:56 | Grasfrosch | 180 | 150 | 0 | 0.0% | 150 | 11 | Flussbarsch (38), Giebel (20), Karausche (16), Brachse (14) |
| 92:65 | Grasfrosch | 180 | 151 | 0 | 0.0% | 151 | 13 | Flussbarsch (32), Giebel (19), Karausche (15), Hecht (12) |
| Tiefes Loch 4.5m (65:60) | Brachse | 183 | 149 | 10 | 6.7% | 139 | 13 | Flussbarsch (25), Karausche (20), Aland (16), Giebel (12) |
| Grundrauschen Ufer (40:70) | - | 183 | 145 | 0 | 0.0% | 0 | 11 | Flussbarsch (20), Karausche (17), Giebel (15), Güster (12) |

## 7. Konkrete Analyse & Verbesserungsvorschläge für den Moskitosee (vor Umsetzung)

1. **Boilies (`pb_d_choc`) mit 0 % Fängen:** Auch bei reinen Level-30-Karpfenruten (`Haarmontage 24`, `Snowman 25`, `Pop-Up 26`) hat `pb_d_choc` am Moskitosee 0 Bisse erzeugt. Für Karpfen (`carp`, `m_carp`) und Schleien (`tench`) sollten Standard-Boilies am Moskitosee nutzbar sein.
2. **Ehrenfischer-Lücken am Moskitosee:** `Grasfrosch (frog)` (0 Fänge), `Laube (c_bleak)` (kaum Fänge), `Wels (w_catfish)` (keine Lvl-30-Trophy) und `Midori goi (midori_g)` (keine Trophy) verhindern aktuell einen vollständigen Ehrenfischer am Moskitosee.
3. **Boot & Schleppangeln vs. Shop-Preise:** `bclp_5031`/`bclp_5067` (Rollen) kosten im Shop teils mehr als die Einsteiger-Ruten und dominieren die Shop-Ausgaben; Bootstickets (`ticket_boat_komar_120`, 8× = 52,80 S.) tragen sich beim Spinnangeln problemlos durch Hecht-, Aland- und Barschfänge.
4. **Trophy-Quote (~8–13 %) am Level-1-See:** Für ein Startgewässer ist die Trophy-Häufigkeit ungewöhnlich hoch; für Ehrenfischer-Progression sollte ein realistischeres Niveau geprüft werden.
