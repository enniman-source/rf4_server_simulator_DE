# AP16 – Umfassender Sandbox-Bericht & RF4-Futtermischungs-Abgleich

**Stand:** 2027-01-01 17:55 · **Stichprobe:** `N = 250` Würfe je Szenario (`3.250` simulierte Fänge gesamt) · **Status:** ✅ Verifiziert

---

## 1. Offizielle RF4-Futtermischungs-Werte vs. Simulator

| Kriterium | Offizielles RF4-Original (RF4-Guide / Wiki) | Vorher im Simulator | Jetzt nach AP16-Korrektur |
| :--- | :--- | :--- | :--- |
| **Standard-Dauer (10 Kugeln, Stillwasser)** | **16 In-Game-Stunden** (~40 Real-Min.) | `6,0h` (~15 Real-Min.), Handwurf `0,6h` (`90s`) | **`16.0h`** (~`40` Real-Min.) |
| **Fluss ohne Lehm (`Windenbach`)** | ~**50 %** kürzer (~8–9 In-Game-Std.) | `5,1h` | **`8.8h`** (~`22` Real-Min.) |
| **Fluss mit Lehm (`feedadds_clay`)** | Deutlich verlängert gegen Strömung (~14–16h) | `5,1h` (Lehm ohne Dauereffekt) | **`14.4h`** (~`36` Real-Min.) |
| **Zusammensetzung** | **Basis** (Wolke/Bindung) + **Zusätze** (Partikelgröße) + **Aroma** (Lockstoff); Trockenmix für Spod/PVA ohne Basis; wirkt **nur auf Friedfische** | `targetShare` & Aroma-Synergie ungenutzt | `targetShare` (`+28 %`), Aroma/Boilie-Synergie (`+15 %`), Startgewässer minimal (`+1–2 %`), Raubfisch immun (`×1,00`) |

---

## 2. Auswertung nach Anglertyp, Rutenart & Futtermischung

