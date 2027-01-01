# AP15 – Gewässer 6: Kuori (`level_003_viiveri_lake`) – Vollanalyse nach AP15-Teststandard

- **Testumfang:** `8` Karriere-Charaktere (Start Lvl 1 → Zwischengewässer → `40` Tage / `400` Würfe je Charakter auf Kuori) + `8` Level-30-Charaktere (`100 %` Skills, Ehrenfischer-Jagd über `40` Tage) + `1.000`-Roll-Artendiagnose.
- **Pflicht-CSVs:** `ap15_06_kuori_karriere_summary.csv`, `ap15_06_kuori_setups.csv`, `ap15_06_kuori_species_ehrenfischer.csv`, `ap15_06_kuori_baits_spots.csv`

## 0. Karriere-Verlauf L1 → Level 16

| Charakter | Start & Route | Prem | Tage | Würfe | XP | Markt+Café (S.) | Tackle+Köder (S.) | Netto (S.) | Levelgeschenke |
|---|---|:---:|---:|---:|---:|---:|---:|---:|---|
| `Career_Pose_NoPrem` | Moskitosee (2 Gew.) | Nein | 64 | 765 | 260120 | 7425.37 | 178.00 | **7747.37** | 9/9 passend (L2-L16) |
| `Career_Pose_Prem` | Moskitosee (2 Gew.) | Ja | 53 | 626 | 262614 | 6475.49 | 135.18 | **6840.31** | 9/9 passend (L2-L16) |
| `Career_Grund_NoPrem` | Windenbach (2 Gew.) | Nein | 37 | 434 | 261651 | 5620.72 | 1312.10 | **4808.62** | 9/9 passend (L2-L16) |
| `Career_Grund_Prem` | Windenbach (2 Gew.) | Ja | 16 | 192 | 260204 | 4179.73 | 1137.33 | **3542.40** | 9/9 passend (L2-L16) |
| `Career_Spin_NoPrem` | Windenbach (2 Gew.) | Nein | 6 | 71 | 268666 | 3150.85 | 794.80 | **2856.05** | 9/9 passend (L2-L16) |
| `Career_Spin_Prem` | Windenbach (2 Gew.) | Ja | 7 | 78 | 279038 | 2594.41 | 715.32 | **2379.09** | 9/9 passend (L2-L16) |
| `Career_Allround_NoPrem` | Moskitosee (2 Gew.) | Nein | 19 | 227 | 260402 | 3569.25 | 1305.50 | **2763.75** | 9/9 passend (L2-L16) |
| `Career_Allround_Prem` | Moskitosee (2 Gew.) | Ja | 11 | 127 | 278822 | 2908.68 | 1162.89 | **2245.79** | 9/9 passend (L2-L16) |

- **Progressions-Befund:** Reale XP-Kurve (`levelForXp`) über Moskitosee/Windenbach und Zwischengewässer; artfremde Levelgeschenke bleiben bei reinen Spezialisten ungenutzt.

## 1. Gesamtübersicht der 16 Charaktere auf Kuori

| Charakter | Typ | Lvl | Prem | Würfe | Bisse | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Arten | Trophy (ST) | Markt (S.) | Café (S.) | Boot (S.) | Ausgaben (S.) | Reingewinn (S.) | XP/Tag |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Career_Pose_NoPrem` | Karriere | 16 | Nein | 400 | 386 | 14 (3.5%) | 13 | 0 | 373 | 14 | 27 (1) | 2571.68 | 214.05 | 0.00 | 1513.82 | **1271.91** | 711.6 |
| `Career_Pose_Prem` | Karriere | 16 | Ja | 400 | 383 | 17 (4.2%) | 25 | 0 | 358 | 13 | 31 (0) | 3878.86 | 259.81 | 0.00 | 1361.19 | **2777.48** | 1096.5 |
| `Career_Grund_NoPrem` | Karriere | 16 | Nein | 400 | 387 | 13 (3.2%) | 29 | 0 | 358 | 10 | 29 (4) | 6073.57 | 258.13 | 0.00 | 3934.32 | **2397.38** | 1274.1 |
| `Career_Grund_Prem` | Karriere | 16 | Ja | 400 | 380 | 20 (5.0%) | 24 | 0 | 356 | 9 | 35 (2) | 7558.36 | 167.31 | 0.00 | 3542.45 | **4183.22** | 2223.2 |
| `Career_Spin_NoPrem` | Karriere | 16 | Nein | 400 | 377 | 23 (5.8%) | 22 | 0 | 355 | 13 | 30 (1) | 8138.68 | 27.39 | 200.00 | 1099.50 | **7066.57** | 2074.8 |
| `Career_Spin_Prem` | Karriere | 16 | Ja | 400 | 386 | 14 (3.5%) | 32 | 0 | 354 | 14 | 36 (5) | 12012.85 | 495.16 | 200.00 | 1009.33 | **11498.68** | 2976.3 |
| `Career_Allround_NoPrem` | Karriere | 16 | Nein | 400 | 381 | 19 (4.8%) | 24 | 0 | 357 | 23 | 32 (0) | 6255.41 | 644.62 | 200.00 | 4645.83 | **2254.20** | 1386.1 |
| `Career_Allround_Prem` | Karriere | 16 | Ja | 400 | 386 | 14 (3.5%) | 29 | 0 | 357 | 19 | 30 (3) | 7619.50 | 119.37 | 200.00 | 4202.57 | **3536.30** | 1989.5 |
| `L30_Pose_NoPrem` | L30 | 30 | Nein | 400 | 386 | 14 (3.5%) | 16 | 0 | 370 | 12 | 32 (0) | 8581.50 | 28.28 | 0.00 | 5159.88 | **3449.90** | 1471.9 |
| `L30_Pose_Prem` | L30 | 30 | Ja | 400 | 387 | 13 (3.2%) | 7 | 0 | 380 | 11 | 40 (2) | 10699.92 | 65.33 | 0.00 | 4648.77 | **6116.48** | 2377.8 |
| `L30_Grund_NoPrem` | L30 | 30 | Nein | 400 | 384 | 16 (4.0%) | 10 | 0 | 374 | 10 | 36 (1) | 6237.23 | 205.70 | 0.00 | 7085.38 | **-642.45** | 1348.6 |
| `L30_Grund_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 12 | 0 | 374 | 12 | 37 (1) | 9756.95 | 184.12 | 0.00 | 6378.84 | **3562.23** | 2174.6 |
| `L30_Spin_NoPrem` | L30 | 30 | Nein | 400 | 383 | 17 (4.2%) | 15 | 0 | 368 | 13 | 24 (2) | 9783.20 | 430.57 | 200.00 | 4408.36 | **5805.41** | 2343.5 |
| `L30_Spin_Prem` | L30 | 30 | Ja | 400 | 380 | 20 (5.0%) | 22 | 0 | 358 | 13 | 33 (0) | 11630.98 | 463.66 | 200.00 | 3984.64 | **8110.00** | 3419.2 |
| `L30_Allround_NoPrem` | L30 | 30 | Nein | 400 | 384 | 16 (4.0%) | 13 | 0 | 371 | 20 | 36 (2) | 9691.01 | 43.31 | 200.00 | 14208.75 | **-4474.43** | 1776.5 |
| `L30_Allround_Prem` | L30 | 30 | Ja | 400 | 386 | 14 (3.5%) | 14 | 0 | 372 | 21 | 42 (2) | 12755.94 | 468.88 | 200.00 | 12809.58 | **415.24** | 2849.3 |

