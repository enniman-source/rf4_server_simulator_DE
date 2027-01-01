# AP15 – To-Do-Liste: Intensive Sandbox-Tests für alle 18 Gewässer

**Grundsatz:** Keine erfundenen Montagen, Spots, Köder oder Fischfänge. Alle Tests laufen ausschließlich gegen die reale Server-Logik (`rollFishFromDBWithRules`, `biteProbabilityGate`, `applyBiteGates`, `cafeTemplates`, `marketPriceCentsForMap`, `applyPremium*`) in isolierten Sandbox-Datenbanken. **Umsetzung von Änderungen erst nach Abschluss der Auswertungen.**

## Testprotokoll je Gewässer
- **Zeitraum je Charakter:** `40` In-Game-Tage (`10 × 5` Stunden = `50` Stunden bzw. 40 Tage Karrieresimulation an allen Spots & Tiefen)
- **Charaktere (16 getrennte Durchläufe je Gewässer = 4 Spezialisierungen × 2 Level × 2 Premium-Modi):**
  - `Level 1` (Start-Skills `0%`, Start-/Anfängerruten & erlaubte L1-Montagen): **Pose**, **Grund**, **Spinning**, **Allround** — jeweils **ohne Premium** und **mit Premium**
  - `Level 30` (100 % ausgeskillt, höherwertige Ruten: Match/Bolo/Waggler, Karpfenruten/Haar/Method/Pop-Up/Snowman, schwere Spinnruten/Texas/Carolina/Drop-Shot/Jerkbait, Allround): **Pose**, **Grund**, **Spinning**, **Allround** — jeweils **ohne Premium** und **mit Premium**
- **Pflicht-Auswertungen:**
  1. Jeder Spot aus dem Spot-Finder (`WaterSpots`) + tiefe Löcher & Grundrauschen
  2. Jede erlaubte Rute, Montage und jeder erlaubte Köder (inkl. nicht funktionierender Köder)
  3. **Ausschlitzer** (Unhooks / Aussteiger), **Fehlbisse** (Nibble-Rejects / Gate-Skips), **Schnurbrüche**
  4. **Spot-Trefferquote vs. Beifang:** Wie oft wird der ausgewiesene Spot-Zielfisch tatsächlich gefangen?
  5. **Trophy- & Super-Trophy-Verhalten** (realistisch oder zu hoch/niedrig?)
  6. **Wirtschaftsvergleich Ohne Premium vs. Mit Premium** (Fischmarkt `+20%`, Café `+15%`, Shop `-10%`, Reparatur `-10%`, XP)
  7. **Konkrete Fehler / Auffälligkeiten & Verbesserungsvorschläge** (noch ohne Produktivänderung)
  8. **Einbindung in `reports/html/AP6_BIS_AP14_NORDSEE_GESAMTAUSWERTUNG.html`**

---

## Status der 18 Gewässer

| Nr. | Gewässer | Level-Key | Freischaltung | Status | Bericht / CSV |
|---:|---|---|---:|:---:|---|
| 1 | **Moskitosee** | `level_001_lake` | Lvl 1 | ✅ Abgeschlossen (V1–V3) | `AP15_01_MOSKITOSEE_BERICHT.md` / `V2` / `V3` |
| 2 | **Elk Lake (Älgsjön)** | `level_019_american_pond` | Lvl 1 | ✅ Abgeschlossen (V1) | `reports/ap15/AP15_03_ELK_LAKE_BERICHT.md` |
| 3 | **Windenbach** | `level_002_kirzah_river` | Lvl 1 | ✅ Abgeschlossen (V1–V2) | `AP15_02_WINDENBACH_BERICHT.md` / `V2` |
| 4 | **Alter Festungssee** | `level_004_torfyanoe_ozero` | Lvl 12 | ✅ Abgeschlossen (V2 nach AP15-Standard) | `reports/ap15/AP15_05_ALTER_FESTUNGSSEE_BERICHT.md` |
| 5 | **Belaja** | `level_010_belaya` | Lvl 12 | ✅ Abgeschlossen (V2 nach AP15-Standard) | `reports/ap15/AP15_04_BELAJA_BERICHT.md` |

