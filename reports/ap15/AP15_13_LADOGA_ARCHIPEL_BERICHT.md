# AP15 – Gewässer 13: Ladoga-Archipel (`level_011_ladoga_02`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Ladoga-Archipel) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_13_ladoga_archipel_karriere_summary.csv`, `ap15_13_ladoga_archipel_setups.csv`, `ap15_13_ladoga_archipel_species_ehrenfischer.csv`, `ap15_13_ladoga_archipel_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 27

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 452059 | 16938.75 | 385.00 | **17053.75** | 9/9 passend (L2-L27) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 605151 | 18079.20 | 346.50 | **18232.70** | 9/9 passend (L2-L27) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 760638 | 35894.55 | 1585.30 | **34809.25** | 9/9 passend (L2-L27) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1089049 | 38115.72 | 1426.77 | **37188.95** | 9/9 passend (L2-L27) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1852936 | 51656.50 | 794.80 | **51361.70** | 9/9 passend (L2-L27) |
| `Career_Spin_Prem` | Windenbach (5 Gew.) | Ja | 150 | 1800 | 3530547 | 60310.58 | 715.32 | **60095.26** | 9/9 passend (L2-L27) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 702345 | 28316.51 | 1515.30 | **27301.21** | 9/9 passend (L2-L27) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1426977 | 37452.97 | 1363.77 | **36589.20** | 9/9 passend (L2-L27) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Ladoga-Archipel

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 27 | Nein | 400 | 386 | 14 (3.5%) | 27 | 0 | 359 | 9 | 36 (5) | 4923.46 | 82.75 | 0.00 | 1510.46 | **3495.75** | 572.8 |
| `Career_Pose_Prem` | Karriere | 27 | Ja | 400 | 386 | 14 (3.5%) | 22 | 0 | 364 | 10 | 37 (2) | 5994.19 | 95.17 | 0.00 | 1362.49 | **4726.87** | 826.1 |
| `Career_Grund_NoPrem` | Karriere | 27 | Nein | 400 | 390 | 10 (2.5%) | 27 | 24 | 339 | 13 | 27 (1) | 3565.29 | 49.02 | 0.00 | 3929.76 | **-315.45** | 2651.7 |
| `Career_Grund_Prem` | Karriere | 27 | Ja | 400 | 383 | 17 (4.2%) | 11 | 27 | 345 | 17 | 31 (2) | 4790.77 | 157.75 | 0.00 | 3540.08 | **1408.44** | 3871.9 |
| `Career_Spin_NoPrem` | Karriere | 27 | Nein | 400 | 389 | 11 (2.8%) | 30 | 5 | 354 | 12 | 35 (2) | 7321.47 | 42.81 | 5280.00 | 6179.26 | **1185.02** | 1812.6 |
| `Career_Spin_Prem` | Karriere | 27 | Ja | 400 | 381 | 19 (4.8%) | 29 | 7 | 345 | 13 | 31 (1) | 8205.69 | 49.24 | 5280.00 | 6087.39 | **2167.54** | 2581.8 |
| `Career_Allround_NoPrem` | Karriere | 27 | Nein | 400 | 385 | 15 (3.8%) | 25 | 12 | 348 | 20 | 21 (2) | 3835.53 | 87.31 | 5280.00 | 9723.67 | **-5800.83** | 1346.7 |
| `Career_Allround_Prem` | Karriere | 27 | Ja | 400 | 380 | 20 (5.0%) | 19 | 7 | 354 | 25 | 28 (2) | 6282.71 | 163.12 | 5280.00 | 9281.92 | **-2836.09** | 2548.2 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 383 | 17 (4.2%) | 8 | 21 | 354 | 15 | 37 (3) | 5944.69 | 105.85 | 0.00 | 5154.76 | **895.78** | 2402.2 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 11 | 21 | 348 | 10 | 24 (1) | 5938.18 | 51.18 | 0.00 | 4639.55 | **1349.81** | 3696.6 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 378 | 22 (5.5%) | 6 | 10 | 362 | 16 | 19 (0) | 3979.70 | 31.69 | 0.00 | 7081.54 | **-3070.15** | 3171.3 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 392 | 8 (2.0%) | 18 | 12 | 362 | 16 | 21 (3) | 4628.44 | 29.00 | 0.00 | 6375.38 | **-1717.94** | 4200.2 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 387 | 13 (3.2%) | 11 | 16 | 360 | 14 | 29 (2) | 8924.71 | 61.35 | 5280.00 | 9485.80 | **-499.74** | 2955.4 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 16 | 19 | 345 | 15 | 28 (1) | 10077.74 | 93.23 | 5280.00 | 9060.90 | **1110.07** | 5066.8 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 383 | 17 (4.2%) | 18 | 19 | 346 | 27 | 29 (2) | 7510.40 | 109.30 | 5280.00 | 19280.75 | **-11661.05** | 2772.9 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 377 | 23 (5.8%) | 6 | 16 | 355 | 25 | 28 (2) | 6942.26 | 265.54 | 5280.00 | 17884.69 | **-10676.89** | 3767.2 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `-1971.33 S.` vs. **Mit Premium:** `-558.52 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 27 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 15 | 25 | 360 | 36 | 0.514 kg | 4798.26 |
| Lvl 27 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 13 | 24 | 363 | 37 | 0.630 kg | 6209.29 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 20 | 7 | 352 | 25 | 2.882 kg | 5100.55 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 17 | 12 | 350 | 36 | 3.427 kg | 6897.58 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 27 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 15 | 21 | 337 | 32 | 3.459 kg | 4466.41 |
| Lvl 27 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 12 | 17 | 347 | 26 | 3.538 kg | 3999.86 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 8 | 9 | 242 | 14 | 3.799 kg | 2954.47 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 11 | 4 | 246 | 16 | 4.188 kg | 3210.17 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 11 | 11 | 236 | 10 | 3.352 kg | 2492.23 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 27 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 6 | 13 | 180 | 15 | 1.728 kg | 3096.74 |
| Lvl 27 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 9 | 17 | 169 | 16 | 2.397 kg | 4439.10 |
| Lvl 27 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 4 | 13 | 179 | 14 | 2.072 kg | 3005.61 |
| Lvl 27 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 11 | 16 | 171 | 21 | 2.854 kg | 5018.95 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 6 | 3 | 89 | 5 | 2.201 kg | 1585.38 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 6 | 82 | 5 | 4.754 kg | 2020.45 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 6 | 1 | 91 | 5 | 2.581 kg | 1648.99 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 7 | 2 | 79 | 6 | 7.817 kg | 3760.49 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 2 | 1 | 95 | 13 | 4.460 kg | 3266.73 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 2 | 91 | 8 | 3.207 kg | 1838.35 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 5 | 86 | 9 | 5.583 kg | 2777.44 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 0 | 7 | 92 | 6 | 3.085 kg | 2188.02 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 27 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 2 | 9 | 121 | 6 | 0.619 kg | 2012.18 |
| Lvl 27 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 2 | 9 | 114 | 13 | 3.293 kg | 1450.17 |
| Lvl 27 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 6 | 6 | 116 | 6 | 2.774 kg | 943.74 |
| Lvl 27 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 4 | 6 | 55 | 5 | 1.821 kg | 1353.33 |
| Lvl 27 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 2 | 3 | 63 | 4 | 2.533 kg | 827.50 |
| Lvl 27 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 7 | 3 | 55 | 4 | 1.737 kg | 1250.18 |
| Lvl 27 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 6 | 0 | 59 | 1 | 2.688 kg | 968.15 |
| Lvl 27 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 6 | 8 | 119 | 10 | 0.456 kg | 1453.55 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 3 | 2 | 81 | 5 | 3.259 kg | 1564.04 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 3 | 1 | 40 | 6 | 3.798 kg | 1000.14 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 3 | 4 | 36 | 3 | 3.532 kg | 1659.99 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 0 | 0 | 44 | 2 | 2.587 kg | 1002.48 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 1 | 2 | 40 | 4 | 5.997 kg | 1719.48 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 6 | 1 | 77 | 7 | 3.158 kg | 1207.86 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 5 | 3 | 76 | 6 | 4.283 kg | 1082.39 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 5 | 4 | 74 | 4 | 2.369 kg | 647.37 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 6 | 1 | 76 | 8 | 2.800 kg | 945.98 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 3 | 3 | 38 | 4 | 3.414 kg | 999.80 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 0 | 1 | 40 | 1 | 4.566 kg | 1036.39 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 1 | 41 | 6 | 3.521 kg | 1132.40 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 4 | 1 | 38 | 1 | 2.757 kg | 617.70 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_011`, Ticket = `ticket_boat_ladoga_2_120` (`660.00 S.` je 5-Tage-Ticket, `8` Tickets = `5280.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 51 | 61 | 41 | 960 | 86.3% | 16 | 76 | 26094.57 |
| Ufer-Spinning | 1114 | 46 | 50 | 25 | 993 | 89.1% | 13 | 88 | 22119.22 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Ladoga-Archipel)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Ludoga-Saibling (`palia_lud`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 2 | Atlantischer Lachs (`a_salmon`) | **Ja** | Ja | 3 | 5 | 1 (0) | 0 / 1000 (0.00%) | shad_2571 (4) | 238:270 (5) | ✅ Machbar (L12) |
| 3 | Ladoga Lachs (`l_salmon`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 4 | Klotzsaibling (`palia_kr`) | **Ja** | Ja | 0 | 1 | 0 (0) | 2 / 1000 (0.00%) | spoon_2400 (1) | 246:278 (1) | ⚠️ 0 Trophies |
| 5 | Valaam-Buckelmaräne (`sig_valaam`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 6 | Vuoksi-Renke (`sig_vouksa`) | **Ja** | Ja | 0 | 3 | 0 (0) | 0 / 1000 (0.00%) | Blutegel (3) | 252:284 (1) | ⚠️ 0 Trophies |
| 7 | Quappe (`burbot`) | **Ja** | Ja | 0 | 50 | 4 (1) | 39 / 1000 (2.56%) | softplastic_m_1953 (50) | 29:68 (5) | ✅ Machbar |
| 8 | Bachsaibling (`salvel_l`) | **Ja** | Ja | 5 | 14 | 5 (0) | 0 / 1000 (0.00%) | Fischstücke (7) | Loch_25m_Archipel_200_200 (7) | ✅ Machbar |
| 9 | Baltischer Stör (`osetr_balt`) | **Ja** | Ja | 4 | 43 | 0 (0) | 19 / 1000 (10.53%) | shad_2571 (43) | 94:48 (6) | ⚠️ 0 Trophies |
| 10 | Schwarzes Felchen (`sig_black`) | **Ja** | Ja | 8 | 11 | 2 (0) | 0 / 1000 (0.00%) | spoon_2400 (12) | 266:295 (3) | ✅ Machbar (L12) |
| 11 | Ladogasee Felchen (`sig_o_l`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 12 | Ladoga-Stör (`l_sturgeon`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 13 | Svir Felchen (`sv_sig`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 14 | Zander (`e.pikeperch`) | **Ja** | Ja | 9 | 18 | 2 (0) | 0 / 1000 (0.00%) | shad_2571 (11) | 246:278 (14) | ✅ Machbar |
| 15 | Ludoga-Renke (`sig_ludoga`) | **Ja** | Ja | 24 | 19 | 1 (0) | 5 / 1000 (0.00%) | spoon_2400 (21) | 48:50 (6) | ✅ Machbar |
| 16 | Seeforelle (`gc_smelt`) | **Ja** | Ja | 74 | 117 | 12 (0) | 9 / 1000 (11.11%) | shad_2571 (77) | 48:50 (15) | ✅ Machbar |
| 17 | Ripus-Maräne (`ripus`) | **Ja** | Ja | 0 | 3 | 0 (0) | 0 / 1000 (0.00%) | Blutegel (3) | 252:284 (1) | ⚠️ 0 Trophies |
| 18 | Brachse (`bream`) | Nein | Ja | 10 | 19 | 1 (0) | 53 / 1000 (16.98%) | Blutegel (13) | Grundrauschen_150_150 (10) | ✅ Machbar |
| 19 | Flussbarsch (`perch`) | **Ja** | Ja | 552 | 636 | 115 (7) | 142 / 1000 (6.34%) | spoon_2400 (232) | 82:54 (69) | ✅ Machbar |
| 20 | Wolchow-Renke (`sig`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 21 | Baikal-Maräne (`b_omul`) | Nein | Ja | 5 | 5 | 1 (0) | 1 / 1000 (0.00%) | spinnerbaits_2228 (10) | 62:34 (1) | ✅ Machbar (L12) |
| 22 | Stint (`e_smelt`) | **Ja** | Ja | 5 | 4 | 0 (0) | 0 / 1000 (0.00%) | muckworm (3) | 94:48 (3) | ⚠️ 0 Trophies |
| 23 | Zährte (`v_bream`) | Nein | Ja | 3 | 0 | 0 (0) | 1 / 1000 (0.00%) | muckworm (2) | 82:54 (2) | ⚠️ 0 Trophies |
| 24 | Zwergmaräne (`vendace`) | **Ja** | Nein | 24 | 17 | 3 (0) | 3 / 1000 (33.33%) | spoon_2400 (20) | 270:299 (6) | ✅ Machbar |
| 25 | Hecht (`n.pike`) | **Ja** | Nein | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 26 | Kaulbarsch (`ruffe`) | **Ja** | Nein | 108 | 225 | 35 (1) | 21 / 1000 (28.57%) | Blutegel (125) | 252:284 (23) | ✅ Machbar |
| 27 | Europäische Äsche (`a_grayling`) | **Ja** | Nein | 2 | 2 | 0 (0) | 0 / 1000 (0.00%) | shad_2556 (2) | Loch_25m_Archipel_200_200 (3) | ⚠️ 0 Trophies |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0-Fänge: Ludoga-Saibling (`palia_lud`), Ladoga Lachs (`l_salmon`), Valaam-Buckelmaräne (`sig_valaam`), Ladogasee Felchen (`sig_o_l`), Hecht (`n.pike`) | 0 Trophies trotz Fängen: Klotzsaibling (`palia_kr`: 1 Fänge, Audit 2/1000, 0.0% Trophy), Vuoksi-Renke (`sig_vouksa`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Baltischer Stör (`osetr_balt`: 47 Fänge, Audit 19/1000, 10.5% Trophy), Ripus-Maräne (`ripus`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Stint (`e_smelt`: 9 Fänge, Audit 0/1000, 0.0% Trophy), Europäische Äsche (`a_grayling`: 4 Fänge, Audit 0/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Wurm (`worm_01`) | Pose | 798 | 721 | 90.4% | 4.4% | 5.3% | 64 | Kaulbarsch (100), Flussbarsch (85), Rotauge (80) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 775 | 708 | 91.4% | 3.7% | 4.9% | 74 | Sumpfelritze (98), Dreistachliger Stichling (90), Aland (73) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 716 | 641 | 89.5% | 4.2% | 5.0% | 60 | Flussbarsch (232), Aland (167), Döbel (117) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 778 | 571 | 73.4% | 4.1% | 3.2% | 4 | Wels (563), Bachsaibling (7), Aal (1) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 612 | 552 | 90.2% | 3.4% | 4.2% | 41 | Aland (200), Flussbarsch (168), Döbel (85) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 532 | 499 | 93.8% | 2.4% | 3.8% | 47 | Kaulbarsch (104), Flussbarsch (93), Karausche (90) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 512 | 469 | 91.6% | 4.9% | 3.5% | 51 | Hasel (168), Sumpfelritze (137), Aland (135) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 321 | 269 | 83.8% | 7.2% | 7.8% | 23 | Flussbarsch (201), Seeforelle (55), Zander (5) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 289 | 260 | 90.0% | 4.2% | 3.8% | 20 | Flussbarsch (151), Quappe (50), Wels (32) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 266 | 250 | 94.0% | 4.9% | 1.1% | 15 | Kaulbarsch (125), Flussbarsch (94), Brachse (13) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 266 | 239 | 89.8% | 3.0% | 7.1% | 23 | Sumpfelritze (73), Hasel (56), Aland (48) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 231 | 79.9% | 3.8% | 4.5% | 20 | Flussbarsch (96), Seeforelle (77), Baltischer Stör (43) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 246 | 230 | 93.5% | 3.3% | 3.3% | 19 | Sumpfelritze (55), Dreistachliger Stichling (46), Hasel (30) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 238:270 | Spot (2.4 m) | Ripus-Maräne | 292 | 251 | 0 (0.0%) | 251 | 29 | Flussbarsch (59), Wels (30), Aland (27) | ⚠️ 0 % Zielfisch |
| 246:278 | Spot (2.4 m) | Baikal-Maräne | 292 | 258 | 1 (0.4%) | 257 | 16 | Flussbarsch (50), Wels (33), Aland (25) | ⚠️ 0 % Zielfisch |
| 252:284 | Spot (2.4 m) | Ripus-Maräne | 292 | 261 | 1 (0.4%) | 260 | 28 | Flussbarsch (54), Aland (36), Wels (34) | ⚠️ 0 % Zielfisch |
| 258:290 | Spot (2.4 m) | Wolchow-Renke | 292 | 256 | 0 (0.0%) | 256 | 16 | Flussbarsch (58), Aland (34), Wels (26) | ⚠️ 0 % Zielfisch |
| 266:295 | Spot (2.4 m) | Vuoksi-Renke | 291 | 251 | 0 (0.0%) | 251 | 22 | Flussbarsch (47), Aland (34), Wels (31) | ⚠️ 0 % Zielfisch |
| 270:299 | Spot (2.4 m) | Baikal-Maräne | 290 | 247 | 0 (0.0%) | 247 | 20 | Flussbarsch (51), Wels (30), Aland (29) | ⚠️ 0 % Zielfisch |
| 29:68 | Spot (2.4 m) | Zährte | 289 | 259 | 0 (0.0%) | 259 | 18 | Flussbarsch (51), Wels (34), Aland (28) | ⚠️ 0 % Zielfisch |
| 34:62 | Spot (2.4 m) | Flussbarsch | 288 | 248 | 58 (23.4%) | 190 | 23 | Flussbarsch (58), Aland (36), Wels (27) | ✅ OK |
| 40:56 | Spot (2.4 m) | Flussbarsch | 288 | 250 | 50 (20.0%) | 200 | 21 | Flussbarsch (50), Aland (32), Wels (22) | ✅ OK |
| 48:50 | Spot (2.4 m) | Brachse | 288 | 263 | 0 (0.0%) | 263 | 17 | Flussbarsch (56), Aland (31), Wels (31) | ⚠️ 0 % Zielfisch |
| 56:46 | Spot (2.4 m) | Brachse | 289 | 262 | 0 (0.0%) | 262 | 19 | Flussbarsch (65), Wels (31), Aland (31) | ⚠️ 0 % Zielfisch |
| 62:34 | Spot (4.5 m) | Quappe | 290 | 257 | 4 (1.6%) | 253 | 25 | Flussbarsch (55), Aland (36), Wels (26) | ✅ OK |
| 66:58 | Spot (2.4 m) | Atlantischer Lachs | 291 | 256 | 0 (0.0%) | 256 | 17 | Flussbarsch (57), Aland (33), Wels (30) | ⚠️ 0 % Zielfisch |
| 74:28 | Spot (4.5 m) | Quappe | 292 | 262 | 2 (0.8%) | 260 | 26 | Flussbarsch (58), Aland (36), Wels (34) | ⚠️ 0 % Zielfisch |
| 76:42 | Spot (2.4 m) | Atlantischer Lachs | 292 | 256 | 0 (0.0%) | 256 | 23 | Flussbarsch (48), Aland (29), Wels (27) | ⚠️ 0 % Zielfisch |
| 82:54 | Spot (2.4 m) | Atlantischer Lachs | 292 | 263 | 0 (0.0%) | 263 | 17 | Flussbarsch (69), Wels (31), Sumpfelritze (28) | ⚠️ 0 % Zielfisch |
| 86:36 | Spot (2.4 m) | Atlantischer Lachs | 292 | 249 | 0 (0.0%) | 249 | 16 | Flussbarsch (51), Wels (38), Aland (29) | ⚠️ 0 % Zielfisch |
| 90:26 | Spot (4.5 m) | Quappe | 292 | 253 | 4 (1.6%) | 249 | 24 | Flussbarsch (55), Wels (30), Aland (27) | ✅ OK |
| 94:48 | Spot (2.4 m) | Atlantischer Lachs | 292 | 259 | 0 (0.0%) | 259 | 17 | Flussbarsch (52), Aland (27), Wels (26) | ⚠️ 0 % Zielfisch |
| 98:22 | Spot (4.5 m) | Quappe | 292 | 257 | 1 (0.4%) | 256 | 24 | Flussbarsch (46), Aland (32), Wels (26) | ⚠️ 0 % Zielfisch |
| Loch_25m_Archipel_200_200 | Tiefes Loch (25.0 m) | char_l | 292 | 264 | 0 (0.0%) | 264 | 24 | Flussbarsch (46), Aland (36), Wels (30) | ⚠️ 0 % Zielfisch |
| Grundrauschen_150_150 | Grundrauschen (6.0 m) |  | 292 | 258 | 0 (0.0%) | 0 | 19 | Flussbarsch (52), Wels (36), Aland (26) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Ludoga-Saibling (`palia_lud`, Audit 0/1000), Ladoga Lachs (`l_salmon`, Audit 0/1000), Valaam-Buckelmaräne (`sig_valaam`, Audit 0/1000), Ladogasee Felchen (`sig_o_l`, Audit 0/1000), Ladoga-Stör (`l_sturgeon`, Audit 0/1000), Svir Felchen (`sv_sig`, Audit 0/1000), Wolchow-Renke (`sig`, Audit 0/1000), Hecht (`n.pike`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Klotzsaibling (`palia_kr`: 1 Fänge, Audit 2/1000, 0.0% Trophy), Vuoksi-Renke (`sig_vouksa`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Baltischer Stör (`osetr_balt`: 47 Fänge, Audit 19/1000, 10.5% Trophy), Ripus-Maräne (`ripus`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Stint (`e_smelt`: 9 Fänge, Audit 0/1000, 0.0% Trophy), Europäische Äsche (`a_grayling`: 4 Fänge, Audit 0/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Zwergmaräne (`vendace`), Hecht (`n.pike`), Kaulbarsch (`ruffe`), Europäische Äsche (`a_grayling`) (erscheinen nur über Fallback) → in `loc_fish` für `拉多加湖群岛` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (17 Spots):** 238:270 (Ripus-Maräne), 246:278 (Baikal-Maräne), 252:284 (Ripus-Maräne), 258:290 (Wolchow-Renke), 266:295 (Vuoksi-Renke), 270:299 (Baikal-Maräne), 29:68 (Zährte), 48:50 (Brachse), 56:46 (Brachse), 66:58 (Atlantischer Lachs), 74:28 (Quappe), 76:42 (Atlantischer Lachs), 82:54 (Atlantischer Lachs), 86:36 (Atlantischer Lachs), 94:48 (Atlantischer Lachs), 98:22 (Quappe), Loch_25m_Archipel_200_200 (char_l) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Bootsticket-Preis (`ticket_boat_ladoga_2_120`):** Aktuell `660.00 S.` pro 5-Tage-Ticket (`5280.00 S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
