# AP15 – Gewässer 15: Kupfersee (`level_018_moskitnoe`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Kupfersee) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_15_kupfersee_karriere_summary.csv`, `ap15_15_kupfersee_setups.csv`, `ap15_15_kupfersee_species_ehrenfischer.csv`, `ap15_15_kupfersee_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 29

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 469714 | 18363.40 | 385.00 | **18478.40** | 9/9 passend (L2-L29) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 603902 | 17679.88 | 346.50 | **17833.38** | 9/9 passend (L2-L29) |
| `Career_Grund_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 844595 | 40195.50 | 1585.30 | **39110.20** | 9/9 passend (L2-L29) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1137686 | 38879.41 | 1426.77 | **37952.64** | 9/9 passend (L2-L29) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1842482 | 54906.69 | 794.80 | **54611.89** | 9/9 passend (L2-L29) |
| `Career_Spin_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 3420318 | 62007.30 | 715.32 | **61791.98** | 9/9 passend (L2-L29) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 734834 | 31147.04 | 1515.30 | **30131.74** | 9/9 passend (L2-L29) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1126598 | 34029.57 | 1363.77 | **33165.80** | 9/9 passend (L2-L29) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Kupfersee

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 29 | Nein | 400 | 379 | 21 (5.2%) | 28 | 4 | 347 | 23 | 33 (4) | 6950.17 | 231.39 | 0.00 | 1507.58 | **5673.98** | 1618.8 |
| `Career_Pose_Prem` | Karriere | 29 | Ja | 400 | 379 | 21 (5.2%) | 26 | 6 | 347 | 23 | 25 (0) | 9797.67 | 261.45 | 0.00 | 1358.82 | **8700.30** | 3030.6 |
| `Career_Grund_NoPrem` | Karriere | 29 | Nein | 400 | 389 | 11 (2.8%) | 20 | 0 | 369 | 17 | 41 (4) | 12589.81 | 1568.26 | 0.00 | 3936.96 | **10221.11** | 3531.7 |
| `Career_Grund_Prem` | Karriere | 29 | Ja | 400 | 380 | 20 (5.0%) | 15 | 0 | 365 | 18 | 33 (0) | 8861.01 | 1605.56 | 0.00 | 3544.40 | **6922.17** | 4635.6 |
| `Career_Spin_NoPrem` | Karriere | 29 | Nein | 400 | 388 | 12 (3.0%) | 29 | 0 | 359 | 4 | 29 (1) | 6377.01 | 20.44 | 0.00 | 900.46 | **5496.99** | 1612.6 |
| `Career_Spin_Prem` | Karriere | 29 | Ja | 400 | 388 | 12 (3.0%) | 28 | 0 | 360 | 4 | 24 (0) | 7009.14 | 97.39 | 0.00 | 810.63 | **6295.90** | 2299.5 |
| `Career_Allround_NoPrem` | Karriere | 29 | Nein | 400 | 389 | 11 (2.8%) | 21 | 0 | 368 | 22 | 40 (6) | 11570.35 | 123.11 | 0.00 | 4448.47 | **7244.99** | 2452.8 |
| `Career_Allround_Prem` | Karriere | 29 | Ja | 400 | 391 | 9 (2.2%) | 29 | 1 | 361 | 23 | 38 (0) | 9768.33 | 1905.56 | 0.00 | 4003.43 | **7670.46** | 3968.9 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 287 | 113 (28.2%) | 11 | 0 | 276 | 17 | 18 (1) | 6325.74 | 168.07 | 0.00 | 5129.80 | **1364.01** | 2714.7 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 286 | 114 (28.5%) | 8 | 0 | 278 | 20 | 41 (0) | 12752.14 | 138.80 | 0.00 | 4619.39 | **8271.55** | 4883.2 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 306 | 94 (23.5%) | 19 | 0 | 287 | 13 | 29 (1) | 10226.47 | 34.85 | 0.00 | 14255.55 | **-3994.23** | 4579.6 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 308 | 92 (23.0%) | 13 | 0 | 295 | 11 | 35 (4) | 17660.59 | 1704.28 | 0.00 | 12834.30 | **6530.57** | 7406.7 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 391 | 9 (2.2%) | 20 | 0 | 371 | 4 | 42 (3) | 9487.07 | 0.00 | 0.00 | 4209.32 | **5277.75** | 2245.9 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 17 | 0 | 363 | 4 | 39 (1) | 9360.97 | 97.39 | 0.00 | 3786.08 | **5672.28** | 3053.1 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 331 | 69 (17.2%) | 11 | 0 | 320 | 17 | 25 (1) | 7221.80 | 104.30 | 0.00 | 21190.44 | **-13864.34** | 3064.2 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 333 | 67 (16.8%) | 14 | 0 | 319 | 17 | 30 (3) | 12753.64 | 238.47 | 0.00 | 19072.53 | **-6080.42** | 4460.1 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `2177.53 S.` vs. **Mit Premium:** `5497.85 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 29 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 18 | 33 | 343 | 38 | 2.285 kg | 9115.09 |
| Lvl 29 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 24 | 21 | 351 | 20 | 2.401 kg | 7961.88 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 114 | 13 | 273 | 34 | 4.886 kg | 10487.23 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 113 | 6 | 281 | 25 | 5.109 kg | 8727.90 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 29 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 9 | 17 | 374 | 39 | 4.293 kg | 12025.10 |
| Lvl 29 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 22 | 18 | 360 | 35 | 4.016 kg | 11066.29 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 267 | 70 | 11 | 186 | 17 | 7.086 kg | 8091.63 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 59 | 7 | 200 | 22 | 8.081 kg | 10857.46 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 57 | 14 | 196 | 25 | 7.823 kg | 10021.27 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 29 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 11 | 29 | 360 | 32 | 1.977 kg | 7383.96 |
| Lvl 29 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 13 | 28 | 359 | 21 | 1.875 kg | 6092.50 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 10 | 11 | 179 | 22 | 2.734 kg | 5098.65 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 200 | 5 | 10 | 185 | 18 | 2.410 kg | 3790.17 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 5 | 8 | 187 | 21 | 2.727 kg | 5385.44 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 9 | 8 | 183 | 20 | 2.637 kg | 4630.86 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 29 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 7 | 120 | 12 | 2.926 kg | 4417.42 |
| Lvl 29 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 5 | 11 | 116 | 12 | 4.305 kg | 2826.01 |
| Lvl 29 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 4 | 11 | 117 | 12 | 5.054 kg | 5308.18 |
| Lvl 29 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 3 | 9 | 123 | 12 | 2.141 kg | 2702.07 |
| Lvl 29 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 1 | 7 | 127 | 17 | 2.050 kg | 3874.93 |
| Lvl 29 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 2 | 5 | 126 | 13 | 2.820 kg | 3406.46 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 27 | 2 | 61 | 5 | 4.016 kg | 2547.01 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 90 | 6 | 4 | 80 | 8 | 2.785 kg | 1902.27 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 90 | 6 | 3 | 81 | 7 | 2.153 kg | 2084.86 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 88 | 24 | 4 | 60 | 3 | 8.475 kg | 2243.10 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 24 | 3 | 62 | 6 | 4.913 kg | 2240.99 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 19 | 1 | 68 | 9 | 7.357 kg | 3000.88 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 23 | 2 | 63 | 5 | 6.455 kg | 1958.02 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 89 | 3 | 3 | 83 | 6 | 2.634 kg | 2424.00 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 88 | 4 | 3 | 81 | 6 | 2.549 kg | 1743.04 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer).

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Kupfersee)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | C2 SuperFreak (`s_freaks`) | **Ja** | Ja | 1 | 2 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (3) | 34:31 (1) | ⚠️ 0 Trophies |
| 2 | F1 Karpfen (`karasekarp`) | **Ja** | Ja | 43 | 35 | 9 (0) | 12 / 1000 (8.33%) | Maiskörner (74) | 44:54 (6) | ✅ Machbar |
| 3 | Dinkelsbühler Spiegelkarpfen (`din_m_carp`) | **Ja** | Ja | 44 | 22 | 6 (1) | 8 / 1000 (25.00%) | Maiskörner (50) | 64:52 (6) | ✅ Machbar |
| 4 | Orenji Ogon (`o_ogon`) | **Ja** | Ja | 4 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (5) | 34:31 (2) | ⚠️ 0 Trophies |
| 5 | Lederkarpfen (`n_carp`) | **Ja** | Ja | 45 | 99 | 17 (1) | 9 / 1000 (11.11%) | boils_cb_bg20 (34) | 59:51 (12) | ✅ Machbar |
| 6 | Kohaku (`kohaku`) | Nein | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Käsewürfel (1) | 58:51 (1) | ⚠️ 0 Trophies |
| 7 | Dinkelsbühler Zeilenkarpfen (`din_l_carp`) | **Ja** | Ja | 16 | 12 | 6 (0) | 1 / 1000 (0.00%) | Maiskörner (26) | 57:50 (4) | ✅ Machbar |
| 8 | Schleie (`tench`) | **Ja** | Ja | 178 | 207 | 40 (1) | 68 / 1000 (7.35%) | boils_cb_bg20 (94) | 42:34 (38) | ✅ Machbar |
| 9 | Narumi Asagi (`n_asagi`) | Nein | Ja | 1 | 0 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (1) | 48:51 (1) | ⚠️ 0 Trophies |
| 10 | Yotsushiro (`yotsushiro`) | Nein | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 58:51 (1) | ⚠️ 0 Trophies |
| 11 | Kvolsdorfsky-Schleie (`kw_tench`) | **Ja** | Ja | 91 | 48 | 13 (0) | 3 / 1000 (33.33%) | Maiskörner (82) | 42:33 (13) | ✅ Machbar |
| 12 | Hi Utsuri (`hi_utsri`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 13 | Mameshibori Goshiki (`m_goshiki`) | Nein | Ja | 1 | 0 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (1) | 58:51 (1) | ⚠️ 0 Trophies |
| 14 | Dinkelsbühler Lederkarpfen (`din_n_carp`) | Nein | Ja | 3 | 0 | 0 (0) | 1 / 1000 (0.00%) | Maiskörner (3) | 66:36 (1) | ⚠️ 0 Trophies |
| 15 | Barbe (`c_barbel`) | **Ja** | Ja | 95 | 166 | 36 (3) | 26 / 1000 (7.69%) | boils_cb_bg20 (67) | 67:57 (16) | ✅ Machbar |
| 16 | Rotauge (`c.roach`) | Nein | Ja | 245 | 51 | 24 (1) | 59 / 1000 (8.47%) | Käsewürfel (159) | 44:54 (19) | ✅ Machbar |
| 17 | Aland (`s.orfe`) | **Ja** | Ja | 238 | 129 | 41 (2) | 141 / 1000 (10.64%) | spinnerbaits_2228 (173) | 56:50 (22) | ✅ Machbar |
| 18 | Karausche (`c.carp`) | **Ja** | Ja | 178 | 69 | 17 (0) | 30 / 1000 (10.00%) | Maiskörner (130) | 50:28 (16) | ✅ Machbar |
| 19 | Spiegelkarpfen (`m_carp`) | **Ja** | Ja | 98 | 285 | 37 (3) | 35 / 1000 (8.57%) | boils_cb_bg20 (115) | 67:57 (25) | ✅ Machbar |
| 20 | Giebel (`crucian`) | **Ja** | Ja | 161 | 49 | 21 (3) | 44 / 1000 (13.64%) | Maiskörner (109) | 66:36 (14) | ✅ Machbar |
| 21 | Schuppenkarpfen (`carp`) | **Ja** | Ja | 153 | 258 | 41 (1) | 29 / 1000 (0.00%) | boils_cb_bg20 (111) | 47:51 (25) | ✅ Machbar |
| 22 | Brachse (`bream`) | **Ja** | Ja | 109 | 23 | 12 (0) | 19 / 1000 (10.53%) | Käsewürfel (75) | 52:40 (10) | ✅ Machbar |
| 23 | Güster (`s.bream`) | Nein | Ja | 145 | 29 | 14 (2) | 0 / 1000 (0.00%) | Käsewürfel (104) | 51:63 (15) | ✅ Machbar |
| 24 | Grasfrosch (`frog`) | Nein | Ja | 0 | 0 | 0 (0) | 139 / 1000 (7.91%) | - | - | ❌ Blockiert (0 %) |
| 25 | Döbel (`e.chub`) | Nein | Ja | 196 | 126 | 32 (0) | 15 / 1000 (13.33%) | spinnerbaits_2228 (133) | 58:50 (24) | ✅ Machbar |
| 26 | Kaulbarsch (`ruffe`) | Nein | Ja | 83 | 4 | 9 (1) | 12 / 1000 (0.00%) | Wurm (80) | 42:34 (9) | ✅ Machbar (L12) |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: C2 SuperFreak (`s_freaks`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Orenji Ogon (`o_ogon`: 5 Fänge, Audit 0/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Maiskörner (`corn`) | Pose | 990 | 885 | 89.4% | 5.7% | 4.3% | 91 | Karausche (130), Giebel (109), Kvolsdorfsky-Schleie (82) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 775 | 694 | 89.5% | 4.1% | 6.2% | 75 | Rotauge (159), Güster (104), Schleie (88) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 536 | 492 | 91.8% | 2.1% | 6.2% | 47 | Aland (173), Flussbarsch (133), Döbel (133) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 532 | 490 | 92.1% | 3.2% | 4.5% | 48 | Kaulbarsch (80), Karausche (61), Rotauge (56) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 534 | 477 | 89.3% | 3.2% | 7.5% | 35 | Flussbarsch (350), Hecht (127) | ✅ Funktioniert |
| boils_cb_bg20 (`boils_cb_bg20`) | Pose | 458 | 421 | 91.9% | 4.1% | 3.9% | 43 | Spiegelkarpfen (115), Schuppenkarpfen (111), Schleie (94) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 463 | 419 | 90.5% | 4.8% | 4.8% | 41 | Hecht (303), Flussbarsch (116) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 347 | 324 | 93.4% | 2.9% | 3.7% | 34 | Flussbarsch (114), Döbel (93), Aland (75) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 347 | 316 | 91.1% | 4.6% | 4.3% | 33 | Flussbarsch (249), Hecht (67) | ✅ Funktioniert |
| boils_cb_bg16 (`boils_cb_bg16`) | Grund | 267 | 245 | 91.8% | 3.4% | 4.9% | 21 | Spiegelkarpfen (59), Schuppenkarpfen (58), Barbe (51) | ✅ Funktioniert |
| Nasses Brot (`bread`) | Pose | 267 | 237 | 88.8% | 2.2% | 7.9% | 16 | Rotauge (54), Karausche (53), Giebel (37) | ✅ Funktioniert |
| boils_cb_bg26 (`boils_cb_bg26`) | Grund | 213 | 198 | 93.0% | 4.2% | 2.8% | 23 | Spiegelkarpfen (83), Schuppenkarpfen (42), Barbe (39) | ✅ Funktioniert |
| boils_cb_bg_pu16 (`boils_cb_bg_pu16`) | Grund | 212 | 187 | 88.2% | 5.7% | 6.1% | 15 | Spiegelkarpfen (51), Schuppenkarpfen (50), Schleie (36) | ✅ Funktioniert |
| pb_d_choc (`pb_d_choc`) | Pose | 459 | 0 | 0.0% | 100.0% | 0.0% | 0 |  | ❌ Tot (0 %) |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 34:31 | Spot (2.4 m) | F1 Karpfen | 256 | 204 | 2 (1.0%) | 202 | 24 | Flussbarsch (40), Hecht (24), Schuppenkarpfen (20) | ⚠️ 0 % Zielfisch |
| 38:58 | Spot (2.4 m) | Barbe | 256 | 210 | 7 (3.3%) | 203 | 18 | Flussbarsch (49), Hecht (24), Spiegelkarpfen (19) | ✅ OK |
| 42:33 | Spot (2.4 m) | Brachse | 256 | 203 | 2 (1.0%) | 201 | 18 | Flussbarsch (41), Schleie (29), Schuppenkarpfen (17) | ⚠️ 0 % Zielfisch |
| 42:34 | Spot (2.4 m) | Rotauge | 256 | 213 | 18 (8.5%) | 195 | 28 | Schleie (38), Flussbarsch (32), Hecht (30) | ✅ OK |
| 44:54 | Spot (2.4 m) | Kohaku | 256 | 220 | 0 (0.0%) | 220 | 24 | Flussbarsch (36), Hecht (24), Aland (20) | ⚠️ 0 % Zielfisch |
| 47:51 | Spot (2.4 m) | Narumi Asagi | 256 | 217 | 0 (0.0%) | 217 | 17 | Flussbarsch (41), Schuppenkarpfen (25), Hecht (21) | ⚠️ 0 % Zielfisch |
| 48:46 | Spot (2.4 m) | Hi Utsuri | 256 | 215 | 0 (0.0%) | 215 | 20 | Flussbarsch (41), Hecht (23), Aland (18) | ⚠️ 0 % Zielfisch |
| 48:51 | Spot (2.4 m) | Dinkelsbühler Spiegelkarpfen | 256 | 201 | 3 (1.5%) | 198 | 18 | Flussbarsch (44), Hecht (21), Aland (17) | ✅ OK |
| 50:28 | Spot (2.4 m) | F1 Karpfen | 256 | 215 | 2 (0.9%) | 213 | 17 | Hecht (36), Flussbarsch (29), Aland (17) | ⚠️ 0 % Zielfisch |
| 51:63 | Spot (2.4 m) | Dinkelsbühler Spiegelkarpfen | 256 | 222 | 3 (1.4%) | 219 | 23 | Flussbarsch (44), Hecht (20), Spiegelkarpfen (18) | ✅ OK |
| 52:40 | Spot (2.4 m) | Rotauge | 256 | 218 | 13 (6.0%) | 205 | 18 | Flussbarsch (40), Spiegelkarpfen (23), Schuppenkarpfen (19) | ✅ OK |
| 56:44 | Spot (2.4 m) | Rotauge | 256 | 227 | 10 (4.4%) | 217 | 26 | Flussbarsch (35), Hecht (29), Schuppenkarpfen (22) | ✅ OK |
| 56:50 | Spot (2.4 m) | F1 Karpfen | 256 | 214 | 3 (1.4%) | 211 | 21 | Flussbarsch (41), Aland (22), Hecht (22) | ✅ OK |
| 57:50 | Spot (2.4 m) | Dinkelsbühler Spiegelkarpfen | 256 | 203 | 2 (1.0%) | 201 | 22 | Flussbarsch (42), Hecht (29), Döbel (15) | ⚠️ 0 % Zielfisch |
| 58:50 | Spot (2.4 m) | F1 Karpfen | 256 | 213 | 4 (1.9%) | 209 | 13 | Flussbarsch (39), Döbel (24), Hecht (19) | ✅ OK |
| 58:51 | Spot (2.4 m) | C2 SuperFreak | 256 | 227 | 0 (0.0%) | 227 | 22 | Flussbarsch (42), Spiegelkarpfen (24), Hecht (23) | ⚠️ 0 % Zielfisch |
| 58:62 | Spot (2.4 m) | Schuppenkarpfen | 256 | 231 | 22 (9.5%) | 209 | 27 | Flussbarsch (42), Schuppenkarpfen (22), Hecht (22) | ✅ OK |
| 59:51 | Spot (2.4 m) | C2 SuperFreak | 256 | 222 | 0 (0.0%) | 222 | 17 | Flussbarsch (46), Hecht (22), Schuppenkarpfen (21) | ⚠️ 0 % Zielfisch |
| 60:48 | Spot (2.4 m) | F1 Karpfen | 256 | 212 | 3 (1.4%) | 209 | 24 | Flussbarsch (45), Hecht (25), Schuppenkarpfen (19) | ✅ OK |
| 61:53 | Spot (2.4 m) | Orenji Ogon | 256 | 207 | 0 (0.0%) | 207 | 15 | Flussbarsch (36), Hecht (27), Aland (20) | ⚠️ 0 % Zielfisch |
| 64:52 | Spot (2.4 m) | Brachse | 256 | 214 | 5 (2.3%) | 209 | 26 | Flussbarsch (46), Hecht (22), Aland (17) | ✅ OK |
| 66:36 | Spot (2.4 m) | Schuppenkarpfen | 256 | 213 | 16 (7.5%) | 197 | 22 | Flussbarsch (35), Hecht (25), Aland (19) | ✅ OK |
| 67:57 | Spot (2.4 m) | Schleie | 256 | 222 | 10 (4.5%) | 212 | 23 | Flussbarsch (45), Spiegelkarpfen (25), Hecht (21) | ✅ OK |
| Loch_5m_Kupfer_50_50 | Tiefes Loch (5.0 m) | Schuppenkarpfen | 256 | 231 | 20 (8.7%) | 211 | 19 | Flussbarsch (44), Hecht (26), Schleie (24) | ✅ OK |
| Grundrauschen_45_45 | Grundrauschen (2.2 m) |  | 256 | 211 | 0 (0.0%) | 0 | 20 | Flussbarsch (34), Hecht (23), Schleie (17) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Hi Utsuri (`hi_utsri`, Audit 0/1000), Grasfrosch (`frog`, Audit 139/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** C2 SuperFreak (`s_freaks`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Orenji Ogon (`o_ogon`: 5 Fänge, Audit 0/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- **Auffällige Köder (>15 % Fehlbisse oder 0 %):** pb_d_choc (`pb_d_choc`) → Köderregeln in `AP15-Final` prüfen.

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (10 Spots):** 34:31 (F1 Karpfen), 42:33 (Brachse), 44:54 (Kohaku), 47:51 (Narumi Asagi), 48:46 (Hi Utsuri), 50:28 (F1 Karpfen), 57:50 (Dinkelsbühler Spiegelkarpfen), 58:51 (C2 SuperFreak), 59:51 (C2 SuperFreak), 61:53 (Orenji Ogon) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
