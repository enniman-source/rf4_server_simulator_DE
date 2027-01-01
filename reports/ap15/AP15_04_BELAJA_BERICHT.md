# AP15 – Gewässer 5: Belaja (`level_010_belaya`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start auf Level 1 am Moskitosee/Windenbach → Aufstieg auf Level 12 → `40` Tage / `400` Würfe je Charakter auf Belaja) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose je Art.
- **Pflicht-CSVs:** `ap15_04_belaja_karriere_summary.csv`, `ap15_04_belaja_setups.csv`, `ap15_04_belaja_species_ehrenfischer.csv`, `ap15_04_belaja_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 12 (49.000 XP)

| Charakter | Startgewässer | Prem | Tage bis L12 | Würfe bis L12 | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto bei L12 (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `CareerL12_Pose_NoPrem` | Moskitosee | Nein | 21 | 251 | 49738 | 2366.80 | 75.20 | **2791.60** | 9/9 passend (L2-L12) |
| `CareerL12_Pose_Prem` | Moskitosee | Ja | 13 | 151 | 49194 | 2597.18 | 49.68 | **3047.50** | 9/9 passend (L2-L12) |
| `CareerL12_Grund_NoPrem` | Windenbach | Nein | 21 | 243 | 51993 | 3634.76 | 1273.90 | **2860.86** | 9/9 passend (L2-L12) |
| `CareerL12_Grund_Prem` | Windenbach | Ja | 19 | 228 | 49299 | 2667.79 | 1143.81 | **2023.98** | 9/9 passend (L2-L12) |
| `CareerL12_Spin_NoPrem` | Windenbach | Nein | 3 | 25 | 54918 | 1181.39 | 794.80 | **886.59** | 9/9 passend (L2-L12) |
| `CareerL12_Spin_Prem` | Windenbach | Ja | 5 | 56 | 49200 | 1790.54 | 715.32 | **1575.22** | 9/9 passend (L2-L12) |
| `CareerL12_Allround_NoPrem` | Moskitosee | Nein | 10 | 114 | 49391 | 1591.95 | 1290.50 | **801.45** | 9/9 passend (L2-L12) |
| `CareerL12_Allround_Prem` | Moskitosee | Ja | 2 | 22 | 53791 | 647.66 | 1150.29 | **-2.63** | 9/9 passend (L2-L12) |

- **Progressions-Befund:** Mit Startsilber (`500,00 S.`) und Einnahmen bis Level 12 können sich alle Spezialisierungen die Level-12-Zielausrüstung leisten. Bei reinen Spezialisten (Pose/Grund/Spin) bleiben jedoch artfremde Levelgeschenke aus `levelGiftTable` ungenutzt bzw. liegen brach.

## 1. Gesamtübersicht der 16 Charaktere auf Belaja

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `CareerL12_Pose_NoPrem` | Karriere | 12 | Nein | 400 | 383 | 17 (4.2%) | 17 | 2 | 364 | 22 | 20 (1) | 3996.45 | 94.21 | 1471.66 | **2619.00** | 1126.2 |
| `CareerL12_Pose_Prem` | Karriere | 12 | Ja | 400 | 383 | 17 (4.2%) | 18 | 1 | 364 | 22 | 52 (3) | 8423.16 | 59.56 | 1326.49 | **7156.23** | 1810.3 |
| `CareerL12_Grund_NoPrem` | Karriere | 12 | Nein | 400 | 384 | 16 (4.0%) | 21 | 6 | 357 | 17 | 26 (1) | 3123.55 | 40.87 | 1888.98 | **1275.44** | 1263.3 |
| `CareerL12_Grund_Prem` | Karriere | 12 | Ja | 400 | 390 | 10 (2.5%) | 23 | 3 | 364 | 16 | 31 (3) | 4471.07 | 848.35 | 1703.59 | **3615.83** | 1413.2 |
| `CareerL12_Spin_NoPrem` | Karriere | 12 | Nein | 400 | 384 | 16 (4.0%) | 23 | 23 | 338 | 11 | 27 (1) | 6174.60 | 298.01 | 895.42 | **5577.19** | 2055.6 |
| `CareerL12_Spin_Prem` | Karriere | 12 | Ja | 400 | 383 | 17 (4.2%) | 22 | 26 | 335 | 11 | 29 (4) | 9264.13 | 424.98 | 805.23 | **8883.88** | 3544.6 |
| `CareerL12_Allround_NoPrem` | Karriere | 12 | Nein | 400 | 390 | 10 (2.5%) | 22 | 10 | 358 | 24 | 27 (1) | 5060.84 | 21.71 | 2414.47 | **2668.08** | 1410.7 |
| `CareerL12_Allround_Prem` | Karriere | 12 | Ja | 400 | 386 | 14 (3.5%) | 20 | 13 | 353 | 27 | 22 (0) | 5265.94 | 296.22 | 2173.26 | **3388.90** | 2180.8 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 384 | 16 (4.0%) | 10 | 0 | 374 | 22 | 32 (4) | 4497.35 | 51.79 | 2370.98 | **2178.16** | 1052.4 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 16 | 0 | 370 | 19 | 32 (2) | 6219.41 | 141.83 | 2134.73 | **4226.51** | 1680.9 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 383 | 17 (4.2%) | 11 | 2 | 370 | 17 | 27 (1) | 2730.12 | 24.08 | 3058.50 | **-304.30** | 973.2 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 10 | 3 | 371 | 16 | 31 (1) | 3529.32 | 22.03 | 2754.93 | **796.42** | 1706.5 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 388 | 12 (3.0%) | 8 | 10 | 370 | 10 | 35 (0) | 8998.28 | 134.25 | 4173.50 | **4959.03** | 2799.9 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 13 | 12 | 359 | 10 | 32 (1) | 10980.66 | 390.39 | 3752.98 | **7618.07** | 4907.5 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 386 | 14 (3.5%) | 7 | 4 | 375 | 23 | 39 (2) | 7582.45 | 227.50 | 9216.50 | **-1406.55** | 2377.4 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 383 | 17 (4.2%) | 14 | 10 | 359 | 24 | 25 (2) | 8543.64 | 129.27 | 8291.24 | **381.67** | 3673.5 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `2195.76 S.` vs. **Mit Premium:** `4508.44 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 19 | 14 | 366 | 33 | 1.438 kg | 6758.54 |
| Lvl 12 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 15 | 21 | 362 | 39 | 1.291 kg | 5740.25 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 14 | 14 | 372 | 30 | 1.269 kg | 6195.11 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 400 | 16 | 12 | 372 | 34 | 1.188 kg | 4621.28 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 13 | 23 | 361 | 22 | 1.234 kg | 4196.80 |
| Lvl 12 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 400 | 13 | 21 | 360 | 35 | 1.356 kg | 4028.98 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 400 | 17 | 14 | 369 | 32 | 0.979 kg | 2948.95 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 400 | 16 | 7 | 372 | 26 | 1.407 kg | 3342.00 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 13 | 21 | 329 | 19 | 3.243 kg | 4492.09 |
| Lvl 12 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 20 | 24 | 344 | 37 | 2.725 kg | 11313.09 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 6 | 3 | 182 | 18 | 3.707 kg | 3176.00 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 9 | 7 | 183 | 18 | 3.839 kg | 7113.48 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 9 | 5 | 176 | 14 | 3.981 kg | 3414.76 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 4 | 6 | 188 | 17 | 3.777 kg | 6575.55 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 3 | 4 | 125 | 5 | 1.264 kg | 1342.03 |
| Lvl 12 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 2 | 9 | 115 | 11 | 1.360 kg | 961.16 |
| Lvl 12 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 133 | 8 | 6 | 117 | 6 | 1.027 kg | 838.11 |
| Lvl 12 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 2 | 11 | 108 | 8 | 3.673 kg | 2147.31 |
| Lvl 12 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 6 | 8 | 120 | 7 | 2.214 kg | 2635.60 |
| Lvl 12 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 3 | 4 | 126 | 12 | 1.228 kg | 2541.29 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 100 | 5 | 3 | 92 | 10 | 1.391 kg | 1994.25 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 5 | 85 | 5 | 5.270 kg | 1658.52 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 3 | 94 | 11 | 3.174 kg | 2947.29 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 100 | 3 | 1 | 96 | 6 | 0.901 kg | 1094.02 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 100 | 7 | 0 | 93 | 9 | 1.344 kg | 903.00 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 100 | 4 | 1 | 93 | 10 | 2.059 kg | 1005.38 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 2 | 89 | 6 | 5.976 kg | 2127.08 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 6 | 92 | 7 | 4.130 kg | 4556.57 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer). Schleppangeln entfällt regulär.

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Belaja)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Europäische Äsche (`a_grayling`) | **Ja** | Ja | 23 | 9 | 5 (1) | 2 / 1000 (50.00%) | spinnerbaits_2228 (17) | 74:39 (6) | ✅ Machbar |
| 2 | Rapfen (`asp`) | Nein | Ja | 70 | 145 | 27 (2) | 66 / 1000 (6.06%) | shad_2571 (122) | 75:51 (13) | ✅ Machbar |
| 3 | Kleine Bodenrenke (`sig_p`) | Nein | Ja | 46 | 14 | 3 (0) | 0 / 1000 (0.00%) | Eintagsfliege (44) | 73:48 (7) | ✅ Machbar |
| 4 | Bachforelle (`riv_brown_trout`) | **Ja** | Ja | 24 | 39 | 11 (1) | 1 / 1000 (100.00%) | shad_2571 (26) | 76:55 (13) | ✅ Machbar |
| 5 | Flusskrebs (`crawfish`) | **Ja** | Ja | 219 | 148 | 29 (0) | 91 / 1000 (6.59%) | Fischstücke (210) | 72:40 (21) | ✅ Machbar |
| 6 | Döbel (`e.chub`) | **Ja** | Ja | 197 | 186 | 29 (1) | 4 / 1000 (0.00%) | Cricket (160) | 69:44 (21) | ✅ Machbar |
| 7 | Taimen (`taimen`) | Nein | Ja | 35 | 70 | 0 (0) | 11 / 1000 (0.00%) | softplastic_m_1953 (31) | 74:63 (13) | ⚠️ 0 Trophies |
| 8 | Flussbarsch (`perch`) | Nein | Ja | 509 | 547 | 90 (3) | 89 / 1000 (13.48%) | softplastic_m_1333 (244) | 77:60 (63) | ✅ Machbar |
| 9 | Aland (`s.orfe`) | Nein | Ja | 331 | 244 | 53 (1) | 131 / 1000 (12.21%) | Eintagsfliege (143) | 72:61 (38) | ✅ Machbar |
| 10 | Arktische Äsche (`zs_grayling`) | Nein | Ja | 13 | 3 | 3 (1) | 0 / 1000 (0.00%) | spinnerbaits_2228 (8) | 67:49 (3) | ✅ Machbar (L12) |
| 11 | Hecht (`n.pike`) | Nein | Ja | 124 | 251 | 32 (2) | 37 / 1000 (16.22%) | shad_2571 (108) | 72:61 (31) | ✅ Machbar |
| 12 | Wels (`w_catfish`) | Nein | Ja | 141 | 115 | 0 (0) | 148 / 1000 (7.43%) | Fischstücke (71) | 73:53 (17) | ⚠️ 0 Trophies |
| 13 | Quappe (`burbot`) | **Ja** | Ja | 7 | 2 | 1 (1) | 14 / 1000 (0.00%) | Fischstücke (9) | 71:42 (3) | ✅ Machbar (L12) |
| 14 | Laube (`c_bleak`) | **Ja** | Ja | 14 | 7 | 0 (0) | 2 / 1000 (0.00%) | Fliegen (5) | 66:55 (7) | ⚠️ 0 Trophies |
| 15 | Hasel (`dace`) | **Ja** | Ja | 91 | 62 | 13 (3) | 47 / 1000 (10.64%) | Eintagsfliege (64) | 66:55 (14) | ✅ Machbar |
| 16 | Zander (`e.pikeperch`) | Nein | Ja | 16 | 5 | 0 (0) | 69 / 1000 (11.59%) | Fischstücke (21) | 77:60 (9) | ⚠️ 0 Trophies |
| 17 | Güster (`s.bream`) | **Ja** | Ja | 68 | 56 | 14 (1) | 107 / 1000 (11.21%) | Blutwurm (55) | 64:52 (11) | ✅ Machbar |
| 18 | Sterlet (`sterlet`) | Nein | Ja | 8 | 4 | 1 (0) | 1 / 1000 (0.00%) | Wurm (11) | 74:46 (3) | ✅ Machbar (L12) |
| 19 | Zobel (`wa_bream`) | Nein | Ja | 10 | 14 | 2 (0) | 2 / 1000 (0.00%) | Blutwurm (7) | 74:46 (8) | ✅ Machbar |
| 20 | Rotauge (`c.roach`) | **Ja** | Nein | 139 | 161 | 31 (3) | 53 / 1000 (7.55%) | Blutwurm (80) | 66:55 (31) | ✅ Machbar |
| 21 | Kaulbarsch (`ruffe`) | **Ja** | Nein | 121 | 127 | 23 (1) | 14 / 1000 (7.14%) | Köcherfliegenlarve (73) | 68:38 (17) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** Blockiert durch `0`-Fänge: ; `0` Trophies trotz Fängen: Laube (`c_bleak`: 21 Fänge, Audit 2/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Wurm (`worm_01`) | Pose | 774 | 727 | 93.9% | 3.2% | 2.7% | 57 | Karausche (118), Giebel (80), Brachse (72) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 724 | 673 | 93.0% | 3.9% | 3.0% | 68 | Karausche (101), Rotauge (80), Flussbarsch (75) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 564 | 518 | 91.8% | 4.4% | 3.5% | 44 | Karausche (82), Kaulbarsch (66), Rotauge (57) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 565 | 516 | 91.3% | 4.2% | 4.4% | 58 | Giebel (85), Karausche (84), Rotauge (76) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 535 | 437 | 81.7% | 2.8% | 6.0% | 27 | Flussbarsch (244), Hecht (106), Wels (66) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 450 | 399 | 88.7% | 3.8% | 2.7% | 31 | Flussbarsch (202), Hecht (103), Wels (61) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 420 | 389 | 92.6% | 3.1% | 3.8% | 40 | Rapfen (122), Flussbarsch (110), Hecht (108) | ✅ Funktioniert |
| Cricket (`cricket`) | Pose | 358 | 338 | 94.4% | 2.2% | 3.4% | 25 | Döbel (160), Aland (136), Hasel (39) | ✅ Funktioniert |
| spoon_lures_1793 (`spoon_lures_1793`) | Spinning | 357 | 321 | 89.9% | 3.1% | 4.8% | 29 | Aland (84), Flussbarsch (58), Döbel (56) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 339 | 311 | 91.7% | 5.0% | 3.2% | 19 | Aland (143), Hasel (64), Kleine Bodenrenke (44) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 358 | 311 | 86.9% | 5.3% | 5.9% | 28 | Aland (70), Flussbarsch (68), Rapfen (46) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 366 | 311 | 85.0% | 3.8% | 4.6% | 14 | Flusskrebs (210), Wels (71), Zander (21) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 233 | 208 | 89.3% | 3.9% | 6.9% | 14 | Karausche (33), Flussmuschel (26), Flussbarsch (24) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 207 | 189 | 91.3% | 3.9% | 4.8% | 21 | Aland (92), Döbel (43), Hasel (31) | ✅ Funktioniert |
| softplastic_g_1285 (`softplastic_g_1285`) | Spinning | 150 | 133 | 88.7% | 4.0% | 2.0% | 12 | Flussbarsch (77), Hecht (34), Wels (15) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 63:56 | Spot (2.2 m) | Güster | 229 | 205 | 7 (3.4%) | 198 | 17 | Flussbarsch (41), Döbel (20), Aland (18) | ✅ OK |
| 64:52 | Spot (2.2 m) | Güster | 228 | 214 | 11 (5.1%) | 203 | 11 | Flussbarsch (41), Karausche (38), Hecht (21) | ✅ OK |
| 65:60 | Spot (2.2 m) | Hecht | 227 | 205 | 9 (4.4%) | 196 | 12 | Flussbarsch (44), Aland (19), Döbel (15) | ✅ OK |
| 66:55 | Spot (2.2 m) | Rapfen | 226 | 207 | 7 (3.4%) | 200 | 18 | Flussbarsch (49), Rotauge (31), Hasel (14) | ✅ OK |
| 67:49 | Spot (2.2 m) | Döbel | 225 | 211 | 15 (7.1%) | 196 | 20 | Flussbarsch (44), Karausche (26), Aland (21) | ✅ OK |
| 68:38 | Spot (3.8 m) | Quappe | 224 | 203 | 2 (1.0%) | 201 | 20 | Flussbarsch (38), Aland (22), Giebel (19) | ⚠️ 0 % Zielfisch |
| 68:53 | Spot (0.8 m) | Laube | 224 | 208 | 0 (0.0%) | 208 | 17 | Karausche (36), Flussbarsch (31), Giebel (23) | ⚠️ 0 % Zielfisch |
| 69:44 | Spot (3.8 m) | Quappe | 224 | 204 | 1 (0.5%) | 203 | 22 | Flussbarsch (28), Döbel (21), Aland (21) | ⚠️ 0 % Zielfisch |
| 69:51 | Spot (0.8 m) | Aland | 224 | 198 | 24 (12.1%) | 174 | 19 | Flussbarsch (37), Aland (24), Karausche (18) | ✅ OK |
| 70:54 | Spot (2.2 m) | Hasel | 224 | 207 | 6 (2.9%) | 201 | 24 | Flussbarsch (43), Aland (23), Hecht (17) | ✅ OK |
| 71:42 | Spot (3.8 m) | Sterlet | 225 | 203 | 1 (0.5%) | 202 | 14 | Flussbarsch (26), Aland (18), Döbel (18) | ⚠️ 0 % Zielfisch |
| 71:52 | Spot (0.8 m) | Laube | 226 | 201 | 0 (0.0%) | 201 | 16 | Flussbarsch (38), Aland (22), Döbel (19) | ⚠️ 0 % Zielfisch |
| 72:40 | Spot (0.8 m) | Europäische Äsche | 227 | 206 | 1 (0.5%) | 205 | 17 | Flussbarsch (30), Flusskrebs (21), Aland (21) | ⚠️ 0 % Zielfisch |
| 72:60 | Spot (0.8 m) | Europäische Äsche | 228 | 206 | 1 (0.5%) | 205 | 12 | Flussbarsch (43), Aland (36), Giebel (15) | ⚠️ 0 % Zielfisch |
| 72:61 | Spot (0.8 m) | Europäische Äsche | 229 | 210 | 1 (0.5%) | 209 | 15 | Aland (38), Flussbarsch (31), Hecht (31) | ⚠️ 0 % Zielfisch |
| 73:48 | Spot (2.2 m) | Hasel | 230 | 206 | 2 (1.0%) | 204 | 14 | Flussbarsch (32), Flusskrebs (19), Brachse (17) | ⚠️ 0 % Zielfisch |
| 73:49 | Spot (0.8 m) | Aland | 231 | 205 | 28 (13.7%) | 177 | 19 | Flussbarsch (30), Aland (28), Brachse (15) | ✅ OK |
| 73:53 | Spot (2.2 m) | Taimen | 232 | 207 | 1 (0.5%) | 206 | 11 | Flussbarsch (38), Aland (18), Flusskrebs (17) | ⚠️ 0 % Zielfisch |
| 73:57 | Spot (0.8 m) | Europäische Äsche | 232 | 216 | 2 (0.9%) | 214 | 24 | Flussbarsch (54), Aland (29), Rotauge (17) | ⚠️ 0 % Zielfisch |
| 74:39 | Spot (3.8 m) | Quappe | 232 | 206 | 0 (0.0%) | 206 | 23 | Flussmuschel (29), Flussbarsch (18), Hecht (15) | ⚠️ 0 % Zielfisch |
| 74:46 | Spot (0.8 m) | Europäische Äsche | 232 | 204 | 0 (0.0%) | 204 | 22 | Flussbarsch (35), Aland (27), Karausche (21) | ⚠️ 0 % Zielfisch |
| 74:63 | Spot (2.2 m) | Rapfen | 232 | 211 | 3 (1.4%) | 208 | 15 | Flussbarsch (32), Hecht (19), Kaulbarsch (14) | ✅ OK |
| 75:51 | Spot (0.8 m) | Europäische Äsche | 232 | 211 | 2 (0.9%) | 209 | 27 | Flussbarsch (49), Döbel (20), Brachse (17) | ⚠️ 0 % Zielfisch |
| 76:55 | Spot (0.8 m) | Europäische Äsche | 232 | 212 | 1 (0.5%) | 211 | 15 | Flussbarsch (39), Aland (22), Flusskrebs (18) | ⚠️ 0 % Zielfisch |
| 77:60 | Spot (3.8 m) | Zander | 232 | 205 | 9 (4.4%) | 196 | 15 | Flussbarsch (63), Karausche (15), Aland (14) | ✅ OK |
| Loch_71_41_Tief_4.5m | Tiefes Loch (4.5 m) | Quappe | 232 | 197 | 1 (0.5%) | 196 | 17 | Flussbarsch (37), Rotauge (15), Hecht (14) | ⚠️ 0 % Zielfisch |
| Loch_74_39_Tief_5.0m | Tiefes Loch (5.0 m) | Wels | 231 | 200 | 13 (6.5%) | 187 | 20 | Flussbarsch (21), Flussmuschel (20), Döbel (20) | ✅ OK |
| Grundrauschen_68_48 | Grundrauschen (2.0 m) |  | 230 | 213 | 0 (0.0%) | 0 | 11 | Flussbarsch (44), Rotauge (23), Aland (21) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten & Ehrenfischer)
- Keine kompletten 0 %-Arten in diesem Lauf.
- **Ehrenfischer-Arten ohne Trophy:** Laube (`c_bleak`: 21 Fänge, Audit 2/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/Trophy-Raten dieser Pflichtarten in `AP15-Final` analog zum Moskitosee/Elk-Lake-Standard auf mindestens ~8–11 % der Fänge bei L30 anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).
- **Basis-Fehlbissrate:** Durch `hookVacuousNibbleRate` (`4,0 %`) plus `biteProbabilityGate` entsteht eine realistische Grund-Fehlbissrate von ca. `4–10 %`, sofern `rollFishFromDBWithRules` gültige Zielfische findet. Höhere Werte deuten direkt auf zu enge `fishing_bait_rules_strict.json`-Filter hin.

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit 0 % Zielfisch-Trefferquote:** 68:38 (Quappe), 68:53 (Laube), 69:44 (Quappe), 71:42 (Sterlet), 71:52 (Laube), 72:40 (Europäische Äsche), 72:60 (Europäische Äsche), 72:61 (Europäische Äsche), 73:48 (Hasel), 73:53 (Taimen), 73:57 (Europäische Äsche), 74:39 (Quappe), 74:46 (Europäische Äsche), 75:51 (Europäische Äsche), 76:55 (Europäische Äsche), Loch_71_41_Tief_4.5m (Quappe).
  - **Ursache:** Entweder ist der ausgewiesene Zielfisch am Spot zu selten gewichtet oder weicht durch falsche Tiefen-/Tageszeit-Zuordnung (z. B. Äsche/Felchen/Quappe) auf Beifang aus.
  - **Verbesserungsvorschlag:** `spot_fish`-Gewichtung und Tiefenfenster für diese Spots in `AP15-Final` nachschärfen, damit der im Spot-Finder genannte Zielfisch verlässlich dominiert.

### 7.4 Karriere-, Geschenk- & Wirtschafts-Balance
- **Levelgeschenke (L2–L12):** Spezialisierte Angler (`Pose`/`Grund`/`Spin`) erhalten weiterhin auch artfremde Sets aus `levelGiftTable`. Vorschlag: `levelGiftTable` in `AP15-Final` strikt nach gewählter Spezialisierung filtern/ersetzen.
- **Café & Premium:** Die Café-Aufträge erhöhen den Erlös sinnvoll; mit Premium (+20 % Markt, +15 % Café, -10 % Shop/Reparatur) liegt der Reingewinn konsistent deutlich über Non-Premium.