> **Verbindliche Test- & Auswertungs-Grundlage:** [`AP15_TESTANWEISUNG_UND_AUSWERTUNGSSTANDARD.md`](AP15_TESTANWEISUNG_UND_AUSWERTUNGSSTANDARD.md) (L1→L34 Karriere + L30 Ehrenfischer + Boot/Trolling + Pflicht-Abschnitte 0–7 inkl. Ursachenanalyse & Verbesserungsvorschlägen).
| 6 | **Kuori** | `level_003_viiveri_lake` | Lvl 16 | ✅ Abgeschlossen | `reports/ap15/AP15_06_KUORI_BERICHT.md` |
| 7 | **Bärensee** | `level_007_grass_lake` | Lvl 18 | ✅ Abgeschlossen | `reports/ap15/AP15_07_BAERENSEE_BERICHT.md` |
| 8 | **Wolchow** | `level_005_volhov` | Lvl 20 | ✅ Abgeschlossen | `reports/ap15/AP15_08_WOLCHOW_BERICHT.md` |
| 9 | **Donez** | `level_013_sev_don` | Lvl 22 | ✅ Abgeschlossen | `reports/ap15/AP15_09_DONEZ_BERICHT.md` |
| 10 | **Sura** | `level_008_sura_river` | Lvl 24 | ✅ Abgeschlossen | `reports/ap15/AP15_10_SURA_BERICHT.md` |
| 11 | **Ladogasee** | `level_006_ladoga` | Lvl 26 | ✅ Abgeschlossen | `reports/ap15/AP15_11_LADOGASEE_BERICHT.md` |
| 12 | **Bernsteinsee** | `level_014_carp_lake` | Lvl 26 | ✅ Abgeschlossen | `reports/ap15/AP15_12_BERNSTEINSEE_BERICHT.md` |
| 13 | **Ladoga-Archipel** | `level_011_ladoga_02` | Lvl 27 | ✅ Abgeschlossen | `reports/ap15/AP15_13_LADOGA_ARCHIPEL_BERICHT.md` |
| 14 | **Achtuba** | `level_009_ahtuba` | Lvl 28 | ✅ Abgeschlossen | `reports/ap15/AP15_14_ACHTUBA_BERICHT.md` |
| 15 | **Kupfersee** | `level_018_moskitnoe` | Lvl 29 | ✅ Abgeschlossen | `reports/ap15/AP15_15_KUPFERSEE_BERICHT.md` |
| 16 | **Untere Tunguska** | `level_015_tunguska` | Lvl 30 | ✅ Abgeschlossen | `reports/ap15/AP15_16_UNTERE_TUNGUSKA_BERICHT.md` |
| 17 | **Jama** | `level_016_yama` | Lvl 32 | ✅ Abgeschlossen | `reports/ap15/AP15_17_JAMA_BERICHT.md` |
| 18 | Europäisches Nordmeer | `level_012_north_sea` | Lvl 34 | ✅ V4 abgeschlossen | `reports/ap14/AP14_V4_REINE_MEER_8x5T_BERICHT.md` |

---

## Genereller Arbeitsauftrag für jedes weitere Gewässer (AP15-Standard)
1. **Ehrenfischer-Whitelist prüfen (`trophyFishWhitelist[levelKey]`):** Exakte Pflichtarten bestimmen.
2. **16-Charaktere-Sandbox-Test (`40` Tage / `400` Würfe je Charakter):**
   - `4` strikt getrennte Spezialisierungen (`Posenangler`, `Grundangler`, `Spinnangler`, `Allrounder`) × `Lvl 1` & `Lvl 30` × `Ohne/Mit Premium`.
   - Alle realen Spots (`spot_fish`), tiefe Löcher, Grundrauschen, sowie Boot/Schleppangeln (falls Bootstation vorhanden).
   - Auswertung von Fehlbissen, Ausschlitzer, Schnurbrüchen, Shop-/Köder-/Boot-/Reparaturkosten, Markt- & Café-Erlös, XP, Fisch × Köder-Matrix, Spot-Trefferquoten und Ehrenfischer-Status.
3. **Ursachenanalyse & V2/V3-Nachtest bei Lücken:** Für fehlende Ehrenfischer-Arten oder 0%-Köder/Spots auf RF4Stats/RF4.info recherchieren und in der Sandbox gegenprüfen.
4. **HTML-Zentrale aktualisieren** (`reports/html/index.html` & `AP6_BIS_AP14_NORDSEE_GESAMTAUSWERTUNG.html`).
5. **Keine Produktivänderungen vorab** – alle gefundenen Korrekturen wandern in die **AP15-Final To-Do-Liste** unten.

---

## AP15-Final – Gesammelte Umsetzungs-To-Do-Liste (Ausführung ganz zum Schluss)

