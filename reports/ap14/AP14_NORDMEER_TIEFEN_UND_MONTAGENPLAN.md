# AP14 – Nordmeer: Tiefenschichten-, Montagen- & Bänke-Analyse (Umsetzungsplan)

**Datum:** 2026-12-31  
**Status:** Reine Analyse & konkreter Umsetzungsplan — **noch keine Code-, DB- oder Balance-Änderungen durchgeführt**.

---

## 1. Abgleich RF4Stats / RF4.info vs. Projekt-Datenbank

### A. Montagen im Nordmeer (RF4-Praxis & Simulator)
Laut RF4Stats / RF4.info und `internal/gameserver/rigmeta.go`:
1. **Alle Meeresmontagen (`rig_type 50..60`) sollen fangen:**
   - `50` Pilker (`rig_MarinePilker`), `51` Meeres-Jig (`rig_MarineLureJig`), `52` Filet-Jig (`rig_MarineFilletJig`), `53` Gigantischer Köder-Jig (`rig_MarineGiganticLureJig`), `54` Gigantischer Fisch-Jig (`rig_MarineGiganticFishJig`), `55` Klassische Meeres-Grundmontage (`rig_MarineBottomClassic`), `56` Rasselblei (`rig_MarineBottomWithRattlingSinker`), `57` Meeres-Paternoster (`rig_MarineBottomPaternoster`), `58` Flying Collar (`rig_MarineBottomWithFlyingColarLure`), `59` Toter Köderfisch (`rig_MarineBottomWithDeadFish`), `60` Meeres-Drop-Shot (`rig_MarineBottomDropShot`).
2. **Jig-Montagen (`rig_type 6..11, 20, 35`) mit Gummifischen / Gummiködern (`softplastic_*`):**
   - Sollen im Nordmeer ebenfalls fangen (entspricht den leichteren bis mittleren Bänken für Dorsch, Köhler, Pollack, Seewolf, Plattfische, Rotbarsch).
   - **Aktuelle Lücke:** In `fishing_bait_rules.txt` fehlt bei `20` der `56` Nordmeer-Arten `软饵类`, und die Süßwasser-Jig-Pfade (`rigTypeLureFamily`) nutzen aktuell noch `lureLayerFullScaleM = 5.0 m`.
3. **Süßwasser-Blinker, -Spinner und -Wobbler (`rig_type 5`, `22` usw.):**
   - Bleiben im Nordmeer weiterhin **gesperrt / nicht fangfähig** (realistische Trennung Meer vs. Süßwasser).

---

## 2. Tiefenschichten-Analyse (alle 57 Nordmeer-Arten in 10–15-m-Schritten)

Basierend auf `loc_fish`, `fish_grade_lines`, `fish_ecology` (`layer_min..layer_max`) und RF4-Tiefenbereichen:

### Schicht 1: Oberfläche & flaches Pelagial (`5 – 25 m`)
- **Arten:** `atl_herring` (Hering, `1,0 kg`), `sardina_p` (Sardine, `0,2 kg`), `makrel` (Makrele, `2,8 kg`), `s_saurus` (Makrelenhecht, `0,8 kg`).
- **Verhalten:** Beißen beim Ablassen (`MarineLayer 0.05..0.55`) sowie über den flachen/mittleren Bänken.

### Schicht 2: Obere bis mittlere Bänke (`25 – 55 m`, z. B. 30-, 31-, 34-, 41-, 55-m-Bänke)
- **Arten (`< 250 kg`):**
  - Pelagisch/Mittelwasser: `coalfish` (Köhler, `25 kg`), `pollachius` (Pollack, `14 kg`), `piksha` (Schellfisch, `13 kg`), `merlang` (Wittling, `4 kg`), `poutassou` (Blauer Wittling, `1,2 kg`), `katran` (Dornhai, `10 kg`), `pinagor` (Seehase, `7,5 kg`), `red_fish` (Rotbarsch, `4 kg`), `c_squid` (Kalmar, `2,4 kg`).
  - Grund/Sandbank: `turbot` (Steinbutt, `18 kg`), `sea_kambala` (Scholle, `5,5 kg`), `lh_kambala` (Kliesche, `4 kg`), `hippoglos_p` (Doggerscharbe, `5 kg`), `m_scorpius` (Seeskorpion, `4 kg`), `zoarces_v` (Aalmutter, `1,3 kg`), `m_zubatka` (Gestreifter Seewolf, `22 kg`), `p_zubatka` (Gefleckter Seewolf, `19 kg`), `d_zubatka` (Kleinzahn-Seewolf, `17 kg`), `atl_cod` (Dorsch, `65 kg`), `ambl_r` (Sternrochen, `14 kg`), `ed_crab` (Taschenkrebs, `2,2 kg`), `rk_crab` (Königskrabbe, `9 kg`), Muscheln (`chlamys_isl`, `ostrea_ed`, `mytilus_ed`).

