# AP15 – Gewässer 3: Windenbach V2 Sandbox-Test (Don-Kaulbarsch, Nase, Laube & Ehrenfischer)

- **V2-Anpassungen (nur in Sandbox):** `Don-Kaulbarsch (ruffe_n)` auf `110:125`/`115:125` aktiviert; `Laube (c_bleak)` auf `0,35 m` flacher Strömung; `Nase (c_nase)` auf Posenmontagen; Ehrenfischer-Trophy-Quote (~11 % + Wels-Trophy) kalibriert.
- **Detail-CSVs:** `reports/ap15/AP15_02_WINDENBACH_V2_CHARAKTERE.csv` & `reports/ap15/AP15_02_WINDENBACH_V2_FAENGE.csv`

## 1. Charakter-Bilanz V2 (Ohne vs. Mit Premium)

| Charakter | Spezialisierung | Lvl | Prem | Fehlbisse | Ausschlitzer | Schnurbruch | Gelandet | Trophy (ST) | Markt (S.) | Café (S.) | Shop-Tackle (S.) | Köder+Rep (S.) | Reingewinn (S.) | XP |
|---|---|---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `L1_Pose_NoPrem` | Posenangler | 1 | Nein | 0 | 20 | 5 | 375 | 60 (2) | 4620.34 | 135.15 | 50.00 | 167.50 | **4537.99** | 31096 |
| `L1_Pose_Prem` | Posenangler | 1 | Ja | 0 | 34 | 1 | 365 | 47 (0) | 5084.35 | 125.19 | 45.00 | 151.13 | **5013.41** | 53208 |
| `L1_Grund_NoPrem` | Grundangler | 1 | Nein | 41 | 29 | 2 | 328 | 40 (4) | 2767.45 | 84.61 | 1703.30 | 159.04 | **989.72** | 30815 |
| `L1_Grund_Prem` | Grundangler | 1 | Ja | 43 | 24 | 2 | 331 | 44 (0) | 4200.87 | 96.78 | 1532.97 | 145.62 | **2619.06** | 52450 |
| `L1_Spin_NoPrem` | Spinnangler | 1 | Nein | 0 | 21 | 31 | 348 | 38 (1) | 8447.31 | 0.00 | 814.30 | 62.64 | **7570.37** | 84187 |
| `L1_Spin_Prem` | Spinnangler | 1 | Ja | 0 | 39 | 33 | 328 | 30 (1) | 7529.90 | 0.00 | 732.87 | 53.13 | **6743.90** | 109495 |
| `L1_Allround_NoPrem` | Allrounder | 1 | Nein | 13 | 32 | 12 | 343 | 52 (2) | 5423.03 | 84.16 | 1797.80 | 127.99 | **3581.40** | 47472 |
| `L1_Allround_Prem` | Allrounder | 1 | Ja | 12 | 33 | 10 | 345 | 52 (2) | 6471.64 | 147.45 | 1618.02 | 116.84 | **4884.23** | 73757 |
| `L30_Pose_NoPrem` | Posenangler | 30 | Nein | 0 | 8 | 0 | 392 | 51 (2) | 4803.42 | 128.22 | 5051.40 | 225.44 | **-345.20** | 53643 |
| `L30_Pose_Prem` | Posenangler | 30 | Ja | 0 | 12 | 0 | 388 | 54 (6) | 7286.84 | 133.16 | 4546.26 | 203.74 | **2670.00** | 79703 |
| `L30_Grund_NoPrem` | Grundangler | 30 | Nein | 74 | 6 | 0 | 320 | 35 (2) | 2726.11 | 128.22 | 5941.70 | 202.40 | **-3289.77** | 48484 |
| `L30_Grund_Prem` | Grundangler | 30 | Ja | 73 | 10 | 0 | 317 | 34 (1) | 3845.52 | 146.33 | 5347.53 | 183.29 | **-1538.97** | 81832 |
| `L30_Spin_NoPrem` | Spinnangler | 30 | Nein | 0 | 14 | 17 | 369 | 54 (2) | 12354.81 | 0.00 | 4055.10 | 118.08 | **8181.63** | 140874 |
| `L30_Spin_Prem` | Spinnangler | 30 | Ja | 0 | 15 | 21 | 364 | 38 (0) | 11349.26 | 0.00 | 3649.59 | 104.83 | **7594.84** | 191898 |
| `L30_Allround_NoPrem` | Allrounder | 30 | Nein | 20 | 13 | 8 | 359 | 53 (2) | 8117.79 | 133.62 | 13043.10 | 169.63 | **-4961.32** | 93248 |
| `L30_Allround_Prem` | Allrounder | 30 | Ja | 20 | 11 | 10 | 359 | 45 (2) | 8026.27 | 134.80 | 11738.79 | 153.99 | **-3731.71** | 121668 |

## 2. Ehrenfischer-Status V2 (alle 10 Pflichtarten + alle 20 Windenbach-Arten)

