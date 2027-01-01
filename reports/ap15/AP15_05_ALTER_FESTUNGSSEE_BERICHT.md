# AP15 – Gewässer 4: Alter Festungssee (`level_004_torfyanoe_ozero`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start auf Level 1 am Moskitosee/Windenbach → Aufstieg auf Level 12 → `40` Tage / `400` Würfe je Charakter auf Alter Festungssee) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose je Art.
- **Pflicht-CSVs:** `ap15_05_alter_festungssee_karriere_summary.csv`, `ap15_05_alter_festungssee_setups.csv`, `ap15_05_alter_festungssee_species_ehrenfischer.csv`, `ap15_05_alter_festungssee_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 12 (49.000 XP)

| Charakter | Startgewässer | Prem | Tage bis L12 | Würfe bis L12 | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto bei L12 (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `CareerL12_Pose_NoPrem` | Moskitosee | Nein | 22 | 262 | 49032 | 2275.99 | 77.40 | **2698.59** | 9/9 passend (L2-L12) |
| `CareerL12_Pose_Prem` | Moskitosee | Ja | 10 | 120 | 49283 | 2098.72 | 44.10 | **2554.62** | 9/9 passend (L2-L12) |
| `CareerL12_Grund_NoPrem` | Windenbach | Nein | 28 | 332 | 49539 | 3030.64 | 1291.70 | **2238.94** | 9/9 passend (L2-L12) |
| `CareerL12_Grund_Prem` | Windenbach | Ja | 16 | 190 | 49057 | 2430.72 | 1136.97 | **1793.75** | 9/9 passend (L2-L12) |
| `CareerL12_Spin_NoPrem` | Windenbach | Nein | 5 | 49 | 51388 | 1326.29 | 794.80 | **1031.49** | 9/9 passend (L2-L12) |
| `CareerL12_Spin_Prem` | Windenbach | Ja | 2 | 22 | 51225 | 626.03 | 715.32 | **410.71** | 9/9 passend (L2-L12) |
| `CareerL12_Allround_NoPrem` | Moskitosee | Nein | 10 | 113 | 49439 | 1375.95 | 1290.30 | **585.65** | 9/9 passend (L2-L12) |
| `CareerL12_Allround_Prem` | Moskitosee | Ja | 4 | 44 | 57600 | 680.76 | 1152.99 | **27.77** | 9/9 passend (L2-L12) |

- **Progressions-Befund:** Mit Startsilber (`500,00 S.`) und Einnahmen bis Level 12 können sich alle Spezialisierungen die Level-12-Zielausrüstung leisten. Bei reinen Spezialisten (Pose/Grund/Spin) bleiben jedoch artfremde Levelgeschenke aus `levelGiftTable` ungenutzt bzw. liegen brach.

## 1. Gesamtübersicht der 16 Charaktere auf Alter Festungssee

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `CareerL12_Pose_NoPrem` | Karriere | 12 | Nein | 400 | 382 | 18 (4.5%) | 18 | 5 | 359 | 16 | 28 (0) | 3358.12 | 66.48 | 1470.46 | **1954.14** | 1515.4 |
| `CareerL12_Pose_Prem` | Karriere | 12 | Ja | 400 | 382 | 18 (4.5%) | 21 | 7 | 354 | 15 | 37 (4) | 5357.99 | 350.90 | 1324.33 | **4384.56** | 1849.5 |
| `CareerL12_Grund_NoPrem` | Karriere | 12 | Nein | 400 | 385 | 15 (3.8%) | 25 | 10 | 350 | 15 | 24 (2) | 4049.89 | 86.08 | 1887.30 | **2248.67** | 1337.4 |
| `CareerL12_Grund_Prem` | Karriere | 12 | Ja | 400 | 382 | 18 (4.5%) | 19 | 4 | 359 | 15 | 31 (3) | 6029.28 | 146.14 | 1702.51 | **4472.91** | 3035.2 |
| `CareerL12_Spin_NoPrem` | Karriere | 12 | Nein | 400 | 383 | 17 (4.2%) | 24 | 12 | 347 | 6 | 29 (2) | 7758.89 | 250.67 | 897.58 | **7111.98** | 2264.6 |
| `CareerL12_Spin_Prem` | Karriere | 12 | Ja | 400 | 384 | 16 (4.0%) | 35 | 22 | 327 | 6 | 31 (2) | 9444.10 | 288.27 | 803.50 | **8928.87** | 3442.4 |
| `CareerL12_Allround_NoPrem` | Karriere | 12 | Nein | 400 | 391 | 9 (2.2%) | 27 | 7 | 357 | 18 | 35 (2) | 6146.13 | 367.54 | 2414.23 | **4099.44** | 1862.4 |
| `CareerL12_Allround_Prem` | Karriere | 12 | Ja | 400 | 380 | 20 (5.0%) | 29 | 8 | 343 | 18 | 32 (1) | 6808.77 | 336.52 | 2171.10 | **4974.19** | 3047.9 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 381 | 19 (4.8%) | 6 | 1 | 374 | 18 | 32 (3) | 4220.13 | 84.66 | 2370.98 | **1933.81** | 1456.6 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 375 | 25 (6.2%) | 6 | 1 | 368 | 18 | 29 (2) | 4575.13 | 304.63 | 2134.15 | **2745.61** | 2623.3 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 379 | 21 (5.2%) | 6 | 0 | 373 | 14 | 35 (1) | 4728.00 | 129.92 | 6161.06 | **-1303.14** | 2169.1 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 6 | 0 | 374 | 16 | 40 (5) | 6318.54 | 63.31 | 5547.24 | **834.61** | 3163.2 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 385 | 15 (3.8%) | 20 | 5 | 360 | 6 | 32 (3) | 9515.53 | 83.41 | 4170.30 | **5428.64** | 2977.8 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 382 | 18 (4.5%) | 18 | 10 | 354 | 6 | 36 (3) | 10544.00 | 288.27 | 3751.54 | **7080.73** | 4394.2 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 388 | 12 (3.0%) | 13 | 4 | 371 | 19 | 32 (5) | 5968.46 | 176.39 | 12329.32 | **-6184.47** | 2376.0 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 385 | 15 (3.8%) | 8 | 1 | 376 | 18 | 36 (1) | 7723.24 | 264.88 | 11099.07 | **-3110.95** | 3790.3 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `1911.13 S.` vs. **Mit Premium:** `3788.82 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 20 | 19 | 353 | 28 | 1.704 kg | 3375.92 |
| Lvl 12 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 16 | 20 | 360 | 37 | 1.650 kg | 5670.88 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 21 | 4 | 375 | 27 | 1.571 kg | 3949.41 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 400 | 23 | 8 | 367 | 34 | 2.237 kg | 5132.71 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 18 | 17 | 359 | 32 | 1.767 kg | 5979.14 |
| Lvl 12 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 400 | 15 | 27 | 350 | 23 | 2.446 kg | 4239.81 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10046_360H` | `bclp_5067` | `braid_15024` | 267 | 13 | 5 | 249 | 29 | 3.315 kg | 4955.45 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 266 | 12 | 3 | 251 | 25 | 2.675 kg | 3390.77 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 16 | 4 | 247 | 21 | 1.728 kg | 2804.51 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 20 | 39 | 318 | 28 | 3.320 kg | 8130.04 |
| Lvl 12 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 13 | 20 | 356 | 32 | 2.853 kg | 9505.83 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 267 | 11 | 11 | 245 | 26 | 3.642 kg | 7254.66 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 267 | 12 | 12 | 233 | 18 | 4.037 kg | 6083.50 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 266 | 10 | 15 | 236 | 24 | 3.723 kg | 6953.18 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 12 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 8 | 119 | 12 | 1.774 kg | 1484.57 |
| Lvl 12 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 4 | 9 | 119 | 9 | 2.019 kg | 1490.06 |
| Lvl 12 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5031` | `braid_15007` | 133 | 4 | 5 | 120 | 10 | 2.373 kg | 1788.72 |
| Lvl 12 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 2 | 15 | 111 | 12 | 4.285 kg | 3596.92 |
| Lvl 12 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 9 | 8 | 114 | 13 | 2.556 kg | 3372.51 |
| Lvl 12 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 5 | 11 | 117 | 11 | 2.091 kg | 1733.49 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 100 | 4 | 0 | 96 | 12 | 2.131 kg | 1965.66 |
| Lvl 30 | Jerkbait-Rig (22) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 2 | 95 | 8 | 2.918 kg | 2032.43 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10046_360H` | `bclp_5067` | `braid_15024` | 100 | 4 | 2 | 94 | 14 | 3.671 kg | 1849.65 |
| Lvl 30 | Matchrute Waggler (21) | `match_10025_M130H` | `bclp_5031` | `braid_15012` | 100 | 3 | 5 | 92 | 10 | 2.285 kg | 1518.82 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 100 | 5 | 4 | 91 | 5 | 3.051 kg | 1074.03 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 100 | 5 | 3 | 91 | 9 | 1.930 kg | 985.88 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 2 | 94 | 4 | 4.647 kg | 1890.91 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 2 | 3 | 94 | 6 | 3.155 kg | 2659.24 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer). Schleppangeln entfällt regulär.

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Alter Festungssee)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Brachse (`bream`) | **Ja** | Ja | 146 | 174 | 29 (2) | 166 / 1000 (9.64%) | Käsewürfel (118) | 10:44 (26) | ✅ Machbar |
| 2 | Schwarzer Amur (`b_carp`) | **Ja** | Ja | 6 | 5 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (11) | 20:65 (3) | ⚠️ 0 Trophies |
| 3 | Güster (`s.bream`) | **Ja** | Ja | 155 | 172 | 27 (2) | 76 / 1000 (13.16%) | Käsewürfel (163) | 23:67 (23) | ✅ Machbar |
| 4 | Hecht (`n.pike`) | **Ja** | Ja | 225 | 452 | 61 (3) | 63 / 1000 (12.70%) | shad_2571 (319) | 24:33 (36) | ✅ Machbar |
| 5 | Aal (`eel`) | **Ja** | Ja | 7 | 8 | 1 (0) | 30 / 1000 (6.67%) | Fischstücke (12) | 23:67 (4) | ✅ Machbar |
| 6 | Grasfrosch (`frog`) | **Ja** | Ja | 5 | 13 | 1 (0) | 76 / 1000 (14.47%) | Fliegen (18) | 19:52 (3) | ✅ Machbar |
| 7 | Flussbarsch (`perch`) | **Ja** | Ja | 371 | 417 | 70 (9) | 73 / 1000 (9.59%) | softplastic_m_1333 (198) | 22:67 (38) | ✅ Machbar |
| 8 | Ostrog Felchen (`sig_ostr`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 9 | Quappe (`burbot`) | Nein | Ja | 80 | 47 | 14 (3) | 62 / 1000 (8.06%) | Fischstücke (51) | 14:48 (16) | ✅ Machbar |
| 10 | Schuppenkarpfen (`carp`) | **Ja** | Ja | 162 | 211 | 31 (2) | 51 / 1000 (13.73%) | Maiskörner (157) | 14:48 (26) | ✅ Machbar |
| 11 | Karausche (`c.carp`) | **Ja** | Ja | 278 | 285 | 57 (2) | 22 / 1000 (4.55%) | Maiskörner (255) | 46:26 (36) | ✅ Machbar |
| 12 | Schleie (`tench`) | **Ja** | Ja | 110 | 181 | 37 (5) | 56 / 1000 (12.50%) | Maiskörner (139) | 42:20 (33) | ✅ Machbar |
| 13 | Schläfergrundel (`a.sleeper`) | **Ja** | Ja | 187 | 119 | 25 (1) | 13 / 1000 (15.38%) | Fischstücke (239) | 63:59 (16) | ✅ Machbar |
| 14 | Weißer Amur (`g_carp`) | **Ja** | Ja | 29 | 54 | 9 (0) | 3 / 1000 (0.00%) | Maiskörner (79) | 27:28 (6) | ✅ Machbar |
| 15 | Kaulbarsch (`ruffe`) | Nein | Ja | 54 | 37 | 10 (0) | 18 / 1000 (16.67%) | muckworm (28) | 24:33 (7) | ✅ Machbar |
| 16 | Aland (`s.orfe`) | Nein | Ja | 244 | 93 | 33 (2) | 117 / 1000 (11.11%) | spoon_lures_1793 (107) | 29:44 (23) | ✅ Machbar |
| 17 | Rotauge (`c.roach`) | **Ja** | Nein | 219 | 252 | 43 (4) | 32 / 1000 (3.12%) | Käsewürfel (162) | 38:52 (25) | ✅ Machbar |
| 18 | Giebel (`crucian`) | **Ja** | Nein | 229 | 266 | 43 (2) | 49 / 1000 (8.16%) | Maiskörner (222) | 23:67 (38) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** Blockiert durch `0`-Fänge: ; `0` Trophies trotz Fängen: Schwarzer Amur (`b_carp`: 11 Fänge, Audit 0/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Maiskörner (`corn`) | Pose | 1079 | 991 | 91.8% | 4.4% | 3.1% | 91 | Karausche (255), Giebel (222), Schuppenkarpfen (157) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 807 | 737 | 91.3% | 4.7% | 3.6% | 76 | Güster (163), Rotauge (162), Schuppenkarpfen (128) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 511 | 471 | 92.2% | 4.1% | 3.7% | 47 | Hecht (319), Flussbarsch (152) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 535 | 429 | 80.2% | 4.1% | 10.1% | 40 | Flussbarsch (198), Hecht (136), Quappe (48) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 438 | 403 | 92.0% | 4.8% | 3.0% | 38 | Karausche (66), Giebel (66), Brachse (52) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 415 | 352 | 84.8% | 6.0% | 4.6% | 25 | Schläfergrundel (239), Quappe (51), Wels (50) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 379 | 344 | 90.8% | 2.1% | 5.5% | 32 | Döbel (89), Flussbarsch (86), Aland (82) | ✅ Funktioniert |
| spoon_lures_1793 (`spoon_lures_1793`) | Spinning | 378 | 325 | 86.0% | 5.0% | 5.0% | 30 | Aland (107), Flussbarsch (85), Döbel (65) | ✅ Funktioniert |
| Nasses Brot (`bread`) | Pose | 340 | 311 | 91.5% | 3.8% | 4.7% | 26 | Rotauge (83), Giebel (75), Karausche (67) | ✅ Funktioniert |
| Erbsenbrei (`porridge_pea`) | Pose | 211 | 198 | 93.8% | 4.7% | 1.4% | 17 | Giebel (63), Karausche (46), Rotauge (46) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 207 | 192 | 92.8% | 2.9% | 4.3% | 20 | Karausche (32), Giebel (23), Kaulbarsch (21) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 208 | 191 | 91.8% | 4.8% | 3.4% | 20 | Aland (77), Döbel (49), Flussbarsch (29) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 212 | 188 | 88.7% | 4.7% | 5.7% | 20 | Karausche (30), Giebel (24), Rotauge (24) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 180 | 168 | 93.3% | 3.9% | 2.8% | 10 | Rotauge (32), Kaulbarsch (28), Schläfergrundel (23) | ✅ Funktioniert |
| softplastic_g_1285 (`softplastic_g_1285`) | Spinning | 183 | 166 | 90.7% | 3.8% | 3.3% | 14 | Flussbarsch (83), Hecht (49), Wels (22) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 184 | 161 | 87.5% | 3.3% | 4.3% | 8 | Flussbarsch (79), Hecht (51), Quappe (16) | ✅ Funktioniert |
| Graupenbrei (`porridge_pearl_barley`) | Pose | 133 | 119 | 89.5% | 4.5% | 6.0% | 5 | Karausche (37), Giebel (20), Güster (14) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 09:50 | Spot (2.2 m) | Güster | 229 | 199 | 20 (10.1%) | 179 | 25 | Schuppenkarpfen (22), Hecht (20), Güster (20) | ✅ OK |
| 10:44 | Spot (2.2 m) | Brachse | 228 | 213 | 26 (12.2%) | 187 | 18 | Flussbarsch (33), Karausche (26), Brachse (26) | ✅ OK |
| 12:40 | Spot (2.2 m) | Güster | 227 | 197 | 12 (6.1%) | 185 | 18 | Hecht (34), Karausche (28), Giebel (22) | ✅ OK |
| 14:48 | Spot (2.2 m) | Brachse | 226 | 206 | 7 (3.4%) | 199 | 18 | Schuppenkarpfen (26), Flussbarsch (24), Hecht (23) | ✅ OK |
| 16:56 | Spot (2.2 m) | Schwarzer Amur | 225 | 196 | 0 (0.0%) | 196 | 10 | Karausche (27), Flussbarsch (26), Hecht (25) | ⚠️ 0 % Zielfisch |
| 19:52 | Spot (2.2 m) | Schleie | 224 | 197 | 10 (5.1%) | 187 | 11 | Hecht (25), Flussbarsch (23), Karausche (19) | ✅ OK |
| 20:65 | Spot (2.2 m) | Karausche | 224 | 200 | 18 (9.0%) | 182 | 19 | Flussbarsch (28), Hecht (23), Döbel (22) | ✅ OK |
| 21:67 | Spot (2.2 m) | Schwarzer Amur | 224 | 203 | 0 (0.0%) | 203 | 21 | Flussbarsch (31), Hecht (26), Giebel (22) | ⚠️ 0 % Zielfisch |
| 22:67 | Spot (2.2 m) | Brachse | 224 | 202 | 17 (8.4%) | 185 | 20 | Flussbarsch (38), Güster (22), Giebel (20) | ✅ OK |
| 23:67 | Spot (2.2 m) | Brachse | 224 | 200 | 7 (3.5%) | 193 | 18 | Giebel (38), Flussbarsch (31), Güster (23) | ✅ OK |
| 24:33 | Spot (2.2 m) | Schuppenkarpfen | 225 | 206 | 10 (4.9%) | 196 | 22 | Hecht (36), Karausche (28), Giebel (23) | ✅ OK |
| 26:62 | Spot (2.2 m) | Karausche | 226 | 204 | 20 (9.8%) | 184 | 18 | Hecht (33), Rotauge (20), Karausche (20) | ✅ OK |
| 27:28 | Spot (3.8 m) | Aal | 227 | 206 | 2 (1.0%) | 204 | 22 | Flussbarsch (36), Rotauge (24), Schuppenkarpfen (23) | ⚠️ 0 % Zielfisch |
| 29:44 | Spot (2.2 m) | Karausche | 228 | 211 | 23 (10.9%) | 188 | 22 | Flussbarsch (28), Hecht (24), Karausche (23) | ✅ OK |
| 31:24 | Spot (3.8 m) | Aal | 229 | 208 | 0 (0.0%) | 208 | 18 | Flussbarsch (36), Hecht (28), Karausche (28) | ⚠️ 0 % Zielfisch |
| 32:38 | Spot (2.2 m) | Schwarzer Amur | 230 | 206 | 0 (0.0%) | 206 | 23 | Flussbarsch (28), Rotauge (20), Aland (18) | ⚠️ 0 % Zielfisch |
| 38:52 | Spot (2.2 m) | Hecht | 231 | 202 | 17 (8.4%) | 185 | 17 | Flussbarsch (29), Rotauge (25), Giebel (20) | ✅ OK |
| 40:30 | Spot (2.2 m) | Schuppenkarpfen | 232 | 206 | 8 (3.9%) | 198 | 25 | Flussbarsch (38), Karausche (25), Giebel (19) | ✅ OK |
| 42:20 | Spot (2.2 m) | Hecht | 232 | 205 | 35 (17.1%) | 170 | 18 | Hecht (35), Schleie (33), Flussbarsch (23) | ✅ OK |
| 46:26 | Spot (2.2 m) | Hecht | 232 | 211 | 35 (16.6%) | 176 | 17 | Karausche (36), Hecht (35), Giebel (31) | ✅ OK |
| 52:32 | Spot (3.8 m) | Quappe | 232 | 210 | 2 (1.0%) | 208 | 23 | Flussbarsch (31), Hecht (23), Schuppenkarpfen (23) | ⚠️ 0 % Zielfisch |
| 56:40 | Spot (3.8 m) | Quappe | 232 | 210 | 4 (1.9%) | 206 | 20 | Flussbarsch (30), Hecht (23), Rotauge (20) | ✅ OK |
| 58:54 | Spot (2.2 m) | Brachse | 232 | 209 | 13 (6.2%) | 196 | 12 | Hecht (30), Flussbarsch (29), Karausche (24) | ✅ OK |
| 63:59 | Spot (2.2 m) | Hecht | 232 | 208 | 16 (7.7%) | 192 | 13 | Flussbarsch (36), Karausche (32), Giebel (23) | ✅ OK |
| 64:18 | Spot (2.2 m) | Hecht | 232 | 211 | 21 (10.0%) | 190 | 19 | Flussbarsch (34), Rotauge (24), Giebel (23) | ✅ OK |
| Loch_09_50_Tief_4.0m | Tiefes Loch (4.0 m) | Ostrog Felchen | 232 | 202 | 0 (0.0%) | 202 | 15 | Schuppenkarpfen (25), Hecht (22), Güster (22) | ⚠️ 0 % Zielfisch |
| Loch_52_32_Tief_4.5m | Tiefes Loch (4.5 m) | Quappe | 231 | 207 | 3 (1.4%) | 204 | 16 | Flussbarsch (28), Hecht (23), Schleie (23) | ✅ OK |
| Grundrauschen_30_45 | Grundrauschen (2.0 m) |  | 230 | 211 | 0 (0.0%) | 0 | 21 | Flussbarsch (30), Hecht (24), Rotauge (20) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Ostrog Felchen (`sig_ostr`, Audit 0/1000).
  - **Ursache:** Entweder fehlen die Arten komplett in `loc_fish` (z. B. `ruffe`/`c.roach` vs. fehlende `spot_fish`-Einträge), oder die Nacht-/Tiefen-/Köderfilter in `rollFishFromDBWithRules` (inkl. `fishing_bait_rules_strict.json` / `DielCurve` / `DepthCM`) schließen die Art bei Standard-Setups aus.
  - **Verbesserungsvorschlag:** Für jede 0 %-Art (`auditLanded == 0` oder `< 5`) die `loc_fish`-Gewichtung, `DielCurve` und `fishing_bait_rules_strict.json` prüfen und in `AP15-Final` gezielt freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Schwarzer Amur (`b_carp`: 11 Fänge, Audit 0/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/Trophy-Raten dieser Pflichtarten in `AP15-Final` analog zum Moskitosee/Elk-Lake-Standard auf mindestens ~8–11 % der Fänge bei L30 anheben.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).
- **Basis-Fehlbissrate:** Durch `hookVacuousNibbleRate` (`4,0 %`) plus `biteProbabilityGate` entsteht eine realistische Grund-Fehlbissrate von ca. `4–10 %`, sofern `rollFishFromDBWithRules` gültige Zielfische findet. Höhere Werte deuten direkt auf zu enge `fishing_bait_rules_strict.json`-Filter hin.

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit 0 % Zielfisch-Trefferquote:** 16:56 (Schwarzer Amur), 21:67 (Schwarzer Amur), 27:28 (Aal), 31:24 (Aal), 32:38 (Schwarzer Amur), 52:32 (Quappe), Loch_09_50_Tief_4.0m (Ostrog Felchen).
  - **Ursache:** Entweder ist der ausgewiesene Zielfisch am Spot zu selten gewichtet oder weicht durch falsche Tiefen-/Tageszeit-Zuordnung (z. B. Äsche/Felchen/Quappe) auf Beifang aus.
  - **Verbesserungsvorschlag:** `spot_fish`-Gewichtung und Tiefenfenster für diese Spots in `AP15-Final` nachschärfen, damit der im Spot-Finder genannte Zielfisch verlässlich dominiert.

### 7.4 Karriere-, Geschenk- & Wirtschafts-Balance
- **Levelgeschenke (L2–L12):** Spezialisierte Angler (`Pose`/`Grund`/`Spin`) erhalten weiterhin auch artfremde Sets aus `levelGiftTable`. Vorschlag: `levelGiftTable` in `AP15-Final` strikt nach gewählter Spezialisierung filtern/ersetzen.
- **Café & Premium:** Die Café-Aufträge erhöhen den Erlös sinnvoll; mit Premium (+20 % Markt, +15 % Café, -10 % Shop/Reparatur) liegt der Reingewinn konsistent deutlich über Non-Premium.
