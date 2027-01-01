# AP14 – Realistischer 8×5-Stunden Nordmeer Sandbox-Test (ungeschönte Ist-Logik)

- **Testumfang:** `8` Sessions à `5` Stunden (`40` Stunden Gesamtzeit, `1.120` Würfe/Züge, **keine** künstlichen Sandbox-Filter)
- **Ticket-Hinweis (`static.sqlite3`):** In `shop_item` existieren nur `24/48/72/120h`-Bootstickets (kein `5h`-Ticket), daher wurden `8 × ticket_boat_norw_sea_a_24` verbucht.
- **Gelandete Fische:** `857` (`40` Arten) · **Schnurbrüche/Überlast:** `4`
- **Einnahmen gesamt:** **`89882.00` Silber** (Fischmarkt: `88905.68` S. + Café-Aufträge: `976.32` S.)
- **Ausgaben gesamt:** **`178670.82` Silber**
- **CSV-Export:** `reports/ap14/AP14_REALISTISCHER_8x5H_FAENGE.csv`

## 1. Einkaufsliste & Ausgaben

| Kategorie | Artikel | ID | Menge | Einzelpreis (S.) | Gesamt (S.) |
|---|---|---|---:|---:|---:|
| Rute | pilkr_10208_os88 | `pilkr_10208_os88` | 1 | 3498.90 | 3498.90 |
| Rute | boatr_10215_040 | `boatr_10215_040` | 1 | 8296.90 | 8296.90 |
| Rute | spin_10036_S98H | `spin_10036_S98H` | 1 | 2248.30 | 2248.30 |
| Rolle | conv_5409 | `conv_5409` | 1 | 53588.60 | 53588.60 |
| Rolle | spin_5690 | `spin_5690` | 1 | 51498.50 | 51498.50 |
| Rolle | spin_5273 | `spin_5273` | 1 | 49798.90 | 49798.90 |
| Schnur | braid_40486 | `braid_40486` | 1 | 1598.70 | 1598.70 |
| Schnur | braid_40471 | `braid_40471` | 1 | 1398.70 | 1398.70 |
| Schnur | braid_15794 | `braid_15794` | 1 | 1254.47 | 1254.47 |
| Ticket (8x Bootsticket) | ticket_boat_norw_sea_a_24 | `ticket_boat_norw_sea_a_24` | 8 | 350.00 | 2800.00 |
| Montage/Köder | pilkerlures_2691 | `pilkerlures_2691` | 2 | 0.00 | 0.00 |
| Montage/Köder | monojig_2458 | `monojig_2458` | 2 | 199.80 | 399.60 |
| Montage/Köder | softplastic_m_1953 | `softplastic_m_1953` | 10 | 5.80 | 58.00 |
| Montage/Köder | softplastic_m_1677 | `softplastic_m_1677` | 5 | 4.75 | 23.75 |
| Montage/Köder | softplastic_g_1285 | `softplastic_g_1285` | 5 | 4.90 | 24.50 |
| Montage/Köder | shad_2571 | `shad_2571` | 2 | 99.50 | 199.00 |
| Montage/Köder | spoon_lures_1793 | `spoon_lures_1793` | 2 | 31.80 | 63.60 |
| Montage/Köder | spinnerbaits_2228 | `spinnerbaits_2228` | 2 | 49.80 | 99.60 |
| Beifänger/Lockstoff | okt_21089_3 | `okt_21089_3` | 4 | 47.80 | 191.20 |
| Beifänger/Lockstoff | okt_21094_3 | `okt_21094_3` | 6 | 54.80 | 328.80 |
| Beifänger/Lockstoff | shr_21107_1 | `shr_21107_1` | 6 | 26.90 | 161.40 |
| Beifänger/Lockstoff | p_rattle_009 | `p_rattle_009` | 3 | 49.80 | 149.40 |
| Naturköder | fb_lugworm | `fb_lugworm` | 5 | 198.00 | 990.00 |

## 2. Montagen-Ergebnis unter realer Ist-Logik (inkl. Fehlschläge & Schnurbrüche)

| Montage | Versuche | Gate-Skip (`marineP`) | Leer / Regel-Block | Gelandet | Schnurbruch | Arten | Erlös (S.) |
|---|---:|---:|---:|---:|---:|---:|---:|
| Pilker (50) | 59 | 10 | 0 | 49 | 0 | 19 | 4793.12 |
| Meeres-Jig (51) | 60 | 7 | 0 | 53 | 0 | 19 | 2643.86 |
| Filet-Jig (52) | 63 | 4 | 0 | 59 | 0 | 9 | 12696.69 |
| Gigantischer Köder-Jig (53) | 63 | 8 | 0 | 55 | 0 | 9 | 4224.36 |
| Gigantischer Fisch-Jig (54) | 64 | 9 | 0 | 55 | 0 | 10 | 10670.37 |
| Klassische Grundmontage (55) | 67 | 6 | 0 | 61 | 0 | 9 | 9421.95 |
| Rasselblei-Montage (56) | 66 | 8 | 0 | 58 | 0 | 17 | 2837.16 |
| Marine-Paternoster 3-Haken (57) | 66 | 9 | 0 | 57 | 0 | 18 | 8931.75 |
| Flying Collar Rig (58) | 67 | 10 | 0 | 57 | 0 | 17 | 4768.89 |
| Toter Köderfisch (59) | 64 | 2 | 0 | 62 | 0 | 18 | 5416.85 |
| Meeres-Drop-Shot (60) | 63 | 10 | 0 | 53 | 0 | 23 | 3863.29 |
| Simple Jig (6) + Gummi | 63 | 0 | 0 | 61 | 2 | 18 | 3481.11 |
| Texas-Rig (7) + Gummi | 60 | 0 | 0 | 59 | 1 | 20 | 4929.90 |
| Drop-Shot-Rig (8) + Gummi | 59 | 0 | 0 | 59 | 0 | 15 | 5295.34 |
| Carolina-Rig (9) + Gummi | 60 | 0 | 0 | 59 | 1 | 23 | 5808.08 |
| Süßwasser-Wobbler (5, Probe) | 58 | 0 | 58 | 0 | 0 | 0 | 0.00 |
| Süßwasser-Blinker (5, Probe) | 58 | 0 | 58 | 0 | 0 | 0 | 0.00 |
| Süßwasser-Spinner (5, Probe) | 60 | 0 | 60 | 0 | 0 | 0 | 0.00 |

