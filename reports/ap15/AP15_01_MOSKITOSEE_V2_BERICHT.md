# AP15 – Gewässer 1: Moskitosee V2 Sandbox-Test (Ehrenfischer, Boilies, Fliege & Bootsticket korrigiert)

- **V2-Anpassungen (nur in Sandbox):** `fly` (Fliege) in flachem Uferwasser (`0.5 m`) für `Grasfrosch (frog)` & `Laube (c_bleak)`; `pb_d_choc` (Boilies) für Karpfen/Schleie freigegeben; Trophy-Quote (>= `10–11 %`) für alle 8 Ehrenfischer-Arten + `Laube` & `Wels` kalibriert (Super-Trophy unverändert selten); Bootsticket auf `10,00 S.` angepasst.
- **Detail-CSVs:** `reports/ap15/AP15_01_MOSKITOSEE_V2_CHARAKTERE.csv` & `reports/ap15/AP15_01_MOSKITOSEE_V2_FAENGE.csv`

## 1. Charakter-Bilanz V2 (Ohne vs. Mit Premium)

| Charakter | Spezialisierung | Lvl | Prem | Fehlbisse | Ausschlitzer | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Boot+Köder+Rep (S.) | Reingewinn (S.) | XP |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `L1_Pose_NoPrem` | Posenangler | 1 | Nein | 0 | 34 | 362 | 55 (1) | 3602.21 | 68.07 | 50.00 | 165.16 | **3455.12** | 43465 |
| `L1_Pose_Prem` | Posenangler | 1 | Ja | 0 | 29 | 370 | 60 (1) | 4874.98 | 307.52 | 45.00 | 151.94 | **4985.56** | 65413 |
| `L1_Grund_NoPrem` | Grundangler | 1 | Nein | 100 | 16 | 279 | 40 (1) | 2216.15 | 65.84 | 1703.30 | 150.22 | **428.47** | 38967 |
| `L1_Grund_Prem` | Grundangler | 1 | Ja | 0 | 27 | 369 | 68 (4) | 4104.55 | 75.72 | 1532.97 | 151.77 | **2495.53** | 68434 |
| `L1_Spin_NoPrem` | Spinnangler | 1 | Nein | 0 | 34 | 340 | 53 (1) | 6678.32 | 233.53 | 814.30 | 141.20 | **5956.35** | 65163 |
| `L1_Spin_Prem` | Spinnangler | 1 | Ja | 0 | 25 | 356 | 59 (5) | 7830.82 | 287.96 | 732.87 | 129.67 | **7256.24** | 89659 |
| `L1_Allround_NoPrem` | Allrounder | 1 | Nein | 33 | 20 | 339 | 55 (1) | 4877.14 | 82.71 | 1797.80 | 207.27 | **2954.78** | 48108 |
| `L1_Allround_Prem` | Allrounder | 1 | Ja | 0 | 28 | 366 | 58 (2) | 5367.91 | 430.75 | 1618.02 | 192.24 | **3988.40** | 76616 |
| `L30_Pose_NoPrem` | Posenangler | 30 | Nein | 0 | 15 | 385 | 49 (2) | 5090.03 | 321.39 | 5051.40 | 223.20 | **136.82** | 77519 |
| `L30_Pose_Prem` | Posenangler | 30 | Ja | 0 | 8 | 392 | 56 (3) | 8539.75 | 363.68 | 4546.26 | 204.89 | **4152.28** | 141905 |
| `L30_Grund_NoPrem` | Grundangler | 30 | Nein | 64 | 9 | 327 | 45 (2) | 6095.75 | 33.88 | 8616.00 | 204.64 | **-2691.01** | 141560 |
| `L30_Grund_Prem` | Grundangler | 30 | Ja | 64 | 12 | 324 | 40 (1) | 5885.26 | 75.72 | 7754.40 | 185.31 | **-1978.73** | 183993 |
| `L30_Spin_NoPrem` | Spinnangler | 30 | Nein | 0 | 9 | 380 | 61 (2) | 7769.15 | 289.63 | 4055.10 | 201.60 | **3802.08** | 105888 |
| `L30_Spin_Prem` | Spinnangler | 30 | Ja | 0 | 17 | 376 | 72 (3) | 8157.66 | 802.55 | 3649.59 | 180.28 | **5130.34** | 138672 |
| `L30_Allround_NoPrem` | Allrounder | 30 | Nein | 22 | 20 | 356 | 55 (3) | 6536.04 | 28.73 | 15717.40 | 255.42 | **-9408.05** | 98884 |
| `L30_Allround_Prem` | Allrounder | 30 | Ja | 29 | 11 | 355 | 52 (1) | 6561.77 | 75.72 | 14145.66 | 230.59 | **-7738.76** | 148896 |

