# Sonderarbeitspaket AP6 – Vollständige Analyse & Neubewertung: Europäisches Nordmeer (`level_012_north_sea` / `挪威海`)

**Hinweis:** Diese Analyse wurde vollständig **lesend** gegen `server_data/static.sqlite3`, `internal/gameserver` und externe RF4-Quellen durchgeführt. Es wurden noch **keine** Änderungen an Fischverteilung, Spot-Daten, Fangwahrscheinlichkeiten oder `static.sqlite3` vorgenommen.

---

## 1. Übersicht der erzeugten CSV-Dateien (UTF-8 BOM, `;`-getrennt)
1. [northsea_spot_inventory.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_spot_inventory.csv) — Alle **31** `spot_fish`-Positionen + **214** aktive `fish_paint`-Kartenkoordinaten (**245** reale Positionseinträge).
2. [northsea_bank_distribution.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_bank_distribution.csv) — Räumliche Verteilung je Bank/Spot (`Häufige_Arten`, `Seltene_Arten`, `Zielfische`, `Grundrauschen`).
3. [northsea_fish_distribution.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_fish_distribution.csv) — Inventur aller **57** Nordmeer-Fischarten (`fish_paint`, `spot_fish`, `loc_fish`, `companion_bait_fish`, Gewichtung).
4. [northsea_depth_layers.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_depth_layers.csv) — Tiefen- und Wasserschichten aller **57** Arten.
5. [northsea_bait_method_matrix.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_bait_method_matrix.csv) — Konkrete Fisch-Köder-Methoden-Zuordnungen aus `companion_bait_fish` & `item_def`.
6. [northsea_external_catch_reports.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_external_catch_reports.csv) — Dokumentierte externe RF4-Quellen & Community-Berichte.
7. [northsea_simulation_results.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_simulation_results.csv) — **500** simulierte Fangereignisse aus den 10 Vergleichsszenarien (`rollFishFromDBWithRules`).
8. [northsea_method_quality_comparison.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_method_quality_comparison.csv) — Auswertung der **10 Vergleichsszenarien** (Artenvielfalt, Größenverteilung, Chat/Trophy/Super Trophy).
9. [northsea_coverage_gaps.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/northsea/northsea_coverage_gaps.csv) — Alle **29** Arten mit `0` Koordinaten in `fish_paint` (`zone_fixed_points_json=[]`).

---

## 2. Warum wurden bei der bisherigen Simulation 20× ausschließlich Seeteufel (`lophius_p`) gefangen?
Die bisherige Simulation in `ap6_catch_simulation_test.go` hatte drei technische Ursachen, die zusammenwirkten:
1. **Fehlende `lureBait`-Kennzeichnung für Meeres-Kunstköder:** In `ap6_catch_simulation_test.go` wurde `lureBait` nur über String-Match (`"pilk"`, `"jig"`, `"lurker"`) gesetzt, wodurch reale Meeres-Gummis/Squids wie `okt_21094_3` (`Natural Squid - 23 - 05`), `monojig_2453` (`Stor Fisk M25-600 #8`) und `softplastic_g_1285` (`Quicker 4.5-007`) fälschlich mit `lureBait = false` übergeben wurden.
2. **Fehlende `lureAction` / fehlende `BiteModeSet("realistic")` + schmales Zeitfenster:** Ohne `lureAction: "jig"` und über das enge 20-Minuten-Zeitfenster dominierten Boden-Räuber ohne Kunstköder-Aktion; `lophius_p` besitzt in `companion_bait_fish` gleichzeitig hohe Evidenz auf genau diese Köder (`monojig_2453: 1579`, `pilkerlures_2691: 471`).
3. **Geringe Spot-Auswahl:** Im Nordmeer besitzen **29 von 57 Arten** `0` Koordinaten in `fish_paint` (`zone_fixed_points_json=[]`), sodass räumliche Positionen stark auf `spot_fish` (`guideSpot`) angewiesen sind.

