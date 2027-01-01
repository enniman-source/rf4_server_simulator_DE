# AP15 – Gewässer 11: Ladogasee (`level_006_ladoga`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Ladogasee) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_11_ladogasee_karriere_summary.csv`, `ap15_11_ladogasee_setups.csv`, `ap15_11_ladogasee_species_ehrenfischer.csv`, `ap15_11_ladogasee_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 26

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 483532 | 18453.60 | 385.00 | **18568.60** | 9/9 passend (L2-L26) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 590580 | 18262.99 | 346.50 | **18416.49** | 9/9 passend (L2-L26) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 769679 | 34102.60 | 1585.30 | **33017.30** | 9/9 passend (L2-L26) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1127265 | 37424.26 | 1426.77 | **36497.49** | 9/9 passend (L2-L26) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1786201 | 54803.42 | 794.80 | **54508.62** | 9/9 passend (L2-L26) |
| `Career_Spin_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 3474475 | 58633.55 | 715.32 | **58418.23** | 9/9 passend (L2-L26) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 733124 | 29845.33 | 1515.30 | **28830.03** | 9/9 passend (L2-L26) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1386866 | 37662.84 | 1363.77 | **36799.07** | 9/9 passend (L2-L26) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Ladogasee

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 26 | Nein | 400 | 386 | 14 (3.5%) | 15 | 1 | 370 | 19 | 37 (2) | 3832.35 | 347.60 | 0.00 | 1513.10 | **2666.85** | 833.4 |
| `Career_Pose_Prem` | Karriere | 26 | Ja | 400 | 382 | 18 (4.5%) | 20 | 0 | 362 | 20 | 25 (2) | 3789.52 | 191.59 | 0.00 | 1362.06 | **2619.05** | 1071.8 |
| `Career_Grund_NoPrem` | Karriere | 26 | Nein | 400 | 381 | 19 (4.8%) | 27 | 6 | 348 | 17 | 34 (1) | 5924.05 | 275.07 | 0.00 | 3931.92 | **2267.20** | 2076.2 |
| `Career_Grund_Prem` | Karriere | 26 | Ja | 400 | 383 | 17 (4.2%) | 22 | 12 | 349 | 19 | 29 (2) | 5448.62 | 77.64 | 0.00 | 3540.94 | **1985.32** | 2881.6 |
| `Career_Spin_NoPrem` | Karriere | 26 | Nein | 400 | 370 | 30 (7.5%) | 26 | 8 | 336 | 15 | 26 (1) | 8444.62 | 0.00 | 5280.00 | 6174.94 | **2269.68** | 2389.2 |
| `Career_Spin_Prem` | Karriere | 26 | Ja | 400 | 379 | 21 (5.2%) | 25 | 8 | 346 | 15 | 35 (1) | 11825.58 | 192.11 | 5280.00 | 6087.60 | **5930.09** | 3967.2 |
| `Career_Allround_NoPrem` | Karriere | 26 | Nein | 400 | 379 | 21 (5.2%) | 22 | 3 | 354 | 31 | 27 (3) | 6064.35 | 146.72 | 5280.00 | 9725.11 | **-3514.04** | 1856.6 |
| `Career_Allround_Prem` | Karriere | 26 | Ja | 400 | 386 | 14 (3.5%) | 27 | 4 | 355 | 27 | 30 (3) | 7651.87 | 532.35 | 5280.00 | 9282.14 | **-1097.92** | 2797.2 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 389 | 11 (2.8%) | 11 | 12 | 366 | 25 | 43 (2) | 7424.78 | 84.19 | 0.00 | 5158.60 | **2350.37** | 1484.3 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 9 | 8 | 367 | 22 | 34 (2) | 8789.53 | 66.47 | 0.00 | 4645.02 | **4210.98** | 3375.1 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 389 | 11 (2.8%) | 7 | 1 | 381 | 18 | 33 (1) | 7400.77 | 336.98 | 0.00 | 7087.62 | **650.13** | 2428.4 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 389 | 11 (2.8%) | 11 | 7 | 371 | 19 | 33 (0) | 6732.30 | 394.16 | 0.00 | 6377.97 | **748.49** | 2919.3 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 381 | 19 (4.8%) | 12 | 7 | 362 | 17 | 36 (1) | 10815.58 | 125.93 | 5280.00 | 9486.44 | **1455.07** | 3243.0 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 385 | 15 (3.8%) | 18 | 9 | 358 | 17 | 30 (3) | 13259.73 | 144.82 | 5280.00 | 9064.64 | **4339.91** | 4954.1 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 384 | 16 (4.0%) | 17 | 9 | 358 | 30 | 29 (2) | 7965.99 | 401.00 | 5280.00 | 19284.59 | **-10917.60** | 2706.9 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 16 | 5 | 363 | 31 | 30 (1) | 9537.84 | 248.85 | 5280.00 | 17886.99 | **-8100.30** | 3591.2 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `-346.54 S.` vs. **Mit Premium:** `1329.45 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 17 | 16 | 367 | 26 | 0.882 kg | 4145.59 |
| Lvl 26 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 15 | 19 | 365 | 36 | 0.801 kg | 3878.80 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 9 | 8 | 375 | 35 | 2.686 kg | 7863.44 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 18 | 12 | 358 | 42 | 1.838 kg | 8452.96 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 19 | 20 | 355 | 35 | 2.518 kg | 6210.54 |
| Lvl 26 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 17 | 29 | 342 | 28 | 2.643 kg | 5416.05 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 7 | 8 | 247 | 17 | 2.865 kg | 3453.71 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 9 | 5 | 250 | 28 | 2.379 kg | 5373.86 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 6 | 5 | 255 | 21 | 2.615 kg | 5806.17 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 14 | 16 | 164 | 13 | 2.433 kg | 3361.89 |
| Lvl 26 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 16 | 18 | 161 | 15 | 4.057 kg | 5658.48 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 7 | 9 | 179 | 15 | 2.632 kg | 4197.75 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 14 | 8 | 178 | 18 | 4.352 kg | 7169.35 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 4 | 93 | 9 | 3.532 kg | 1982.63 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 3 | 91 | 7 | 5.547 kg | 3941.51 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 7 | 5 | 87 | 12 | 3.810 kg | 3638.29 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 5 | 2 | 87 | 6 | 4.745 kg | 2968.94 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 2 | 91 | 11 | 3.699 kg | 3309.12 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 4 | 92 | 6 | 3.731 kg | 2295.87 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 6 | 5 | 88 | 7 | 4.622 kg | 3203.06 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 5 | 91 | 8 | 3.880 kg | 2893.90 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 7 | 120 | 11 | 0.699 kg | 1111.03 |
| Lvl 26 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 7 | 8 | 115 | 14 | 2.718 kg | 2585.51 |
| Lvl 26 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 7 | 4 | 121 | 11 | 2.286 kg | 2461.40 |
| Lvl 26 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 3 | 6 | 57 | 4 | 3.105 kg | 1849.99 |
| Lvl 26 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 3 | 6 | 58 | 3 | 3.645 kg | 1661.82 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 1 | 4 | 62 | 1 | 3.697 kg | 1097.62 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 5 | 6 | 55 | 3 | 4.474 kg | 1501.27 |
| Lvl 26 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 4 | 8 | 121 | 10 | 1.046 kg | 1945.88 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 2 | 4 | 83 | 9 | 2.246 kg | 2131.61 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 1 | 4 | 39 | 2 | 2.085 kg | 761.30 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 4 | 38 | 0 | 5.956 kg | 960.98 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 3 | 2 | 38 | 5 | 3.571 kg | 1364.48 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 4 | 3 | 37 | 7 | 5.860 kg | 2118.78 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 4 | 2 | 82 | 8 | 1.730 kg | 1208.25 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 11 | 1 | 75 | 4 | 2.565 kg | 1207.10 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 2 | 5 | 80 | 5 | 2.460 kg | 1228.75 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 2 | 1 | 84 | 8 | 3.565 kg | 2095.51 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 1 | 44 | 4 | 4.650 kg | 1525.98 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 2 | 40 | 2 | 3.221 kg | 980.34 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 1 | 41 | 3 | 2.961 kg | 1253.99 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 3 | 40 | 2 | 4.784 kg | 1157.02 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_006`, Ticket = `ticket_boat_ladoga_120` (`660.00 S.` je 5-Tage-Ticket, `8` Tickets = `5280.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 59 | 64 | 22 | 968 | 87.0% | 17 | 77 | 33308.26 |
| Ufer-Spinning | 1114 | 49 | 59 | 23 | 983 | 88.2% | 16 | 86 | 27546.10 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Ladogasee)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Ludoga-Saibling (`palia_lud`) | **Ja** | Ja | 23 | 23 | 8 (0) | 5 / 1000 (0.00%) | spoon_2400 (19) | 78:30 (22) | ✅ Machbar |
| 2 | Atlantischer Lachs (`a_salmon`) | Nein | Ja | 11 | 10 | 3 (0) | 0 / 1000 (0.00%) | spoon_2400 (7) | 38:58 (4) | ✅ Machbar |
| 3 | Ladoga Lachs (`l_salmon`) | **Ja** | Ja | 9 | 12 | 4 (0) | 0 / 1000 (0.00%) | shad_2556 (7) | 266:295 (4) | ✅ Machbar |
| 4 | Klotzsaibling (`palia_kr`) | **Ja** | Ja | 0 | 3 | 0 (0) | 3 / 1000 (0.00%) | spoon_2400 (2) | 266:295 (2) | ⚠️ 0 Trophies |
| 5 | Valaam-Buckelmaräne (`sig_valaam`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 6 | Vuoksi-Renke (`sig_vouksa`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 7 | Quappe (`burbot`) | Nein | Ja | 156 | 236 | 40 (1) | 97 / 1000 (11.34%) | Fischstücke (298) | 52:48 (30) | ✅ Machbar |
| 8 | Bachsaibling (`salvel_l`) | **Ja** | Ja | 46 | 74 | 11 (2) | 4 / 1000 (0.00%) | Fischstücke (70) | 44:52 (48) | ✅ Machbar |
| 9 | Baltischer Stör (`osetr_balt`) | Nein | Ja | 8 | 17 | 0 (0) | 10 / 1000 (10.00%) | shad_2571 (17) | 78:30 (4) | ⚠️ 0 Trophies |
| 10 | Schwarzes Felchen (`sig_black`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 11 | Ladogasee Felchen (`sig_o_l`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 12 | Ladoga-Stör (`l_sturgeon`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 13 | Svir Felchen (`sv_sig`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 14 | Zander (`e.pikeperch`) | **Ja** | Ja | 86 | 147 | 21 (0) | 54 / 1000 (5.56%) | Fischstücke (69) | 68:36 (25) | ✅ Machbar |
| 15 | Ludoga-Renke (`sig_ludoga`) | **Ja** | Ja | 11 | 16 | 2 (0) | 3 / 1000 (33.33%) | spoon_2400 (13) | 78:30 (6) | ✅ Machbar |
| 16 | Seeforelle (`gc_smelt`) | **Ja** | Ja | 54 | 57 | 10 (1) | 4 / 1000 (25.00%) | shad_2556 (30) | Grundrauschen_45_55 (24) | ✅ Machbar |
| 17 | Ripus-Maräne (`ripus`) | **Ja** | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Blutegel (1) | 96:24 (1) | ⚠️ 0 Trophies |
| 18 | Brachse (`bream`) | Nein | Ja | 69 | 89 | 10 (0) | 32 / 1000 (6.25%) | Blutegel (52) | 96:24 (16) | ✅ Machbar |
| 19 | Flussbarsch (`perch`) | Nein | Ja | 525 | 511 | 103 (5) | 109 / 1000 (12.84%) | spoon_2400 (159) | 72:46 (84) | ✅ Machbar |
| 20 | Wolchow-Renke (`sig`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 21 | Baikal-Maräne (`b_omul`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 22 | Stint (`e_smelt`) | **Ja** | Ja | 11 | 10 | 0 (0) | 0 / 1000 (0.00%) | Wurm (6) | 64:54 (13) | ⚠️ 0 Trophies |
| 23 | Zährte (`v_bream`) | **Ja** | Ja | 7 | 10 | 1 (1) | 1 / 1000 (0.00%) | muckworm (7) | 64:54 (3) | ✅ Machbar (L12) |
| 24 | Hecht (`n.pike`) | **Ja** | Nein | 148 | 209 | 28 (0) | 35 / 1000 (8.57%) | shad_2571 (107) | 64:54 (39) | ✅ Machbar |
| 25 | Zope (`b_bream`) | **Ja** | Nein | 6 | 11 | 2 (0) | 2 / 1000 (0.00%) | Wurm (6) | 64:54 (6) | ✅ Machbar |
| 26 | Rotauge (`c.roach`) | **Ja** | Nein | 151 | 108 | 25 (1) | 35 / 1000 (11.43%) | Wurm (83) | 28:70 (21) | ✅ Machbar |
| 27 | Zwergmaräne (`vendace`) | **Ja** | Nein | 10 | 14 | 2 (0) | 3 / 1000 (0.00%) | Eintagsfliege (7) | 52:48 (11) | ✅ Machbar |
| 28 | Dreistachliger Stichling (`stickleback_threesp`) | **Ja** | Nein | 49 | 41 | 8 (0) | 0 / 1000 (0.00%) | Blutwurm (37) | 88:28 (12) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0-Fänge: Valaam-Buckelmaräne (`sig_valaam`), Vuoksi-Renke (`sig_vouksa`), Wolchow-Renke (`sig`) | 0 Trophies trotz Fängen: Klotzsaibling (`palia_kr`: 3 Fänge, Audit 3/1000, 0.0% Trophy), Ripus-Maräne (`ripus`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Stint (`e_smelt`: 21 Fänge, Audit 0/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Wurm (`worm_01`) | Pose | 744 | 678 | 91.1% | 3.8% | 5.0% | 63 | Kaulbarsch (114), Flussbarsch (104), Karausche (90) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 775 | 657 | 84.8% | 4.9% | 3.4% | 49 | Quappe (298), Wels (209), Bachsaibling (70) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 724 | 652 | 90.1% | 3.9% | 6.1% | 63 | Karausche (91), Flussbarsch (76), Giebel (66) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 716 | 636 | 88.8% | 4.1% | 5.9% | 52 | Flussbarsch (159), Aland (142), Döbel (119) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 533 | 495 | 92.9% | 3.2% | 3.9% | 57 | Kaulbarsch (104), Karausche (92), Flussbarsch (77) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 462 | 436 | 94.4% | 3.0% | 2.6% | 44 | Aland (137), Hasel (81), Sumpfelritze (79) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 321 | 276 | 86.0% | 6.2% | 6.9% | 22 | Flussbarsch (126), Hecht (81), Seeforelle (30) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 321 | 264 | 82.2% | 7.8% | 6.5% | 20 | Flussbarsch (83), Quappe (59), Wels (42) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 291 | 263 | 90.4% | 4.5% | 4.1% | 21 | Flussbarsch (65), Aland (60), Döbel (39) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 289 | 262 | 90.7% | 4.5% | 4.2% | 27 | Flussbarsch (88), Hecht (53), Quappe (31) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 266 | 252 | 94.7% | 3.4% | 1.9% | 18 | Kaulbarsch (103), Flussbarsch (85), Brachse (52) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 250 | 86.5% | 2.8% | 4.8% | 21 | Hecht (107), Zander (44), Flussbarsch (40) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 246 | 233 | 94.7% | 3.7% | 1.6% | 19 | Kaulbarsch (34), Karausche (33), Sumpfelritze (28) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 212 | 198 | 93.4% | 3.3% | 3.3% | 18 | Aland (36), Grasfrosch (34), Sumpfelritze (34) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 211 | 194 | 91.9% | 5.2% | 2.8% | 17 | Kaulbarsch (30), Flussbarsch (21), Döbel (19) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 240:268 | Spot (2.4 m) | Ripus-Maräne | 305 | 276 | 0 (0.0%) | 276 | 28 | Flussbarsch (39), Quappe (21), Karausche (20) | ⚠️ 0 % Zielfisch |
| 248:276 | Spot (2.4 m) | Baikal-Maräne | 305 | 275 | 0 (0.0%) | 275 | 15 | Flussbarsch (33), Kaulbarsch (23), Aland (22) | ⚠️ 0 % Zielfisch |
| 254:282 | Spot (2.4 m) | Ripus-Maräne | 305 | 273 | 0 (0.0%) | 273 | 29 | Flussbarsch (45), Quappe (25), Kaulbarsch (22) | ⚠️ 0 % Zielfisch |
| 260:288 | Spot (2.4 m) | Wolchow-Renke | 305 | 270 | 0 (0.0%) | 270 | 32 | Flussbarsch (37), Quappe (25), Kaulbarsch (21) | ⚠️ 0 % Zielfisch |
| 266:295 | Spot (2.4 m) | Vuoksi-Renke | 305 | 265 | 0 (0.0%) | 265 | 20 | Flussbarsch (33), Aland (19), Sumpfelritze (17) | ⚠️ 0 % Zielfisch |
| 272:301 | Spot (2.4 m) | Baikal-Maräne | 304 | 275 | 0 (0.0%) | 275 | 24 | Flussbarsch (47), Quappe (26), Zander (19) | ⚠️ 0 % Zielfisch |
| 28:70 | Spot (2.4 m) | Zährte | 304 | 271 | 0 (0.0%) | 271 | 22 | Flussbarsch (67), Hecht (24), Kaulbarsch (23) | ⚠️ 0 % Zielfisch |
| 32:64 | Spot (2.4 m) | Flussbarsch | 304 | 272 | 73 (26.8%) | 199 | 26 | Flussbarsch (73), Hecht (28), Kaulbarsch (26) | ✅ OK |
| 38:58 | Spot (2.4 m) | Flussbarsch | 304 | 272 | 67 (24.6%) | 205 | 28 | Flussbarsch (67), Kaulbarsch (26), Zander (22) | ✅ OK |
| 44:52 | Spot (2.4 m) | Brachse | 304 | 270 | 6 (2.2%) | 264 | 26 | Bachsaibling (48), Flussbarsch (34), Aland (24) | ✅ OK |
| 52:48 | Spot (2.4 m) | Brachse | 305 | 272 | 5 (1.8%) | 267 | 22 | Flussbarsch (45), Quappe (30), Aland (21) | ✅ OK |
| 64:54 | Spot (2.4 m) | Atlantischer Lachs | 305 | 274 | 0 (0.0%) | 274 | 21 | Flussbarsch (50), Hecht (39), Wels (26) | ⚠️ 0 % Zielfisch |
| 68:36 | Spot (4.5 m) | Quappe | 305 | 269 | 20 (7.4%) | 249 | 15 | Flussbarsch (54), Zander (25), Quappe (20) | ✅ OK |
| 72:46 | Spot (2.4 m) | Atlantischer Lachs | 305 | 274 | 0 (0.0%) | 274 | 31 | Flussbarsch (84), Kaulbarsch (39), Wels (21) | ⚠️ 0 % Zielfisch |
| 78:30 | Spot (4.5 m) | Quappe | 305 | 277 | 24 (8.7%) | 253 | 18 | Flussbarsch (26), Quappe (24), Ludoga-Saibling (22) | ✅ OK |
| 84:38 | Spot (2.4 m) | Atlantischer Lachs | 305 | 280 | 3 (1.1%) | 277 | 31 | Flussbarsch (48), Aland (27), Quappe (23) | ✅ OK |
| 88:28 | Spot (4.5 m) | Quappe | 305 | 284 | 26 (9.2%) | 258 | 27 | Flussbarsch (49), Quappe (26), Sumpfelritze (25) | ✅ OK |
| 92:44 | Spot (2.4 m) | Atlantischer Lachs | 305 | 272 | 1 (0.4%) | 271 | 27 | Flussbarsch (55), Kaulbarsch (43), Wels (21) | ⚠️ 0 % Zielfisch |
| 96:24 | Spot (4.5 m) | Quappe | 305 | 274 | 18 (6.6%) | 256 | 22 | Flussbarsch (39), Aland (29), Quappe (18) | ✅ OK |
| Loch_14m_Ladoga_55_55 | Tiefes Loch (14.0 m) | char_l | 305 | 269 | 0 (0.0%) | 269 | 21 | Flussbarsch (72), Karausche (26), Wels (24) | ⚠️ 0 % Zielfisch |
| Grundrauschen_45_55 | Grundrauschen (4.0 m) |  | 305 | 282 | 0 (0.0%) | 0 | 26 | Aland (40), Flussbarsch (39), Seeforelle (24) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Valaam-Buckelmaräne (`sig_valaam`, Audit 0/1000), Vuoksi-Renke (`sig_vouksa`, Audit 0/1000), Schwarzes Felchen (`sig_black`, Audit 0/1000), Ladogasee Felchen (`sig_o_l`, Audit 0/1000), Ladoga-Stör (`l_sturgeon`, Audit 0/1000), Svir Felchen (`sv_sig`, Audit 0/1000), Wolchow-Renke (`sig`, Audit 0/1000), Baikal-Maräne (`b_omul`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Klotzsaibling (`palia_kr`: 3 Fänge, Audit 3/1000, 0.0% Trophy), Ripus-Maräne (`ripus`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Stint (`e_smelt`: 21 Fänge, Audit 0/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Hecht (`n.pike`), Zope (`b_bream`), Rotauge (`c.roach`), Zwergmaräne (`vendace`), Dreistachliger Stichling (`stickleback_threesp`) (erscheinen nur über Fallback) → in `loc_fish` für `拉多加湖` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (11 Spots):** 240:268 (Ripus-Maräne), 248:276 (Baikal-Maräne), 254:282 (Ripus-Maräne), 260:288 (Wolchow-Renke), 266:295 (Vuoksi-Renke), 272:301 (Baikal-Maräne), 28:70 (Zährte), 64:54 (Atlantischer Lachs), 72:46 (Atlantischer Lachs), 92:44 (Atlantischer Lachs), Loch_14m_Ladoga_55_55 (char_l) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Bootsticket-Preis (`ticket_boat_ladoga_120`):** Aktuell `660.00 S.` pro 5-Tage-Ticket (`5280.00 S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
