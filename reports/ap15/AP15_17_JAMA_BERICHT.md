# AP15 – Gewässer 17: Jama (`level_016_yama`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Jama) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_17_jama_karriere_summary.csv`, `ap15_17_jama_setups.csv`, `ap15_17_jama_species_ehrenfischer.csv`, `ap15_17_jama_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 32

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 450513 | 16930.95 | 385.00 | **17045.95** | 9/9 passend (L2-L32) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 590597 | 19347.76 | 346.50 | **19501.26** | 9/9 passend (L2-L32) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 758058 | 36063.05 | 1585.30 | **34977.75** | 9/9 passend (L2-L32) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1279465 | 42566.62 | 1426.77 | **41639.85** | 9/9 passend (L2-L32) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1769235 | 49320.63 | 794.80 | **49025.83** | 9/9 passend (L2-L32) |
| `Career_Spin_Prem` | Windenbach (5 Gew.) | Ja | 150 | 1800 | 3853273 | 65130.62 | 715.32 | **64915.30** | 9/9 passend (L2-L32) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 709972 | 28702.77 | 1515.30 | **27687.47** | 9/9 passend (L2-L32) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1242036 | 36440.07 | 1363.77 | **35576.30** | 9/9 passend (L2-L32) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Jama

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 32 | Nein | 400 | 373 | 27 (6.8%) | 20 | 0 | 353 | 16 | 23 (1) | 4787.66 | 371.11 | 0.00 | 1509.02 | **3649.75** | 917.5 |
| `Career_Pose_Prem` | Karriere | 32 | Ja | 400 | 381 | 19 (4.8%) | 17 | 1 | 363 | 17 | 33 (0) | 5266.15 | 426.78 | 0.00 | 1362.27 | **4330.66** | 1258.0 |
| `Career_Grund_NoPrem` | Karriere | 32 | Nein | 400 | 383 | 17 (4.2%) | 15 | 2 | 366 | 6 | 30 (2) | 6785.38 | 135.89 | 0.00 | 3936.24 | **2985.03** | 1444.1 |
| `Career_Grund_Prem` | Karriere | 32 | Ja | 400 | 381 | 19 (4.8%) | 20 | 1 | 360 | 6 | 44 (3) | 7729.87 | 140.01 | 0.00 | 3543.32 | **4326.56** | 1920.4 |
| `Career_Spin_NoPrem` | Karriere | 32 | Nein | 400 | 378 | 22 (5.5%) | 16 | 0 | 362 | 20 | 32 (1) | 8492.65 | 16.88 | 0.00 | 901.18 | **7608.35** | 1323.0 |
| `Career_Spin_Prem` | Karriere | 32 | Ja | 400 | 387 | 13 (3.2%) | 29 | 0 | 358 | 19 | 43 (2) | 11197.13 | 0.00 | 0.00 | 810.19 | **10386.94** | 1997.9 |
| `Career_Allround_NoPrem` | Karriere | 32 | Nein | 400 | 384 | 16 (4.0%) | 18 | 0 | 366 | 21 | 36 (2) | 8091.72 | 135.07 | 0.00 | 4447.99 | **3778.80** | 1398.5 |
| `Career_Allround_Prem` | Karriere | 32 | Ja | 400 | 384 | 16 (4.0%) | 18 | 0 | 366 | 20 | 29 (1) | 10478.76 | 426.78 | 0.00 | 4004.51 | **6901.03** | 2276.4 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 383 | 17 (4.2%) | 9 | 4 | 370 | 22 | 46 (1) | 14323.64 | 350.19 | 0.00 | 5159.88 | **9513.95** | 2138.3 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 382 | 18 (4.5%) | 12 | 2 | 368 | 24 | 26 (1) | 13443.33 | 402.72 | 0.00 | 4645.31 | **9200.74** | 2906.9 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 388 | 12 (3.0%) | 8 | 1 | 379 | 5 | 40 (2) | 7010.45 | 138.63 | 0.00 | 7086.98 | **62.10** | 1411.6 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 381 | 19 (4.8%) | 6 | 2 | 373 | 8 | 31 (2) | 10248.75 | 135.36 | 0.00 | 6378.55 | **4005.56** | 2293.5 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 387 | 13 (3.2%) | 14 | 0 | 373 | 21 | 38 (4) | 12535.12 | 19.62 | 0.00 | 4209.96 | **8344.78** | 1854.7 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 388 | 12 (3.0%) | 20 | 0 | 368 | 21 | 38 (1) | 12598.74 | 22.56 | 0.00 | 3787.52 | **8833.78** | 2427.0 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 385 | 15 (3.8%) | 15 | 1 | 369 | 24 | 34 (0) | 11785.57 | 301.81 | 0.00 | 14008.11 | **-1920.73** | 1731.0 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 14 | 3 | 367 | 23 | 33 (4) | 12031.51 | 390.55 | 0.00 | 12608.14 | **-186.08** | 2373.1 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `4252.75 S.` vs. **Mit Premium:** `5974.90 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 32 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 28 | 20 | 351 | 27 | 1.101 kg | 5382.37 |
| Lvl 32 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 18 | 17 | 365 | 29 | 0.910 kg | 5065.32 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 19 | 7 | 374 | 42 | 2.828 kg | 15961.55 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 16 | 14 | 364 | 30 | 2.118 kg | 12162.98 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 32 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 19 | 15 | 364 | 43 | 1.754 kg | 7702.15 |
| Lvl 32 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 17 | 20 | 362 | 31 | 1.500 kg | 6963.70 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 11 | 4 | 250 | 22 | 1.754 kg | 5808.18 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 7 | 2 | 256 | 31 | 1.710 kg | 6603.92 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 13 | 8 | 246 | 18 | 1.646 kg | 4995.44 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 32 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 18 | 20 | 362 | 39 | 1.510 kg | 9302.87 |
| Lvl 32 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 17 | 25 | 358 | 36 | 1.684 kg | 10391.20 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 4 | 10 | 186 | 25 | 2.085 kg | 6493.18 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 200 | 6 | 10 | 184 | 20 | 1.624 kg | 4630.78 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 6 | 8 | 186 | 20 | 1.902 kg | 7061.17 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 9 | 6 | 185 | 11 | 2.691 kg | 6962.33 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 32 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 2 | 2 | 128 | 13 | 2.080 kg | 4276.84 |
| Lvl 32 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 5 | 4 | 123 | 15 | 1.855 kg | 2584.31 |
| Lvl 32 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 8 | 4 | 121 | 8 | 1.734 kg | 2935.42 |
| Lvl 32 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 6 | 4 | 125 | 9 | 1.396 kg | 3044.10 |
| Lvl 32 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 5 | 10 | 120 | 14 | 1.593 kg | 3447.52 |
| Lvl 32 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 6 | 12 | 115 | 6 | 1.765 kg | 2585.83 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 2 | 4 | 84 | 5 | 1.848 kg | 2405.53 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 90 | 4 | 3 | 83 | 10 | 1.757 kg | 2770.38 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 90 | 4 | 6 | 80 | 10 | 1.481 kg | 1911.76 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 4 | 0 | 84 | 8 | 2.334 kg | 3526.42 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 5 | 2 | 80 | 5 | 1.992 kg | 3188.59 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 4 | 4 | 78 | 7 | 2.003 kg | 2263.98 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 2 | 1 | 85 | 6 | 1.654 kg | 1997.04 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 89 | 3 | 4 | 82 | 7 | 2.074 kg | 2130.40 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 88 | 3 | 5 | 80 | 9 | 2.761 kg | 3967.10 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer).

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Jama)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Dolly-Varden-Forelle (`malma`) | **Ja** | Ja | 33 | 51 | 4 (0) | 3 / 1000 (0.00%) | shad_2571 (24) | 188:200 (18) | ✅ Machbar |
| 2 | Keta-Lachs (`keta`) | **Ja** | Ja | 11 | 43 | 4 (0) | 12 / 1000 (8.33%) | Cricket (22) | 142:138 (5) | ✅ Machbar |
| 3 | Japanischer Saibling (`kunja`) | **Ja** | Ja | 39 | 62 | 9 (0) | 105 / 1000 (7.62%) | Eintagsfliege (35) | 194:196 (13) | ✅ Machbar |
| 4 | Silberlachs (`kijuch`) | **Ja** | Ja | 18 | 34 | 6 (1) | 4 / 1000 (25.00%) | shad_2571 (23) | 198:176 (10) | ✅ Machbar |
| 5 | Kamtschatka-Regenbogenforelle (`mikija`) | **Ja** | Ja | 16 | 29 | 4 (0) | 9 / 1000 (22.22%) | shad_2571 (16) | 198:176 (9) | ✅ Machbar |
| 6 | Regenbogenstint (`a_smelt`) | Nein | Ja | 17 | 4 | 2 (0) | 1 / 1000 (0.00%) | spoon_2400 (8) | 194:196 (6) | ✅ Machbar (L12) |
| 7 | Masu-Lachs (`onkor_m`) | **Ja** | Ja | 16 | 21 | 8 (0) | 5 / 1000 (40.00%) | spinnerbaits_2228 (14) | 198:176 (5) | ✅ Machbar |
| 8 | Mongolische Rotfeder (`chan_m`) | **Ja** | Ja | 90 | 85 | 13 (0) | 87 / 1000 (9.20%) | spinnerbaits_2228 (87) | 198:176 (13) | ✅ Machbar |
| 9 | Brachymystax (`lenok_t`) | **Ja** | Ja | 13 | 30 | 3 (0) | 0 / 1000 (0.00%) | Cricket (21) | 194:196 (8) | ✅ Machbar |
| 10 | Masu-Lachs (Sesshaft) (`onkor_mg`) | **Ja** | Ja | 6 | 40 | 6 (0) | 6 / 1000 (16.67%) | Cricket (31) | 160:146 (6) | ✅ Machbar |
| 11 | Ugui (`trib_h`) | **Ja** | Ja | 83 | 73 | 13 (2) | 19 / 1000 (10.53%) | spinnerbaits_2228 (71) | 170:202 (13) | ✅ Machbar |
| 12 | Chereshnev Saibling (`golets_lev`) | **Ja** | Ja | 9 | 30 | 4 (0) | 1 / 1000 (0.00%) | Cricket (11) | 136:182 (5) | ✅ Machbar |
| 13 | Rotlachs (`nerka`) | **Ja** | Ja | 11 | 39 | 7 (1) | 0 / 1000 (0.00%) | Cricket (16) | 146:141 (5) | ✅ Machbar |
| 14 | Lenok (`lenok_o`) | Nein | Ja | 53 | 70 | 5 (0) | 24 / 1000 (12.50%) | Fliegen (26) | 194:196 (8) | ✅ Machbar |
| 15 | Königslachs (`chavycha`) | **Ja** | Ja | 16 | 31 | 2 (0) | 19 / 1000 (15.79%) | Eintagsfliege (22) | 152:168 (6) | ✅ Machbar |
| 16 | Bachschmerle (`barb_toni`) | Nein | Ja | 142 | 60 | 17 (0) | 21 / 1000 (19.05%) | Wurm (91) | 156:152 (33) | ✅ Machbar |
| 17 | Prosopium (`valyok`) | Nein | Ja | 9 | 57 | 8 (0) | 1 / 1000 (0.00%) | Eintagsfliege (25) | Loch_6m_Jama_120_120 (6) | ✅ Machbar |
| 18 | Neiva (`neiva`) | **Ja** | Ja | 2 | 8 | 0 (0) | 4 / 1000 (0.00%) | spinnerbaits_2228 (5) | 136:182 (2) | ⚠️ 0 Trophies |
| 19 | Langnasen-Saugdöbel (`chukuchan`) | **Ja** | Ja | 410 | 344 | 68 (7) | 89 / 1000 (7.87%) | Wurm (213) | 188:200 (47) | ✅ Machbar |
| 20 | Kaluga-Hausen (`kaluga`) | Nein | Ja | 0 | 3 | 0 (0) | 0 / 1000 (0.00%) | Fischstücke (3) | 190:182 (2) | ⚠️ 0 Trophies |
| 21 | Ostsibirische Äsche (`os_grayling`) | **Ja** | Ja | 31 | 58 | 8 (0) | 10 / 1000 (10.00%) | Cricket (29) | 198:176 (12) | ✅ Machbar |
| 22 | Neunstachliger Stichling (`stickleback_ninesp`) | Nein | Ja | 97 | 29 | 10 (0) | 0 / 1000 (0.00%) | Köcherfliegenlarve (59) | 118:162 (12) | ✅ Machbar |
| 23 | Seesaibling (`a_char`) | **Ja** | Ja | 3 | 13 | 5 (0) | 15 / 1000 (0.00%) | shad_2571 (8) | 174:188 (5) | ✅ Machbar |
| 24 | Quappe (`burbot`) | Nein | Ja | 320 | 477 | 71 (3) | 151 / 1000 (9.27%) | Fischstücke (674) | 175:206 (34) | ✅ Machbar |
| 25 | Fernöstliches Neunauge (`fe_lamprey`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 26 | Buckellachs (`gorbusha`) | Nein | Ja | 8 | 24 | 2 (0) | 5 / 1000 (40.00%) | shad_2571 (16) | 188:200 (4) | ✅ Machbar (L12) |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: Neiva (`neiva`: 10 Fänge, Audit 4/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Wurm (`worm_01`) | Pose | 749 | 680 | 90.8% | 4.5% | 3.5% | 70 | Flussbarsch (321), Langnasen-Saugdöbel (213), Bachschmerle (91) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 728 | 677 | 93.0% | 4.0% | 2.1% | 58 | Quappe (674), Kaluga-Hausen (3) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 557 | 515 | 92.5% | 4.3% | 3.2% | 48 | Flussbarsch (245), Mongolische Rotfeder (87), Ugui (71) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 555 | 501 | 90.3% | 3.8% | 5.9% | 48 | Flussbarsch (251), Mongolische Rotfeder (79), Ugui (70) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 533 | 492 | 92.3% | 3.9% | 3.8% | 49 | Flussbarsch (290), Langnasen-Saugdöbel (196), Prosopium (5) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 477 | 435 | 91.2% | 5.0% | 3.8% | 33 | Flussbarsch (189), Langnasen-Saugdöbel (140), Bachschmerle (51) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 407 | 370 | 90.9% | 3.4% | 5.7% | 32 | Flussbarsch (128), Langnasen-Saugdöbel (88), Bachschmerle (60) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 408 | 370 | 90.7% | 4.9% | 4.4% | 38 | Flussbarsch (268), Ostsibirische Äsche (28), Lenok (26) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 409 | 369 | 90.2% | 5.9% | 3.7% | 30 | Flussbarsch (222), Japanischer Saibling (35), Prosopium (25) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 268 | 92.7% | 3.5% | 3.8% | 28 | Flussbarsch (96), Dolly-Varden-Forelle (24), Japanischer Saibling (23) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 291 | 268 | 92.1% | 2.7% | 5.2% | 38 | Flussbarsch (190), Quappe (50), Dolly-Varden-Forelle (10) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 266 | 252 | 94.7% | 4.5% | 0.8% | 22 | Flussbarsch (130), Langnasen-Saugdöbel (117), Prosopium (4) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 268 | 240 | 89.6% | 4.5% | 6.0% | 23 | Flussbarsch (192), Dolly-Varden-Forelle (7), Japanischer Saibling (7) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 267 | 239 | 89.5% | 3.7% | 6.7% | 25 | Flussbarsch (171), Quappe (44), Dolly-Varden-Forelle (10) | ✅ Funktioniert |
| Cricket (`cricket`) | Pose | 196 | 185 | 94.4% | 4.1% | 1.5% | 14 | Masu-Lachs (Sesshaft) (31), Ostsibirische Äsche (29), Lenok (25) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 118:162 | Spot (2.4 m) | Buckellachs | 208 | 190 | 2 (1.1%) | 188 | 16 | Flussbarsch (86), Quappe (24), Langnasen-Saugdöbel (21) | ✅ OK |
| 124:174 | Spot (2.4 m) | Silberlachs | 208 | 188 | 0 (0.0%) | 188 | 19 | Flussbarsch (90), Quappe (29), Langnasen-Saugdöbel (21) | ⚠️ 0 % Zielfisch |
| 132:156 | Spot (2.4 m) | Regenbogenstint | 208 | 187 | 0 (0.0%) | 187 | 18 | Flussbarsch (96), Quappe (33), Langnasen-Saugdöbel (14) | ⚠️ 0 % Zielfisch |
| 136:182 | Spot (2.4 m) | Seesaibling | 208 | 186 | 1 (0.5%) | 185 | 24 | Flussbarsch (76), Quappe (26), Langnasen-Saugdöbel (25) | ⚠️ 0 % Zielfisch |
| 138:150 | Spot (2.4 m) | Seesaibling | 208 | 191 | 1 (0.5%) | 190 | 11 | Flussbarsch (82), Quappe (21), Langnasen-Saugdöbel (19) | ⚠️ 0 % Zielfisch |
| 142:138 | Spot (2.4 m) | Neunstachliger Stichling | 208 | 185 | 0 (0.0%) | 185 | 24 | Flussbarsch (93), Langnasen-Saugdöbel (28), Quappe (24) | ⚠️ 0 % Zielfisch |
| 146:141 | Spot (2.4 m) | Keta-Lachs | 208 | 190 | 3 (1.6%) | 187 | 12 | Flussbarsch (89), Langnasen-Saugdöbel (28), Quappe (22) | ✅ OK |
| 148:144 | Spot (2.4 m) | Neunstachliger Stichling | 207 | 187 | 0 (0.0%) | 187 | 13 | Flussbarsch (81), Langnasen-Saugdöbel (32), Quappe (31) | ⚠️ 0 % Zielfisch |
| 152:168 | Spot (2.4 m) | Silberlachs | 206 | 190 | 2 (1.1%) | 188 | 13 | Flussbarsch (74), Quappe (30), Langnasen-Saugdöbel (20) | ✅ OK |
| 156:152 | Spot (2.4 m) | Keta-Lachs | 205 | 188 | 4 (2.1%) | 184 | 21 | Flussbarsch (85), Bachschmerle (33), Quappe (24) | ✅ OK |
| 160:146 | Spot (2.4 m) | Regenbogenstint | 205 | 188 | 0 (0.0%) | 188 | 17 | Flussbarsch (93), Quappe (21), Langnasen-Saugdöbel (19) | ⚠️ 0 % Zielfisch |
| 162:178 | Spot (2.4 m) | Buckellachs | 205 | 184 | 1 (0.5%) | 183 | 16 | Flussbarsch (81), Langnasen-Saugdöbel (25), Quappe (23) | ⚠️ 0 % Zielfisch |
| 164:168 | Spot (2.4 m) | Keta-Lachs | 205 | 190 | 3 (1.6%) | 187 | 17 | Flussbarsch (87), Langnasen-Saugdöbel (33), Quappe (29) | ✅ OK |
| 170:202 | Spot (2.4 m) | Buckellachs | 205 | 190 | 0 (0.0%) | 190 | 18 | Flussbarsch (80), Quappe (26), Langnasen-Saugdöbel (18) | ⚠️ 0 % Zielfisch |
| 174:188 | Spot (2.4 m) | Seesaibling | 205 | 188 | 5 (2.7%) | 183 | 24 | Flussbarsch (91), Quappe (29), Langnasen-Saugdöbel (16) | ✅ OK |
| 175:206 | Spot (2.4 m) | Silberlachs | 205 | 184 | 0 (0.0%) | 184 | 15 | Flussbarsch (99), Quappe (34), Langnasen-Saugdöbel (21) | ⚠️ 0 % Zielfisch |
| 176:154 | Spot (2.4 m) | Mongolische Rotfeder | 205 | 187 | 1 (0.5%) | 186 | 17 | Flussbarsch (105), Quappe (23), Langnasen-Saugdöbel (19) | ⚠️ 0 % Zielfisch |
| 182:198 | Spot (2.4 m) | Buckellachs | 205 | 188 | 3 (1.6%) | 185 | 18 | Flussbarsch (63), Langnasen-Saugdöbel (26), Quappe (23) | ✅ OK |
| 184:162 | Spot (2.4 m) | Regenbogenstint | 205 | 188 | 1 (0.5%) | 187 | 14 | Flussbarsch (108), Langnasen-Saugdöbel (22), Quappe (19) | ⚠️ 0 % Zielfisch |
| 188:200 | Spot (2.4 m) | Brachymystax | 205 | 194 | 1 (0.5%) | 193 | 15 | Flussbarsch (65), Langnasen-Saugdöbel (47), Quappe (28) | ⚠️ 0 % Zielfisch |
| 190:182 | Spot (4.5 m) | Quappe | 205 | 192 | 32 (16.7%) | 160 | 22 | Flussbarsch (99), Quappe (32), Langnasen-Saugdöbel (17) | ✅ OK |
| 194:196 | Spot (2.4 m) | Japanischer Saibling | 205 | 189 | 13 (6.9%) | 176 | 19 | Flussbarsch (70), Langnasen-Saugdöbel (24), Quappe (24) | ✅ OK |
| 198:176 | Spot (4.5 m) | Quappe | 205 | 192 | 22 (11.5%) | 170 | 17 | Langnasen-Saugdöbel (46), Flussbarsch (46), Quappe (22) | ✅ OK |
| 202:190 | Spot (2.4 m) | Japanischer Saibling | 206 | 189 | 3 (1.6%) | 186 | 23 | Flussbarsch (95), Langnasen-Saugdöbel (38), Quappe (18) | ✅ OK |
| 206:193 | Spot (2.4 m) | Japanischer Saibling | 207 | 195 | 1 (0.5%) | 194 | 17 | Flussbarsch (88), Langnasen-Saugdöbel (36), Quappe (23) | ⚠️ 0 % Zielfisch |
| 210:188 | Spot (4.5 m) | Quappe | 208 | 190 | 29 (15.3%) | 161 | 23 | Flussbarsch (100), Langnasen-Saugdöbel (31), Quappe (29) | ✅ OK |
| 214:182 | Spot (4.5 m) | Quappe | 208 | 198 | 31 (15.7%) | 167 | 17 | Flussbarsch (82), Quappe (31), Langnasen-Saugdöbel (22) | ✅ OK |
| 222:174 | Spot (4.5 m) | Quappe | 208 | 185 | 28 (15.1%) | 157 | 21 | Flussbarsch (97), Quappe (28), Langnasen-Saugdöbel (25) | ✅ OK |
| 228:166 | Spot (4.5 m) | Quappe | 208 | 188 | 22 (11.7%) | 166 | 26 | Flussbarsch (97), Quappe (22), Langnasen-Saugdöbel (19) | ✅ OK |
| Loch_6m_Jama_120_120 | Tiefes Loch (6.0 m) | Keta-Lachs | 208 | 194 | 1 (0.5%) | 193 | 15 | Flussbarsch (116), Quappe (23), Neunstachliger Stichling (8) | ⚠️ 0 % Zielfisch |
| Grundrauschen_100_100 | Grundrauschen (2.5 m) |  | 208 | 186 | 0 (0.0%) | 0 | 14 | Flussbarsch (79), Langnasen-Saugdöbel (28), Quappe (26) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Fernöstliches Neunauge (`fe_lamprey`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Neiva (`neiva`: 10 Fänge, Audit 4/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (15 Spots):** 124:174 (Silberlachs), 132:156 (Regenbogenstint), 136:182 (Seesaibling), 138:150 (Seesaibling), 142:138 (Neunstachliger Stichling), 148:144 (Neunstachliger Stichling), 160:146 (Regenbogenstint), 162:178 (Buckellachs), 170:202 (Buckellachs), 175:206 (Silberlachs), 176:154 (Mongolische Rotfeder), 184:162 (Regenbogenstint), 188:200 (Brachymystax), 206:193 (Japanischer Saibling), Loch_6m_Jama_120_120 (Keta-Lachs) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