### Moskitosee (`level_001_lake`)
- [x] **Grasfrosch-Köderregeln (`fishing_bait_rules.txt`):** Neben `fly` auch `mayfly`, `gadfly`, `gadfly_little`, `bloodworm` und `caddisfly` für `frog` zulassen (mit `fly` als ~90 %-Spitzenköder).
- [x] **Boilies (`pb_d_choc`) am Moskitosee:** Für `carp`, `m_carp` und `tench` freigeben (behebt 0 %-Fehlbisse auf L30-Karpfen- & Match-Haarmontagen).
- [x] **Bootsticket (`boatstation_01` / `ticket_boat_komar_120`):** Preis von `660 S.` auf `10 S.` (Anfängersee-Niveau) senken.
- [x] **Ehrenfischer-Trophy-Kalibrierung:** Alle 8 Ehrenfischer-Arten (`s.orfe`, `c.roach`, `ruffe`, `a.sleeper`, `c.carp`, `crucian`, `frog`, `perch`) + `c_bleak`/`w_catfish` auf verlässliche Trophy-Chancen (~10–11 %, ohne Super-Trophy-Inflation) absichern.

### Windenbach (`level_002_kirzah_river`)
- [x] **Don-Kaulbarsch (`ruffe_n`):** Basisgewichtung auf `110:125` & `115:125` erhöhen, damit die Ehrenfischer-Pflichtart zuverlässig beißt.
- [x] **Nase (`c_nase`):** Posen-Strömungs-Vorbedingung in `fishing_bait_rules.txt` für `bloodworm`/`caddisfly`/`mayfly`/`maggot` am Windenbach entlasten.
- [x] **Laube (`c_bleak`):** Flache Ufer-/Strömungstiefe (`0,35 m`) auf `70:88`, `86:103`, `88:106` für Ehrenfischer-Fänge & Trophies absichern.
- [x] **Erbsen (`peas`) & Ehrenfischer-Trophies:** Fehlbiss-Rate auf Grundmontagen prüfen und alle 10 Ehrenfischer-Arten inkl. `ruffe_n` & `c_bleak` auf ~10–11 % Trophy-Chance absichern.

### Übergreifend (aus AP15-Fehlbiss-Analyse)
- [x] **Gestaffelte Fehlbissrate je Grundmontage (`hook_nibble_rate`):** Einfache Grundmontage (`~10 %`), Paternoster (`~8 %`), Schlaufenmontage (`~6 %`), Method Feeder (`~5 %`), Haarmontage/Snowman/Pop-Up (`~4 %`); `peas` & `pb_d_choc` in den Köderregeln vervollständigen, um `0`-Fisch-Blocks zu beseitigen.

### Elk Lake / Älgsjön (`level_019_american_pond`)
- [x] **Bootsticket (`boatstation_19` / `ticket_boat_losinoe_120`):** Preis von `660 S.` auf `10–15 S.` (Anfängersee-Niveau) senken.
- [x] **Krebsfleisch (`crawfish_meat`):** Köderregel-Block (`335/335` Fehlbisse) am Elk Lake für Welse & Barsche freigeben.
- [x] **Amerikanischer Maifisch (`g_shad`) & Alligatorhecht (`agar`):** `g_shad` auf `118:92`/`92:88` inkl. Trophy-Chance (`9,9 %` vorhanden, aber `0,00 %` Fanganteil im freien Mix) für Ehrenfischer (17/17) absichern; `agar` (`0,00 %` Fanganteil / `0 %` Trophy) & `sgar` (`0,00 %` / `0 %` Trophy) sowie `walleye` (Trophy-Grenze auf Naturködern) prüfen.

### Belaja (`level_010_belaya`)
- [x] **BEL-01 – Laube (`c_bleak`, Ehrenfischer-Pflicht):** `21` Fänge, aber **`0` Trophies** (auch `0,00 %` Trophy im `1.000`-Roll-Audit mit nur `2/1000` Treffern) – Trophy-Quote auf ~`8–11 %` und flache Ufer-Spotgewichtung (`68:53`, `71:52`) für Ehrenfischer (`10/10`) anheben.
- [x] **BEL-02 – `loc_fish` vs. Ehrenfischer-Whitelist (`c.roach` & `ruffe`):** Beide Ehrenfischer-Pflichtarten fehlen in `loc_fish` für `白河` (`In loc_fish = Nein`) und erscheinen nur über Fallback – explizit in `loc_fish` ergänzen.
- [x] **BEL-03 – Spot-Zielfisch-Verdrängung (Äsche `a_grayling` & Quappe `burbot`):** `a_grayling` erreicht an ihren eigenen Spots (`72:40`, `72:60`, `72:61`, `73:57`, `74:46`, `75:51`, `76:55`) nur `0,0–0,9 %` Trefferquote (verdrängt durch `perch`/`s.orfe`); `burbot` an `68:38`, `69:44`, `74:39`, `Loch_71_41` nur `0,0–1,0 %` – `spot_fish`-Gewichtung nachschärfen.
- [x] **BEL-04 – Taimen (`taimen`) & Wels (`w_catfish`):** `taimen` mit `105` Fängen (`11/1000` Audit) und `0` Trophies prüfen; `levelGiftTable` für Spezialisten (`Pose`/`Grund`/`Spin`) strikt filtern.

