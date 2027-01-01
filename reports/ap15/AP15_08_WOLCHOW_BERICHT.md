# AP15 – Gewässer 8: Wolchow (`level_005_volhov`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Wolchow) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_08_wolchow_karriere_summary.csv`, `ap15_08_wolchow_setups.csv`, `ap15_08_wolchow_species_ehrenfischer.csv`, `ap15_08_wolchow_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 20

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 449811 | 17269.42 | 385.00 | **17384.42** | 9/9 passend (L2-L20) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 590126 | 22136.92 | 346.50 | **22290.42** | 9/9 passend (L2-L20) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 145 | 1739 | 800133 | 36184.84 | 1573.10 | **35111.74** | 9/9 passend (L2-L20) |
| `Career_Grund_Prem` | Windenbach (3 Gew.) | Ja | 94 | 1124 | 802318 | 33027.00 | 1305.09 | **32221.91** | 9/9 passend (L2-L20) |
| `Career_Spin_NoPrem` | Windenbach (3 Gew.) | Nein | 97 | 1154 | 800099 | 36783.61 | 794.80 | **36488.81** | 9/9 passend (L2-L20) |
| `Career_Spin_Prem` | Windenbach (3 Gew.) | Ja | 66 | 791 | 800244 | 26040.09 | 715.32 | **25824.77** | 9/9 passend (L2-L20) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 726197 | 31321.92 | 1515.30 | **30306.62** | 9/9 passend (L2-L20) |
| `Career_Allround_Prem` | Moskitosee (3 Gew.) | Ja | 119 | 1423 | 801169 | 30314.73 | 1318.41 | **29496.32** | 9/9 passend (L2-L20) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Wolchow

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 20 | Nein | 400 | 386 | 14 (3.5%) | 30 | 0 | 356 | 22 | 42 (2) | 4886.58 | 143.27 | 0.00 | 1509.74 | **3520.11** | 1007.1 |
| `Career_Pose_Prem` | Karriere | 20 | Ja | 400 | 384 | 16 (4.0%) | 25 | 0 | 359 | 22 | 33 (1) | 5623.11 | 139.70 | 0.00 | 1361.41 | **4401.40** | 1310.4 |
| `Career_Grund_NoPrem` | Karriere | 20 | Nein | 400 | 380 | 20 (5.0%) | 27 | 2 | 351 | 20 | 33 (0) | 2891.70 | 57.42 | 0.00 | 3932.64 | **-983.52** | 838.0 |
| `Career_Grund_Prem` | Karriere | 20 | Ja | 400 | 386 | 14 (3.5%) | 18 | 5 | 363 | 18 | 38 (1) | 4241.29 | 162.73 | 0.00 | 3543.96 | **860.06** | 1076.3 |
| `Career_Spin_NoPrem` | Karriere | 20 | Nein | 400 | 384 | 16 (4.0%) | 26 | 4 | 354 | 11 | 35 (3) | 11054.80 | 1203.65 | 200.00 | 1099.26 | **11159.19** | 2318.0 |
| `Career_Spin_Prem` | Karriere | 20 | Ja | 400 | 382 | 18 (4.5%) | 27 | 4 | 351 | 11 | 35 (3) | 13381.30 | 236.17 | 200.00 | 1008.68 | **12608.79** | 3491.7 |
| `Career_Allround_NoPrem` | Karriere | 20 | Nein | 400 | 386 | 14 (3.5%) | 9 | 3 | 374 | 29 | 36 (1) | 6600.42 | 179.95 | 200.00 | 4649.91 | **2130.46** | 1523.2 |
| `Career_Allround_Prem` | Karriere | 20 | Ja | 400 | 374 | 26 (6.5%) | 27 | 2 | 345 | 28 | 34 (0) | 7285.71 | 232.22 | 200.00 | 4199.98 | **3317.95** | 2011.7 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 385 | 15 (3.8%) | 16 | 0 | 369 | 22 | 40 (1) | 6044.70 | 153.51 | 0.00 | 5159.56 | **1038.65** | 1321.8 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 14 | 0 | 366 | 21 | 39 (2) | 5957.09 | 115.15 | 0.00 | 4644.73 | **1427.51** | 1580.5 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 385 | 15 (3.8%) | 13 | 1 | 371 | 21 | 38 (1) | 4766.02 | 47.70 | 0.00 | 7084.42 | **-2270.70** | 1596.9 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 13 | 1 | 372 | 20 | 31 (0) | 4662.26 | 95.27 | 0.00 | 6378.26 | **-1620.73** | 1919.1 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 375 | 25 (6.2%) | 20 | 2 | 353 | 11 | 30 (1) | 10479.11 | 1366.08 | 200.00 | 4403.56 | **7441.63** | 3300.3 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 388 | 12 (3.0%) | 15 | 2 | 371 | 11 | 43 (1) | 15607.46 | 305.89 | 200.00 | 3988.38 | **11924.97** | 4829.5 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 388 | 12 (3.0%) | 12 | 4 | 372 | 28 | 36 (2) | 9211.16 | 100.13 | 200.00 | 14209.07 | **-4897.78** | 2526.2 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 391 | 9 (2.2%) | 14 | 1 | 376 | 29 | 25 (1) | 7027.52 | 303.86 | 200.00 | 12810.73 | **-5479.35** | 2893.3 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `2142.26 S.` vs. **Mit Premium:** `3430.07 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 20 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 14 | 21 | 365 | 37 | 1.259 kg | 5769.94 |
| Lvl 20 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 16 | 34 | 350 | 38 | 0.913 kg | 4883.17 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 18 | 16 | 366 | 42 | 1.527 kg | 6569.77 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 17 | 14 | 369 | 37 | 1.230 kg | 5609.73 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 20 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 17 | 18 | 363 | 35 | 0.917 kg | 3161.86 |
| Lvl 20 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 17 | 27 | 351 | 36 | 0.826 kg | 4075.84 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 4 | 5 | 257 | 23 | 1.544 kg | 3106.24 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 15 | 11 | 239 | 26 | 1.929 kg | 3471.27 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 10 | 10 | 247 | 20 | 1.595 kg | 2953.45 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 20 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 8 | 12 | 179 | 16 | 2.269 kg | 5498.60 |
| Lvl 20 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 4 | 15 | 178 | 20 | 3.688 kg | 7796.09 |
| Lvl 20 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 9 | 16 | 172 | 19 | 2.698 kg | 5902.02 |
| Lvl 20 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 13 | 10 | 176 | 15 | 3.301 kg | 6205.16 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 3 | 92 | 12 | 3.029 kg | 2662.21 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 2 | 4 | 94 | 15 | 5.372 kg | 7203.10 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 8 | 2 | 89 | 4 | 3.134 kg | 1341.08 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 5 | 7 | 88 | 9 | 3.847 kg | 3551.81 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 3 | 91 | 5 | 4.101 kg | 2582.85 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 8 | 6 | 86 | 8 | 4.785 kg | 3063.20 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 7 | 89 | 6 | 3.679 kg | 2540.70 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 3 | 95 | 14 | 5.164 kg | 4331.25 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 20 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 4 | 4 | 124 | 9 | 1.109 kg | 1636.15 |
| Lvl 20 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 7 | 7 | 118 | 12 | 0.970 kg | 1642.82 |
| Lvl 20 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 10 | 3 | 120 | 16 | 1.033 kg | 1894.56 |
| Lvl 20 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 4 | 3 | 59 | 6 | 3.765 kg | 1892.53 |
| Lvl 20 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 4 | 3 | 61 | 6 | 2.648 kg | 1588.84 |
| Lvl 20 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 4 | 3 | 61 | 8 | 3.139 kg | 2353.32 |
| Lvl 20 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 2 | 8 | 53 | 3 | 3.587 kg | 1620.88 |
| Lvl 20 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 5 | 5 | 123 | 10 | 0.885 kg | 1481.48 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 1 | 2 | 87 | 10 | 1.469 kg | 1791.20 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 1 | 0 | 43 | 5 | 3.632 kg | 1360.72 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 1 | 2 | 42 | 3 | 4.328 kg | 1280.07 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 2 | 2 | 41 | 3 | 2.478 kg | 887.32 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 1 | 0 | 43 | 7 | 3.987 kg | 1741.90 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 2 | 4 | 83 | 10 | 1.421 kg | 1431.84 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 3 | 2 | 83 | 3 | 1.204 kg | 700.87 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 2 | 2 | 84 | 4 | 1.238 kg | 651.26 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 3 | 1 | 84 | 9 | 1.848 kg | 1245.36 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 3 | 39 | 5 | 5.618 kg | 1788.54 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 2 | 40 | 2 | 6.291 kg | 1839.84 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 0 | 4 | 39 | 0 | 2.569 kg | 588.41 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 2 | 40 | 0 | 5.540 kg | 1152.48 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_volhov`, Ticket = `ticket_boat_volh_120` (`25.00 S.` je 5-Tage-Ticket, `8` Tickets = `200.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 44 | 62 | 11 | 996 | 89.5% | 11 | 102 | 41374.62 |
| Ufer-Spinning | 1114 | 51 | 58 | 11 | 994 | 89.2% | 11 | 89 | 29398.30 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Wolchow)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Rapfen (`asp`) | **Ja** | Ja | 60 | 58 | 12 (1) | 37 / 1000 (5.41%) | shad_2571 (45) | 548:476 (4) | ✅ Machbar |
| 2 | Zope (`b_bream`) | **Ja** | Ja | 6 | 4 | 2 (0) | 0 / 1000 (0.00%) | Wurm (4) | 95:100 (3) | ✅ Machbar (L12) |
| 3 | Brachse (`bream`) | **Ja** | Ja | 67 | 89 | 13 (1) | 24 / 1000 (8.33%) | Käsewürfel (38) | 332:492 (6) | ✅ Machbar |
| 4 | Quappe (`burbot`) | **Ja** | Ja | 40 | 88 | 20 (1) | 41 / 1000 (9.76%) | softplastic_m_1953 (44) | 652:460 (6) | ✅ Machbar |
| 5 | Rotauge (`c.roach`) | **Ja** | Ja | 166 | 162 | 32 (1) | 35 / 1000 (8.57%) | Käsewürfel (98) | 308:516 (10) | ✅ Machbar |
| 6 | Nase (`c_nase`) | **Ja** | Ja | 4 | 2 | 1 (0) | 1 / 1000 (0.00%) | muckworm (3) | 131:97 (2) | ✅ Machbar |
| 7 | Hasel (`dace`) | **Ja** | Ja | 73 | 62 | 12 (0) | 17 / 1000 (5.88%) | Eintagsfliege (44) | 556:499 (7) | ✅ Machbar |
| 8 | Zander (`e.pikeperch`) | **Ja** | Ja | 111 | 160 | 31 (1) | 28 / 1000 (3.57%) | shad_2571 (71) | 106:118 (17) | ✅ Machbar |
| 9 | Gründling (`gudgeon`) | **Ja** | Ja | 80 | 27 | 8 (0) | 2 / 1000 (100.00%) | Wurm (34) | 556:499 (5) | ✅ Machbar (L12) |
| 10 | Ladoga Lachs (`l_salmon`) | **Ja** | Ja | 14 | 18 | 2 (0) | 0 / 1000 (0.00%) | shad_2571 (16) | 665:462 (2) | ✅ Machbar (L12) |
| 11 | Hecht (`n.pike`) | **Ja** | Ja | 148 | 182 | 39 (2) | 0 / 1000 (0.00%) | shad_2571 (64) | 131:97 (14) | ✅ Machbar |
| 12 | Flussbarsch (`perch`) | **Ja** | Ja | 492 | 503 | 103 (6) | 95 / 1000 (12.63%) | spoon_2400 (142) | Grundrauschen_90_90 (26) | ✅ Machbar |
| 13 | Kaulbarsch (`ruffe`) | **Ja** | Ja | 110 | 175 | 30 (0) | 16 / 1000 (6.25%) | Blutegel (102) | 484:492 (11) | ✅ Machbar |
| 14 | Güster (`s.bream`) | **Ja** | Ja | 40 | 81 | 13 (0) | 49 / 1000 (10.20%) | Käsewürfel (58) | 588:100 (5) | ✅ Machbar |
| 15 | Aland (`s.orfe`) | **Ja** | Ja | 256 | 208 | 50 (2) | 157 / 1000 (12.10%) | spoon_2400 (111) | 129:94 (17) | ✅ Machbar |
| 16 | Zährte (`v_bream`) | **Ja** | Ja | 0 | 1 | 0 (0) | 2 / 1000 (0.00%) | muckworm (1) | 572:620 (1) | ⚠️ 0 Trophies |
| 17 | Zwergmaräne (`vendace`) | **Ja** | Ja | 14 | 23 | 4 (0) | 3 / 1000 (0.00%) | spoon_2400 (14) | 98:106 (8) | ✅ Machbar |
| 18 | Zobel (`wa_bream`) | **Ja** | Ja | 22 | 11 | 5 (0) | 1 / 1000 (0.00%) | Blutwurm (8) | 131:97 (9) | ✅ Machbar |
| 19 | Atlantischer Lachs (`a_salmon`) | Nein | Ja | 8 | 24 | 3 (0) | 1 / 1000 (0.00%) | shad_2571 (21) | 88:102 (3) | ✅ Machbar |
| 20 | Karausche (`c.carp`) | Nein | Ja | 179 | 142 | 24 (1) | 32 / 1000 (6.25%) | Maiskörner (135) | 724:124 (9) | ✅ Machbar |
| 21 | Laube (`c_bleak`) | Nein | Ja | 48 | 22 | 11 (0) | 2 / 1000 (0.00%) | Fliegen (25) | 164:260 (4) | ✅ Machbar |
| 22 | Flusskrebs (`crawfish`) | Nein | Ja | 139 | 102 | 20 (0) | 89 / 1000 (14.61%) | Fischstücke (145) | 128:90 (13) | ✅ Machbar |
| 23 | Fluss-Wandermuschel (`dreissena`) | Nein | Ja | 38 | 29 | 5 (1) | 19 / 1000 (21.05%) | muckworm (20) | 572:620 (4) | ✅ Machbar |
| 24 | Aal (`eel`) | Nein | Ja | 0 | 1 | 0 (0) | 0 / 1000 (0.00%) | Fischstücke (1) | 108:96 (1) | ⚠️ 0 Trophies |
| 25 | Flussmuschel (`freshwater_mussel`) | Nein | Ja | 63 | 38 | 12 (0) | 8 / 1000 (0.00%) | muckworm (49) | 484:660 (4) | ✅ Machbar |
| 26 | Wels (`w_catfish`) | Nein | Ja | 47 | 90 | 0 (0) | 21 / 1000 (9.52%) | Fischstücke (32) | 92:98 (6) | ⚠️ 0 Trophies |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: Zährte (`v_bream`: 1 Fänge, Audit 2/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Maiskörner (`corn`) | Pose | 619 | 567 | 91.6% | 3.9% | 4.5% | 33 | Karausche (135), Giebel (111), Schleie (87) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 556 | 498 | 89.6% | 4.1% | 5.0% | 46 | Flussbarsch (142), Aland (111), Döbel (69) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 479 | 446 | 93.1% | 4.0% | 2.9% | 45 | Flussbarsch (69), Kaulbarsch (57), Schläfergrundel (51) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 478 | 426 | 89.1% | 3.6% | 7.3% | 50 | Flussbarsch (56), Kaulbarsch (37), Rotauge (36) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 478 | 425 | 88.9% | 4.6% | 4.6% | 31 | Schläfergrundel (230), Flusskrebs (145), Wels (32) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 409 | 379 | 92.7% | 3.9% | 3.4% | 42 | Rotauge (98), Güster (58), Schuppenkarpfen (52) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 409 | 376 | 91.9% | 4.6% | 3.4% | 57 | Kaulbarsch (34), Flussbarsch (29), Aland (28) | ✅ Funktioniert |
| softplastic_g_1285 (`softplastic_g_1285`) | Spinning | 291 | 266 | 91.4% | 3.1% | 4.5% | 26 | Flussbarsch (120), Hecht (44), Quappe (38) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 262 | 90.7% | 4.5% | 4.8% | 23 | Zander (71), Hecht (64), Rapfen (45) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 289 | 262 | 90.7% | 4.2% | 4.2% | 25 | Flussbarsch (118), Hecht (46), Quappe (44) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 268 | 242 | 90.3% | 3.4% | 6.3% | 25 | Flussbarsch (111), Hecht (57), Zander (40) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 267 | 235 | 88.0% | 3.0% | 7.1% | 32 | Flussbarsch (115), Hecht (48), Quappe (33) | ✅ Funktioniert |
| Erbsenbrei (`porridge_pea`) | Grund | 266 | 235 | 88.3% | 6.0% | 5.6% | 21 | Giebel (80), Rotauge (64), Karausche (61) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 267 | 225 | 84.3% | 7.9% | 6.4% | 14 | Flussbarsch (55), Aland (49), Döbel (37) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 217 | 203 | 93.5% | 1.8% | 4.6% | 24 | Aland (55), Grasfrosch (47), Hasel (35) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 214 | 201 | 93.9% | 3.3% | 2.8% | 20 | Kaulbarsch (102), Flussbarsch (68), Brachse (26) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 212 | 191 | 90.1% | 2.4% | 7.5% | 15 | Flussbarsch (31), Kaulbarsch (21), Döbel (18) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 196 | 184 | 93.9% | 2.6% | 3.6% | 18 | Kaulbarsch (31), Flussbarsch (19), Karausche (18) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 196 | 180 | 91.8% | 5.6% | 2.6% | 21 | Aland (77), Hasel (44), Grasfrosch (35) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 100:95 | Spot (2.4 m) | Atlantischer Lachs | 85 | 78 | 0 (0.0%) | 78 | 10 | Flussbarsch (11), Hecht (9), Aland (6) | ⚠️ 0 % Zielfisch |
| 102:114 | Spot (2.4 m) | Atlantischer Lachs | 84 | 78 | 0 (0.0%) | 78 | 7 | Aland (14), Flussbarsch (11), Hecht (11) | ⚠️ 0 % Zielfisch |
| 106:118 | Spot (2.4 m) | Atlantischer Lachs | 83 | 73 | 0 (0.0%) | 73 | 3 | Zander (17), Flussbarsch (9), Döbel (8) | ⚠️ 0 % Zielfisch |
| 108:96 | Spot (2.4 m) | Atlantischer Lachs | 82 | 75 | 0 (0.0%) | 75 | 11 | Flussbarsch (10), Zwergmaräne (7), Aland (7) | ⚠️ 0 % Zielfisch |
| 109:90 | Spot (2.4 m) | Flusskrebs | 81 | 72 | 3 (4.2%) | 69 | 6 | Flussbarsch (13), Giebel (9), Hecht (7) | ✅ OK |
| 111:126 | Spot (2.4 m) | Flusskrebs | 80 | 78 | 3 (3.8%) | 75 | 5 | Flussbarsch (17), Aland (11), Hasel (4) | ✅ OK |
| 112:102 | Spot (2.4 m) | Rotauge | 80 | 69 | 2 (2.9%) | 67 | 10 | Flussbarsch (14), Aland (11), Hecht (7) | ✅ OK |
| 115:108 | Spot (2.4 m) | Rapfen | 80 | 72 | 1 (1.4%) | 71 | 8 | Flussbarsch (11), Schläfergrundel (8), Rotauge (7) | ✅ OK |
| 119:112 | Spot (2.4 m) | Zope | 80 | 77 | 0 (0.0%) | 77 | 7 | Flussbarsch (11), Kaulbarsch (9), Zander (6) | ⚠️ 0 % Zielfisch |
| 121:122 | Spot (2.4 m) | Karausche | 80 | 74 | 2 (2.7%) | 72 | 6 | Flussbarsch (15), Aland (10), Rotauge (7) | ✅ OK |
| 124:88 | Spot (2.4 m) | Zope | 81 | 74 | 0 (0.0%) | 74 | 8 | Flussbarsch (10), Zander (7), Aland (6) | ⚠️ 0 % Zielfisch |
| 127:43 | Spot (2.4 m) | Karausche | 82 | 72 | 4 (5.6%) | 68 | 11 | Flussbarsch (24), Schleie (6), Schuppenkarpfen (4) | ✅ OK |
| 127:90 | Spot (2.4 m) | Karausche | 83 | 67 | 4 (6.0%) | 63 | 9 | Flussbarsch (23), Flusskrebs (12), Schläfergrundel (6) | ✅ OK |
| 128:90 | Spot (4.5 m) | Aal | 84 | 79 | 0 (0.0%) | 79 | 8 | Flussbarsch (24), Flusskrebs (13), Aland (7) | ⚠️ 0 % Zielfisch |
| 128:91 | Spot (4.5 m) | Aal | 85 | 75 | 0 (0.0%) | 75 | 6 | Flussbarsch (23), Aland (8), Flusskrebs (6) | ⚠️ 0 % Zielfisch |
| 129:94 | Spot (2.4 m) | Zope | 86 | 75 | 0 (0.0%) | 75 | 6 | Aland (17), Zander (10), Hecht (8) | ⚠️ 0 % Zielfisch |
| 131:97 | Spot (2.4 m) | Gründling | 87 | 82 | 2 (2.4%) | 80 | 7 | Hecht (14), Flussbarsch (12), Zobel (9) | ✅ OK |
| 134:99 | Spot (2.4 m) | Gründling | 88 | 82 | 4 (4.9%) | 78 | 5 | Flussbarsch (22), Aland (9), Schläfergrundel (7) | ✅ OK |
| 164:228 | Spot (2.4 m) | Flussbarsch | 89 | 81 | 11 (13.6%) | 70 | 7 | Flussbarsch (11), Kaulbarsch (7), Karausche (5) | ✅ OK |
| 164:260 | Spot (4.5 m) | Quappe | 90 | 84 | 3 (3.6%) | 81 | 7 | Flussbarsch (10), Schläfergrundel (9), Aland (7) | ✅ OK |
| 228:732 | Spot (2.4 m) | Nase | 91 | 77 | 0 (0.0%) | 77 | 11 | Flussbarsch (10), Zander (8), Hecht (6) | ⚠️ 0 % Zielfisch |
| 308:516 | Spot (2.4 m) | Flussbarsch | 92 | 83 | 8 (9.6%) | 75 | 15 | Aland (10), Rotauge (10), Schläfergrundel (9) | ✅ OK |
| 308:580 | Spot (2.4 m) | Nase | 93 | 82 | 0 (0.0%) | 82 | 6 | Flussbarsch (11), Rotauge (8), Hecht (7) | ⚠️ 0 % Zielfisch |
| 332:484 | Spot (4.5 m) | Quappe | 94 | 89 | 2 (2.2%) | 87 | 5 | Flussbarsch (14), Rotauge (10), Schläfergrundel (6) | ✅ OK |
| 332:492 | Spot (2.4 m) | Flussbarsch | 95 | 88 | 11 (12.5%) | 77 | 11 | Flussbarsch (11), Hecht (9), Brachse (6) | ✅ OK |
| 355:476 | Spot (2.4 m) | Flussbarsch | 96 | 83 | 14 (16.9%) | 69 | 7 | Flussbarsch (14), Aland (8), Kaulbarsch (6) | ✅ OK |
| 356:484 | Spot (2.4 m) | Zwergmaräne | 96 | 88 | 0 (0.0%) | 88 | 6 | Flussbarsch (12), Hecht (10), Döbel (10) | ⚠️ 0 % Zielfisch |
| 362:487 | Spot (2.4 m) | Brachse | 96 | 87 | 2 (2.3%) | 85 | 9 | Flussbarsch (17), Aland (8), Rotauge (7) | ✅ OK |
| 372:312 | Spot (2.4 m) | Brachse | 96 | 88 | 3 (3.4%) | 85 | 11 | Flussbarsch (14), Aland (6), Schläfergrundel (6) | ✅ OK |
| 380:316 | Spot (2.4 m) | Brachse | 96 | 80 | 3 (3.8%) | 77 | 5 | Flussbarsch (16), Aland (8), Schläfergrundel (5) | ✅ OK |
| 404:690 | Spot (2.4 m) | Flussbarsch | 96 | 88 | 9 (10.2%) | 79 | 8 | Zander (11), Karausche (9), Flussbarsch (9) | ✅ OK |
| 452:500 | Spot (2.4 m) | Nase | 96 | 82 | 0 (0.0%) | 82 | 6 | Flussbarsch (10), Aland (8), Giebel (7) | ⚠️ 0 % Zielfisch |
| 460:512 | Spot (2.4 m) | Brachse | 96 | 81 | 1 (1.2%) | 80 | 3 | Flussbarsch (11), Hecht (7), Karausche (6) | ✅ OK |
| 466:507 | Spot (2.4 m) | Brachse | 96 | 84 | 3 (3.6%) | 81 | 5 | Flussbarsch (14), Kaulbarsch (8), Schläfergrundel (6) | ✅ OK |
| 484:492 | Spot (2.4 m) | Nase | 96 | 89 | 0 (0.0%) | 89 | 9 | Flussbarsch (12), Kaulbarsch (11), Aland (8) | ⚠️ 0 % Zielfisch |
| 484:660 | Spot (2.4 m) | Brachse | 96 | 94 | 4 (4.3%) | 90 | 11 | Flussbarsch (10), Aland (10), Hecht (7) | ✅ OK |
| 492:660 | Spot (4.5 m) | Quappe | 96 | 91 | 5 (5.5%) | 86 | 4 | Flussbarsch (14), Hecht (10), Aland (8) | ✅ OK |
| 494:535 | Spot (2.4 m) | Zwergmaräne | 96 | 81 | 1 (1.2%) | 80 | 8 | Flussbarsch (14), Aland (6), Zander (6) | ✅ OK |
| 496:521 | Spot (2.4 m) | Flussbarsch | 96 | 85 | 19 (22.4%) | 66 | 7 | Flussbarsch (19), Zander (8), Rotauge (5) | ✅ OK |
| 500:612 | Spot (4.5 m) | Quappe | 96 | 87 | 1 (1.1%) | 86 | 7 | Flussbarsch (14), Giebel (7), Hecht (7) | ✅ OK |
| 512:487 | Spot (4.5 m) | Quappe | 96 | 87 | 2 (2.3%) | 85 | 7 | Flussbarsch (14), Hecht (7), Karausche (7) | ✅ OK |
| 524:476 | Spot (2.4 m) | Brachse | 96 | 88 | 0 (0.0%) | 88 | 9 | Flussbarsch (16), Schläfergrundel (9), Kaulbarsch (7) | ⚠️ 0 % Zielfisch |
| 530:468 | Spot (2.4 m) | Brachse | 96 | 82 | 3 (3.7%) | 79 | 4 | Flussbarsch (10), Schläfergrundel (8), Giebel (7) | ✅ OK |
| 532:588 | Spot (2.4 m) | Flussbarsch | 96 | 91 | 15 (16.5%) | 76 | 12 | Flussbarsch (15), Giebel (8), Kaulbarsch (7) | ✅ OK |
| 545:468 | Spot (2.4 m) | Brachse | 96 | 83 | 1 (1.2%) | 82 | 8 | Flussbarsch (15), Aland (10), Schläfergrundel (9) | ✅ OK |
| 548:476 | Spot (2.4 m) | Zwergmaräne | 96 | 90 | 2 (2.2%) | 88 | 6 | Flussbarsch (16), Aland (10), Karausche (8) | ✅ OK |
| 556:499 | Spot (4.5 m) | Quappe | 96 | 87 | 0 (0.0%) | 87 | 7 | Flussbarsch (11), Schläfergrundel (7), Hasel (7) | ⚠️ 0 % Zielfisch |
| 564:100 | Spot (2.4 m) | Zwergmaräne | 96 | 91 | 0 (0.0%) | 91 | 13 | Flussbarsch (14), Rotauge (8), Zander (7) | ⚠️ 0 % Zielfisch |
| 564:695 | Spot (2.4 m) | Flussbarsch | 96 | 87 | 10 (11.5%) | 77 | 5 | Flussbarsch (10), Hecht (7), Zander (6) | ✅ OK |
| 572:620 | Spot (4.5 m) | Quappe | 96 | 87 | 2 (2.3%) | 85 | 8 | Flussbarsch (9), Karausche (8), Aland (7) | ✅ OK |
| 577:523 | Spot (4.5 m) | Quappe | 96 | 92 | 3 (3.3%) | 89 | 8 | Flussbarsch (18), Aland (10), Karausche (8) | ✅ OK |
| 588:100 | Spot (4.5 m) | Quappe | 96 | 88 | 2 (2.3%) | 86 | 10 | Flussbarsch (21), Kaulbarsch (8), Karausche (6) | ✅ OK |
| 612:932 | Spot (2.4 m) | Nase | 96 | 87 | 0 (0.0%) | 87 | 15 | Flussbarsch (14), Döbel (7), Karausche (7) | ⚠️ 0 % Zielfisch |
| 644:461 | Spot (2.4 m) | Flussbarsch | 96 | 87 | 14 (16.1%) | 73 | 6 | Flussbarsch (14), Rotauge (8), Karausche (7) | ✅ OK |
| 652:460 | Spot (4.5 m) | Quappe | 96 | 83 | 6 (7.2%) | 77 | 7 | Aland (14), Flussbarsch (13), Döbel (6) | ✅ OK |
| 659:476 | Spot (2.4 m) | Nase | 96 | 90 | 0 (0.0%) | 90 | 8 | Flussbarsch (15), Rotauge (10), Flusskrebs (8) | ⚠️ 0 % Zielfisch |
| 665:462 | Spot (2.4 m) | Zwergmaräne | 96 | 92 | 1 (1.1%) | 91 | 15 | Flussbarsch (16), Hecht (7), Karausche (7) | ✅ OK |
| 724:124 | Spot (2.4 m) | Brachse | 96 | 83 | 0 (0.0%) | 83 | 9 | Flussbarsch (9), Karausche (9), Aland (7) | ⚠️ 0 % Zielfisch |
| 748:684 | Spot (2.4 m) | Brachse | 96 | 88 | 1 (1.1%) | 87 | 9 | Flussbarsch (14), Aland (8), Flusskrebs (7) | ✅ OK |
| 795:520 | Spot (2.4 m) | Nase | 96 | 87 | 1 (1.1%) | 86 | 5 | Flussbarsch (14), Rotauge (8), Schläfergrundel (8) | ✅ OK |
| 820:572 | Spot (2.4 m) | Brachse | 95 | 91 | 2 (2.2%) | 89 | 10 | Flussbarsch (15), Giebel (8), Rotauge (7) | ✅ OK |
| 88:102 | Spot (2.4 m) | Flusskrebs | 94 | 88 | 6 (6.8%) | 82 | 8 | Flussbarsch (23), Karausche (8), Schläfergrundel (7) | ✅ OK |
| 92:98 | Spot (2.4 m) | Flusskrebs | 93 | 79 | 2 (2.5%) | 77 | 14 | Flussbarsch (17), Zander (8), Wels (6) | ✅ OK |
| 94:118 | Spot (2.4 m) | Fluss-Wandermuschel | 92 | 83 | 0 (0.0%) | 83 | 7 | Flussbarsch (10), Rotauge (8), Hecht (8) | ⚠️ 0 % Zielfisch |
| 95:100 | Spot (2.4 m) | Zander | 91 | 78 | 2 (2.6%) | 76 | 8 | Flussbarsch (14), Aland (11), Döbel (7) | ✅ OK |
| 95:110 | Spot (0.8 m) | Aland | 90 | 85 | 12 (14.1%) | 73 | 9 | Flussbarsch (22), Aland (12), Rotauge (8) | ✅ OK |
| 97:123 | Spot (2.4 m) | Hecht | 89 | 82 | 0 (0.0%) | 82 | 13 | Flussbarsch (22), Schläfergrundel (7), Döbel (5) | ⚠️ 0 % Zielfisch |
| 98:106 | Spot (2.4 m) | Rapfen | 88 | 83 | 1 (1.2%) | 82 | 9 | Flussbarsch (18), Aland (11), Zwergmaräne (8) | ✅ OK |
| Loch_10m_Staudamm_110_110 | Tiefes Loch (10.0 m) | Wels | 87 | 79 | 1 (1.3%) | 78 | 11 | Hecht (11), Flussbarsch (8), Rotauge (6) | ✅ OK |
| Grundrauschen_90_90 | Grundrauschen (3.0 m) |  | 86 | 81 | 0 (0.0%) | 0 | 7 | Flussbarsch (26), Rotauge (7), Giebel (6) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- Keine kompletten 0 %-Arten in diesem Lauf.
- **Ehrenfischer-Arten ohne Trophy:** Zährte (`v_bream`: 1 Fänge, Audit 2/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (22 Spots):** 100:95 (Atlantischer Lachs), 102:114 (Atlantischer Lachs), 106:118 (Atlantischer Lachs), 108:96 (Atlantischer Lachs), 119:112 (Zope), 124:88 (Zope), 128:90 (Aal), 128:91 (Aal), 129:94 (Zope), 228:732 (Nase), 308:580 (Nase), 356:484 (Zwergmaräne), 452:500 (Nase), 484:492 (Nase), 524:476 (Brachse), 556:499 (Quappe), 564:100 (Zwergmaräne), 612:932 (Nase), 659:476 (Nase), 724:124 (Brachse), 94:118 (Fluss-Wandermuschel), 97:123 (Hecht) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