| Anglertyp | Gewässer & Spot | Köder | Futter | Zielfisch | Treffer | Trophäen | Ø Gewicht | Silber | Top-4 Fänge am Platz |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | :--- |
| Stipprute (L1 Starter) | Moskitosee (Rotaugen-Spot) | Wurm (Standard) | Ohne Futter | Rotauge | 104 (41.6%) | 13 | 320 g | 676.31 S. | Rotauge: 104 (41.6%), Grasfrosch: 63 (25.2%), Karausche: 15 (6.0%), Güster: 13 (5.2%) |
| Stipprute (L1 Starter) | Moskitosee (Rotaugen-Spot) | Wurm (Standard) | Mit feed_plotva | Rotauge | 107 (42.8%) | 5 | 394 g | 474.60 S. | Rotauge: 107 (42.8%), Grasfrosch: 61 (24.4%), Karausche: 15 (6.0%), Güster: 13 (5.2%) |
| Stipprute (L12) | Alter Festungssee (35:58 Rotauge) | Perlgraupen (Top-Köder) | Ohne Futter | Rotauge | 44 (17.6%) | 11 | 706 g | 847.05 S. | Karausche: 58 (23.2%), Giebel: 49 (19.6%), Rotauge: 44 (17.6%), Schläfergrundel: 42 (16.8%) |
| Stipprute (L12) | Alter Festungssee (35:58 Rotauge) | Perlgraupen (Top-Köder) | Mit feed_plotva | Rotauge | 69 (27.6%) | 13 | 709 g | 874.54 S. | Rotauge: 69 (27.6%), Karausche: 65 (26.0%), Giebel: 56 (22.4%), Schläfergrundel: 19 (7.6%) |
| Feeder/Grund (L1 Starter) | Windenbach (Donau-Kaulbarsch-Spot) | Wurm (Standard) | Ohne Futter | Don-Kaulbarsch | 104 (41.6%) | 1 | 765 g | 675.17 S. | Don-Kaulbarsch: 104 (41.6%), Zobel: 20 (8.0%), Hasel: 14 (5.6%), Gründling: 14 (5.6%) |
| Feeder/Grund (L1 Starter) | Windenbach (Donau-Kaulbarsch-Spot) | Eintagsfliegenlarve (Goldköder) | Ohne Futter | Don-Kaulbarsch | 104 (41.6%) | 6 | 970 g | 868.26 S. | Don-Kaulbarsch: 104 (41.6%), Zobel: 20 (8.0%), Hasel: 14 (5.6%), Gründling: 14 (5.6%) |
| Feeder/Grund (L12) | Alter Festungssee (Brachsen-Spot) | Knoblauchteig (Top-Köder) | Ohne Futter | Brachse | 110 (44.0%) | 11 | 1218 g | 1473.82 S. | Brachse: 110 (44.0%), Rotauge: 52 (20.8%), Karausche: 42 (16.8%), Grasfrosch: 7 (2.8%) |
| Feeder/Grund (L12) | Alter Festungssee (Brachsen-Spot) | Knoblauchteig (Top-Köder) | Mit feed_lesh | Brachse | 125 (50.0%) | 13 | 992 g | 1368.13 S. | Brachse: 125 (50.0%), Rotauge: 55 (22.0%), Karausche: 39 (15.6%), Flussbarsch: 6 (2.4%) |
| Match/Pose (L12) | Belaja (Bachforellen-Spot) | Eintagsfliegenlarve (Gold/Insekt) | Ohne Futter | Bachforelle | 31 (12.4%) | 2 | 1145 g | 2436.54 S. | Bachforelle: 31 (12.4%), Quappe: 30 (12.0%), Güster: 22 (8.8%), Laube: 20 (8.0%) |
| Karpfenrute / Haar (L26) | Bernsteinsee (Karpfen-Spot) | Erdbeer-Boilie 16mm | Ohne Futter | Schuppenkarpfen | 154 (61.6%) | 6 | 3041 g | 2630.07 S. | Schuppenkarpfen: 154 (61.6%), Schleie: 17 (6.8%), Hecht: 15 (6.0%), Aland: 14 (5.6%) |
| Karpfenrute / Haar (L26) | Bernsteinsee (Karpfen-Spot) | Erdbeer-Boilie 16mm | Mit Erdbeer-feed_karp (Synergie) | Schuppenkarpfen | 170 (68.0%) | 9 | 4659 g | 3819.58 S. | Schuppenkarpfen: 170 (68.0%), Schleie: 14 (5.6%), Hecht: 10 (4.0%), Giebel: 7 (2.8%) |
| Spinnrute (L12) | Belaja (Bachforellen-Spot) | Spiker #2 018 | Ohne Futter | Bachforelle | 27 (10.8%) | 0 | 823 g | 1908.56 S. | Quappe: 32 (12.8%), Bachforelle: 27 (10.8%), Güster: 23 (9.2%), Flusskrebs: 22 (8.8%) |
| Spinnrute (L12) | Belaja (Bachforellen-Spot) | Spiker #2 018 | Mit feed_plotva (Raubfisch-Check) | Bachforelle | 26 (10.4%) | 0 | 711 g | 1542.60 S. | Rotauge: 39 (15.6%), Bachforelle: 26 (10.4%), Quappe: 25 (10.0%), Güster: 25 (10.0%) |

---

## 3. Café-10-Slot-Logik (Beispiel Alter Festungssee)

| Slot | Kategorie | Fischart | Stückzahl | Mindestgewicht | Belohnung | Laufzeit |
| ---: | :--- | :--- | ---: | ---: | ---: | ---: |
| 1 | Einsteiger (1–4) | Güster | 7 Stk. | 320 g | 74.95 S. | 196 Min. |
| 2 | Einsteiger (1–4) | Karausche | 5 Stk. | 189 g | 8.33 S. | 165 Min. |
| 3 | Einsteiger (1–4) | Aland | 2 Stk. | 650 g | 16.64 S. | 189 Min. |
| 4 | Einsteiger (1–4) | Quappe | 2 Stk. | 3600 g | 93.92 S. | 201 Min. |
| 5 | Standard (5–7) | Schläfergrundel | 2 Stk. | 20 g | 9.13 S. | 282 Min. |
| 6 | Standard (5–7) | Döbel | 2 Stk. | 750 g | 38.66 S. | 251 Min. |
| 7 | Standard (5–7) | Grasfrosch | 1 Stk. | 64 g | 1.71 S. | 250 Min. |
| 8 | Anspruchsvoll (8) | Weißer Amur | 1 Stk. | 15999 g | 97.93 S. | 642 Min. |
| 9 | Schwer (9) | Rotauge | 1 Stk. | 1200 g | 44.14 S. | 610 Min. |
| 10 | Top / Trophy / Selten (10) | Weißer Amur | 1 Stk. | 40689 g | 1081.12 S. | 1544 Min. |