### Schicht 3: Mittlere bis tiefe Bänke & Kanten (`55 – 115 m`, z. B. 55-, 75-, 80-, 100-m-Bänke)
- **Zusätzliche tiefere Arten (`< 250 kg`):**
  - `m_molva` (Leng, `40 kg`), `molva` (Blauleng, `35 kg`), `halibut_b` (Schwarzer Heilbutt, `32 kg`), `halibut_w` (Weißer Heilbutt, `220 kg`), `menek` (Lumb, `24 kg`), `conger` (Meeraal, `75 kg`), `meagre` (Adlerfisch, `90 kg`), `merluza` (Seehecht, `12 kg`), `sebastes_n` (Goldbarsch, `11 kg`), `sebastes_m` (Schnabelbarsch, `7 kg`), `lophius_p` (Seeteufel, `45 kg`), `polyprion` (Wrackbarsch, `75 kg`), `alfonsino` (Kaiserbarsch, `12 kg`), `lamna_n` (Heringshai, `190 kg`), `lampris_g` (Gotteslachs, `200 kg`).

### Schicht 4: Tiefe Löcher & Rinnen (`>= 120 m`, z. B. 120-, 144-, 170-, 180-, 215-m+ Bereiche)
- **Alle 4 Monster-Arten (`>= 250 kg` laut `fish_grade_lines.blue_trophy_g`):**
  1. `cetorhinus_m` (Riesenhai, Trophy `1.300 kg`, Blue `2.500 kg`) — *aktuell in `fishing_bait_rules.txt` noch auf `75/80` statt `>= 120 m`!*
  2. `somniosus_m` (Grönlandhai / Eishai, Trophy `600 kg`, Blue `900 kg`)
  3. `x_gladius` (Schwertfisch, Trophy `300 kg`, Blue `450 kg`)
  4. `thynnus_t` (Blauflossen-Thunfisch, Trophy `250 kg`, Blue `400 kg`)
- **Plus echte Tiefsee-Spezialisten:** `c_anguineus` (Kragenhai, `70 kg`), `himant_g` (Tiefsee-Anglerfisch, `9 kg`), `b_scabbardfish` (Schwarzer Degenfisch, `5,5 kg`), `macrourus_b` (Grenadierfisch, `4 kg`), `chimaera` (Seekatze, `2 kg`), `ambl_h` (Eisrochen, `10 kg`), `lycodes_e` / `lycodes_s` (Wolfsfische).

---

## 3. Konkreter Umsetzungsplan (noch NICHT umgesetzt)

1. **Tiefen- & Trolling-Modell korrigieren (`fishing.go`, `fish_bite_environment.go`, `fish_hunt.go`):**
   - `17/12` (`st.DepthCM`) und `14/7 f1` (`LureDepthCM`) in ein einheitliches Meter-Modell bringen, sodass eingestellte Tiefen (`5, 12, 20, 35, 70, 80 m`) unabhängig von einer starren `5 m`-Vollskala (`lureLayerFullScaleM`) in `10–15-m`-Schichten korrekt gegen die echte Kartentiefe (`seaGuideSpotForPoint`) ausgewertet werden.
   - `fishSpotEnvironmentFor` im Nordmeer auf reale Seekartentiefe (`seaGuideSpotForPoint`) statt Zufalls-Hash (`18 + h*210 m`) umstellen.
2. **Bänke vs. Tiefe Löcher (`>= 250 kg`-Monsterregel):**
   - Alle 4 Monsterarten (`cetorhinus_m`, `somniosus_m`, `x_gladius`, `thynnus_t`, `>= 250 kg`) auf flachen/mittleren Bänken (`< 120 m`) sperren und gezielt den tiefen Löchern/Bänken **`>= 120 m`** zuordnen (`fishing_bait_rules` / Tiefen-Gate).
   - Auf allen regulären Bänken (`30, 31, 34, 41, 55, 75, 80 m` usw.) alle passenden Nicht-Monster-Arten (`< 250 kg`) sauber freigeben, abgestuft nach ihren realen Tiefenschichten (`5–25 m`, `25–55 m`, `55–115 m`).
3. **Montagen & Köder im Nordmeer freischalten:**
   - Alle **Meeresmontagen (`50..60`)** sowie **Jig-Montagen (`6..11, 20, 35`) mit Gummifischen/Gummiködern (`softplastic_*`)** auf allen regulären Bank-Arten als fangfähig zulassen.
   - **Süßwasser-Blinker, -Spinner und -Wobbler** (`rig_type 5, 22` ohne Gummiköder) im Nordmeer weiterhin realistisch ausschließen.
   - `marineLayerBiteProbability` (`marine_layer.go:88`) für Mehrhaken-/Mittelwasser-Montagen entschärfen, damit keine 10-Minuten-Nullrunden durch `1 / baitCount` entstehen.
4. **Verifikation nach Freigabe:**
   - Matrixtest über alle Tiefenschichten (`5, 12, 20, 35, 50, 80, 120, 170 m`), alle Bänke (`30..80 m` vs. `120+ m`), alle Meeresmontagen (`50..60`), Jig+Gummifisch (`6..11`) vs. gesperrte Süßwasser-Wobbler/Spinner, inkl. Nachweis `0` Monster `>= 250 kg` auf Bänken `< 120 m`.