## 3. Nordmeer Café-Aufträge (`level_012_north_sea`)

| Fischart | Menge | Ab Gewicht | Belohnung (S.) | Gefangen | Erfüllt |
|---|---:|---:|---:|---:|:---:|
| Gemeine Miesmuschel (`mytilus_ed`) | 2 | 40 g | 118.33 | 2/2 | Ja |
| Rotbarsch (`sebastes_m`) | 2 | 2200 g | 156.57 | 2/2 | Ja |
| Tiefenrotbarsch (`red_fish`) | 5 | 600 g | 199.85 | 5/5 | Ja |
| Seeskorpion (`m_scorpius`) | 6 | 600 g | 104.05 | 6/6 | Ja |
| Schellfisch (`piksha`) | 3 | 6249 g | 210.00 | 3/3 | Ja |
| Blauer Wittling (`poutassou`) | 6 | 200 g | 79.98 | 1/6 | Nein |
| Aalmutter (`zoarces_v`) | 2 | 539 g | 149.53 | 1/2 | Nein |
| Makrelenhecht (`s_saurus`) | 4 | 150 g | 130.00 | 0/4 | Nein |
| Blauleng (`m_molva`) | 1 | 19500 g | 3301.76 | 0/1 | Nein |
| Doggerscharbe (`hippoglos_p`) | 1 | 2349 g | 187.52 | 1/1 | Ja |

- **Café-Gesamterlös:** `976.32` Silber (statt `877.04` Silber am Fischmarkt für dieselben Fische)

## 4. Standort-, Bank- & Loch-Ergebnisse

| Standort / Bank | Wassertiefe | Angeltiefe | Gelandet | Schnurbrüche | Arten | Erlös (S.) | Top-Fänge |
|---|---:|---:|---:|---:|---:|---:|---|
| Freiwasser-Trolling 12m | 150 m | 12 m | 61 | 0 | 18 | 7159.73 | Blauer Seewolf (12), Köhler (8), Steinköhler (8), Alfonsino (4) |
| Freiwasser-Trolling 35m | 150 m | 35 m | 58 | 0 | 15 | 5239.00 | Blauer Seewolf (9), Tiefenrotbarsch (8), Köhler (7), Gestreifter Seewolf (6) |
| 30m-Bank | 30 m | 28 m | 61 | 0 | 17 | 5786.60 | Blauer Seewolf (13), Köhler (12), Steinköhler (6), Atlantischer Kabeljau (5) |
| 31m-Bank | 31 m | 29 m | 57 | 0 | 18 | 3481.87 | Köhler (8), Steinköhler (7), Scholle (6), Lumb (5) |
| 34m-Bank | 34 m | 32 m | 62 | 1 | 18 | 3364.08 | Köhler (15), Dornhai (5), Kliesche (5), Seeskorpion (5) |
| 41m-Bank | 41 m | 38 m | 63 | 0 | 20 | 4460.69 | Doggerscharbe (12), Köhler (6), Scholle (6), Seeskorpion (4) |
| 55m-Bank / Loch | 55 m | 52 m | 63 | 1 | 14 | 7031.64 | Doggerscharbe (15), Blauer Seewolf (10), Wittling (8), Atlantischer Kabeljau (7) |
| 75m-Bank | 75 m | 70 m | 64 | 0 | 19 | 4577.80 | Köhler (17), Blauer Seewolf (6), Lumb (6), Atlantischer Kabeljau (5) |
| 80m-Bank | 80 m | 75 m | 63 | 1 | 15 | 4003.25 | Köhler (14), Atlantischer Kabeljau (9), Seeskorpion (6), Lumb (6) |
| 120m-Tiefsee-Loch | 120 m | 115 m | 61 | 0 | 18 | 9852.47 | Köhler (13), Blauer Seewolf (8), Steinköhler (7), Seeskorpion (4) |
| 144m-Tiefsee-Loch | 144 m | 138 m | 62 | 1 | 17 | 10830.12 | Atlantischer Kabeljau (10), Blauer Seewolf (9), Tiefenrotbarsch (8), Gestreifter Seewolf (7) |
| 170m-Tiefsee-Loch | 170 m | 162 m | 61 | 0 | 23 | 8240.41 | Blauer Seewolf (9), Tiefenrotbarsch (8), Atlantischer Kabeljau (7), Köhler (6) |
| 180m-Tiefsee-Loch | 180 m | 172 m | 61 | 0 | 18 | 11633.12 | Atlantischer Kabeljau (9), Gestreifter Seewolf (9), Blauer Seewolf (6), Wrackbarsch (5) |
| 215m-Tiefsee-Rinne | 215 m | 205 m | 60 | 0 | 18 | 4121.94 | Köhler (9), Atlantischer Kabeljau (7), Blauer Seewolf (7), Steinköhler (7) |