- **Premium-Vergleich:** Ø Reingewinn **Ohne Premium:** `2141.06 S.` vs. **Mit Premium:** `5024.95 S.` (+20 % Fischmarkt, +15 % Café, -10 % Shop/Werkstatt, +50 % XP).

## 2. Einzelauswertung je Angelart (Spezialisierungen im Detail)

### 2.1 Posenangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 16 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 400 | 15 | 18 | 367 | 25 | 0.811 kg | 3295.10 |
| Lvl 16 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 400 | 16 | 20 | 364 | 33 | 0.736 kg | 3446.59 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 400 | 12 | 12 | 376 | 41 | 1.795 kg | 10260.67 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 400 | 15 | 11 | 374 | 31 | 1.771 kg | 9085.93 |

### 2.2 Grundangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 16 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 400 | 24 | 30 | 346 | 31 | 1.604 kg | 6677.81 |
| Lvl 16 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 400 | 9 | 23 | 368 | 33 | 1.751 kg | 7189.93 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 266 | 12 | 5 | 249 | 18 | 1.598 kg | 5312.32 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 267 | 9 | 10 | 248 | 24 | 1.490 kg | 4641.00 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 267 | 9 | 7 | 251 | 31 | 1.777 kg | 6339.11 |

### 2.3 Spinnangler

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 16 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 7 | 11 | 182 | 18 | 1.889 kg | 4114.26 |
| Lvl 16 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 200 | 10 | 12 | 178 | 20 | 3.357 kg | 7087.60 |
| Lvl 16 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 14 | 11 | 175 | 15 | 2.282 kg | 4137.40 |
| Lvl 16 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 200 | 6 | 20 | 174 | 13 | 2.784 kg | 4920.32 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 4 | 4 | 92 | 5 | 2.714 kg | 2378.92 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 6 | 5 | 89 | 7 | 3.725 kg | 3216.35 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 6 | 3 | 91 | 5 | 1.736 kg | 1798.32 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 100 | 3 | 6 | 91 | 4 | 3.410 kg | 3416.92 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 5 | 1 | 94 | 8 | 3.299 kg | 2678.64 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 7 | 7 | 86 | 9 | 2.991 kg | 3220.27 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 6 | 91 | 10 | 2.985 kg | 2722.12 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 100 | 3 | 5 | 92 | 9 | 2.224 kg | 2147.52 |

### 2.4 Allrounder