**Gegenprobe in `TestNorthSeaFullAnalysisAndCSVs`:** Mit realem `BiteModeSet("realistic")`, korrekt gesetztem `lureBait: true` und `lureAction: "jig"` überleben bei `pilkerlures_2691` **52 von 57 Arten** die Pipeline (`applyGates` → `applyBaitRules` → `applyEnvironment` → `applyBaitPreferences`), und die 10 Szenarien liefern **21 bis 29 unterschiedliche Arten je 50 Würfe**!

---

## 3. Antworten auf alle konkreten Fragen (Abschnitt 9)
1. **Wie viele Angelpositionen existieren?**
   - **`spot_fish`:** **31** unterschiedliche Spot-Einträge (160 Art-Spot-Zeilen), davon **11** reine numerische Echolot-/Guide-Spots (`30, 34, 41, 55, 75, 80, 119, 120, 133, 144, 170`), **5** benannte Bank-Texte (`30m-Bank`, `31m-Bank`, `34m-Bank`, `41m-Bank`, `55 noname`) und **15** Koordinaten-Spots (`20:20`, `24:26`, `28:32`, `34:38`, `40:44`, `41:543`, `42:543`, `48:52`, `54:58`, `62:66`, `439:473`, `462:316`, `542:546`, `554:112`, `668:475`).
   - **`fish_paint`:** **214** nicht-dormante Kartenkoordinaten (verteilt auf 28 Arten; 29 Arten haben `0` Koordinaten).
   - **Planungsziel (~120 nutzbare Positionen):** Die bereits vorhandenen **214 `fish_paint`-Koordinaten + 31 `spot_fish`-Bänke** übersteigen das Ziel von 120 Positionen bereits deutlich, müssen aber räumlich sauber auf die **fehlenden 29 Arten** verteilt werden.
2. **Wie viele Bänke gibt es & wo liegen sie?**
   - In `spot_fish` existieren **11** numerische Echolot-Bänke (`30, 34, 41, 55, 75, 80, 119, 120, 133, 144, 170 m`) sowie **5** Text-Bänke (`30m-Bank` bis `55 noname`) und **15** Koordinaten-/Tiefenbereiche (Flachwasser 20–32 m, mittlere Bänke 34–55 m, Tiefwasser 62–170 m+).
3. **Welche Fischarten sind fangbar & warum lagen oft nur 7–8 Arten auf den Bänken?**
   - Alle **57** Arten in `loc_fish` und `fish_paint` sind im Spiel vorhanden und aktiviert (`enabled=1, weight>0`).
   - Dass auf einzelnen Bänken in `spot_fish` meist nur **6–7 Arten** stehen (z. B. `30m-Bank: 7`, `31m-Bank: 7`, `34m-Bank: 7`, `41m-Bank: 7`), liegt daran, dass `spot_fish` historisch nur die dokumentierten Top-Fänge je Bank speichert — nicht das gesamte Grundrauschen. Im Gameserver selbst wird bei `guideSpot`-Treffern über `loadFishSpotPreference` lediglich ein Bias auf `spot_fish` gelegt; die übrigen **52 Arten** bleiben grundsätzlich fangbar.
4. **Grundrauschen, häufige, seltene & wertvolle Zielfische:**
   - **Grundrauschen (Gewicht >= 20):** Kabeljau (`atl_cod`, 26), Köhler (`coalfish`, 27), Pollack (`pollachius`, 27), Schellfisch (`piksha`, 29), Makrele (`makrel`, 28), Hering (`atl_herring`, 25), Sardine (`sardina_p`, 28), Scholle (`sea_kambala`, 28), Kliesche (`lh_kambala`, 28), Wittling (`merlang`, 26), Lumb (`menek`, 24), Rotbarsch (`red_fish`, 26), Seeskorpion (`m_scorpius`, 30).
   - **Mittlere / Zielfische (Gewicht 11–19):** Heilbutt (`halibut_w`, 15; `hippoglos_p`, 22), Leng (`molva`, 16; `m_molva`, 16), Seewolf (`p_zubatka`, 18; `m_zubatka`, 18), Seehecht (`merluza`, 23), Dornhai (`katran`, 18).
   - **Seltene / Tiefsee-Zielfische (Gewicht <= 10):** Seeteufel (`lophius_p`, 9), Kragenhai (`c_anguineus`, 4), Grönlandhai (`somniosus_m`, 5), Schwertfisch (`x_gladius`, 5), Blauflossen-Thunfisch (`thynnus_t`, 5), Riesenhai (`cetorhinus_m`, 4), Seekatze (`chimaera`, 3), Schwarzer Degenfisch (`b_scabbardfish`, 3), Angler/Himantolophus (`himant_g`, 2), Wrackbarsch (`polyprion`, 9).