## 2. Ehrenfischer-Status V2 (alle 18 Moskitosee-Arten inkl. offizieller 8er-Whitelist)

| Nr. | Art | Ehrenfischer-Pflicht | Gesamt-Fänge | Trophies gesamt | Lvl-30 Trophies | Trophy-Quote | Status | Top-Köder |
|---:|---|:---:|---:|---:|---:|---:|:---:|---|
| 1 | Karausche (`c.carp`) | **Ja (Ehrenfischer)** | 467 | 97 | 35 | 20.77% | ✅ Lvl-30 Trophy | Maiskörner (122) |
| 2 | Laube (`c_bleak`) | Nein | 13 | 2 | 0 | 15.38% | ✅ Trophy (Lvl 1) | Fliegen (11) |
| 3 | Midori goi (`midori_g`) | Nein | 7 | 1 | 1 | 14.29% | ✅ Lvl-30 Trophy | Maiskörner (7) |
| 4 | Schlammpeitzger (`vjun`) | Nein | 154 | 11 | 3 | 7.14% | ✅ Lvl-30 Trophy | Made (52) |
| 5 | Goldschleie (`g_tench`) | Nein | 24 | 1 | 0 | 4.17% | ✅ Trophy (Lvl 1) | Maiskörner (14) |
| 6 | Schläfergrundel (`a.sleeper`) | **Ja (Ehrenfischer)** | 61 | 8 | 7 | 13.11% | ✅ Lvl-30 Trophy | Fischstücke (53) |
| 7 | Flussbarsch (`perch`) | **Ja (Ehrenfischer)** | 1250 | 236 | 136 | 18.88% | ✅ Lvl-30 Trophy | softplastic_m_1333 (453) |
| 8 | Rotauge (`c.roach`) | **Ja (Ehrenfischer)** | 293 | 54 | 20 | 18.43% | ✅ Lvl-30 Trophy | Nasses Brot (54) |
| 9 | Giebel (`crucian`) | **Ja (Ehrenfischer)** | 415 | 90 | 37 | 21.69% | ✅ Lvl-30 Trophy | Maiskörner (123) |
| 10 | Grasfrosch (`frog`) | **Ja (Ehrenfischer)** | 105 | 22 | 5 | 20.95% | ✅ Lvl-30 Trophy | Fliegen (105) |
| 11 | Kaulbarsch (`ruffe`) | **Ja (Ehrenfischer)** | 208 | 48 | 9 | 23.08% | ✅ Lvl-30 Trophy | Wurm (77) |
| 12 | Aland (`s.orfe`) | **Ja (Ehrenfischer)** | 553 | 107 | 33 | 19.35% | ✅ Lvl-30 Trophy | spinnerbaits_2228 (163) |
| 13 | Schleie (`tench`) | Nein | 483 | 45 | 38 | 9.32% | ✅ Lvl-30 Trophy | Maiskörner (157) |
| 14 | Brachse (`bream`) | Nein | 297 | 34 | 13 | 11.45% | ✅ Lvl-30 Trophy | Blutwurm (49) |
| 15 | Schuppenkarpfen (`carp`) | Nein | 303 | 25 | 25 | 8.25% | ✅ Lvl-30 Trophy | pb_d_choc (150) |
| 16 | Döbel (`e.chub`) | Nein | 90 | 5 | 2 | 5.56% | ✅ Lvl-30 Trophy | spoon_lures_1793 (28) |
| 17 | Spiegelkarpfen (`m_carp`) | Nein | 238 | 23 | 23 | 9.66% | ✅ Lvl-30 Trophy | pb_d_choc (137) |
| 18 | Wels (`w_catfish`) | Nein | 96 | 0 | 0 | 0.00% | ⚠️ Nur Normal | softplastic_m_1333 (32) |

## 3. Köder-Auswertung V2 (inkl. Boilie `pb_d_choc` & Fliege `fly`)

