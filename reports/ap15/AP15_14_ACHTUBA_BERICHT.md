# AP15 – Gewässer 14: Achtuba (`level_009_ahtuba`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Achtuba) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_14_achtuba_karriere_summary.csv`, `ap15_14_achtuba_setups.csv`, `ap15_14_achtuba_species_ehrenfischer.csv`, `ap15_14_achtuba_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 28

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 433966 | 18284.28 | 385.00 | **18399.28** | 9/9 passend (L2-L28) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 600196 | 22447.98 | 346.50 | **22601.48** | 9/9 passend (L2-L28) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 764258 | 36401.82 | 1585.30 | **35316.52** | 9/9 passend (L2-L28) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1205828 | 39620.03 | 1426.77 | **38693.26** | 9/9 passend (L2-L28) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1934832 | 52349.06 | 794.80 | **52054.26** | 9/9 passend (L2-L28) |
| `Career_Spin_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 3471689 | 64519.51 | 715.32 | **64304.19** | 9/9 passend (L2-L28) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 711633 | 27248.42 | 1515.30 | **26233.12** | 9/9 passend (L2-L28) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1292136 | 32917.55 | 1363.77 | **32053.78** | 9/9 passend (L2-L28) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Achtuba

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 28 | Nein | 400 | 383 | 17 (4.2%) | 30 | 0 | 353 | 31 | 43 (4) | 4752.22 | 80.17 | 0.00 | 1509.02 | **3323.37** | 1085.8 |
| `Career_Pose_Prem` | Karriere | 28 | Ja | 400 | 386 | 14 (3.5%) | 16 | 0 | 370 | 28 | 34 (2) | 5954.65 | 214.50 | 0.00 | 1363.79 | **4805.36** | 2036.2 |
| `Career_Grund_NoPrem` | Karriere | 28 | Nein | 400 | 391 | 9 (2.2%) | 24 | 0 | 367 | 21 | 36 (0) | 3924.13 | 130.23 | 0.00 | 3936.48 | **117.88** | 650.7 |
| `Career_Grund_Prem` | Karriere | 28 | Ja | 400 | 391 | 9 (2.2%) | 30 | 0 | 361 | 23 | 33 (4) | 5644.79 | 149.76 | 0.00 | 3543.53 | **2251.02** | 1043.2 |
| `Career_Spin_NoPrem` | Karriere | 28 | Nein | 400 | 383 | 17 (4.2%) | 21 | 0 | 362 | 9 | 42 (4) | 9265.72 | 123.97 | 5280.00 | 6181.18 | **3208.51** | 1631.2 |
| `Career_Spin_Prem` | Karriere | 28 | Ja | 400 | 384 | 16 (4.0%) | 26 | 1 | 357 | 10 | 40 (4) | 12811.47 | 118.02 | 5280.00 | 6089.98 | **6839.51** | 2567.1 |
| `Career_Allround_NoPrem` | Karriere | 28 | Nein | 400 | 382 | 18 (4.5%) | 25 | 2 | 355 | 34 | 35 (3) | 6578.63 | 58.83 | 5280.00 | 9725.35 | **-3087.89** | 1250.6 |
| `Career_Allround_Prem` | Karriere | 28 | Ja | 400 | 384 | 16 (4.0%) | 25 | 0 | 359 | 35 | 31 (2) | 6849.03 | 40.20 | 5280.00 | 9283.00 | **-2393.77** | 1664.1 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 378 | 22 (5.5%) | 8 | 2 | 368 | 28 | 33 (3) | 9274.11 | 58.83 | 0.00 | 5159.24 | **4173.70** | 1745.0 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 377 | 23 (5.8%) | 10 | 7 | 360 | 28 | 36 (3) | 10912.81 | 24.54 | 0.00 | 4643.01 | **6294.34** | 2946.8 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 382 | 18 (4.5%) | 9 | 0 | 373 | 21 | 37 (1) | 7055.47 | 34.96 | 0.00 | 7085.06 | **5.37** | 2285.4 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 382 | 18 (4.5%) | 12 | 0 | 370 | 21 | 38 (2) | 9580.08 | 0.00 | 0.00 | 6377.69 | **3202.39** | 3886.6 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 380 | 20 (5.0%) | 17 | 0 | 363 | 10 | 31 (1) | 10755.72 | 0.00 | 5280.00 | 9486.76 | **1268.96** | 2070.3 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 20 | 1 | 365 | 10 | 28 (1) | 10268.12 | 118.02 | 5280.00 | 9066.66 | **1319.48** | 2505.7 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 381 | 19 (4.8%) | 16 | 0 | 365 | 32 | 39 (3) | 12289.16 | 137.59 | 5280.00 | 19286.83 | **-6860.08** | 2488.9 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 381 | 19 (4.8%) | 14 | 0 | 367 | 33 | 31 (2) | 10305.44 | 142.56 | 5280.00 | 17888.14 | **-7440.14** | 2976.8 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `268.73 S.` vs. **Mit Premium:** `1859.77 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 28 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 16 | 26 | 358 | 37 | 1.416 kg | 5077.28 |
| Lvl 28 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 15 | 20 | 365 | 40 | 1.481 kg | 5775.93 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 23 | 9 | 363 | 29 | 2.426 kg | 10296.34 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 22 | 9 | 365 | 40 | 2.120 kg | 9930.55 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 28 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 12 | 27 | 361 | 38 | 0.678 kg | 4623.62 |
| Lvl 28 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 6 | 27 | 367 | 31 | 0.749 kg | 5095.35 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 13 | 6 | 247 | 24 | 2.630 kg | 5117.85 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 10 | 8 | 249 | 27 | 3.232 kg | 5954.99 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 13 | 7 | 247 | 24 | 3.067 kg | 5575.66 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 28 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 11 | 9 | 180 | 21 | 2.083 kg | 4353.25 |
| Lvl 28 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 11 | 12 | 176 | 22 | 2.042 kg | 5177.38 |
| Lvl 28 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 6 | 19 | 175 | 19 | 2.055 kg | 6107.36 |
| Lvl 28 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 5 | 7 | 188 | 20 | 2.052 kg | 6538.89 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 6 | 5 | 89 | 8 | 2.218 kg | 3274.05 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 2 | 96 | 11 | 2.647 kg | 3577.71 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 4 | 6 | 90 | 9 | 1.623 kg | 1497.02 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 4 | 5 | 91 | 5 | 2.801 kg | 2263.90 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 7 | 5 | 88 | 5 | 2.587 kg | 3351.21 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 5 | 91 | 10 | 2.034 kg | 2781.33 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 3 | 92 | 6 | 2.498 kg | 2459.80 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 6 | 91 | 5 | 1.914 kg | 1868.69 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 28 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 10 | 9 | 113 | 11 | 1.797 kg | 1785.98 |
| Lvl 28 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 5 | 6 | 121 | 9 | 0.576 kg | 1073.88 |
| Lvl 28 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 6 | 12 | 115 | 7 | 0.706 kg | 1304.31 |
| Lvl 28 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 4 | 4 | 59 | 10 | 2.392 kg | 2261.15 |
| Lvl 28 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 2 | 4 | 61 | 6 | 2.079 kg | 1801.27 |
| Lvl 28 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 2 | 4 | 61 | 6 | 2.021 kg | 2042.38 |
| Lvl 28 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 0 | 4 | 63 | 7 | 1.924 kg | 1565.03 |
| Lvl 28 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 5 | 7 | 121 | 10 | 1.178 kg | 1668.44 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 10 | 3 | 77 | 6 | 2.097 kg | 2299.08 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 2 | 41 | 4 | 2.287 kg | 969.09 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 2 | 43 | 6 | 2.584 kg | 1713.54 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 0 | 3 | 42 | 5 | 3.343 kg | 1807.69 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 5 | 2 | 38 | 0 | 1.995 kg | 725.70 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 2 | 5 | 82 | 10 | 2.306 kg | 2014.12 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 4 | 1 | 83 | 7 | 2.810 kg | 1230.87 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 3 | 5 | 80 | 9 | 3.922 kg | 3298.86 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 6 | 2 | 80 | 9 | 3.962 kg | 3173.35 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 1 | 42 | 2 | 2.021 kg | 890.10 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 2 | 41 | 3 | 2.517 kg | 1453.56 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 1 | 41 | 5 | 2.808 kg | 2062.89 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 1 | 42 | 4 | 1.940 kg | 1082.49 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_009`, Ticket = `ticket_boat_ahtuba_120` (`660.00 S.` je 5-Tage-Ticket, `8` Tickets = `5280.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 37 | 52 | 3 | 1021 | 91.7% | 11 | 99 | 30549.49 |
| Ufer-Spinning | 1114 | 51 | 62 | 1 | 1000 | 89.8% | 10 | 100 | 31075.99 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Achtuba)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Seelaube (`shemaya`) | **Ja** | Ja | 21 | 15 | 4 (0) | 0 / 1000 (0.00%) | Eintagsfliege (15) | 42:98 (10) | ✅ Machbar |
| 2 | Persischer Stör (`p_sturgeon`) | **Ja** | Ja | 0 | 3 | 0 (0) | 0 / 1000 (0.00%) | Fischstücke (3) | 118:29 (1) | ⚠️ 0 Trophies |
| 3 | Braschnikow-Hering (`b_herring`) | **Ja** | Ja | 1 | 0 | 0 (0) | 0 / 1000 (0.00%) | Wurm (1) | 64:128 (1) | ⚠️ 0 Trophies |
| 4 | Kaspi-Maifisch (`c_herring`) | **Ja** | Ja | 5 | 8 | 0 (0) | 0 / 1000 (0.00%) | Eintagsfliege (8) | 51:138 (5) | ⚠️ 0 Trophies |
| 5 | Weißlachs (`wfish`) | **Ja** | Ja | 18 | 29 | 2 (0) | 0 / 1000 (0.00%) | shad_2571 (18) | 88:112 (10) | ✅ Machbar (L12) |
| 6 | Großmäuliger Büffelfisch (`buffalo`) | **Ja** | Ja | 14 | 28 | 7 (1) | 1 / 1000 (0.00%) | Maiskörner (33) | 60:133 (4) | ✅ Machbar |
| 7 | Kaspischer Schwarzrücken-Hering (`k_herring`) | **Ja** | Ja | 28 | 28 | 2 (0) | 16 / 1000 (0.00%) | spoon_2400 (21) | 141:97 (11) | ✅ Machbar |
| 8 | Schwarzer Büffelfisch (`bl_buffalo`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 9 | Wels (`w_catfish`) | **Ja** | Ja | 6 | 8 | 0 (0) | 0 / 1000 (0.00%) | spoon_2400 (4) | 132:115 (4) | ⚠️ 0 Trophies |
| 10 | Wildkarpfen (`common_carp`) | **Ja** | Ja | 34 | 112 | 21 (2) | 49 / 1000 (4.08%) | boils_cb_bg20 (63) | 36:106 (13) | ✅ Machbar |
| 11 | Marmorkarpfen (`bh_carp`) | **Ja** | Ja | 0 | 1 | 0 (0) | 0 / 1000 (0.00%) | Käsewürfel (1) | 144:101 (1) | ⚠️ 0 Trophies |
| 12 | Kaspische Forelle (`k_salmon`) | **Ja** | Ja | 1 | 2 | 0 (0) | 0 / 1000 (0.00%) | shad_2571 (2) | 42:98 (1) | ⚠️ 0 Trophies |
| 13 | Kutum (`kutum`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 14 | Beluga-Stör (`beluga`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 15 | Scherg (`st_sturgeon`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 16 | Sterlet (`sterlet`) | **Ja** | Ja | 1 | 5 | 0 (0) | 5 / 1000 (20.00%) | Blutegel (4) | 100:57 (3) | ⚠️ 0 Trophies |
| 17 | Ostbrasse (`e_bream`) | **Ja** | Ja | 11 | 0 | 0 (0) | 0 / 1000 (0.00%) | Wurm (8) | 67:108 (2) | ⚠️ 0 Trophies |
| 18 | Aral-Barbe (`sh_barbel`) | **Ja** | Ja | 10 | 13 | 1 (0) | 16 / 1000 (18.75%) | Fischstücke (20) | 100:57 (10) | ✅ Machbar |
| 19 | Südlicher Neunstachliger Stichling (`stickleback_ss`) | **Ja** | Ja | 73 | 0 | 6 (0) | 12 / 1000 (25.00%) | Wurm (40) | 122:27 (5) | ✅ Machbar (L12) |
| 20 | Glatt-Stör (`osetr_ship`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 21 | Silberkarpfen (`s_carp`) | **Ja** | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 22 | Rapfen (`asp`) | **Ja** | Ja | 161 | 235 | 41 (2) | 55 / 1000 (20.00%) | shad_2571 (166) | 90:74 (17) | ✅ Machbar |
| 23 | Weißer Amur (`g_carp`) | **Ja** | Ja | 23 | 89 | 6 (0) | 13 / 1000 (0.00%) | Maiskörner (53) | 141:98 (8) | ✅ Machbar |
| 24 | Kaspineunauge (`c_lamprey`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 25 | Russischer Stör (`r_sturgeon`) | **Ja** | Ja | 0 | 1 | 1 (0) | 0 / 1000 (0.00%) | Fischstücke (1) | Loch_15m_Achtuba_80_80 (1) | ✅ Machbar |
| 26 | Quappe (`burbot`) | **Ja** | Ja | 3 | 1 | 1 (0) | 0 / 1000 (0.00%) | softplastic_m_1333 (2) | 74:92 (2) | ✅ Machbar (L12) |
| 27 | Döbel (`e.chub`) | Nein | Ja | 124 | 207 | 26 (1) | 9 / 1000 (11.11%) | spoon_2400 (89) | 78:88 (12) | ✅ Machbar |
| 28 | Zander (`e.pikeperch`) | **Ja** | Ja | 16 | 24 | 2 (0) | 0 / 1000 (0.00%) | shad_2571 (12) | 42:98 (12) | ✅ Machbar |
| 29 | Flussmuschel (`freshwater_mussel`) | Nein | Ja | 50 | 22 | 6 (0) | 2 / 1000 (0.00%) | muckworm (36) | 96:104 (4) | ✅ Machbar |
| 30 | Sichling (`sabrefish`) | **Ja** | Ja | 4 | 3 | 0 (0) | 5 / 1000 (20.00%) | Eintagsfliege (3) | 64:128 (3) | ⚠️ 0 Trophies |
| 31 | Rotauge (`c.roach`) | Nein | Ja | 98 | 91 | 23 (6) | 21 / 1000 (9.52%) | muckworm (50) | 64:128 (12) | ✅ Machbar |
| 32 | Giebel (`crucian`) | Nein | Ja | 117 | 89 | 18 (0) | 26 / 1000 (11.54%) | Maiskörner (122) | 51:85 (14) | ✅ Machbar |
| 33 | Hecht (`n.pike`) | **Ja** | Ja | 43 | 56 | 9 (1) | 0 / 1000 (0.00%) | shad_2571 (23) | 64:128 (22) | ✅ Machbar |
| 34 | Rotfeder (`rudd`) | **Ja** | Ja | 38 | 30 | 3 (0) | 6 / 1000 (0.00%) | Eintagsfliege (16) | 42:98 (8) | ✅ Machbar |
| 35 | Aland (`s.orfe`) | **Ja** | Ja | 254 | 302 | 57 (7) | 166 / 1000 (6.63%) | spinnerbaits_2228 (173) | 42:98 (22) | ✅ Machbar |
| 36 | Schlammpeitzger (`vjun`) | **Ja** | Ja | 135 | 68 | 21 (0) | 5 / 1000 (0.00%) | Blutegel (129) | 78:88 (10) | ✅ Machbar |
| 37 | Albino-Wels (`w_catfish_a`) | Nein | Ja | 2 | 36 | 0 (0) | 1 / 1000 (0.00%) | Fischstücke (38) | 36:106 (4) | ⚠️ 0 Trophies |
| 38 | Laube (`c_bleak`) | **Ja** | Nein | 13 | 1 | 2 (0) | 7 / 1000 (14.29%) | Fliegen (6) | 126:122 (3) | ✅ Machbar (L12) |
| 39 | Nase (`c_nase`) | **Ja** | Nein | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 40 | Wobla (`vobla`) | **Ja** | Nein | 76 | 24 | 14 (2) | 2 / 1000 (0.00%) | Blutegel (53) | 101:57 (6) | ✅ Machbar |
| 41 | Zobel (`wa_bream`) | **Ja** | Nein | 11 | 4 | 3 (0) | 0 / 1000 (0.00%) | Wurm (5) | 64:128 (6) | ✅ Machbar |
| 42 | Zope (`b_bream`) | **Ja** | Nein | 4 | 1 | 1 (0) | 57 / 1000 (14.04%) | muckworm (3) | 100:57 (3) | ✅ Machbar (L12) |
| 43 | Kaulbarsch (`ruffe`) | **Ja** | Nein | 107 | 70 | 20 (1) | 1 / 1000 (0.00%) | Blutegel (94) | 104:59 (10) | ✅ Machbar |
| 44 | Hasel (`dace`) | **Ja** | Nein | 37 | 40 | 6 (2) | 19 / 1000 (5.26%) | Fliegen (23) | 126:122 (6) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0-Fänge: Schwarzer Büffelfisch (`bl_buffalo`), Kutum (`kutum`), Scherg (`st_sturgeon`), Glatt-Stör (`osetr_ship`), Silberkarpfen (`s_carp`), Nase (`c_nase`) | 0 Trophies trotz Fängen: Persischer Stör (`p_sturgeon`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Braschnikow-Hering (`b_herring`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Kaspi-Maifisch (`c_herring`: 13 Fänge, Audit 0/1000, 0.0% Trophy), Wels (`w_catfish`: 14 Fänge, Audit 0/1000, 0.0% Trophy), Marmorkarpfen (`bh_carp`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Kaspische Forelle (`k_salmon`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Sterlet (`sterlet`: 6 Fänge, Audit 5/1000, 20.0% Trophy), Ostbrasse (`e_bream`: 11 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 7 Fänge, Audit 5/1000, 20.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Fischstücke (`fish_pieces`) | Grund | 674 | 606 | 89.9% | 4.3% | 4.5% | 54 | Flusskrebs (538), Albino-Wels (38), Aral-Barbe (20) | ✅ Funktioniert |
| Maiskörner (`corn`) | Pose | 621 | 562 | 90.5% | 5.6% | 3.9% | 56 | Karausche (144), Giebel (122), Schleie (64) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 558 | 502 | 90.0% | 4.5% | 5.6% | 44 | Aland (173), Flussbarsch (125), Döbel (89) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 556 | 494 | 88.8% | 5.2% | 5.8% | 46 | Aland (165), Flussbarsch (126), Döbel (89) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 479 | 440 | 91.9% | 3.8% | 4.4% | 41 | Karausche (75), Rotauge (50), Gründling (49) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 479 | 439 | 91.6% | 4.2% | 4.2% | 49 | Schlammpeitzger (129), Kaulbarsch (94), Flussbarsch (79) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 478 | 420 | 87.9% | 3.3% | 8.8% | 43 | Karausche (45), Südlicher Neunstachliger Stichling (40), Rotauge (38) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 270 | 93.4% | 2.8% | 3.8% | 25 | Rapfen (166), Flussbarsch (49), Hecht (23) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 288 | 269 | 93.4% | 2.8% | 3.5% | 26 | Flussbarsch (237), Hecht (19), Zander (9) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 268 | 246 | 91.8% | 3.4% | 4.9% | 30 | Flussbarsch (128), Rapfen (92), Hecht (13) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 268 | 240 | 89.6% | 3.4% | 6.3% | 28 | Flussbarsch (217), Hecht (12), Zander (7) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 212 | 199 | 93.9% | 1.9% | 4.2% | 23 | Karausche (30), Giebel (24), Wobla (15) | ✅ Funktioniert |
| boils_cb_bg20 (`boils_cb_bg20`) | Grund | 213 | 199 | 93.4% | 5.2% | 1.4% | 20 | Schleie (83), Wildkarpfen (63), Weißer Amur (51) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 213 | 193 | 90.6% | 4.2% | 5.2% | 17 | Südlicher Neunstachliger Stichling (23), Giebel (22), Karausche (14) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 217 | 193 | 88.9% | 5.5% | 5.5% | 14 | Aland (53), Flussbarsch (31), Döbel (30) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 196 | 184 | 93.9% | 3.6% | 2.6% | 16 | Aland (55), Flussbarsch (46), Hasel (21) | ✅ Funktioniert |
| Cricket (`cricket`) | Pose | 196 | 182 | 92.9% | 4.1% | 3.1% | 16 | Döbel (89), Aland (63), Hasel (18) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 195 | 177 | 90.8% | 6.2% | 3.1% | 19 | Rotauge (50), Brachse (32), Schleie (30) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 100:57 | Spot (4.5 m) | Persischer Stör | 167 | 155 | 0 (0.0%) | 155 | 16 | Flussbarsch (34), Aland (12), Rapfen (12) | ⚠️ 0 % Zielfisch |
| 101:57 | Spot (2.4 m) | Russischer Stör | 166 | 148 | 0 (0.0%) | 148 | 18 | Flussbarsch (34), Flusskrebs (21), Aland (11) | ⚠️ 0 % Zielfisch |
| 104:59 | Spot (4.5 m) | Persischer Stör | 165 | 147 | 0 (0.0%) | 147 | 16 | Flussbarsch (25), Aland (14), Rapfen (14) | ⚠️ 0 % Zielfisch |
| 118:29 | Spot (4.5 m) | Quappe | 164 | 151 | 0 (0.0%) | 151 | 13 | Flussbarsch (34), Flusskrebs (17), Rapfen (16) | ⚠️ 0 % Zielfisch |
| 121:27 | Spot (4.5 m) | Persischer Stör | 163 | 150 | 1 (0.7%) | 149 | 21 | Flussbarsch (30), Aland (18), Flusskrebs (14) | ⚠️ 0 % Zielfisch |
| 122:27 | Spot (4.5 m) | Persischer Stör | 162 | 147 | 0 (0.0%) | 147 | 18 | Flussbarsch (39), Flusskrebs (15), Aland (12) | ⚠️ 0 % Zielfisch |
| 126:122 | Spot (2.4 m) | Schwarzer Büffelfisch | 161 | 152 | 0 (0.0%) | 152 | 14 | Flussbarsch (25), Aland (20), Flusskrebs (12) | ⚠️ 0 % Zielfisch |
| 128:119 | Spot (2.4 m) | Großmäuliger Büffelfisch | 160 | 146 | 0 (0.0%) | 146 | 12 | Flussbarsch (33), Flusskrebs (17), Aland (12) | ⚠️ 0 % Zielfisch |
| 132:115 | Spot (2.4 m) | Großmäuliger Büffelfisch | 160 | 146 | 0 (0.0%) | 146 | 15 | Flusskrebs (20), Flussbarsch (16), Aland (16) | ⚠️ 0 % Zielfisch |
| 138:95 | Spot (2.4 m) | Giebel | 160 | 141 | 8 (5.7%) | 133 | 18 | Flussbarsch (29), Flusskrebs (19), Karausche (16) | ✅ OK |
| 141:97 | Spot (2.4 m) | Großmäuliger Büffelfisch | 161 | 157 | 2 (1.3%) | 155 | 11 | Flussbarsch (29), Flusskrebs (16), Schleie (15) | ✅ OK |
| 141:98 | Spot (2.4 m) | Schwarzer Büffelfisch | 162 | 143 | 0 (0.0%) | 143 | 15 | Flussbarsch (24), Flusskrebs (19), Rapfen (13) | ⚠️ 0 % Zielfisch |
| 142:98 | Spot (2.4 m) | Kaspischer Schwarzrücken-Hering | 163 | 150 | 5 (3.3%) | 145 | 14 | Flussbarsch (31), Aland (19), Schleie (15) | ✅ OK |
| 144:101 | Spot (2.4 m) | Schwarzer Büffelfisch | 164 | 142 | 0 (0.0%) | 142 | 15 | Flussbarsch (33), Flusskrebs (15), Aland (13) | ⚠️ 0 % Zielfisch |
| 33:103 | Spot (2.4 m) | Wildkarpfen | 165 | 151 | 2 (1.3%) | 149 | 16 | Flussbarsch (36), Aland (16), Flusskrebs (15) | ✅ OK |
| 36:106 | Spot (2.4 m) | Wildkarpfen | 166 | 149 | 13 (8.7%) | 136 | 13 | Flussbarsch (32), Brachse (22), Aland (15) | ✅ OK |
| 42:98 | Spot (2.4 m) | Wildkarpfen | 167 | 155 | 3 (1.9%) | 152 | 9 | Aland (22), Flussbarsch (21), Flusskrebs (12) | ✅ OK |
| 44:108 | Spot (2.4 m) | Rotauge | 168 | 153 | 8 (5.2%) | 145 | 17 | Flussbarsch (33), Flusskrebs (18), Aland (12) | ✅ OK |
| 48:112 | Spot (2.4 m) | Rotauge | 169 | 154 | 2 (1.3%) | 152 | 10 | Flussbarsch (27), Aland (18), Flusskrebs (18) | ✅ OK |
| 51:138 | Spot (2.4 m) | Aral-Barbe | 170 | 164 | 0 (0.0%) | 164 | 16 | Flussbarsch (40), Flusskrebs (16), Karausche (15) | ⚠️ 0 % Zielfisch |
| 51:85 | Spot (2.4 m) | Aral-Barbe | 171 | 156 | 0 (0.0%) | 156 | 16 | Flussbarsch (24), Flusskrebs (22), Aland (15) | ⚠️ 0 % Zielfisch |
| 54:134 | Spot (2.4 m) | Ostbrasse | 172 | 158 | 0 (0.0%) | 158 | 19 | Flussbarsch (20), Aland (18), Flusskrebs (14) | ⚠️ 0 % Zielfisch |
| 60:133 | Spot (2.4 m) | Kutum | 173 | 151 | 0 (0.0%) | 151 | 9 | Flussbarsch (34), Flusskrebs (21), Rapfen (14) | ⚠️ 0 % Zielfisch |
| 63:133 | Spot (2.4 m) | Kutum | 174 | 161 | 0 (0.0%) | 161 | 18 | Flussbarsch (28), Flusskrebs (21), Rapfen (16) | ⚠️ 0 % Zielfisch |
| 64:128 | Spot (2.4 m) | Ostbrasse | 175 | 161 | 1 (0.6%) | 160 | 19 | Hecht (22), Rotauge (12), Flussbarsch (11) | ⚠️ 0 % Zielfisch |
| 67:108 | Spot (4.5 m) | Quappe | 176 | 156 | 0 (0.0%) | 156 | 12 | Flussbarsch (33), Aland (17), Karausche (12) | ⚠️ 0 % Zielfisch |
| 74:92 | Spot (2.4 m) | Rapfen | 176 | 165 | 9 (5.5%) | 156 | 14 | Flussbarsch (21), Aland (15), Flusskrebs (14) | ✅ OK |
| 78:88 | Spot (2.4 m) | Braschnikow-Hering | 176 | 160 | 0 (0.0%) | 160 | 12 | Flussbarsch (37), Flusskrebs (20), Döbel (12) | ⚠️ 0 % Zielfisch |
| 82:84 | Spot (2.4 m) | Zander | 176 | 156 | 0 (0.0%) | 156 | 15 | Flussbarsch (33), Flusskrebs (21), Aland (13) | ⚠️ 0 % Zielfisch |
| 86:96 | Spot (2.4 m) | Zander | 176 | 160 | 5 (3.1%) | 155 | 13 | Flusskrebs (18), Aland (16), Flussbarsch (15) | ✅ OK |
| 88:112 | Spot (2.4 m) | Zander | 175 | 162 | 0 (0.0%) | 162 | 20 | Flussbarsch (27), Aland (15), Flusskrebs (13) | ⚠️ 0 % Zielfisch |
| 90:74 | Spot (4.5 m) | Quappe | 174 | 156 | 0 (0.0%) | 156 | 19 | Flussbarsch (18), Aland (18), Rapfen (17) | ⚠️ 0 % Zielfisch |
| 91:70 | Spot (4.5 m) | Quappe | 173 | 150 | 0 (0.0%) | 150 | 16 | Flussbarsch (34), Aland (16), Flusskrebs (14) | ⚠️ 0 % Zielfisch |
| 93:111 | Spot (4.5 m) | Wels | 172 | 150 | 0 (0.0%) | 150 | 11 | Flussbarsch (33), Aland (19), Rapfen (14) | ⚠️ 0 % Zielfisch |
| 96:104 | Spot (2.4 m) | Zander | 171 | 157 | 0 (0.0%) | 157 | 11 | Flussbarsch (35), Aland (17), Flusskrebs (16) | ⚠️ 0 % Zielfisch |
| 98:55 | Spot (4.5 m) | Persischer Stör | 170 | 156 | 0 (0.0%) | 156 | 16 | Flussbarsch (30), Flusskrebs (20), Aland (18) | ⚠️ 0 % Zielfisch |
| Loch_15m_Achtuba_80_80 | Tiefes Loch (15.0 m) | Beluga-Stör | 169 | 149 | 0 (0.0%) | 149 | 15 | Flussbarsch (37), Aland (15), Rapfen (13) | ⚠️ 0 % Zielfisch |
| Grundrauschen_100_100 | Grundrauschen (3.5 m) |  | 168 | 150 | 0 (0.0%) | 0 | 15 | Flussbarsch (38), Flusskrebs (18), Aland (14) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Schwarzer Büffelfisch (`bl_buffalo`, Audit 0/1000), Kutum (`kutum`, Audit 0/1000), Beluga-Stör (`beluga`, Audit 0/1000), Scherg (`st_sturgeon`, Audit 0/1000), Glatt-Stör (`osetr_ship`, Audit 0/1000), Silberkarpfen (`s_carp`, Audit 0/1000), Kaspineunauge (`c_lamprey`, Audit 0/1000), Nase (`c_nase`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Persischer Stör (`p_sturgeon`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Braschnikow-Hering (`b_herring`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Kaspi-Maifisch (`c_herring`: 13 Fänge, Audit 0/1000, 0.0% Trophy), Wels (`w_catfish`: 14 Fänge, Audit 0/1000, 0.0% Trophy), Marmorkarpfen (`bh_carp`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Kaspische Forelle (`k_salmon`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Sterlet (`sterlet`: 6 Fänge, Audit 5/1000, 20.0% Trophy), Ostbrasse (`e_bream`: 11 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 7 Fänge, Audit 5/1000, 20.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Laube (`c_bleak`), Nase (`c_nase`), Wobla (`vobla`), Zobel (`wa_bream`), Zope (`b_bream`), Kaulbarsch (`ruffe`), Hasel (`dace`) (erscheinen nur über Fallback) → in `loc_fish` für `阿赫图巴河` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (27 Spots):** 100:57 (Persischer Stör), 101:57 (Russischer Stör), 104:59 (Persischer Stör), 118:29 (Quappe), 121:27 (Persischer Stör), 122:27 (Persischer Stör), 126:122 (Schwarzer Büffelfisch), 128:119 (Großmäuliger Büffelfisch), 132:115 (Großmäuliger Büffelfisch), 141:98 (Schwarzer Büffelfisch), 144:101 (Schwarzer Büffelfisch), 51:138 (Aral-Barbe), 51:85 (Aral-Barbe), 54:134 (Ostbrasse), 60:133 (Kutum), 63:133 (Kutum), 64:128 (Ostbrasse), 67:108 (Quappe), 78:88 (Braschnikow-Hering), 82:84 (Zander), 88:112 (Zander), 90:74 (Quappe), 91:70 (Quappe), 93:111 (Wels), 96:104 (Zander), 98:55 (Persischer Stör), Loch_15m_Achtuba_80_80 (Beluga-Stör) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Bootsticket-Preis (`ticket_boat_ahtuba_120`):** Aktuell `660.00 S.` pro 5-Tage-Ticket (`5280.00 S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