### Alter Festungssee (`level_004_torfyanoe_ozero`)
- [x] **OST-01 – Ostrog Felchen (`sig_ostr`):** Komplett **`0` Fänge** bei `6.400` Würfen UND **`0/1000` im 1.000-Roll-Audit** (auch am tiefen Loch `09:50`, `4,0 m`) – `loc_fish`/`fishing_bait_rules_strict.json`/Tiefenfenster prüfen und auf `09:50` (`3–4 m`) über Insekten/Larven freischalten.
- [x] **OST-02 – Schwarzer Amur (`b_carp`, Ehrenfischer-Pflicht):** Nur `11` Fänge und **`0` Trophies** (`0/1000` Audit, `0,0 %` Zielfisch an `16:56`, `21:67`, `32:38`) – blockiert den Ehrenfischer (`14/14`); Spot-Gewichtung & Trophy-Rate (~`8–10 %`) auf Mais/Muschel/Boilie anheben.
- [x] **OST-03 – Aal (`eel`) & Quappe (`burbot`) Spot-Trefferquote:** An den Zielspots `27:28` (`1,0 %`), `31:24` (`0,0 %`) und `52:32` (`1,0 %`) durch `perch`/`c.roach`/`carp` verdrängt – Nacht-/Grundgewichtung an diesen Spots erhöhen.
- [x] **OST-04 – `loc_fish` vs. Ehrenfischer-Whitelist (`c.roach` & `crucian`):** Beide Ehrenfischer-Pflichtarten fehlen in `loc_fish` für `旧奥斯特罗格湖` (`In loc_fish = Nein`) – sauber in `loc_fish` eintragen.

### Übergreifend L16–L32 (Systemische Befunde aus allen 12 Gewässern)
- [x] **SYS-01 – Boilie `pb_d_choc` Komplett-Blockade:** Auf allen Karpfengewässern (`Bärensee`, `Bernsteinsee`, `Kupfersee` + `Moskitosee`) `0 %` Fänge / `100 %` Fehlbisse → in `fishing_bait_rules_strict.json` für Karpfen/Graskarpfen/Schleie/Barbe freigeben.
- [x] **SYS-02 – Einheitlicher 660-S.-Bootsticket-Bug (`ticket_boat_*_120`):** Auf allen `8` befahrbaren Gewässern (`Kuori`, `Wolchow`, `Donez`, `Sura`, `Ladogasee`, `Ladoga-Archipel`, `Achtuba`, `Untere Tunguska`) kostet das 5-Tage-Ticket pauschal `660,00 S.` (`5.280 S.` / 40 Tage) → gestaffelt auf realistische `15–50 S.` senken.
- [x] **SYS-03 – Levelgeschenke (`levelGiftTable`):** Spezialisten (`Pose`/`Grund`/`Spin`) erhalten weiterhin artfremde Sets → nach Spezialisierung filtern.

### Kuori (`level_003_viiveri_lake`)
- [x] **KUO-01 – Kuori Felchen (`sig_kuor`):** `12` Fänge, `0` Trophies (`1/1000` Audit) → Trophy-Rate auf ~`8–11 %` anheben; `6` Ehrenfischer-Arten (`perch`, `s.orfe`, `ruffe`, `bream`, `burbot`, `n.pike`) in `loc_fish` ergänzen; `9` schwache Spots (u. a. `120:84`, `115:86`, `Loch_10m_Nord_105_115`) nachschärfen.

### Bärensee (`level_007_grass_lake`)
- [x] **BAE-01 – Schwarzer Amur (`b_carp`) & Laube (`c_bleak`):** `27`/`8` Fänge, `0` Trophies → Trophy-Rate anheben; `7` Ehrenfischer-Arten (`tench`, `n_carp`, `carp`, `crucian`, `s.bream`, `m_carp`, `c_bleak`) in `loc_fish` ergänzen; `10` Spots (`Goldschleie` / `b_carp`) nachschärfen.

### Wolchow (`level_005_volhov`)
- [x] **WOL-01 – Zährte (`v_bream`):** `8` Fänge, `0` Trophies → Trophy-Rate anheben; `6` Ehrenfischer-Arten (`bream`, `burbot`, `vendace`, `perch`, `c_nase`, `s.bream`) in `loc_fish` ergänzen; `9` Spots (u. a. `100:95` Zander, `109:90` Lachs, `128:90` Aal) nachschärfen.

