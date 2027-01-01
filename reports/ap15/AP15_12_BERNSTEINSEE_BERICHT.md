# AP15 – Gewässer 12: Bernsteinsee (`level_014_carp_lake`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Bernsteinsee) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_12_bernsteinsee_karriere_summary.csv`, `ap15_12_bernsteinsee_setups.csv`, `ap15_12_bernsteinsee_species_ehrenfischer.csv`, `ap15_12_bernsteinsee_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 26

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 433998 | 16112.29 | 385.00 | **16227.29** | 9/9 passend (L2-L26) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 596112 | 20062.45 | 346.50 | **20215.95** | 9/9 passend (L2-L26) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 794738 | 37821.69 | 1585.30 | **36736.39** | 9/9 passend (L2-L26) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1170584 | 39952.13 | 1426.77 | **39025.36** | 9/9 passend (L2-L26) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 150 | 1800 | 1793924 | 50086.89 | 794.80 | **49792.09** | 9/9 passend (L2-L26) |
| `Career_Spin_Prem` | Windenbach (5 Gew.) | Ja | 150 | 1800 | 3553017 | 59039.14 | 715.32 | **58823.82** | 9/9 passend (L2-L26) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 713127 | 30727.30 | 1515.30 | **29712.00** | 9/9 passend (L2-L26) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1143009 | 30543.29 | 1363.77 | **29679.52** | 9/9 passend (L2-L26) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Bernsteinsee

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 26 | Nein | 400 | 382 | 18 (4.5%) | 19 | 4 | 359 | 21 | 34 (0) | 4749.60 | 65.26 | 0.00 | 1510.46 | **3304.40** | 1580.1 |
| `Career_Pose_Prem` | Karriere | 26 | Ja | 400 | 382 | 18 (4.5%) | 22 | 2 | 358 | 25 | 35 (4) | 8534.65 | 141.87 | 0.00 | 1361.19 | **7315.33** | 2716.7 |
| `Career_Grund_NoPrem` | Karriere | 26 | Nein | 400 | 388 | 12 (3.0%) | 21 | 0 | 367 | 18 | 34 (2) | 8457.25 | 708.14 | 0.00 | 3936.48 | **5228.91** | 3794.7 |
| `Career_Grund_Prem` | Karriere | 26 | Ja | 400 | 380 | 20 (5.0%) | 20 | 0 | 360 | 21 | 25 (0) | 9838.60 | 799.12 | 0.00 | 3543.32 | **7094.40** | 5540.3 |
| `Career_Spin_NoPrem` | Karriere | 26 | Nein | 400 | 382 | 18 (4.5%) | 28 | 8 | 346 | 6 | 27 (1) | 8247.04 | 27.63 | 0.00 | 897.34 | **7377.33** | 2183.7 |
| `Career_Spin_Prem` | Karriere | 26 | Ja | 400 | 383 | 17 (4.2%) | 23 | 17 | 343 | 6 | 41 (1) | 10911.56 | 0.00 | 0.00 | 806.95 | **10104.61** | 3300.3 |
| `Career_Allround_NoPrem` | Karriere | 26 | Nein | 400 | 383 | 17 (4.2%) | 28 | 3 | 352 | 22 | 22 (1) | 5438.26 | 108.99 | 0.00 | 4444.63 | **1102.62** | 2494.3 |
| `Career_Allround_Prem` | Karriere | 26 | Ja | 400 | 380 | 20 (5.0%) | 25 | 4 | 351 | 23 | 31 (2) | 7376.08 | 0.00 | 0.00 | 4001.27 | **3374.81** | 3449.7 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 295 | 105 (26.2%) | 4 | 0 | 291 | 18 | 27 (1) | 8030.68 | 80.40 | 0.00 | 5134.60 | **2976.48** | 3869.3 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 288 | 112 (28.0%) | 8 | 0 | 280 | 18 | 32 (3) | 9931.26 | 795.84 | 0.00 | 4619.97 | **6107.13** | 5635.6 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 303 | 97 (24.2%) | 11 | 0 | 292 | 12 | 23 (4) | 10119.78 | 664.41 | 0.00 | 14257.15 | **-3472.96** | 5395.4 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 305 | 95 (23.8%) | 10 | 0 | 295 | 12 | 26 (2) | 13367.92 | 689.02 | 0.00 | 12834.30 | **1222.64** | 8733.1 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 379 | 21 (5.2%) | 14 | 6 | 359 | 6 | 31 (0) | 9518.04 | 27.63 | 0.00 | 4205.48 | **5340.19** | 3145.3 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 14 | 3 | 367 | 6 | 34 (1) | 12335.26 | 31.77 | 0.00 | 3787.23 | **8579.80** | 5070.1 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 339 | 61 (15.2%) | 12 | 4 | 323 | 21 | 32 (2) | 10814.82 | 0.00 | 0.00 | 21191.40 | **-10376.58** | 4527.2 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 334 | 66 (16.5%) | 9 | 3 | 322 | 20 | 30 (1) | 10865.13 | 795.84 | 0.00 | 19073.39 | **-7412.42** | 5762.0 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `1435.05 S.` vs. **Mit Premium:** `4548.29 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 18 | 15 | 365 | 29 | 2.107 kg | 6599.41 |
| Lvl 26 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 18 | 26 | 352 | 40 | 2.086 kg | 6829.96 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 108 | 7 | 285 | 32 | 6.196 kg | 10102.79 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 109 | 5 | 286 | 27 | 6.278 kg | 8364.76 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 13 | 25 | 362 | 38 | 4.761 kg | 11191.17 |
| Lvl 26 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 19 | 16 | 365 | 21 | 4.780 kg | 7951.76 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 267 | 64 | 5 | 198 | 15 | 8.830 kg | 7451.85 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 66 | 8 | 192 | 15 | 9.296 kg | 7528.35 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 62 | 8 | 197 | 19 | 8.880 kg | 9248.68 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 400 | 18 | 24 | 344 | 30 | 2.791 kg | 10000.31 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 400 | 17 | 27 | 345 | 38 | 2.970 kg | 9177.33 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 10 | 3 | 186 | 9 | 4.395 kg | 4862.14 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 200 | 12 | 5 | 181 | 18 | 3.607 kg | 4995.97 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 4 | 10 | 181 | 20 | 4.690 kg | 6734.76 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 200 | 11 | 10 | 178 | 18 | 3.861 kg | 5301.76 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 26 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 10 | 117 | 15 | 1.997 kg | 1956.70 |
| Lvl 26 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 4 | 11 | 117 | 6 | 4.284 kg | 2194.76 |
| Lvl 26 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 7 | 6 | 120 | 8 | 3.812 kg | 1931.15 |
| Lvl 26 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 135 | 10 | 9 | 112 | 11 | 3.377 kg | 2947.57 |
| Lvl 26 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 135 | 5 | 10 | 117 | 4 | 2.611 kg | 1855.92 |
| Lvl 26 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 6 | 7 | 120 | 9 | 2.527 kg | 2012.89 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 25 | 1 | 64 | 5 | 6.294 kg | 2148.07 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 90 | 6 | 7 | 73 | 5 | 4.943 kg | 2397.88 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 90 | 3 | 1 | 85 | 10 | 4.484 kg | 2681.70 |
| Lvl 30 | Karpfen Haarmontage (24) | `carp_10086_CF128XH` | `bclp_5067` | `braid_15024` | 88 | 17 | 2 | 69 | 12 | 9.953 kg | 3554.78 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 26 | 1 | 62 | 7 | 5.880 kg | 1717.31 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 19 | 3 | 66 | 6 | 9.241 kg | 2542.14 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 21 | 2 | 65 | 5 | 8.382 kg | 2794.32 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 89 | 6 | 1 | 80 | 8 | 3.246 kg | 1898.08 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 88 | 4 | 3 | 81 | 4 | 3.636 kg | 2454.05 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Nicht befahrbar** (`spot_def` enthält keinen `boatstation_*`-Eintrag – reines Ufer-/Watgewässer).

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Bernsteinsee)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Zeilkarpfen (`l_carp`) | **Ja** | Ja | 64 | 145 | 14 (0) | 10 / 1000 (10.00%) | Maiskörner (66) | 83:145 (14) | ✅ Machbar |
| 2 | Schuppenkarpfen (`carp`) | **Ja** | Ja | 81 | 141 | 24 (0) | 50 / 1000 (10.00%) | Käsewürfel (51) | 132:147 (20) | ✅ Machbar |
| 3 | Geister-Spiegelkarpfen (`m_carp_ghost`) | **Ja** | Ja | 2 | 1 | 2 (0) | 0 / 1000 (0.00%) | Maiskörner (3) | 114:142 (1) | ✅ Machbar |
| 4 | Albino-Schuppenkarpfen (`carp_albino`) | **Ja** | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 114:142 (1) | ⚠️ 0 Trophies |
| 5 | Goldener Spiegelkarpfen (`m_carp_red`) | **Ja** | Ja | 1 | 0 | 0 (0) | 0 / 1000 (0.00%) | Nasses Brot (1) | 83:145 (1) | ⚠️ 0 Trophies |
| 6 | Geister-Zeilkarpfen (`l_carp_ghost`) | **Ja** | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Nasses Brot (1) | 118:84 (1) | ⚠️ 0 Trophies |
| 7 | Albino-Zeilkarpfen (`l_carp_albino`) | **Ja** | Ja | 1 | 2 | 1 (0) | 0 / 1000 (0.00%) | Maiskörner (3) | 135:147 (2) | ✅ Machbar (L12) |
| 8 | Spiegelkarpfen (`m_carp`) | **Ja** | Ja | 78 | 241 | 28 (3) | 51 / 1000 (11.76%) | Maiskörner (89) | 162:78 (22) | ✅ Machbar |
| 9 | Geister-Lederkarpfen (`n_carp_ghost`) | **Ja** | Ja | 0 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (1) | 112:76 (1) | ⚠️ 0 Trophies |
| 10 | Karausche (`c.carp`) | Nein | Ja | 225 | 75 | 30 (2) | 37 / 1000 (13.51%) | Maiskörner (165) | Loch_5m_Bernstein_80_100 (23) | ✅ Machbar |
| 11 | Barbe (`c_barbel`) | **Ja** | Ja | 70 | 91 | 11 (1) | 20 / 1000 (15.00%) | Maiskörner (31) | 98:68 (14) | ✅ Machbar |
| 12 | Geister-Schuppenkarpfen (`carp_ghost`) | **Ja** | Ja | 10 | 0 | 1 (0) | 11 / 1000 (9.09%) | Maiskörner (6) | 161:78 (3) | ✅ Machbar (L12) |
| 13 | Weißer Amur (`g_carp`) | **Ja** | Ja | 74 | 117 | 10 (0) | 21 / 1000 (14.29%) | Maiskörner (60) | 40:133 (21) | ✅ Machbar |
| 14 | Albino-Spiegelkarpfen (`m_carp_albino`) | **Ja** | Ja | 2 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (3) | 120:155 (1) | ⚠️ 0 Trophies |
| 15 | Gerahmter Spiegelkarpfen (`r_carp`) | **Ja** | Ja | 70 | 143 | 23 (1) | 8 / 1000 (12.50%) | boils_cb_bg20 (58) | 142:110 (20) | ✅ Machbar |
| 16 | Goldkarpfen (`carp_red`) | **Ja** | Ja | 2 | 0 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 88:118 (1) | ⚠️ 0 Trophies |
| 17 | Geister-Gerahmter Spiegelkarpfen (`r_carp_ghost`) | **Ja** | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 128:134 (1) | ⚠️ 0 Trophies |
| 18 | Brachse (`bream`) | **Ja** | Ja | 131 | 41 | 11 (1) | 31 / 1000 (25.81%) | Käsewürfel (110) | 128:134 (10) | ✅ Machbar |
| 19 | Rotauge (`c.roach`) | Nein | Ja | 268 | 73 | 27 (4) | 44 / 1000 (9.09%) | Käsewürfel (182) | 114:142 (21) | ✅ Machbar |
| 20 | Albino-Lederkarpfen (`n_carp_albino`) | **Ja** | Ja | 1 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 83:145 (1) | ⚠️ 0 Trophies |
| 21 | Schleie (`tench`) | **Ja** | Ja | 204 | 154 | 36 (1) | 70 / 1000 (5.71%) | Käsewürfel (103) | 124:66 (25) | ✅ Machbar |
| 22 | Giebel (`crucian`) | Nein | Ja | 169 | 68 | 16 (0) | 55 / 1000 (12.73%) | Maiskörner (134) | 78:102 (16) | ✅ Machbar |
| 23 | Aal (`eel`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 24 | Lederkarpfen (`n_carp`) | **Ja** | Ja | 33 | 87 | 15 (1) | 3 / 1000 (0.00%) | Maiskörner (38) | 161:78 (17) | ✅ Machbar |
| 25 | Albino Gerahmter Spiegelkarpfen (`r_carp_albino`) | **Ja** | Ja | 0 | 1 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (1) | 112:76 (1) | ⚠️ 0 Trophies |
| 26 | Aland (`s.orfe`) | **Ja** | Ja | 234 | 104 | 41 (2) | 161 / 1000 (10.56%) | spinnerbaits_2228 (158) | 102:132 (25) | ✅ Machbar |
| 27 | Hecht (`n.pike`) | **Ja** | Nein | 173 | 413 | 56 (1) | 72 / 1000 (5.56%) | shad_2571 (327) | 68:98 (34) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: Albino-Schuppenkarpfen (`carp_albino`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Goldener Spiegelkarpfen (`m_carp_red`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Zeilkarpfen (`l_carp_ghost`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Lederkarpfen (`n_carp_ghost`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Albino-Spiegelkarpfen (`m_carp_albino`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Goldkarpfen (`carp_red`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Gerahmter Spiegelkarpfen (`r_carp_ghost`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Albino-Lederkarpfen (`n_carp_albino`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Albino Gerahmter Spiegelkarpfen (`r_carp_albino`: 1 Fänge, Audit 0/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Maiskörner (`corn`) | Pose | 990 | 922 | 93.1% | 3.5% | 3.0% | 81 | Karausche (165), Giebel (134), Spiegelkarpfen (89) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 775 | 702 | 90.6% | 3.9% | 5.5% | 70 | Rotauge (182), Güster (115), Brachse (110) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 532 | 479 | 90.0% | 4.3% | 5.1% | 32 | Karausche (64), Kaulbarsch (58), Giebel (54) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 534 | 459 | 86.0% | 4.1% | 6.7% | 35 | Flussbarsch (215), Hecht (126), Wels (60) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 536 | 459 | 85.6% | 5.2% | 6.3% | 48 | Aland (158), Flussbarsch (138), Döbel (81) | ✅ Funktioniert |
| boils_cb_bg20 (`boils_cb_bg20`) | Pose | 458 | 428 | 93.4% | 4.4% | 2.2% | 46 | Spiegelkarpfen (87), Schleie (66), Gerahmter Spiegelkarpfen (58) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 463 | 427 | 92.2% | 5.2% | 2.6% | 39 | Hecht (327), Flussbarsch (100) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 347 | 317 | 91.4% | 4.3% | 4.0% | 27 | Flussbarsch (109), Döbel (80), Aland (70) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 347 | 301 | 86.7% | 4.9% | 4.0% | 26 | Flussbarsch (122), Wels (76), Quappe (64) | ✅ Funktioniert |
| boils_cb_bg16 (`boils_cb_bg16`) | Grund | 267 | 241 | 90.3% | 3.4% | 6.4% | 21 | Schleie (45), Spiegelkarpfen (44), Gerahmter Spiegelkarpfen (33) | ✅ Funktioniert |
| Nasses Brot (`bread`) | Pose | 267 | 239 | 89.5% | 5.2% | 5.2% | 26 | Rotauge (75), Karausche (63), Giebel (47) | ✅ Funktioniert |
| boils_cb_bg26 (`boils_cb_bg26`) | Grund | 213 | 196 | 92.0% | 3.8% | 4.2% | 22 | Spiegelkarpfen (50), Gerahmter Spiegelkarpfen (36), Zeilkarpfen (31) | ✅ Funktioniert |
| boils_cb_bg_pu16 (`boils_cb_bg_pu16`) | Grund | 212 | 195 | 92.0% | 4.2% | 3.8% | 11 | Spiegelkarpfen (43), Schuppenkarpfen (33), Gerahmter Spiegelkarpfen (25) | ✅ Funktioniert |
| pb_d_choc (`pb_d_choc`) | Pose | 459 | 0 | 0.0% | 100.0% | 0.0% | 0 |  | ❌ Tot (0 %) |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 102:132 | Spot (2.4 m) | Lederkarpfen | 240 | 212 | 7 (3.3%) | 205 | 19 | Aland (25), Rotauge (19), Schleie (19) | ✅ OK |
| 108:138 | Spot (2.4 m) | Barbe | 240 | 194 | 4 (2.1%) | 190 | 21 | Flussbarsch (31), Aland (21), Rotauge (18) | ✅ OK |
| 112:76 | Spot (2.4 m) | Rotauge | 240 | 188 | 9 (4.8%) | 179 | 14 | Flussbarsch (25), Aland (19), Hecht (14) | ✅ OK |
| 114:142 | Spot (2.4 m) | Weißer Amur | 240 | 196 | 9 (4.6%) | 187 | 17 | Rotauge (21), Spiegelkarpfen (21), Aland (19) | ✅ OK |
| 118:84 | Spot (2.4 m) | Lederkarpfen | 240 | 203 | 3 (1.5%) | 200 | 22 | Flussbarsch (26), Aland (19), Rotauge (15) | ✅ OK |
| 120:155 | Spot (2.4 m) | Albino-Schuppenkarpfen | 239 | 199 | 0 (0.0%) | 199 | 26 | Hecht (28), Flussbarsch (26), Wels (15) | ⚠️ 0 % Zielfisch |
| 124:66 | Spot (2.4 m) | Geister-Schuppenkarpfen | 238 | 204 | 0 (0.0%) | 204 | 21 | Flussbarsch (69), Schleie (25), Hecht (15) | ⚠️ 0 % Zielfisch |
| 128:134 | Spot (2.4 m) | Schuppenkarpfen | 237 | 201 | 6 (3.0%) | 195 | 13 | Hecht (32), Flussbarsch (27), Rotauge (14) | ✅ OK |
| 132:147 | Spot (2.4 m) | Schuppenkarpfen | 236 | 202 | 20 (9.9%) | 182 | 22 | Hecht (28), Flussbarsch (25), Schuppenkarpfen (20) | ✅ OK |
| 135:147 | Spot (2.4 m) | Zeilkarpfen | 235 | 185 | 12 (6.5%) | 173 | 24 | Schleie (22), Flussbarsch (22), Rotauge (17) | ✅ OK |
| 136:122 | Spot (2.4 m) | Barbe | 235 | 196 | 4 (2.0%) | 192 | 20 | Flussbarsch (28), Aland (16), Karausche (15) | ✅ OK |
| 142:110 | Spot (2.4 m) | Schuppenkarpfen | 235 | 204 | 7 (3.4%) | 197 | 19 | Flussbarsch (30), Schleie (25), Hecht (20) | ✅ OK |
| 161:78 | Spot (2.4 m) | Schuppenkarpfen | 235 | 200 | 16 (8.0%) | 184 | 18 | Flussbarsch (19), Spiegelkarpfen (18), Hecht (17) | ✅ OK |
| 162:78 | Spot (2.4 m) | Spiegelkarpfen | 235 | 193 | 22 (11.4%) | 171 | 21 | Spiegelkarpfen (22), Hecht (21), Flussbarsch (19) | ✅ OK |
| 40:133 | Spot (2.4 m) | Geister-Spiegelkarpfen | 235 | 200 | 0 (0.0%) | 200 | 16 | Hecht (34), Flussbarsch (27), Güster (24) | ⚠️ 0 % Zielfisch |
| 64:94 | Spot (2.4 m) | Rotauge | 235 | 204 | 13 (6.4%) | 191 | 19 | Flussbarsch (28), Hecht (23), Karausche (20) | ✅ OK |
| 68:98 | Spot (2.4 m) | Rotauge | 235 | 210 | 11 (5.2%) | 199 | 19 | Flussbarsch (35), Hecht (34), Aland (15) | ✅ OK |
| 74:82 | Spot (2.4 m) | Geister-Schuppenkarpfen | 235 | 198 | 0 (0.0%) | 198 | 9 | Flussbarsch (46), Hecht (25), Rotauge (16) | ⚠️ 0 % Zielfisch |
| 78:102 | Spot (2.4 m) | Schuppenkarpfen | 235 | 193 | 8 (4.1%) | 185 | 15 | Flussbarsch (19), Hecht (18), Giebel (16) | ✅ OK |
| 83:145 | Spot (2.4 m) | Schuppenkarpfen | 235 | 194 | 7 (3.6%) | 187 | 13 | Flussbarsch (20), Aland (20), Rotauge (17) | ✅ OK |
| 84:146 | Spot (2.4 m) | Geister-Spiegelkarpfen | 235 | 189 | 0 (0.0%) | 189 | 16 | Flussbarsch (27), Hecht (16), Spiegelkarpfen (13) | ⚠️ 0 % Zielfisch |
| 86:74 | Spot (2.4 m) | Karausche | 236 | 188 | 13 (6.9%) | 175 | 13 | Hecht (23), Schleie (22), Rotauge (15) | ✅ OK |
| 88:118 | Spot (2.4 m) | Spiegelkarpfen | 237 | 196 | 17 (8.7%) | 179 | 19 | Flussbarsch (24), Hecht (18), Spiegelkarpfen (17) | ✅ OK |
| 94:124 | Spot (2.4 m) | Schuppenkarpfen | 238 | 212 | 5 (2.4%) | 207 | 14 | Flussbarsch (33), Hecht (29), Schleie (16) | ✅ OK |
| 98:68 | Spot (2.4 m) | Schuppenkarpfen | 239 | 201 | 8 (4.0%) | 193 | 19 | Hecht (29), Flussbarsch (29), Karausche (15) | ✅ OK |
| Loch_5m_Bernstein_80_100 | Tiefes Loch (5.0 m) | Schuppenkarpfen | 240 | 196 | 4 (2.0%) | 192 | 16 | Hecht (29), Flussbarsch (28), Karausche (23) | ✅ OK |
| Grundrauschen_120_120 | Grundrauschen (2.5 m) |  | 240 | 207 | 0 (0.0%) | 0 | 19 | Flussbarsch (34), Hecht (30), Aland (21) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Aal (`eel`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Albino-Schuppenkarpfen (`carp_albino`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Goldener Spiegelkarpfen (`m_carp_red`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Zeilkarpfen (`l_carp_ghost`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Lederkarpfen (`n_carp_ghost`: 1 Fänge, Audit 0/1000, 0.0% Trophy), Albino-Spiegelkarpfen (`m_carp_albino`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Goldkarpfen (`carp_red`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Geister-Gerahmter Spiegelkarpfen (`r_carp_ghost`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Albino-Lederkarpfen (`n_carp_albino`: 2 Fänge, Audit 0/1000, 0.0% Trophy), Albino Gerahmter Spiegelkarpfen (`r_carp_albino`: 1 Fänge, Audit 0/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Hecht (`n.pike`) (erscheinen nur über Fallback) → in `loc_fish` für `琥珀湖` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- **Auffällige Köder (>15 % Fehlbisse oder 0 %):** pb_d_choc (`pb_d_choc`) → Köderregeln in `AP15-Final` prüfen.

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (5 Spots):** 120:155 (Albino-Schuppenkarpfen), 124:66 (Geister-Schuppenkarpfen), 40:133 (Geister-Spiegelkarpfen), 74:82 (Geister-Schuppenkarpfen), 84:146 (Geister-Spiegelkarpfen) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