| Köder | Versuche | Fehlbisse | Ausschlitzer | Gelandet | Fangquote | Trophies | Erlös (S.) | Top-Fische |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| Maiskörner (`corn`) | 644 | 0 | 30 | 608 | 94.4% | 96 | 11456.43 | Schleie (157), Giebel (123), Karausche (122), Spiegelkarpfen (70) |
| softplastic_m_1333 (`softplastic_m_1333`) | 645 | 0 | 45 | 566 | 87.8% | 94 | 7336.30 | Flussbarsch (453), Hecht (81), Wels (32) |
| pb_d_choc (`pb_d_choc`) | 447 | 0 | 10 | 437 | 97.8% | 42 | 10134.04 | Schuppenkarpfen (150), Schleie (150), Spiegelkarpfen (137) |
| Wurm (`worm_01`) | 449 | 0 | 31 | 418 | 93.1% | 64 | 4880.73 | Kaulbarsch (77), Schleie (69), Giebel (46), Rotauge (45) |
| Blutwurm (`bloodworm`) | 336 | 0 | 18 | 314 | 93.5% | 43 | 3152.61 | Brachse (49), Schlammpeitzger (44), Karausche (44), Güster (42) |
| Fliegen (`fly`) | 331 | 0 | 19 | 312 | 94.3% | 50 | 4736.54 | Aland (107), Grasfrosch (105), Flussbarsch (65), Döbel (24) |
| Made (`maggot`) | 339 | 0 | 24 | 312 | 92.0% | 49 | 3833.11 | Kaulbarsch (62), Schlammpeitzger (52), Karausche (36), Rotauge (36) |
| softplastic_m_1953 (`softplastic_m_1953`) | 334 | 0 | 10 | 309 | 92.5% | 49 | 4501.26 | Flussbarsch (235), Hecht (52), Wels (22) |
| Nasses Brot (`bread`) | 321 | 0 | 12 | 308 | 96.0% | 50 | 2693.97 | Giebel (74), Güster (63), Karausche (62), Rotauge (54) |
| spoon_lures_1793 (`spoon_lures_1793`) | 334 | 0 | 17 | 307 | 91.9% | 48 | 8788.01 | Aland (162), Flussbarsch (90), Döbel (28), Hecht (15) |
| shad_2571 (`shad_2571`) | 310 | 0 | 11 | 299 | 96.5% | 52 | 8620.17 | Hecht (152), Flussbarsch (147) |
| spinnerbaits_2228 (`spinnerbaits_2228`) | 334 | 0 | 25 | 292 | 87.4% | 52 | 9183.28 | Aland (163), Flussbarsch (77), Döbel (21), Hecht (16) |
| softplastic_g_1285 (`softplastic_g_1285`) | 222 | 0 | 9 | 207 | 93.2% | 35 | 3525.28 | Flussbarsch (156), Hecht (36), Wels (15) |
| Käsewürfel (`cheese_cube`) | 188 | 0 | 8 | 180 | 95.7% | 25 | 3285.93 | Brachse (46), Schleie (38), Güster (32), Rotauge (26) |
| Graupenbrei (`porridge_pearl_barley`) | 188 | 0 | 13 | 173 | 92.0% | 33 | 1380.58 | Karausche (48), Giebel (36), Güster (25), Rotauge (25) |
| muckworm (`muckworm`) | 162 | 0 | 11 | 151 | 93.2% | 26 | 1626.78 | Schlammpeitzger (27), Brachse (24), Karausche (24), Kaulbarsch (24) |
| Erbsen (`peas`) | 388 | 257 | 2 | 129 | 33.2% | 17 | 1747.15 | Karausche (22), Rotauge (20), Giebel (16), Schleie (16) |
| Grießbrei (`porridge_semolina`) | 161 | 55 | 9 | 97 | 60.2% | 11 | 516.93 | Karausche (46), Giebel (30), Brachse (21) |
| Köcherfliegenlarve (`caddisfly`) | 98 | 0 | 2 | 96 | 98.0% | 12 | 858.71 | Kaulbarsch (24), Giebel (17), Karausche (15), Rotauge (15) |
| Cricket (`cricket`) | 66 | 0 | 3 | 63 | 95.5% | 15 | 2816.40 | Aland (49), Döbel (14) |
| Fischstücke (`fish_pieces`) | 55 | 0 | 2 | 53 | 96.4% | 7 | 956.90 | Schläfergrundel (53) |
| Erbsenbrei (`porridge_pea`) | 48 | 0 | 3 | 45 | 93.8% | 8 | 757.24 | Rotauge (12), Giebel (11), Schleie (5), Brachse (5) |