### Donez (`level_013_sev_don`)
- [x] **DON-01 – 0 %-Arten & Trophies:** `u_lamprey` & `ch_beluga` (`0/1000` Audit) freischalten; `5` Ehrenfischer-Arten ohne Trophy (`cha_herring`, `shemaya_cha`, `sabrefish`, `vyrezub`, `ruffe_n`) auf ~`8–11 %` Trophy heben; `n.pike` in `loc_fish` ergänzen; `5` schwache Spots nachschärfen.

### Sura (`level_008_sura_river`)
- [x] **SUR-01 – Russischer Stör (`r_sturgeon`):** `0` Fänge (`0/1000` Audit) & `8` fehlende `loc_fish`-Ehrenfischer-Arten (`n.pike`, `b_bream`, `c_nase`, `r_sturgeon`, `s.orfe`, `sterlet`, `sabrefish`, `dace`) ergänzen; Trophy-Raten für `s_carp`, `bh_carp`, `b_bream`, `sabrefish` anheben; `11` Spots nachschärfen.

### Ladogasee (`level_006_ladoga`)
- [x] **LAD-01 – Maränen/Renken/Stör-Blocker:** `8` Arten mit `0` Fängen (`sig_valaam`, `sig_vouksa`, `sig_black`, `sig_o_l`, `l_sturgeon`, `sv_sig`, `sig`, `b_omul`) prüfen/freischalten; `palia_kr`, `ripus`, `e_smelt` Trophy-Raten anheben; `5` Arten in `loc_fish` ergänzen; `11` Spots nachschärfen.

### Bernsteinsee (`level_014_carp_lake`)
- [x] **BER-01 – Aal (`eel`) & Sonderkarpfen-Trophies:** `eel` (`0/1000` Audit) und `n.pike` in `loc_fish` prüfen; `9` seltene Karpfen-Varianten (`carp_albino`, `m_carp_red`, `l_carp_ghost`, `n_carp_ghost`, `m_carp_albino`, `carp_red`, `r_carp_ghost`, `n_carp_albino`, `r_carp_albino`) auf verlässliche Trophy-Raten bringen; `5` Spots nachschärfen.

### Ladoga-Archipel (`level_011_ladoga_02`)
- [x] **ARC-01 – Lachs/Saibling/Renken-Blocker:** `8` Arten mit `0` Fängen (`palia_lud`, `l_salmon`, `sig_valaam`, `sig_o_l`, `l_sturgeon`, `sv_sig`, `sig`, `n.pike`) freischalten; Trophy-Raten für `palia_kr`, `sig_vouksa`, `ripus`, `e_smelt`, `a_grayling` anheben; `4` Arten in `loc_fish` ergänzen; `17` Spots nachschärfen.

### Achtuba (`level_009_ahtuba`)
- [x] **ACH-01 – Stör-/Büffelfisch-/Kaspifisch-Blocker:** `8` Arten mit `0` Fängen (`bl_buffalo`, `kutum`, `beluga`, `st_sturgeon`, `osetr_ship`, `s_carp`, `c_lamprey`, `c_nase`) & `9` Ehrenfischer-Arten ohne Trophy (`p_sturgeon`, `b_herring`, `c_herring`, `w_catfish`, `bh_carp`, `k_salmon`, `sterlet`, `e_bream`, `sabrefish`) beheben; `7` Arten in `loc_fish` ergänzen; `27` Spots nachschärfen.

### Kupfersee (`level_018_moskitnoe`)
- [x] **KUP-01 – Hi Utsuri (`hi_utsri`) & Sonderkarpfen:** `hi_utsri` (`0/1000` Audit) und `frog` (`0` Fänge im Mix) freischalten; `s_freaks` & `o_ogon` Trophy-Raten anheben; `10` Spots nachschärfen.

### Untere Tunguska (`level_015_tunguska`)
- [x] **TUN-01 – Sibirischer Stör/Sterlet & Maränen:** `zs_sturgeon` & `syb_sterlet` (`0/1000` Audit) freischalten; `a_omul`, `a_catfish`, `sig_p` Trophy-Raten anheben; `20` Spots nachschärfen.

### Jama (`level_016_yama`)
- [x] **JAM-01 – Fernöstliches Neunauge (`fe_lamprey`) & Neiva (`neiva`):** `fe_lamprey` (`0/1000` Audit) freischalten; `neiva` (`10` Fänge, `0` Trophies) Trophy-Rate anheben; `15` Spots nachschärfen.