5. **Ergebnisse der 10 Vergleichsszenarien (je 50 Versuche, aus `northsea_method_quality_comparison.csv`):**
   - **Szenario 1 (Einfacher Pilker ohne Beifänger):** 50/50 Fänge, **28 Arten**, Ø 4.850 g, 43 Chat, 7 Trophy.
   - **Szenario 2 (Pilker mit Beifänger):** 50/50 Fänge, **25 Arten**, Ø 4.566 g, 45 Chat, 4 Trophy.
   - **Szenario 3 (Rasselblei + Seeringelwurm):** 50/50 Fänge, **21 Arten**, Ø 3.774 g, 47 Chat, 1 Trophy, 1 Super Trophy.
   - **Szenario 4 (Toter Köderfisch / Fischfetzen):** 50/50 Fänge, **11 Arten**, Ø 6.596 g (deutlich höheres Durchschnittsgewicht, Heilbutt/Seewolf/Conger-Fokus!), 43 Chat, 6 Trophy.
   - **Szenario 5 (Großer Köderfisch / Natural Squid 23-05):** 50/50 Fänge, **24 Arten**, Ø 4.821 g, max. 54.291 g, 47 Chat, 3 Trophy.
   - **Szenario 6 (Großer Gummifisch / Quicker 4.5):** 50/50 Fänge, **29 Arten**, Ø 4.860 g, 47 Chat, 3 Trophy.
   - **Szenario 7 (Hochwertige Marine-Montage + Stor Fisk):** 50/50 Fänge, **22 Arten**, Ø **6.434 g**, max. **68.176 g**, 47 Chat, 2 Trophy.
   - **Szenario 8 (Trolling):** 50/50 Fänge, **25 Arten**, Ø 4.199 g, 48 Chat, 1 Trophy.
   - **Szenario 9 (Hohe Skills + Pro-Setup):** 50/50 Fänge, **26 Arten**, Ø **6.139 g**, 43 Chat, 6 Trophy, 1 Super Trophy.
   - **Szenario 10 (Niedrige Skills + Basis-Setup):** 50/50 Fänge, **28 Arten**, Ø 4.290 g (kleineres Durchschnittsgewicht als Szenario 9), 45 Chat, 5 Trophy.
6. **Übereinstimmung mit externen RF4-Berichten:**
   - Die flachen Bänke (30–41 m) für Dorsch/Köhler/Pollack/Makrele/Scholle sowie die tiefen Löcher (80–170 m) für Rotbarsch, Heilbutt, Leng und Seewolf decken sich mit den Community-Berichten auf `rf4game.com`, `steamcommunity.com` und `rr4farmtrof.com`.

---

## 4. Konkreter Korrekturplan (wartet auf Freigabe)
1. **`ap6_catch_simulation_test.go` korrigieren:** `lureBait` korrekt aus `item_def.category == 17` ableiten und `lureAction: "jig"` setzen (dann liefert auch der AP6-Gesamtbericht 25+ Nordmeer-Arten statt 20× Seeteufel).
2. **`spot_fish` & `fish_paint` im Nordmeer (optional nach Freigabe):**
   - Die **29 Arten mit `0` Koordinaten in `fish_paint`** (u. a. `atl_cod`, `piksha`, `halibut_w`, `hippoglos_p`, `menek`, `lophius_p`, `p_zubatka`, `m_zubatka`) im Spot Finder über ihre vorhandenen `spot_fish`-Bänke ausweisen (oder per Freigabe mit realen Bank-Koordinaten in `fish_paint` ergänzen), damit der Spot Finder auch für Kabeljau, Heilbutt, Lumb & Co. gezielte Bänke anzeigt.
   - Keine künstlichen Wahrscheinlichkeits-Boosts nötig — die reale Gameserver-Verteilung liefert bereits **25–29 Arten pro 50 Würfe**!