| Level | Montage | Rute | Rolle | Schnur | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Trophies | Ø Gewicht | Erlös (S.) |
|---|---|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Lvl 16 (Karriere) | Bolognese Laufpose (3) | `bolo_10021_LB500` | `bclp_5031` | `braid_15012` | 132 | 3 | 7 | 122 | 5 | 0.685 kg | 984.29 |
| Lvl 16 (Karriere) | Einfache Grund (12) | `feeder_10048_FD390` | `bclp_5031` | `braid_15007` | 132 | 6 | 7 | 119 | 10 | 1.693 kg | 1775.81 |
| Lvl 16 (Karriere) | Paternoster Grund (13) | `feeder_10048_FD420` | `bclp_5033` | `braid_15018` | 133 | 2 | 11 | 120 | 11 | 1.655 kg | 2521.85 |
| Lvl 16 (Karriere) | Simple Jig (6) | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 67 | 2 | 7 | 58 | 5 | 1.594 kg | 882.62 |
| Lvl 16 (Karriere) | Simple Jig (6) [Boot/Trolling] | `spin_10001_S60MH` | `bclp_5031` | `braid_15008` | 68 | 3 | 3 | 62 | 7 | 3.353 kg | 3166.45 |
| Lvl 16 (Karriere) | Spinner / Blinker (5) | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 68 | 6 | 7 | 55 | 3 | 2.030 kg | 875.75 |
| Lvl 16 (Karriere) | Spinner / Blinker (5) [Boot/Trolling] | `spin_10001_S60L` | `bclp_5031` | `braid_15008` | 67 | 5 | 3 | 59 | 10 | 3.206 kg | 2630.62 |
| Lvl 16 (Karriere) | Stipprute Laufpose (2) | `tele_10012_tl16` | `- (Stippe)` | `braid_15006` | 133 | 6 | 8 | 119 | 11 | 0.783 kg | 1254.67 |
| Lvl 30 | Bolognese Laufpose (3) | `bolo_10021_LB600` | `bclp_5031` | `braid_15012` | 90 | 3 | 0 | 87 | 9 | 2.004 kg | 2773.04 |
| Lvl 30 | Drop-Shot-Rig (8) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 0 | 2 | 43 | 5 | 1.982 kg | 887.78 |
| Lvl 30 | Drop-Shot-Rig (8) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 2 | 41 | 3 | 4.740 kg | 2827.74 |
| Lvl 30 | Jerkbait-Rig (22) | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 5 | 1 | 39 | 1 | 1.416 kg | 511.09 |
| Lvl 30 | Jerkbait-Rig (22) [Boot/Trolling] | `cast_10006_C70H` | `bclp_5327` | `braid_15020` | 45 | 0 | 3 | 42 | 5 | 2.601 kg | 1713.72 |
| Lvl 30 | Matchrute Waggler (21) | `match_10028_M140XH` | `bclp_5033` | `braid_15018` | 89 | 6 | 2 | 81 | 13 | 1.768 kg | 2581.21 |
| Lvl 30 | Method Feeder (16) | `feeder_10050_FD390XH` | `bclp_5033` | `braid_15018` | 88 | 1 | 1 | 86 | 10 | 1.498 kg | 1914.70 |
| Lvl 30 | Schlaufenmontage (15) | `feeder_10050_FD360M` | `bclp_5033` | `braid_15018` | 88 | 4 | 4 | 80 | 11 | 1.763 kg | 2239.81 |
| Lvl 30 | Schwere Grundmontage (12) | `carp_10046_360XH` | `bclp_5067` | `braid_15024` | 88 | 4 | 3 | 81 | 6 | 1.213 kg | 1143.18 |
| Lvl 30 | Texas-Rig (7) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 45 | 2 | 3 | 40 | 6 | 3.860 kg | 2202.70 |
| Lvl 30 | Texas-Rig (7) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 2 | 3 | 39 | 0 | 3.071 kg | 882.84 |
| Lvl 30 | Wobbler / Blinker (5) | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 1 | 0 | 43 | 2 | 2.525 kg | 805.60 |
| Lvl 30 | Wobbler / Blinker (5) [Boot/Trolling] | `spin_10036_S98H` | `bclp_5327` | `braid_15020` | 44 | 0 | 3 | 41 | 7 | 3.002 kg | 2070.79 |

## 3. Boot & Schleppangeln vs. Uferangeln

- **Befahrbares Gewässer:** `boatstation` = `boatstation_viiveri`, Ticket = `ticket_boat_vii_120` (`25.00 S.` je 5-Tage-Ticket, `8` Tickets = `200.00 S.` für 40 Tage).

