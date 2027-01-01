# AP15 – Gewässer 9: Donez (`level_013_sev_don`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Donez) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_09_donez_karriere_summary.csv`, `ap15_09_donez_setups.csv`, `ap15_09_donez_species_ehrenfischer.csv`, `ap15_09_donez_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 22

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 455471 | 17928.50 | 385.00 | **18043.50** | 9/9 passend (L2-L22) |
| `Career_Pose_Prem` | Moskitosee (3 Gew.) | Ja | 150 | 1800 | 644972 | 22285.23 | 346.50 | **22438.73** | 9/9 passend (L2-L22) |
| `Career_Grund_NoPrem` | Windenbach (3 Gew.) | Nein | 150 | 1800 | 803152 | 36735.53 | 1585.30 | **35650.23** | 9/9 passend (L2-L22) |
| `Career_Grund_Prem` | Windenbach (4 Gew.) | Ja | 150 | 1800 | 1143795 | 38759.91 | 1426.77 | **37833.14** | 9/9 passend (L2-L22) |
| `Career_Spin_NoPrem` | Windenbach (4 Gew.) | Nein | 140 | 1675 | 1814109 | 49701.74 | 794.80 | **49406.94** | 9/9 passend (L2-L22) |
| `Career_Spin_Prem` | Windenbach (4 Gew.) | Ja | 97 | 1163 | 1802748 | 39206.49 | 715.32 | **38991.17** | 9/9 passend (L2-L22) |
| `Career_Allround_NoPrem` | Moskitosee (3 Gew.) | Nein | 150 | 1800 | 700127 | 28560.88 | 1515.30 | **27545.58** | 9/9 passend (L2-L22) |
| `Career_Allround_Prem` | Moskitosee (4 Gew.) | Ja | 150 | 1800 | 1144653 | 36640.41 | 1363.77 | **35776.64** | 9/9 passend (L2-L22) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Donez

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 22 | Nein | 400 | 376 | 24 (6.0%) | 20 | 1 | 355 | 28 | 30 (0) | 4105.04 | 50.56 | 0.00 | 1509.50 | **2646.10** | 785.0 |
| `Career_Pose_Prem` | Karriere | 22 | Ja | 400 | 385 | 15 (3.8%) | 30 | 0 | 355 | 27 | 31 (2) | 5793.90 | 167.74 | 0.00 | 1360.55 | **4601.09** | 1163.6 |
| `Career_Grund_NoPrem` | Karriere | 22 | Nein | 400 | 388 | 12 (3.0%) | 26 | 10 | 352 | 23 | 34 (5) | 5102.55 | 48.63 | 0.00 | 3932.88 | **1218.30** | 1116.0 |
| `Career_Grund_Prem` | Karriere | 22 | Ja | 400 | 389 | 11 (2.8%) | 26 | 1 | 362 | 23 | 37 (1) | 4596.24 | 55.93 | 0.00 | 3543.75 | **1108.42** | 1645.5 |
| `Career_Spin_NoPrem` | Karriere | 22 | Nein | 400 | 386 | 14 (3.5%) | 13 | 3 | 370 | 11 | 36 (1) | 10378.22 | 43.07 | 5280.00 | 6183.10 | **4238.19** | 2349.1 |
| `Career_Spin_Prem` | Karriere | 22 | Ja | 400 | 387 | 13 (3.2%) | 33 | 6 | 348 | 11 | 31 (1) | 11989.60 | 0.00 | 5280.00 | 6088.03 | **5901.57** | 3625.0 |
| `Career_Allround_NoPrem` | Karriere | 22 | Nein | 400 | 380 | 20 (5.0%) | 30 | 3 | 347 | 34 | 41 (3) | 7294.98 | 123.33 | 5280.00 | 9723.43 | **-2305.12** | 1324.4 |
| `Career_Allround_Prem` | Karriere | 22 | Ja | 400 | 391 | 9 (2.2%) | 20 | 4 | 367 | 34 | 24 (2) | 5378.69 | 118.21 | 5280.00 | 9284.73 | **-3787.83** | 2099.8 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 377 | 23 (5.8%) | 9 | 0 | 368 | 28 | 34 (3) | 7805.51 | 102.78 | 0.00 | 5159.24 | **2749.05** | 1462.4 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 383 | 17 (4.2%) | 14 | 0 | 369 | 28 | 31 (1) | 5536.21 | 167.74 | 0.00 | 4645.60 | **1058.35** | 1744.8 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 389 | 11 (2.8%) | 13 | 1 | 375 | 24 | 32 (2) | 5483.54 | 57.36 | 0.00 | 7085.70 | **-1544.80** | 1978.8 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 385 | 15 (3.8%) | 8 | 3 | 374 | 22 | 29 (2) | 5882.70 | 55.93 | 0.00 | 6378.84 | **-440.21** | 2754.2 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 393 | 7 (1.8%) | 20 | 5 | 368 | 11 | 27 (2) | 10809.44 | 43.07 | 5280.00 | 9488.36 | **1364.15** | 3099.1 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 19 | 8 | 357 | 11 | 30 (3) | 13193.25 | 0.00 | 5280.00 | 9064.35 | **4128.90** | 3966.4 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 387 | 13 (3.2%) | 6 | 0 | 381 | 32 | 33 (1) | 8807.84 | 116.14 | 5280.00 | 19291.95 | **-10367.97** | 2577.0 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 384 | 16 (4.0%) | 13 | 5 | 366 | 34 | 38 (0) | 13928.60 | 92.31 | 5280.00 | 17887.85 | **-3866.94** | 3725.2 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `-250.26 S.` vs. **Mit Premium:** `1087.92 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 22 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 19 | 27 | 353 | 33 | 0.966 kg | 5039.12 |
| Lvl 22 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 20 | 23 | 357 | 28 | 0.799 kg | 5010.81 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 20 | 9 | 371 | 31 | 1.512 kg | 5825.04 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 20 | 14 | 366 | 34 | 1.561 kg | 7699.60 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 22 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 14 | 23 | 353 | 35 | 1.340 kg | 5274.15 |
| Lvl 22 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 9 | 29 | 361 | 36 | 1.289 kg | 4485.31 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 10 | 2 | 253 | 16 | 2.350 kg | 4365.36 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 11 | 13 | 242 | 26 | 2.669 kg | 3672.21 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 5 | 6 | 254 | 19 | 1.815 kg | 3385.06 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 22 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 5 | 10 | 180 | 15 | 3.125 kg | 5306.22 |
| Lvl 22 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 7 | 13 | 178 | 18 | 2.880 kg | 5957.76 |
| Lvl 22 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 10 | 10 | 180 | 14 | 2.833 kg | 4774.07 |
| Lvl 22 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 5 | 13 | 180 | 20 | 3.209 kg | 6362.48 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 2 | 8 | 89 | 7 | 4.503 kg | 2514.56 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 5 | 89 | 4 | 4.109 kg | 2569.01 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 3 | 3 | 91 | 5 | 3.168 kg | 2123.56 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 2 | 7 | 89 | 3 | 2.671 kg | 2246.82 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 2 | 2 | 96 | 15 | 3.717 kg | 5689.45 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 1 | 91 | 11 | 2.884 kg | 3337.25 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 1 | 6 | 93 | 6 | 4.118 kg | 3136.14 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 7 | 87 | 6 | 3.866 kg | 2427.85 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 22 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 5 | 9 | 118 | 10 | 0.602 kg | 1168.20 |
| Lvl 22 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 8 | 9 | 115 | 13 | 1.576 kg | 2114.96 |
| Lvl 22 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 3 | 9 | 119 | 14 | 1.629 kg | 1566.19 |
| Lvl 22 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 3 | 2 | 60 | 3 | 2.333 kg | 1721.11 |
| Lvl 22 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 1 | 3 | 63 | 4 | 3.065 kg | 1869.23 |
| Lvl 22 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 2 | 3 | 62 | 4 | 2.482 kg | 1495.21 |
| Lvl 22 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 3 | 7 | 56 | 4 | 2.639 kg | 1443.43 |
| Lvl 22 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 4 | 8 | 121 | 13 | 0.851 kg | 1435.70 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 1 | 1 | 88 | 5 | 1.243 kg | 1143.67 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 1 | 0 | 44 | 7 | 3.681 kg | 2219.68 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 2 | 40 | 5 | 3.243 kg | 1711.94 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 0 | 1 | 44 | 4 | 2.905 kg | 1464.45 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 2 | 2 | 39 | 4 | 3.097 kg | 1354.49 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 6 | 2 | 81 | 8 | 2.764 kg | 1997.24 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 6 | 3 | 79 | 7 | 3.582 kg | 2207.10 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 2 | 1 | 85 | 7 | 1.484 kg | 884.08 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 3 | 3 | 82 | 5 | 3.050 kg | 2816.47 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 1 | 2 | 41 | 5 | 6.293 kg | 1753.56 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 2 | 41 | 6 | 3.758 kg | 2028.56 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 0 | 41 | 3 | 4.258 kg | 1361.47 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 0 | 42 | 5 | 4.284 kg | 1901.18 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_013`, Ticket = `ticket_boat_donetc_120` (`660.00 S.` je 5-Tage-Ticket, `8` Tickets = `5280.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 38 | 62 | 18 | 995 | 89.4% | 11 | 90 | 33210.00 |
| Ufer-Spinning | 1114 | 32 | 47 | 14 | 1021 | 91.7% | 11 | 88 | 33559.48 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Donez)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Donauhering (`cha_herring`) | **Ja** | Ja | 16 | 13 | 0 (0) | 1 / 1000 (0.00%) | spinnerbaits_2228 (14) | 159:79 (9) | ⚠️ 0 Trophies |
| 2 | Tyulka-Sardine (`tiulka`) | **Ja** | Ja | 13 | 9 | 2 (0) | 1 / 1000 (0.00%) | Blutegel (7) | 104:116 (5) | ✅ Machbar |
| 3 | Taran (`taran`) | **Ja** | Ja | 117 | 23 | 12 (0) | 5 / 1000 (0.00%) | Blutwurm (57) | 28:139 (11) | ✅ Machbar |
| 4 | Rotauge (`c.roach`) | Nein | Ja | 120 | 177 | 31 (2) | 21 / 1000 (4.76%) | Käsewürfel (108) | 41:145 (19) | ✅ Machbar |
| 5 | Kürbiskernbarsch (`pumps_sunfish`) | **Ja** | Ja | 57 | 48 | 10 (0) | 10 / 1000 (10.00%) | Blutegel (45) | 92:118 (7) | ✅ Machbar |
| 6 | Schwarzmeer-Seelaube (`shemaya_cha`) | **Ja** | Ja | 2 | 2 | 0 (0) | 0 / 1000 (0.00%) | Fliegen (2) | 95:141 (4) | ⚠️ 0 Trophies |
| 7 | Zobel (`wa_bream`) | Nein | Ja | 13 | 7 | 2 (0) | 0 / 1000 (0.00%) | muckworm (8) | 95:141 (11) | ✅ Machbar (L12) |
| 8 | Schwarzmeerforelle (`bs_salmon`) | Nein | Ja | 31 | 24 | 3 (0) | 3 / 1000 (0.00%) | spinnerbaits_2228 (15) | 41:145 (17) | ✅ Machbar |
| 9 | Fluss-Wandermuschel (`dreissena`) | Nein | Ja | 93 | 37 | 5 (0) | 11 / 1000 (18.18%) | muckworm (45) | 20:160 (25) | ✅ Machbar (L12) |
| 10 | Rotfeder (`rudd`) | **Ja** | Ja | 28 | 52 | 7 (0) | 9 / 1000 (0.00%) | Eintagsfliege (27) | 118:132 (8) | ✅ Machbar |
| 11 | Sichling (`sabrefish`) | **Ja** | Ja | 7 | 2 | 0 (0) | 1 / 1000 (0.00%) | Fliegen (4) | 112:124 (8) | ⚠️ 0 Trophies |
| 12 | Schwarzmeer-Kutum (`vyrezub`) | **Ja** | Ja | 0 | 3 | 0 (0) | 0 / 1000 (0.00%) | Maiskörner (2) | 95:141 (2) | ⚠️ 0 Trophies |
| 13 | Nase (`c_nase`) | **Ja** | Ja | 9 | 5 | 4 (0) | 0 / 1000 (0.00%) | muckworm (5) | 95:141 (10) | ✅ Machbar (L12) |
| 14 | Zander (`e.pikeperch`) | **Ja** | Ja | 145 | 181 | 33 (1) | 39 / 1000 (10.26%) | shad_2571 (84) | 112:124 (45) | ✅ Machbar |
| 15 | Güster (`s.bream`) | Nein | Ja | 79 | 106 | 14 (1) | 55 / 1000 (7.27%) | Käsewürfel (73) | 168:178 (13) | ✅ Machbar |
| 16 | Ukrainisches Bachneunauge (`u_lamprey`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 17 | Döbel (`e.chub`) | Nein | Ja | 133 | 208 | 35 (1) | 9 / 1000 (0.00%) | spinnerbaits_2228 (93) | 41:145 (22) | ✅ Machbar |
| 18 | Don-Kaulbarsch (`ruffe_n`) | **Ja** | Ja | 2 | 0 | 0 (0) | 1 / 1000 (0.00%) | Wurm (1) | 28:139 (1) | ⚠️ 0 Trophies |
| 19 | Rapfen (`asp`) | Nein | Ja | 88 | 115 | 22 (1) | 2 / 1000 (50.00%) | shad_2571 (65) | 76:98 (12) | ✅ Machbar |
| 20 | Schwarzmeer-Beluga (`ch_beluga`) | Nein | Ja | 0 | 0 | 0 (0) | 0 / 1000 (0.00%) | - | - | ❌ Blockiert (0 %) |
| 21 | Wildkarpfen (`common_carp`) | **Ja** | Ja | 8 | 52 | 10 (0) | 33 / 1000 (12.12%) | Maiskörner (47) | 112:124 (9) | ✅ Machbar |
| 22 | Giebel (`crucian`) | Nein | Ja | 94 | 107 | 15 (1) | 29 / 1000 (17.24%) | Maiskörner (88) | 41:145 (26) | ✅ Machbar |
| 23 | Weißer Amur (`g_carp`) | **Ja** | Ja | 3 | 51 | 2 (1) | 32 / 1000 (6.25%) | Maiskörner (49) | 28:138 (6) | ✅ Machbar |
| 24 | Schleie (`tench`) | **Ja** | Ja | 18 | 92 | 10 (1) | 86 / 1000 (10.47%) | Käsewürfel (50) | 124:140 (10) | ✅ Machbar |
| 25 | Brachse (`bream`) | Nein | Ja | 78 | 144 | 20 (0) | 33 / 1000 (15.15%) | Käsewürfel (72) | 86:106 (18) | ✅ Machbar |
| 26 | Karausche (`c.carp`) | Nein | Ja | 164 | 130 | 27 (0) | 57 / 1000 (5.26%) | Maiskörner (83) | 82:102 (30) | ✅ Machbar |
| 27 | Hasel (`dace`) | **Ja** | Ja | 39 | 66 | 11 (0) | 13 / 1000 (0.00%) | Eintagsfliege (33) | Grundrauschen_100_100 (12) | ✅ Machbar |
| 28 | Flussmuschel (`freshwater_mussel`) | Nein | Ja | 91 | 30 | 14 (2) | 4 / 1000 (0.00%) | muckworm (52) | 40:144 (12) | ✅ Machbar |
| 29 | Grasfrosch (`frog`) | Nein | Ja | 28 | 27 | 3 (0) | 71 / 1000 (5.63%) | Fliegen (28) | 118:132 (7) | ✅ Machbar |
| 30 | Flussbarsch (`perch`) | Nein | Ja | 368 | 344 | 71 (6) | 85 / 1000 (15.29%) | spoon_2400 (108) | 98:110 (34) | ✅ Machbar |
| 31 | Russischer Stör (`r_sturgeon`) | Nein | Ja | 4 | 1 | 1 (0) | 0 / 1000 (0.00%) | Fischstücke (5) | 95:141 (1) | ✅ Machbar |
| 32 | Kaulbarsch (`ruffe`) | Nein | Ja | 105 | 83 | 14 (1) | 9 / 1000 (0.00%) | Blutegel (56) | 41:132 (17) | ✅ Machbar |
| 33 | Aland (`s.orfe`) | **Ja** | Ja | 176 | 254 | 39 (5) | 146 / 1000 (7.53%) | spoon_2400 (107) | 104:116 (24) | ✅ Machbar |
| 34 | Hecht (`n.pike`) | **Ja** | Nein | 154 | 166 | 31 (1) | 24 / 1000 (4.17%) | shad_2571 (94) | 112:124 (24) | ✅ Machbar |

- **Ehrenfischer-Urteil:** ❌ **Aktuell NICHT vollständig erreichbar!** 0 Trophies trotz Fängen: Donauhering (`cha_herring`: 29 Fänge, Audit 1/1000, 0.0% Trophy), Schwarzmeer-Seelaube (`shemaya_cha`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 9 Fänge, Audit 1/1000, 0.0% Trophy), Schwarzmeer-Kutum (`vyrezub`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Don-Kaulbarsch (`ruffe_n`: 2 Fänge, Audit 1/1000, 0.0% Trophy).

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Blutwurm (`bloodworm`) | Pose | 675 | 623 | 92.3% | 3.1% | 4.6% | 51 | Karausche (68), Gründling (68), Taran (57) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 559 | 504 | 90.2% | 3.6% | 5.4% | 37 | Flussbarsch (101), Aland (95), Döbel (93) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 555 | 501 | 90.3% | 4.0% | 4.3% | 43 | Flussbarsch (108), Aland (107), Döbel (85) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 479 | 436 | 91.0% | 1.9% | 7.1% | 40 | Rotauge (57), Karausche (55), Flussmuschel (52) | ✅ Funktioniert |
| Fischstücke (`fish_pieces`) | Grund | 478 | 427 | 89.3% | 4.0% | 3.3% | 42 | Flusskrebs (225), Wels (78), Zander (44) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 478 | 415 | 86.8% | 6.3% | 6.5% | 38 | Karausche (47), Taran (37), Kaulbarsch (35) | ✅ Funktioniert |
| Maiskörner (`corn`) | Pose | 409 | 383 | 93.6% | 3.9% | 2.4% | 37 | Giebel (88), Karausche (83), Weißer Amur (49) | ✅ Funktioniert |
| Käsewürfel (`cheese_cube`) | Pose | 409 | 382 | 93.4% | 3.9% | 2.7% | 30 | Rotauge (108), Güster (73), Brachse (72) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 274 | 94.8% | 1.4% | 3.8% | 27 | Hecht (94), Zander (84), Rapfen (65) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 289 | 257 | 88.9% | 3.1% | 4.5% | 27 | Flussbarsch (104), Hecht (38), Wels (38) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 267 | 245 | 91.8% | 3.0% | 5.2% | 28 | Flussbarsch (96), Hecht (51), Rapfen (44) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 268 | 235 | 87.7% | 2.6% | 6.3% | 16 | Flussbarsch (73), Hecht (48), Zander (35) | ✅ Funktioniert |
| Blutegel (`black_leech`) | Grund | 213 | 195 | 91.5% | 6.1% | 2.3% | 16 | Kaulbarsch (56), Flussbarsch (47), Kürbiskernbarsch (45) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 217 | 194 | 89.4% | 3.7% | 6.9% | 20 | Aland (48), Grasfrosch (28), Döbel (27) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 211 | 189 | 89.6% | 4.7% | 5.7% | 19 | Taran (22), Rotauge (19), Flussmuschel (17) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 212 | 189 | 89.2% | 3.3% | 7.5% | 13 | Karausche (21), Taran (17), Gründling (17) | ✅ Funktioniert |
| Cricket (`cricket`) | Pose | 196 | 185 | 94.4% | 2.0% | 3.6% | 16 | Aland (72), Döbel (66), Hasel (32) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 196 | 180 | 91.8% | 6.6% | 1.5% | 18 | Aland (51), Hasel (33), Flussbarsch (30) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| 104:116 | Spot (2.4 m) | Brachse | 249 | 232 | 9 (3.9%) | 223 | 18 | Flussbarsch (28), Aland (24), Zander (17) | ✅ OK |
| 112:124 | Spot (2.4 m) | Rapfen | 248 | 227 | 5 (2.2%) | 222 | 25 | Zander (45), Flussbarsch (25), Hecht (24) | ✅ OK |
| 118:132 | Spot (2.4 m) | Rapfen | 247 | 225 | 8 (3.6%) | 217 | 17 | Flussbarsch (32), Aland (19), Hecht (14) | ✅ OK |
| 124:140 | Spot (2.4 m) | Zander | 246 | 225 | 11 (4.9%) | 214 | 21 | Flussbarsch (24), Aland (17), Döbel (17) | ✅ OK |
| 132:148 | Spot (2.4 m) | Brachse | 245 | 225 | 8 (3.6%) | 217 | 22 | Flussbarsch (31), Aland (20), Flusskrebs (16) | ✅ OK |
| 140:156 | Spot (2.4 m) | Rapfen | 244 | 221 | 11 (5.0%) | 210 | 22 | Flussbarsch (28), Kaulbarsch (17), Döbel (16) | ✅ OK |
| 148:162 | Spot (2.4 m) | Nase | 243 | 222 | 0 (0.0%) | 222 | 19 | Flussbarsch (22), Aland (18), Flusskrebs (15) | ⚠️ 0 % Zielfisch |
| 156:168 | Spot (2.4 m) | Russischer Stör | 242 | 219 | 0 (0.0%) | 219 | 30 | Flussbarsch (31), Aland (19), Flusskrebs (16) | ⚠️ 0 % Zielfisch |
| 159:79 | Spot (2.4 m) | Tyulka-Sardine | 241 | 214 | 0 (0.0%) | 214 | 20 | Flussbarsch (33), Aland (20), Hecht (15) | ⚠️ 0 % Zielfisch |
| 162:174 | Spot (2.4 m) | Zander | 240 | 219 | 13 (5.9%) | 206 | 24 | Flussbarsch (25), Aland (22), Flusskrebs (15) | ✅ OK |
| 168:178 | Spot (2.4 m) | Brachse | 241 | 218 | 6 (2.8%) | 212 | 18 | Flussbarsch (28), Aland (15), Döbel (15) | ✅ OK |
| 20:160 | Spot (2.4 m) | Flussmuschel | 242 | 226 | 6 (2.7%) | 220 | 14 | Flussbarsch (29), Fluss-Wandermuschel (25), Aland (18) | ✅ OK |
| 28:138 | Spot (2.4 m) | Zander | 243 | 221 | 21 (9.5%) | 200 | 21 | Flussbarsch (26), Zander (21), Rotauge (15) | ✅ OK |
| 28:139 | Spot (2.4 m) | Zander | 244 | 228 | 38 (16.7%) | 190 | 18 | Zander (38), Flussbarsch (26), Rotauge (17) | ✅ OK |
| 40:144 | Spot (2.4 m) | Rotauge | 245 | 220 | 18 (8.2%) | 202 | 24 | Flussbarsch (21), Rotauge (18), Zander (15) | ✅ OK |
| 41:132 | Spot (2.4 m) | Ukrainisches Bachneunauge | 246 | 225 | 0 (0.0%) | 225 | 14 | Flussbarsch (23), Kaulbarsch (17), Rotauge (16) | ⚠️ 0 % Zielfisch |
| 41:145 | Spot (2.4 m) | Taran | 247 | 219 | 5 (2.3%) | 214 | 19 | Giebel (26), Döbel (22), Flussbarsch (20) | ✅ OK |
| 76:98 | Spot (2.4 m) | Rotauge | 248 | 222 | 5 (2.3%) | 217 | 17 | Flussbarsch (24), Giebel (17), Hecht (16) | ✅ OK |
| 82:102 | Spot (2.4 m) | Rotauge | 249 | 221 | 8 (3.6%) | 213 | 18 | Flussbarsch (34), Karausche (30), Aland (16) | ✅ OK |
| 86:106 | Spot (2.4 m) | Rotauge | 250 | 227 | 7 (3.1%) | 220 | 25 | Flussbarsch (32), Karausche (28), Brachse (18) | ✅ OK |
| 88:112 | Spot (2.4 m) | Karausche | 250 | 222 | 14 (6.3%) | 208 | 13 | Flussbarsch (31), Aland (22), Karausche (14) | ✅ OK |
| 92:118 | Spot (2.4 m) | Schleie | 250 | 231 | 7 (3.0%) | 224 | 14 | Flussbarsch (22), Döbel (20), Aland (16) | ✅ OK |
| 95:141 | Spot (2.4 m) | Donauhering | 250 | 224 | 5 (2.2%) | 219 | 21 | Flusskrebs (25), Flussbarsch (25), Gründling (21) | ✅ OK |
| 98:110 | Spot (2.4 m) | Karausche | 250 | 229 | 12 (5.2%) | 217 | 21 | Flussbarsch (34), Aland (20), Döbel (18) | ✅ OK |
| Loch_7.5m_Fluss_120_110 | Tiefes Loch (7.5 m) | Beluga-Stör | 250 | 228 | 0 (0.0%) | 228 | 23 | Flussbarsch (29), Aland (23), Rotauge (19) | ⚠️ 0 % Zielfisch |
| Grundrauschen_100_100 | Grundrauschen (2.5 m) |  | 250 | 224 | 0 (0.0%) | 0 | 20 | Flussbarsch (29), Aland (20), Döbel (14) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- **0 %-Arten im 6.400-Wurf-Test:** Ukrainisches Bachneunauge (`u_lamprey`, Audit 0/1000), Schwarzmeer-Beluga (`ch_beluga`, Audit 0/1000).
  - **Verbesserungsvorschlag:** `loc_fish`-Gewichtung, Tiefen-/Zeitfenster und `fishing_bait_rules_strict.json` für diese Arten in `AP15-Final` prüfen und freischalten.
- **Ehrenfischer-Arten ohne Trophy:** Donauhering (`cha_herring`: 29 Fänge, Audit 1/1000, 0.0% Trophy), Schwarzmeer-Seelaube (`shemaya_cha`: 4 Fänge, Audit 0/1000, 0.0% Trophy), Sichling (`sabrefish`: 9 Fänge, Audit 1/1000, 0.0% Trophy), Schwarzmeer-Kutum (`vyrezub`: 3 Fänge, Audit 0/1000, 0.0% Trophy), Don-Kaulbarsch (`ruffe_n`: 2 Fänge, Audit 1/1000, 0.0% Trophy).
  - **Verbesserungsvorschlag:** Trophy-Schwellen/-Raten dieser Pflichtarten in `AP15-Final` auf mindestens ~8–11 % anheben.
- **Ehrenfischer-Arten fehlen in `loc_fish`:** Hecht (`n.pike`) (erscheinen nur über Fallback) → in `loc_fish` für `北顿涅茨河` ergänzen.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (5 Spots):** 148:162 (Nase), 156:168 (Russischer Stör), 159:79 (Tyulka-Sardine), 41:132 (Ukrainisches Bachneunauge), Loch_7.5m_Fluss_120_110 (Beluga-Stör) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Bootsticket-Preis (`ticket_boat_donetc_120`):** Aktuell `660.00 S.` pro 5-Tage-Ticket (`5280.00 S.` für 40 Tage) — in `AP15-Final` analog zu Anfänger-/Mittelklassegewässern auf realitätsnahe `20–50 S.` je nach Gewässerstufe prüfen.
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