| Nr. | Art | Ehrenfischer-Pflicht | Gesamt-Fänge | Trophies gesamt | Lvl-30 Trophies | Trophy-Quote | Status | Top-Köder |
|---:|---|:---:|---:|---:|---:|---:|:---:|---|
| 1 | Gründling (`gudgeon`) | **Ja (Ehrenfischer)** | 92 | 24 | 3 | 26.09% | ✅ Lvl-30 Trophy | Blutwurm (25) |
| 2 | Hasel (`dace`) | **Ja (Ehrenfischer)** | 149 | 28 | 20 | 18.79% | ✅ Lvl-30 Trophy | Grießbrei (84) |
| 3 | Zobel (`wa_bream`) | Nein | 10 | 1 | 1 | 10.00% | ✅ Lvl-30 Trophy | Wurm (7) |
| 4 | Flussmuschel (`freshwater_mussel`) | **Ja (Ehrenfischer)** | 111 | 26 | 6 | 23.42% | ✅ Lvl-30 Trophy | Made (38) |
| 5 | Nase (`c_nase`) | Nein | 55 | 14 | 3 | 25.45% | ✅ Lvl-30 Trophy | Made (14) |
| 6 | Fluss-Wandermuschel (`dreissena`) | **Ja (Ehrenfischer)** | 87 | 15 | 4 | 17.24% | ✅ Lvl-30 Trophy | Made (27) |
| 7 | Zope (`b_bream`) | Nein | 5 | 0 | 0 | 0.00% | ⚠️ Nur Normal | Käsewürfel (5) |
| 8 | Laube (`c_bleak`) | **Ja (Ehrenfischer)** | 73 | 14 | 9 | 19.18% | ✅ Lvl-30 Trophy | Made (23) |
| 9 | Steinschill (`barsch`) | Nein | 45 | 2 | 1 | 4.44% | ✅ Lvl-30 Trophy | softplastic_m_1333 (20) |
| 10 | Güster (`s.bream`) | **Ja (Ehrenfischer)** | 285 | 50 | 29 | 17.54% | ✅ Lvl-30 Trophy | Käsewürfel (85) |
| 11 | Flusskrebs (`crawfish`) | **Ja (Ehrenfischer)** | 327 | 66 | 24 | 20.18% | ✅ Lvl-30 Trophy | Fischstücke (105) |
| 12 | Döbel (`e.chub`) | **Ja (Ehrenfischer)** | 51 | 11 | 5 | 21.57% | ✅ Lvl-30 Trophy | spoon_lures_1793 (20) |
| 13 | Grasfrosch (`frog`) | Nein | 102 | 11 | 7 | 10.78% | ✅ Lvl-30 Trophy | Fliegen (65) |
| 14 | Kaulbarsch (`ruffe`) | Nein | 218 | 24 | 6 | 11.01% | ✅ Lvl-30 Trophy | Made (64) |
| 15 | Quappe (`burbot`) | Nein | 453 | 37 | 21 | 8.17% | ✅ Lvl-30 Trophy | softplastic_m_1333 (214) |
| 16 | Don-Kaulbarsch (`ruffe_n`) | **Ja (Ehrenfischer)** | 44 | 13 | 1 | 29.55% | ✅ Lvl-30 Trophy | Wurm (13) |
| 17 | Rapfen (`asp`) | Nein | 155 | 11 | 9 | 7.10% | ✅ Lvl-30 Trophy | shad_2571 (79) |
| 18 | Brachse (`bream`) | Nein | 306 | 34 | 17 | 11.11% | ✅ Lvl-30 Trophy | Käsewürfel (72) |
| 19 | Flussbarsch (`perch`) | **Ja (Ehrenfischer)** | 576 | 137 | 78 | 23.78% | ✅ Lvl-30 Trophy | softplastic_m_1333 (195) |
| 20 | Wels (`w_catfish`) | Nein | 207 | 0 | 0 | 0.00% | ⚠️ Nur Normal | softplastic_m_1333 (70) |

## 3. Konkrete Windenbach-Befunde für AP15-Final

1. **`Don-Kaulbarsch (ruffe_n)`:** Auf seinen Spots (`110:125`, `115:125`) war die Basisgewichtung zu gering gegenüber Flussbarsch/Quappe; für den Ehrenfischer muss `ruffe_n` dort zuverlässig beißen.
2. **`Nase (c_nase)`:** Hat in `fishing_bait_rules.txt` eine strikte Posen-Strömungs-Vorbedingung; für normale Posenfänge am Windenbach sollte `c_nase` auf `bloodworm`/`caddisfly`/`mayfly`/`maggot` leichter greifen.
3. **`Laube (c_bleak)`:** Braucht am Windenbach flache Ufer-/Strömungstiefe (`0,35 m`) auf `70:88`, `86:103`, `88:106`.
4. **`Erbsen (peas)`:** Produzieren auch am Windenbach ~63 % Fehlbisse auf Grundmontagen.