| Modus | Würfe | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Fangquote | Arten | Trophies | Fischmarkt (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Boot / Schleppangeln | 1113 | 47 | 72 | 0 | 994 | 89.3% | 14 | 94 | 37301.14 |
| Ufer-Spinning | 1114 | 55 | 56 | 0 | 1003 | 90.0% | 14 | 83 | 23995.20 |

## 4. Ehrenfischer-Prüfung & 1.000-Roll-Artendiagnose (Kuori)

| Nr. | Art | Pflicht | In `loc_fish` | Gelandet (Karriere) | Gelandet (L30) | Trophies (ST) | 1.000-Roll-Audit (Treffer / Trophy-%) | Top-Köder | Top-Spot | Status |
|---:|---|:---:|:---:|---:|---:|---:|---|---|---|:---:|
| 1 | Regenbogenforelle (`riv_rb_trout`) | **Ja** | Ja | 16 | 24 | 3 (0) | 3 / 1000 (0.00%) | shad_2571 (13) | -15:-25 (4) | ✅ Machbar |
| 2 | Seeforelle (`gc_smelt`) | **Ja** | Ja | 55 | 59 | 4 (0) | 1 / 1000 (0.00%) | shad_2571 (32) | -3:-37 (4) | ✅ Machbar |
| 3 | Sewan-Forelle (`sevan_trout`) | **Ja** | Ja | 3 | 19 | 1 (0) | 1 / 1000 (0.00%) | shad_2571 (12) | -52:-44 (3) | ✅ Machbar |
| 4 | Seesaibling Kuorsky (`chartus_kuoriius`) | **Ja** | Ja | 35 | 43 | 11 (0) | 6 / 1000 (0.00%) | shad_2571 (26) | 98:97 (3) | ✅ Machbar |
| 5 | Kuori Felchen (`sig_kuor`) | **Ja** | Ja | 5 | 3 | 1 (0) | 1 / 1000 (0.00%) | Köcherfliegenlarve (3) | 106:99 (2) | ✅ Machbar (L12) |
| 6 | Seesaibling (`a_char`) | **Ja** | Ja | 27 | 26 | 7 (1) | 3 / 1000 (0.00%) | shad_2571 (14) | 86:112 (3) | ✅ Machbar |
| 7 | Brachse (`bream`) | **Ja** | Ja | 86 | 48 | 14 (0) | 58 / 1000 (12.07%) | muckworm (49) | 118:96 (6) | ✅ Machbar |
| 8 | Quappe (`burbot`) | **Ja** | Ja | 297 | 490 | 72 (5) | 125 / 1000 (6.40%) | Fischstücke (673) | 108:17 (16) | ✅ Machbar |
| 9 | Hecht (`n.pike`) | **Ja** | Ja | 148 | 227 | 37 (1) | 30 / 1000 (20.00%) | shad_2571 (111) | 114:55 (11) | ✅ Machbar |
| 10 | Flussbarsch (`perch`) | **Ja** | Ja | 602 | 472 | 91 (9) | 139 / 1000 (13.67%) | spoon_2400 (174) | 132:-52 (21) | ✅ Machbar |
| 11 | Kaulbarsch (`ruffe`) | **Ja** | Ja | 199 | 143 | 26 (0) | 31 / 1000 (9.68%) | muckworm (123) | -52:-12 (8) | ✅ Machbar |
| 12 | Aland (`s.orfe`) | **Ja** | Ja | 312 | 479 | 83 (2) | 155 / 1000 (9.68%) | Cricket (181) | -30:-10 (27) | ✅ Machbar |
| 13 | Bachsaibling (`salvel_l`) | **Ja** | Ja | 42 | 52 | 9 (1) | 5 / 1000 (0.00%) | spoon_2400 (28) | 86:112 (4) | ✅ Machbar |
| 14 | Zwergmaräne (`vendace`) | **Ja** | Ja | 19 | 262 | 29 (0) | 4 / 1000 (50.00%) | Eintagsfliege (242) | -84:-12 (9) | ✅ Machbar |
| 15 | Europäische Äsche (`a_grayling`) | Nein | Ja | 16 | 10 | 0 (0) | 1 / 1000 (100.00%) | spoon_2400 (13) | -15:-25 (2) | ⚠️ 0 Trophies |
| 16 | Rotauge (`c.roach`) | Nein | Ja | 206 | 86 | 15 (1) | 58 / 1000 (13.79%) | muckworm (88) | 116:52 (8) | ✅ Machbar |
| 17 | Sumpfelritze (`golyan`) | Nein | Ja | 181 | 142 | 29 (1) | 0 / 1000 (0.00%) | Fliegen (139) | 156:-36 (9) | ✅ Machbar |
| 18 | Peledmaräne (`peled`) | Nein | Ja | 7 | 3 | 0 (0) | 0 / 1000 (0.00%) | Fliegen (4) | -20:-6 (4) | ⚠️ 0 Trophies |

- **Ehrenfischer-Urteil:** ✅ Alle Ehrenfischer-Pflichtarten sind fangbar und haben Trophies geliefert.

## 5. Köder- & Montage-Matrix (inkl. Fehlbiss-Analyse)

| Köder | Methode | Versuche | Gelandet | Fangquote | Fehlbisse | Ausschlitzer | Trophies | Top-3-Fische | Bewertung |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| Fischstücke (`fish_pieces`) | Grund | 728 | 674 | 92.6% | 3.3% | 4.1% | 67 | Quappe (673), Bachsaibling (1) | ✅ Funktioniert |
| Wurm (`worm_01`) | Pose | 743 | 674 | 90.7% | 4.2% | 5.1% | 49 | Karausche (119), Kaulbarsch (112), Flussbarsch (99) | ✅ Funktioniert |
| Eintagsfliege (`mayfly`) | Pose | 675 | 628 | 93.0% | 3.7% | 3.3% | 65 | Zwergmaräne (242), Aland (145), Sumpfelritze (110) | ✅ Funktioniert |
| spoon_2400 (`spoon_2400`) | Spinning | 556 | 504 | 90.6% | 4.7% | 4.7% | 45 | Flussbarsch (174), Aland (143), Hecht (69) | ✅ Funktioniert |
| spinnerbaits_2228 (`spinnerbaits_2228`) | Spinning | 556 | 498 | 89.6% | 4.3% | 6.1% | 47 | Flussbarsch (164), Aland (149), Hecht (68) | ✅ Funktioniert |
| muckworm (`muckworm`) | Grund | 533 | 490 | 91.9% | 3.6% | 4.5% | 41 | Kaulbarsch (123), Karausche (92), Rotauge (88) | ✅ Funktioniert |
| Blutwurm (`bloodworm`) | Pose | 478 | 440 | 92.1% | 3.1% | 4.8% | 50 | Flussbarsch (78), Karausche (75), Giebel (68) | ✅ Funktioniert |
| Fliegen (`fly`) | Pose | 408 | 373 | 91.4% | 4.4% | 4.2% | 30 | Sumpfelritze (139), Grasfrosch (132), Aland (90) | ✅ Funktioniert |
| softplastic_m_1953 (`softplastic_m_1953`) | Spinning | 291 | 269 | 92.4% | 4.1% | 3.4% | 20 | Flussbarsch (118), Quappe (57), Hecht (50) | ✅ Funktioniert |
| shad_2571 (`shad_2571`) | Spinning | 289 | 262 | 90.7% | 3.1% | 6.2% | 22 | Hecht (111), Flussbarsch (41), Seeforelle (32) | ✅ Funktioniert |
| shad_2556 (`shad_2556`) | Spinning | 267 | 242 | 90.6% | 5.6% | 3.7% | 22 | Flussbarsch (130), Hecht (39), Seeforelle (20) | ✅ Funktioniert |
| softplastic_m_1333 (`softplastic_m_1333`) | Spinning | 268 | 222 | 82.8% | 6.0% | 11.2% | 21 | Flussbarsch (95), Quappe (45), Hecht (38) | ✅ Funktioniert |
| Made (`maggot`) | Pose | 217 | 196 | 90.3% | 4.1% | 5.5% | 16 | Kaulbarsch (43), Rotauge (36), Flussbarsch (31) | ✅ Funktioniert |
| Cricket (`cricket`) | Pose | 196 | 186 | 94.9% | 2.6% | 2.6% | 21 | Aland (181), Bachforelle (5) | ✅ Funktioniert |
| Köcherfliegenlarve (`caddisfly`) | Pose | 195 | 177 | 90.8% | 5.1% | 4.1% | 14 | Kaulbarsch (34), Flussbarsch (29), Aland (25) | ✅ Funktioniert |

## 6. Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)

| Spot | Typ / Tiefe | Zielfisch | Versuche | Gelandet | Zielfisch-Treffer | Beifang | Trophies | Top-Fänge | Status |
|---|---|---|---:|---:|---:|---:|---:|---|:---:|
| -100:76 | Spot (2.4 m) | Hecht | 64 | 61 | 3 (4.9%) | 58 | 5 | Flussbarsch (13), Quappe (10), Aland (7) | ✅ OK |
| -102:55 | Spot (2.4 m) | Hecht | 64 | 57 | 3 (5.3%) | 54 | 5 | Quappe (9), Flussbarsch (8), Karausche (6) | ✅ OK |
| -108:68 | Spot (4.5 m) | Quappe | 64 | 60 | 6 (10.0%) | 54 | 4 | Flussbarsch (11), Quappe (6), Kaulbarsch (5) | ✅ OK |
| -111:45 | Spot (2.4 m) | Hecht | 64 | 60 | 9 (15.0%) | 51 | 4 | Flussbarsch (13), Hecht (9), Quappe (7) | ✅ OK |
| -116:76 | Spot (2.4 m) | Brachse | 64 | 61 | 0 (0.0%) | 61 | 2 | Flussbarsch (17), Quappe (11), Aland (9) | ⚠️ 0 % Zielfisch |
| -124:36 | Spot (2.4 m) | Flussbarsch | 64 | 61 | 10 (16.4%) | 51 | 8 | Flussbarsch (10), Quappe (8), Hecht (8) | ✅ OK |
| -124:52 | Spot (2.4 m) | Kaulbarsch | 64 | 60 | 0 (0.0%) | 60 | 5 | Flussbarsch (11), Aland (10), Hecht (6) | ⚠️ 0 % Zielfisch |
| -129:23 | Spot (2.4 m) | Hecht | 64 | 60 | 5 (8.3%) | 55 | 1 | Aland (12), Flussbarsch (9), Quappe (7) | ✅ OK |
| -131:44 | Spot (2.4 m) | Hecht | 64 | 54 | 4 (7.4%) | 50 | 5 | Flussbarsch (10), Quappe (9), Sumpfelritze (5) | ✅ OK |
| -132:52 | Spot (2.4 m) | Flussbarsch | 64 | 62 | 11 (17.7%) | 51 | 5 | Flussbarsch (11), Aland (10), Quappe (8) | ✅ OK |
| -140:-9 | Spot (2.4 m) | Hecht | 65 | 61 | 3 (4.9%) | 58 | 8 | Flussbarsch (8), Zwergmaräne (8), Aland (7) | ✅ OK |
| -148:-20 | Spot (2.4 m) | Flussbarsch | 66 | 59 | 12 (20.3%) | 47 | 6 | Quappe (14), Flussbarsch (12), Aland (7) | ✅ OK |
| -151:46 | Spot (2.4 m) | Flussbarsch | 67 | 58 | 13 (22.4%) | 45 | 4 | Flussbarsch (13), Aland (9), Quappe (7) | ✅ OK |
| -153:-57 | Spot (0.8 m) | Aland | 68 | 58 | 4 (6.9%) | 54 | 4 | Flussbarsch (16), Grasfrosch (6), Brachse (5) | ✅ OK |
| -155:-49 | Spot (0.8 m) | Aland | 69 | 64 | 14 (21.9%) | 50 | 3 | Aland (14), Flussbarsch (12), Hecht (6) | ✅ OK |
| -156:20 | Spot (2.4 m) | Hecht | 70 | 66 | 3 (4.5%) | 63 | 5 | Quappe (13), Flussbarsch (11), Sumpfelritze (9) | ✅ OK |
| -156:4 | Spot (2.4 m) | Flussbarsch | 71 | 64 | 7 (10.9%) | 57 | 8 | Aland (8), Sumpfelritze (8), Flussbarsch (7) | ✅ OK |
| -157:-32 | Spot (2.4 m) | Hecht | 72 | 64 | 4 (6.2%) | 60 | 6 | Flussbarsch (13), Aland (9), Karausche (7) | ✅ OK |
| -15:-25 | Spot (4.5 m) | Quappe | 73 | 71 | 10 (14.1%) | 61 | 9 | Aland (13), Flussbarsch (12), Quappe (10) | ✅ OK |
| -164:-56 | Spot (0.8 m) | Aland | 74 | 70 | 10 (14.3%) | 60 | 3 | Quappe (15), Flussbarsch (12), Aland (10) | ✅ OK |
| -20:-6 | Spot (0.8 m) | Aland | 75 | 67 | 16 (23.9%) | 51 | 6 | Aland (16), Flussbarsch (11), Quappe (8) | ✅ OK |
| -30:-10 | Spot (4.5 m) | Quappe | 76 | 69 | 8 (11.6%) | 61 | 8 | Aland (27), Quappe (8), Flussbarsch (7) | ✅ OK |
| -3:-37 | Spot (2.4 m) | Hecht | 77 | 71 | 4 (5.6%) | 67 | 3 | Flussbarsch (16), Quappe (13), Aland (8) | ✅ OK |
| -4:20 | Spot (2.4 m) | Kaulbarsch | 78 | 71 | 7 (9.9%) | 64 | 4 | Flussbarsch (12), Quappe (11), Aland (9) | ✅ OK |
| -52:-12 | Spot (2.4 m) | Hecht | 79 | 76 | 4 (5.3%) | 72 | 4 | Flussbarsch (18), Quappe (9), Sumpfelritze (8) | ✅ OK |
| -52:-44 | Spot (2.4 m) | Brachse | 80 | 72 | 1 (1.4%) | 71 | 5 | Flussbarsch (13), Quappe (9), Aland (7) | ✅ OK |
| -60:-20 | Spot (2.4 m) | Brachse | 80 | 73 | 3 (4.1%) | 70 | 6 | Quappe (16), Aland (11), Flussbarsch (10) | ✅ OK |
| -60:-92 | Spot (2.4 m) | Flussbarsch | 80 | 71 | 8 (11.3%) | 63 | 6 | Aland (11), Quappe (9), Flussbarsch (8) | ✅ OK |
| -84:-12 | Spot (2.4 m) | Flussbarsch | 80 | 78 | 16 (20.5%) | 62 | 10 | Flussbarsch (16), Aland (15), Zwergmaräne (9) | ✅ OK |
| 100:20 | Spot (2.4 m) | Hecht | 80 | 69 | 5 (7.2%) | 64 | 7 | Quappe (12), Flussbarsch (12), Aland (10) | ✅ OK |
| 100:40 | Spot (4.5 m) | Quappe | 80 | 73 | 12 (16.4%) | 61 | 8 | Quappe (12), Aland (11), Hecht (8) | ✅ OK |
| 101:94 | Spot (2.4 m) | Seesaibling | 80 | 72 | 0 (0.0%) | 72 | 7 | Flussbarsch (14), Quappe (9), Aland (8) | ⚠️ 0 % Zielfisch |
| 102:88 | Spot (2.4 m) | Seesaibling | 80 | 74 | 0 (0.0%) | 74 | 5 | Flussbarsch (14), Aland (11), Quappe (9) | ⚠️ 0 % Zielfisch |
| 103:89 | Spot (2.4 m) | Seesaibling | 80 | 74 | 1 (1.4%) | 73 | 4 | Flussbarsch (15), Quappe (12), Aland (11) | ✅ OK |
| 105:47 | Spot (2.4 m) | Flussbarsch | 80 | 75 | 12 (16.0%) | 63 | 5 | Flussbarsch (12), Aland (11), Quappe (9) | ✅ OK |
| 105:91 | Spot (0.8 m) | Europäische Äsche | 80 | 73 | 0 (0.0%) | 73 | 5 | Flussbarsch (16), Aland (10), Zwergmaräne (8) | ⚠️ 0 % Zielfisch |
| 106:99 | Spot (2.4 m) | Seesaibling | 80 | 75 | 0 (0.0%) | 75 | 4 | Aland (13), Quappe (11), Flussbarsch (10) | ⚠️ 0 % Zielfisch |
| 108:17 | Spot (2.4 m) | Hecht | 80 | 72 | 4 (5.6%) | 68 | 8 | Quappe (16), Flussbarsch (15), Aland (13) | ✅ OK |
| 109:95 | Spot (2.4 m) | Seesaibling | 80 | 73 | 1 (1.4%) | 72 | 7 | Flussbarsch (18), Aland (10), Quappe (9) | ✅ OK |
| 111:97 | Spot (2.4 m) | Seesaibling | 80 | 68 | 0 (0.0%) | 68 | 7 | Flussbarsch (12), Quappe (9), Aland (8) | ⚠️ 0 % Zielfisch |
| 113:92 | Spot (2.4 m) | Bachsaibling | 80 | 71 | 1 (1.4%) | 70 | 13 | Flussbarsch (19), Quappe (9), Aland (5) | ✅ OK |
| 114:55 | Spot (2.4 m) | Hecht | 80 | 72 | 11 (15.3%) | 61 | 9 | Flussbarsch (13), Hecht (11), Aland (8) | ✅ OK |
| 115:86 | Spot (2.4 m) | Seeforelle | 80 | 75 | 2 (2.7%) | 73 | 7 | Aland (14), Flussbarsch (10), Sumpfelritze (7) | ✅ OK |
| 116:-76 | Spot (2.4 m) | Kaulbarsch | 80 | 71 | 4 (5.6%) | 67 | 9 | Aland (13), Flussbarsch (9), Quappe (8) | ✅ OK |
| 116:52 | Spot (2.4 m) | Brachse | 80 | 73 | 2 (2.7%) | 71 | 12 | Quappe (14), Flussbarsch (10), Rotauge (8) | ✅ OK |
| 118:96 | Spot (0.8 m) | Europäische Äsche | 80 | 71 | 1 (1.4%) | 70 | 5 | Flussbarsch (16), Quappe (11), Aland (10) | ✅ OK |
| 120:20 | Spot (2.4 m) | Hecht | 79 | 73 | 3 (4.1%) | 70 | 6 | Aland (11), Flussbarsch (10), Zwergmaräne (9) | ✅ OK |
| 120:84 | Spot (2.4 m) | Seesaibling | 78 | 72 | 1 (1.4%) | 71 | 4 | Aland (8), Quappe (8), Flussbarsch (8) | ✅ OK |
| 124:90 | Spot (0.8 m) | Europäische Äsche | 77 | 69 | 1 (1.4%) | 68 | 2 | Flussbarsch (14), Quappe (13), Aland (7) | ✅ OK |
| 129:8 | Spot (2.4 m) | Hecht | 76 | 67 | 7 (10.4%) | 60 | 5 | Aland (11), Flussbarsch (10), Hecht (7) | ✅ OK |
| 130:87 | Spot (2.4 m) | Rotauge | 75 | 67 | 3 (4.5%) | 64 | 5 | Flussbarsch (15), Aland (7), Quappe (7) | ✅ OK |
| 132:-52 | Spot (2.4 m) | Hecht | 74 | 65 | 2 (3.1%) | 63 | 5 | Flussbarsch (21), Quappe (11), Aland (7) | ✅ OK |
| 132:52 | Spot (2.4 m) | Brachse | 73 | 67 | 3 (4.5%) | 64 | 8 | Flussbarsch (18), Quappe (9), Aland (7) | ✅ OK |
| 140:-20 | Spot (2.4 m) | Brachse | 72 | 64 | 4 (6.2%) | 60 | 5 | Aland (10), Flussbarsch (8), Kaulbarsch (7) | ✅ OK |
| 140:28 | Spot (2.4 m) | Flussbarsch | 71 | 64 | 15 (23.4%) | 49 | 5 | Flussbarsch (15), Quappe (14), Aland (10) | ✅ OK |
| 140:44 | Spot (2.4 m) | Kaulbarsch | 70 | 63 | 6 (9.5%) | 57 | 0 | Quappe (14), Flussbarsch (7), Kaulbarsch (6) | ✅ OK |
| 156:-36 | Spot (4.5 m) | Quappe | 69 | 66 | 6 (9.1%) | 60 | 7 | Flussbarsch (11), Sumpfelritze (9), Karausche (7) | ✅ OK |
| 156:-5 | Spot (2.4 m) | Hecht | 68 | 62 | 6 (9.7%) | 56 | 7 | Flussbarsch (14), Kaulbarsch (7), Aland (6) | ✅ OK |
| 164:28 | Spot (2.4 m) | Flussbarsch | 67 | 63 | 16 (25.4%) | 47 | 4 | Flussbarsch (16), Aland (8), Sumpfelritze (5) | ✅ OK |
| 28:-92 | Spot (2.4 m) | Kaulbarsch | 66 | 59 | 4 (6.8%) | 55 | 7 | Flussbarsch (15), Aland (10), Quappe (9) | ✅ OK |
| 34:-7 | Spot (4.5 m) | Quappe | 65 | 60 | 9 (15.0%) | 51 | 4 | Bachforelle (14), Flussbarsch (11), Quappe (9) | ✅ OK |
| 36:-60 | Spot (2.4 m) | Brachse | 64 | 59 | 2 (3.4%) | 57 | 7 | Flussbarsch (16), Aland (10), Quappe (6) | ✅ OK |
| 38:-35 | Spot (2.4 m) | Hecht | 64 | 55 | 1 (1.8%) | 54 | 2 | Quappe (15), Flussbarsch (11), Aland (6) | ✅ OK |
| 42:41 | Spot (2.4 m) | Flussbarsch | 64 | 58 | 7 (12.1%) | 51 | 7 | Rotauge (8), Quappe (8), Flussbarsch (7) | ✅ OK |
| 43:-19 | Spot (4.5 m) | Quappe | 64 | 61 | 4 (6.6%) | 57 | 3 | Flussbarsch (12), Aland (7), Zwergmaräne (7) | ✅ OK |
| 44:-68 | Spot (4.5 m) | Quappe | 64 | 59 | 9 (15.3%) | 50 | 9 | Flussbarsch (10), Quappe (9), Zwergmaräne (7) | ✅ OK |
| 44:60 | Spot (2.4 m) | Flussbarsch | 64 | 55 | 10 (18.2%) | 45 | 7 | Quappe (12), Flussbarsch (10), Aland (5) | ✅ OK |
| 4:44 | Spot (2.4 m) | Brachse | 64 | 60 | 0 (0.0%) | 60 | 9 | Flussbarsch (17), Quappe (6), Aland (5) | ⚠️ 0 % Zielfisch |
| 68:52 | Spot (2.4 m) | Flussbarsch | 64 | 57 | 14 (24.6%) | 43 | 10 | Flussbarsch (14), Karausche (7), Kaulbarsch (6) | ✅ OK |
| 68:60 | Spot (4.5 m) | Quappe | 64 | 59 | 9 (15.3%) | 50 | 5 | Flussbarsch (10), Quappe (9), Hecht (6) | ✅ OK |
| 76:-12 | Spot (2.4 m) | Hecht | 64 | 58 | 5 (8.6%) | 53 | 6 | Flussbarsch (12), Quappe (8), Aland (8) | ✅ OK |
| 76:-68 | Spot (2.4 m) | Brachse | 64 | 57 | 1 (1.8%) | 56 | 2 | Flussbarsch (8), Aland (7), Quappe (6) | ✅ OK |
| 76:76 | Spot (2.4 m) | Flussbarsch | 64 | 58 | 11 (19.0%) | 47 | 5 | Aland (13), Flussbarsch (11), Quappe (8) | ✅ OK |
| 81:118 | Spot (2.4 m) | Sumpfelritze | 64 | 58 | 3 (5.2%) | 55 | 3 | Quappe (16), Aland (8), Güster (5) | ✅ OK |
| 83:115 | Spot (0.8 m) | Europäische Äsche | 64 | 59 | 0 (0.0%) | 59 | 9 | Flussbarsch (14), Quappe (9), Kaulbarsch (7) | ⚠️ 0 % Zielfisch |
| 84:28 | Spot (2.4 m) | Hecht | 64 | 58 | 6 (10.3%) | 52 | 5 | Aland (12), Karausche (7), Hecht (6) | ✅ OK |
| 86:112 | Spot (2.4 m) | Rotauge | 64 | 59 | 0 (0.0%) | 59 | 9 | Flussbarsch (13), Aland (9), Quappe (6) | ⚠️ 0 % Zielfisch |
| 88:104 | Spot (0.8 m) | Europäische Äsche | 64 | 58 | 0 (0.0%) | 58 | 7 | Quappe (14), Flussbarsch (12), Aland (7) | ⚠️ 0 % Zielfisch |
| 88:37 | Spot (2.4 m) | Flussbarsch | 64 | 61 | 12 (19.7%) | 49 | 6 | Flussbarsch (12), Aland (10), Quappe (9) | ✅ OK |
| 89:109 | Spot (0.8 m) | Europäische Äsche | 64 | 57 | 0 (0.0%) | 57 | 5 | Flussbarsch (10), Aland (10), Quappe (7) | ⚠️ 0 % Zielfisch |
| 90:42 | Spot (2.4 m) | Hecht | 64 | 58 | 3 (5.2%) | 55 | 6 | Quappe (10), Flussbarsch (10), Aland (7) | ✅ OK |
| 90:92 | Spot (2.4 m) | Seesaibling Kuorsky | 64 | 59 | 0 (0.0%) | 59 | 9 | Flussbarsch (11), Aland (10), Quappe (9) | ⚠️ 0 % Zielfisch |
| 92:100 | Spot (2.4 m) | Seesaibling | 64 | 59 | 1 (1.7%) | 58 | 5 | Flussbarsch (11), Aland (9), Sumpfelritze (6) | ✅ OK |
| 92:52 | Spot (2.4 m) | Brachse | 64 | 60 | 0 (0.0%) | 60 | 3 | Flussbarsch (8), Quappe (8), Zwergmaräne (8) | ⚠️ 0 % Zielfisch |
| 94:98 | Spot (2.4 m) | Seesaibling | 64 | 61 | 2 (3.3%) | 59 | 13 | Quappe (11), Flussbarsch (9), Aland (8) | ✅ OK |
| 96:95 | Spot (2.4 m) | Seesaibling Kuorsky | 64 | 60 | 1 (1.7%) | 59 | 4 | Flussbarsch (10), Aland (8), Quappe (8) | ✅ OK |
| 98:97 | Spot (2.4 m) | Sewan-Forelle | 64 | 58 | 0 (0.0%) | 58 | 5 | Flussbarsch (13), Aland (10), Quappe (5) | ⚠️ 0 % Zielfisch |
| 99:102 | Spot (2.4 m) | Seesaibling | 64 | 56 | 0 (0.0%) | 56 | 2 | Flussbarsch (11), Quappe (8), Grasfrosch (6) | ⚠️ 0 % Zielfisch |
| Loch_10m_Nord_105_115 | Tiefes Loch (10.0 m) | k_char | 64 | 53 | 0 (0.0%) | 53 | 4 | Aland (10), Flussbarsch (9), Quappe (8) | ⚠️ 0 % Zielfisch |
| Loch_15m_Mitte_112_102 | Tiefes Loch (15.0 m) | Quappe | 64 | 56 | 8 (14.3%) | 48 | 5 | Flussbarsch (11), Quappe (8), Aland (7) | ✅ OK |
| Grundrauschen_95_95 | Grundrauschen (3.0 m) |  | 64 | 58 | 0 (0.0%) | 0 | 10 | Aland (10), Flussbarsch (9), Quappe (8) | ✅ OK |

## 7. Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge

### 7.1 Kritische Blocker (0 %-Arten, `loc_fish` & Ehrenfischer)
- Keine kompletten 0 %-Arten in diesem Lauf.

### 7.2 Köder-, Montage- & Fehlbiss-Probleme
- Alle getesteten Köder lagen bei stabiler Fehlbissrate (<15 %).

### 7.3 Spot- & Tiefen-Probleme
- **Spots mit <1 % Zielfisch-Trefferquote (17 Spots):** -116:76 (Brachse), -124:52 (Kaulbarsch), 101:94 (Seesaibling), 102:88 (Seesaibling), 105:91 (Europäische Äsche), 106:99 (Seesaibling), 111:97 (Seesaibling), 4:44 (Brachse), 83:115 (Europäische Äsche), 86:112 (Rotauge), 88:104 (Europäische Äsche), 89:109 (Europäische Äsche), 90:92 (Seesaibling Kuorsky), 92:52 (Brachse), 98:97 (Sewan-Forelle), 99:102 (Seesaibling), Loch_10m_Nord_105_115 (k_char) → `spot_fish`-Gewichtung bzw. Tiefenfenster in `AP15-Final` nachschärfen.

### 7.4 Karriere-, Bootsticket- & Wirtschafts-Balance
- **Levelgeschenke:** Spezialisierte Angler erhalten weiterhin artfremde Sets aus `levelGiftTable` → in `AP15-Final` nach Spezialisierung filtern.
