# AP15 – Gewässer 10: Sura (`level_008_sura_river`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Sura) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_10_sura_karriere_summary.csv`, `ap15_10_sura_setups.csv`, `ap15_10_sura_species_ehrenfischer.csv`, `ap15_10_sura_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 24

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 437519 | 16489.78 | 385.00 | **16604.78** | 9/9 passend (L2-L24) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 623523 | 21983.96 | 346.50 | **22137.46** | 9/9 passend (L2-L24) |
| `Career_Grund_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 809785 | 34763.61 | 1585.30 | **33678.31** | 9/9 passend (L2-L24) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1142520 | 38259.16 | 1426.77 | **37332.39** | 9/9 passend (L2-L24) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1618882 | 47791.34 | 794.80 | **47496.54** | 9/9 passend (L2-L24) |
| `Career_Spin_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 3433398 | 60249.70 | 715.32 | **60034.38** | 9/9 passend (L2-L24) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 700290 | 30777.91 | 1515.30 | **29762.61** | 9/9 passend (L2-L24) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1303694 | 37995.63 | 1363.77 | **37131.86** | 9/9 passend (L2-L24) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Sura

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 24 | Nein | 400 | 388 | 12 (3.0%) | 20 | 0 | 368 | 24 | 33 (1) | 4360.35 | 193.57 | 0.00 | 1512.62 | **3041.30** | 1008.4 |
| `Career_Pose_Prem` | Karriere | 24 | Ja | 400 | 385 | 15 (3.8%) | 23 | 0 | 362 | 24 | 42 (3) | 5885.41 | 92.42 | 0.00 | 1362.06 | **4615.77** | 1396.1 |
| `Career_Grund_NoPrem` | Karriere | 24 | Nein | 400 | 386 | 14 (3.5%) | 21 | 2 | 363 | 23 | 34 (1) | 5375.73 | 116.95 | 0.00 | 3935.52 | **1557.16** | 1058.5 |
| `Career_Grund_Prem` | Karriere | 24 | Ja | 400 | 385 | 15 (3.8%) | 18 | 2 | 365 | 24 | 35 (2) | 5254.60 | 42.60 | 0.00 | 3544.40 | **1752.80** | 1396.1 |
| `Career_Spin_NoPrem` | Karriere | 24 | Nein | 400 | 391 | 9 (2.2%) | 25 | 2 | 364 | 9 | 44 (0) | 10295.34 | 164.40 | 5280.00 | 6181.66 | **4278.08** | 2009.2 |
| `Career_Spin_Prem` | Karriere | 24 | Ja | 400 | 382 | 18 (4.5%) | 26 | 4 | 352 | 9 | 23 (0) | 7855.78 | 238.88 | 5280.00 | 6088.90 | **2005.76** | 2695.0 |
| `Career_Allround_NoPrem` | Karriere | 24 | Nein | 400 | 386 | 14 (3.5%) | 25 | 2 | 359 | 30 | 33 (4) | 5472.10 | 86.96 | 5280.00 | 9726.31 | **-4167.25** | 1183.0 |
| `Career_Allround_Prem` | Karriere | 24 | Ja | 400 | 378 | 22 (5.5%) | 22 | 1 | 355 | 28 | 35 (1) | 7286.38 | 146.13 | 5280.00 | 9282.14 | **-1849.63** | 1934.2 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 375 | 25 (6.2%) | 13 | 0 | 362 | 29 | 32 (1) | 5783.19 | 367.65 | 0.00 | 5157.32 | **993.52** | 1650.9 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 7 | 0 | 379 | 28 | 46 (6) | 7779.27 | 174.44 | 0.00 | 4648.48 | **3305.23** | 2166.3 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 376 | 24 (6.0%) | 12 | 2 | 362 | 21 | 34 (1) | 4066.80 | 32.69 | 0.00 | 7081.54 | **-2982.05** | 1136.0 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 387 | 13 (3.2%) | 11 | 0 | 376 | 22 | 37 (1) | 5417.40 | 114.32 | 0.00 | 6379.41 | **-847.69** | 2046.5 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 384 | 16 (4.0%) | 19 | 4 | 361 | 9 | 38 (3) | 12838.13 | 164.40 | 5280.00 | 9486.12 | **3516.41** | 2469.2 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 389 | 11 (2.8%) | 12 | 3 | 374 | 9 | 31 (5) | 13046.71 | 238.88 | 5280.00 | 9069.25 | **4216.34** | 3249.9 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 385 | 15 (3.8%) | 15 | 3 | 367 | 28 | 27 (1) | 7096.40 | 176.37 | 5280.00 | 19287.47 | **-12014.70** | 2182.5 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 387 | 13 (3.2%) | 14 | 2 | 371 | 30 | 36 (2) | 9018.09 | 412.17 | 5280.00 | 17889.29 | **-8459.03** | 2900.2 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `-722.19 S.` vs. **Mit Premium:** `592.44 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 24 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 14 | 22 | 364 | 36 | 1.019 kg | 5377.25 |
| Lvl 24 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 13 | 21 | 366 | 39 | 1.184 kg | 5015.85 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 22 | 7 | 371 | 41 | 1.861 kg | 7444.92 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 17 | 13 | 370 | 37 | 1.802 kg | 6454.84 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 24 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 19 | 22 | 357 | 32 | 1.148 kg | 5048.48 |
| Lvl 24 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 10 | 17 | 371 | 37 | 1.129 kg | 5658.20 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 10 | 6 | 249 | 30 | 1.457 kg | 3761.21 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 16 | 10 | 241 | 18 | 1.359 kg | 2880.29 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 11 | 7 | 248 | 23 | 1.539 kg | 2921.92 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 24 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 6 | 13 | 177 | 17 | 2.479 kg | 4941.46 |
| Lvl 24 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 8 | 12 | 179 | 22 | 2.241 kg | 4757.86 |
| Lvl 24 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 8 | 16 | 176 | 10 | 2.230 kg | 3730.58 |
| Lvl 24 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 5 | 10 | 184 | 18 | 2.555 kg | 4989.10 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 4 | 90 | 8 | 2.784 kg | 4307.74 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 4 | 92 | 10 | 2.569 kg | 2105.86 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 3 | 3 | 93 | 9 | 3.653 kg | 3943.64 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 3 | 5 | 92 | 8 | 2.333 kg | 2351.74 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 2 | 93 | 4 | 2.362 kg | 1976.32 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 5 | 89 | 16 | 4.364 kg | 6767.50 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 3 | 92 | 9 | 1.831 kg | 1945.97 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 5 | 94 | 5 | 2.975 kg | 2774.35 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 24 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 4 | 4 | 124 | 13 | 0.978 kg | 1548.56 |
| Lvl 24 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 8 | 8 | 115 | 8 | 0.735 kg | 1146.42 |
| Lvl 24 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 8 | 7 | 118 | 11 | 1.227 kg | 2059.92 |
| Lvl 24 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 3 | 5 | 59 | 8 | 2.601 kg | 1823.85 |
| Lvl 24 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 3 | 6 | 59 | 3 | 2.386 kg | 1705.82 |
| Lvl 24 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 2 | 5 | 60 | 5 | 2.599 kg | 1695.28 |
| Lvl 24 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 5 | 7 | 55 | 5 | 2.254 kg | 1364.23 |
| Lvl 24 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 3 | 5 | 124 | 15 | 1.114 kg | 1555.26 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 3 | 4 | 83 | 7 | 1.263 kg | 1593.24 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 1 | 44 | 3 | 3.418 kg | 1269.58 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 3 | 41 | 2 | 3.231 kg | 847.49 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 0 | 1 | 44 | 4 | 4.780 kg | 1366.24 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 4 | 2 | 39 | 6 | 2.031 kg | 1498.55 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 4 | 4 | 79 | 5 | 3.438 kg | 1665.83 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 5 | 4 | 79 | 4 | 1.488 kg | 763.14 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 2 | 2 | 84 | 12 | 1.811 kg | 1628.77 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 3 | 3 | 82 | 5 | 1.976 kg | 858.73 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 3 | 1 | 41 | 6 | 2.958 kg | 1593.33 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 1 | 40 | 4 | 3.344 kg | 1461.77 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 2 | 40 | 3 | 2.837 kg | 904.09 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 1 | 42 | 2 | 2.352 kg | 1014.69 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_sura`, Ticket = `ticket_boat_sura_120` (`660.00 S.` je 5-Tage-Ticket, `8` Tickets = `5280.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 40 | 61 | 6 | 1006 | 90.4% | 9 | 101 | 31638.96 |
| Ufer-Spinning | 1114 | 38 | 56 | 11 | 1009 | 90.6% | 9 | 86 | 29498.08 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Sura)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Silberkarpfen (`s_carp`) | **Ja** | Ja | 1 | 0 | 0 (0) | 0 / 1000 (0.00%) | Wurm (1) | 84:88 (1) | ⚠️ 0 Trophies |
| 2 | Steinschill (`barsch`) | **Ja** | Ja | 81 | 104 | 18 (0) | 59 / 1000 (6.78%) | softplastic_m_1333 (49) | Loch_8m_Sura_95_35 (18) | ✅ Machbar |
| 3 | Rapfen (`asp`) | **Ja** | Ja | 104 | 154 | 29 (3) | 90 / 1000 (11.11%) | shad_2571 (125) | Loch_8m_Sura_95_35 (25) | ✅ Machbar |
| 4 | Wildkarpfen (`common_carp`) | **Ja** | Ja | 26 | 42 | 8 (0) | 43 / 1000 (16.28%) | Maiskörner (25) | Loch_8m_Sura_95_35 (11) | ✅ Machbar |
| 5 | Flussmuschel (`freshwater_mussel`) | Nein | Ja | 99 | 19 | 9 (1) | 4 / 1000 (25.00%) | muckworm (34) | 62:74 (9) | ✅ Machbar |
| 6 | Rotfeder (`rudd`) | **Ja** | Ja | 17 | 40 | 4 (0) | 4 / 1000 (0.00%) | Eintagsfliege (16) | 58:42 (7) | ✅ Machbar |
| 7 | Marmorkarpfen (`bh_carp`) | **Ja** | Ja | 4 | 0 | 0 (0) | 0 / 1000 (0.00%) | Blutwurm (2) | 82:91 (1) | ⚠️ 0 Trophies |
| 8 | Quappe (`burbot`) | Nein | Ja | 78 | 88 | 14 (1) | 22 / 1000 (13.64%) | softplastic_m_1333 (54) | 85:36 (13) | ✅ Machbar |
| 9 | Flusskrebs (`crawfish`) | Nein | Ja | 174 | 162 | 25 (0) | 67 / 1000 (7.46%) | Fischstücke (233) | 79:34 (26) | ✅ Machbar |
| 10 | Fluss-Wandermuschel (`dreissena`) | Nein | Ja | 128 | 35 | 21 (1) | 2 / 1000 (0.00%) | muckworm (52) | 81:89 (36) | ✅ Machbar |
| 11 | Döbel (`e.chub`) | Nein | Ja | 59 | 82 | 12 (2) | 9 / 1000 (11.11%) | spoon_2400 (72) | 58:42 (13) | ✅ Machbar |
| 12 | Zander (`e.pikeperch`) | **Ja** | Ja | 51 | 87 | 13 (0) | 2 / 1000 (0.00%) | shad_2571 (43) | Grundrauschen_70_50 (17) | ✅ Machbar |
| 13 | Flussbarsch (`perch`) | Nein | Ja | 580 | 542 | 115 (4) | 105 / 1000 (5.71%) | softplastic_m_1333 (217) | 79:34 (70) | ✅ Machbar |
| 14 | Wels (`w_catfish`) | **Ja** | Ja | 42 | 74 | 0 (0) | 14 / 1000 (14.29%) | Fischstücke (43) | 46:68 (12) | ⚠️ 0 Trophies |
| 15 | Hecht (`n.pike`) | **Ja** | Nein | 91 | 101 | 17 (0) | 0 / 1000 (0.00%) | shad_2571 (46) | 85:36 (22) | ✅ Machbar |
| 16 | Zope (`b_bream`) | **Ja** | Nein | 2 | 2 | 0 (0) | 0 / 1000 (0.00%) | Wurm (2) | 32:96 (1) | ⚠️ 0 Trophies |
| 17 | Nase (`c_nase`) | **Ja** | Nein | 2 | 2 | 1 (0) | 0 / 1000 (0.00%) | muckworm (3) | 85:36 (2) | ✅ Machbar (L12) |
| 18 | Russischer Stör (`r_sturgeon`) | **Ja** | Nein | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 19 | Aland (`s.orfe`) | **Ja** | Nein | 160 | 160 | 30 (2) | 181 / 1000 (8.84%) | spoon_2400 (197) | Loch_7.5m_Sura_80_50 (30) | ✅ Machbar |
| 20 | Sterlet (`sterlet`) | **Ja** | Nein | 8 | 4 | 1 (0) | 0 / 1000 (0.00%) | Blutegel (6) | Loch_8m_Sura_95_35 (2) | ✅ Machbar (L12) |
| 21 | Sichling (`sabrefish`) | **Ja** | Nein | 0 | 2 | 0 (0) | 2 / 1000 (0.00%) | Eintagsfliege (1) | Loch_7.5m_Sura_80_50 (1) | ⚠️ 0 Trophies |
| 22 | Hasel (`dace`) | **Ja** | Nein | 33 | 38 | 9 (2) | 21 / 1000 (19.05%) | Eintagsfliege (35) | 84:88 (11) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0-Fänge: Russischer Stör (`r_sturgeon`) | 0 Trophies trotz Fängen: Silberkarpfen (`s_carp`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Marmorkarpfen (`bh_carp`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Wels (`w_catfish`: 116 Fänge, Audit 14/1000, 14.3% Trophy), Zope (`b_bream`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 2 Fänge, Audit 2/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Fischstücke (`fish_pieces`) | Grund | 674 | 617 | 91.5% | 4.0% | 3.1% | 58 | Schläfergrundel (253), Flusskrebs (233), Quappe (47) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 612 | 543 | 88.7% | 4.6% | 6.4% | 45 | Aland (197), Flussbarsch (119), Döbel (72) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 532 | 485 | 91.2% | 3.6% | 5.1% | 41 | Kaulbarsch (49), Fluss-Wandermuschel (48), Rotauge (47) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 479 | 441 | 92.1% | 3.8% | 4.2% | 42 | Kaulbarsch (61), Rotauge (60), Fluss-Wandermuschel (52) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 479 | 435 | 90.8% | 5.6% | 3.5% | 48 | Kaulbarsch (182), Flussbarsch (152), Brachse (84) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 462 | 423 | 91.6% | 4.5% | 3.9% | 49 | Gründling (47), Rotauge (45), Kaulbarsch (39) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 428 | 384 | 89.7% | 2.8% | 6.1% | 29 | Flussbarsch (217), Quappe (54), Steinschill (49) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 410 | 376 | 91.7% | 5.4% | 2.9% | 31 | Rotauge (107), Güster (65), Schuppenkarpfen (52) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 321 | 292 | 91.0% | 2.8% | 6.2% | 36 | Flussbarsch (148), Rapfen (81), Hecht (45) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 268 | 92.7% | 3.1% | 4.2% | 31 | Rapfen (125), Flussbarsch (54), Hecht (46) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 289 | 266 | 92.0% | 3.8% | 3.5% | 15 | Flussbarsch (154), Steinschill (37), Quappe (27) | ✅ Funktioniert |
| softplastic_g_1285 (`softplastic_g_1285`) | Spinning | 288 | 262 | 91.0% | 3.1% | 3.5% | 31 | Flussbarsch (133), Steinschill (39), Quappe (33) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 266 | 246 | 92.5% | 2.3% | 5.3% | 24 | Kaulbarsch (37), Rotauge (31), Gründling (19) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 267 | 240 | 89.9% | 3.4% | 6.7% | 25 | Rotauge (43), Kaulbarsch (28), Flusskrebs (21) | ✅ Funktioniert |
| Erbsenbrei (`porridge_pea`) | Grund | 213 | 201 | 94.4% | 2.8% | 2.8% | 19 | Rotauge (74), Karausche (56), Giebel (34) | ✅ Funktioniert |
| Maiskörner (`corn`) | Pose | 195 | 182 | 93.3% | 2.6% | 4.1% | 18 | Karausche (32), Giebel (26), Wildkarpfen (25) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 196 | 179 | 91.3% | 6.1% | 2.6% | 18 | Aland (57), Flussbarsch (44), Hasel (35) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 26:94 | Spot (2.4 m) | Rapfen | 292 | 263 | 18 (6.8%) | 245 | 30 | Rotauge (59), Flussbarsch (57), Rapfen (18) | ✅ OK |
| 29:99 | Spot (2.4 m) | Rapfen | 292 | 266 | 14 (5.3%) | 252 | 21 | Flussbarsch (67), Flusskrebs (21), Rotauge (19) | ✅ OK |
| 32:96 | Spot (2.4 m) | Rapfen | 292 | 270 | 9 (3.3%) | 261 | 26 | Flussbarsch (41), Kaulbarsch (23), Aland (22) | ✅ OK |
| 42:62 | Spot (2.4 m) | Rotfeder | 292 | 268 | 0 (0.0%) | 268 | 31 | Flussbarsch (64), Giebel (22), Rotauge (21) | ⚠️ 0 % Zielfisch |
| 46:68 | Spot (2.4 m) | Rotfeder | 291 | 265 | 3 (1.1%) | 262 | 20 | Flussbarsch (29), Hecht (22), Schläfergrundel (18) | ✅ OK |
| 48:54 | Spot (2.4 m) | Zander | 290 | 266 | 0 (0.0%) | 266 | 44 | Flussbarsch (65), Flusskrebs (21), Aland (19) | ⚠️ 0 % Zielfisch |
| 54:80 | Spot (2.4 m) | Zander | 289 | 268 | 10 (3.7%) | 258 | 20 | Flussbarsch (42), Schläfergrundel (18), Aland (17) | ✅ OK |
| 58:42 | Spot (4.5 m) | Quappe | 288 | 268 | 4 (1.5%) | 264 | 28 | Flussbarsch (59), Schläfergrundel (31), Rotauge (18) | ✅ OK |
| 62:74 | Spot (2.4 m) | Zander | 288 | 256 | 10 (3.9%) | 246 | 31 | Flussbarsch (45), Kaulbarsch (18), Aland (17) | ✅ OK |
| 65:52 | Spot (2.4 m) | Zander | 288 | 261 | 8 (3.1%) | 253 | 19 | Flussbarsch (40), Hecht (20), Schläfergrundel (17) | ✅ OK |
| 68:48 | Spot (2.4 m) | Zander | 289 | 264 | 14 (5.3%) | 250 | 17 | Flussbarsch (39), Hecht (17), Karausche (17) | ✅ OK |
| 72:44 | Spot (2.4 m) | Zander | 290 | 263 | 11 (4.2%) | 252 | 23 | Flussbarsch (39), Kaulbarsch (19), Rotauge (18) | ✅ OK |
| 78:86 | Spot (2.4 m) | Rotfeder | 291 | 275 | 0 (0.0%) | 275 | 24 | Flussbarsch (62), Rotauge (25), Flusskrebs (24) | ⚠️ 0 % Zielfisch |
| 79:34 | Spot (2.4 m) | Marmorkarpfen | 292 | 273 | 1 (0.4%) | 272 | 23 | Flussbarsch (70), Flusskrebs (26), Kaulbarsch (25) | ⚠️ 0 % Zielfisch |
| 81:32 | Spot (2.4 m) | Marmorkarpfen | 292 | 264 | 0 (0.0%) | 264 | 30 | Flussbarsch (56), Kaulbarsch (28), Brachse (22) | ⚠️ 0 % Zielfisch |
| 81:89 | Spot (2.4 m) | Silberkarpfen | 292 | 262 | 0 (0.0%) | 262 | 28 | Flussbarsch (61), Fluss-Wandermuschel (36), Kaulbarsch (18) | ⚠️ 0 % Zielfisch |
| 82:91 | Spot (2.4 m) | Rotfeder | 292 | 266 | 0 (0.0%) | 266 | 22 | Flussbarsch (67), Fluss-Wandermuschel (33), Rotauge (20) | ⚠️ 0 % Zielfisch |
| 84:88 | Spot (2.4 m) | Marmorkarpfen | 292 | 262 | 0 (0.0%) | 262 | 26 | Flussbarsch (45), Kaulbarsch (24), Rotauge (17) | ⚠️ 0 % Zielfisch |
| 85:36 | Spot (2.4 m) | Marmorkarpfen | 292 | 259 | 0 (0.0%) | 259 | 28 | Flussbarsch (35), Hecht (22), Rotauge (17) | ⚠️ 0 % Zielfisch |
| Loch_7.5m_Sura_80_50 | Tiefes Loch (7.5 m) | Scherg | 292 | 263 | 0 (0.0%) | 263 | 19 | Flussbarsch (46), Aland (30), Rotauge (18) | ⚠️ 0 % Zielfisch |
| Loch_8m_Sura_95_35 | Tiefes Loch (8.0 m) | Wels | 292 | 275 | 2 (0.7%) | 273 | 23 | Flussbarsch (54), Rotauge (27), Rapfen (25) | ⚠️ 0 % Zielfisch |
| Grundrauschen_70_50 | Grundrauschen (3.0 m) |  | 292 | 263 | 0 (0.0%) | 0 | 27 | Flussbarsch (39), Kaulbarsch (22), Schläfergrundel (17) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Russischer Stör (`r_sturgeon`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Silberkarpfen (`s_carp`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Marmorkarpfen (`bh_carp`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Wels (`w_catfish`: 116 Fänge, Audit 14/1000, 14.3% Trophy), Zope (`b_bream`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 2 Fänge, Audit 2/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Hecht (`n.pike`), Zope (`b_bream`), Nase (`c_nase`), Russischer Stör (`r_sturgeon`), Aland (`s.orfe`), Sterlet (`sterlet`), Sichling (`sabrefish`), Hasel (`dace`) (erscheinen nur über Fallback) → in `loc_fish` für `苏拉河` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (11 Spots):** 42:62 (Rotfeder), 48:54 (Zander), 78:86 (Rotfeder), 79:34 (Marmorkarpfen), 81:32 (Marmorkarpfen), 81:89 (Silberkarpfen), 82:91 (Rotfeder), 84:88 (Marmorkarpfen), 85:36 (Marmorkarpfen), Loch_7.5m_Sura_80_50 (Scherg), Loch_8m_Sura_95_35 (Wels) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Bootsticket-Preis (`ticket_boat_sura_120`):** Aktuell `660.00 S.` pro 5-Tage-Ticket (`5280.00 S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
