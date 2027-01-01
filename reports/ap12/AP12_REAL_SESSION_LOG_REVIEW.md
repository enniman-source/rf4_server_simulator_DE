# AP12-10 – Realsession- und Logdatei-Analyse (`uid=1001009`, `player`)

**Untersuchungszeitraum:** `2026-12-30T18:55:35+01:00` bis `2026-12-30T19:31:13+01:00` (Europe/Berlin, UTC+1)  
**Datenbasis (ausschließlich lesend):** `logs/gateway.log`, `logs/gameserver.log`, `logs/admin.log`, `data/rf4server.db`  
**Keine Änderungen** an Quellcode, Datenbanken, Fangwahrscheinlichkeiten, Köderregeln, Spots oder Inventar vorgenommen.

---

## 1. Identifizierter Spieler & Launcher-Sichtbarkeit

- **Charaktername (`profile.name`):** `player`
- **Angezeigtes Level (`profile.level`):** `12` (`xp = 70606`, `silver = 53362` Cents = `533.62` Silber, `gold = 24412` Cents, `membership = 2`)
- **Tatsächliche UID:** `1001009`
- **Spielsession:** Gateway/Gameserver `sid = 2` (`18:55:35.014+01:00` Login → `19:31:03.395+01:00` Disconnect, `reason=gateway_close`)
- **Warum `player` in der Launcher-Charakterauswahl fehlte:**  
  In `cmd/launcher/admin_control.go` (Z. 605–611) lädt die Charakterliste (`FROM gw_account a LEFT JOIN profile p ON p.uid = a.userid`) ausgehend von `gw_account`. Für `userid = 1001009` existiert in `gw_account` **kein Eintrag** (`gw_account: None`), während `profile`, `item`, `catch_log`, `launcher_points` (`281` Pkt.), `launcher_daily_quests`, `launcher_weekly_quests` und `launcher_login_bonus` vollständig für `uid = 1001009` vorhanden sind. Dadurch tauchte `player` in `ListPlayers` (`FROM profile p`) auf, fehlte aber in der `gw_account`-basierten Charakterauswahl.

---

## 2. Zeitraum, Logquellen & Protokollierungslücken

| Quelle | Zeitraum (Europe/Berlin) | Inhalt / Befund |
|---|---|---|
| `logs/gateway.log` | `18:55:35.014` – `19:31:03.395` | Login (`userid=1001009`, `region=DE`, `locale=de-DE`), Hermes-Handshake, Tunnel, Session-Close (`sid=2`). Tokens/IDs wurden nicht gespeichert. |
| `logs/gameserver.log` | `18:55:35.029` – `19:31:13.119` | `976` Logzeilen für `sid=2`: Spawn (`level_002_kirzah_river`), Travel (`18:55:55.551` nach `level_001_lake` / `loc1_01`), Rutenwechsel, `71` Würfe (`14/2`), `64` `14/14 fish push`, `55` `14/11 fish hooked`, `3` Drill-Aussteiger (`14/12`), `9` unhooked Abgänge, `1` `9/3 挖饵` (`muckworm x1`), `20/1`/`20/2` Fischmarkt (`43` Fische für `11561` Cents = `115.61` Silber verkauft). |
| `logs/admin.log` | `16:29:18` | Nur Startmeldungen der Admin-Konsole. |
| `data/rf4server.db` | `ts >= 1798653000` (`19:00:05`–`19:26:10`) | `51` gelandete Fänge in `catch_log` (`id 1508..1558`), `item`/`rig`/`rod_setting`, `fish_paint`, `fish_water_mask`, `hook_bite_profile`. |

**Nicht protokolliert (ausdrücklich dokumentiert):**
- **Keine Launcher-HTTP-/Spot-Finder-Access-Logs** auf der Festplatte (`cmd/launcher/main.go` schreibt bei `/api/spots/featured`, `/api/spots/water`, `/api/spots/map` kein Logfile). Welcher konkrete Spot im UI angeklickt wurde, ist daher aus den Server-Logs nicht direkt ablesbar, sondern nur über die tatsächlichen Spieler- und Wurfkoordinaten (`62:86`–`63:87`) mit den aktiven `fish_paint`-Spots abzugleichen.
- **Keine Schnur-/Vorfach-Metadaten in `cast distance calc`** bei Stippruten (`line_diameter_mm=0`, `line_length_m=0`, `bait_item=""`), da Stippruten keine Rolle (`reel=""`) besitzen und die Montagenkomponenten in `fields_json` der Rute liegen.
- **Verbleib der 8-Fisch-Differenz** zwischen `51` `catch_log`-Einträgen (`source='keep'`) und `43` verkauften Fischen (`20/2`, `keepnet_items = 0`): Im `gameserver.log` wird manuelles Freilassen aus dem Setzkescher oder Köderherstellung nicht separat protokolliert.

---

## 3. Spot Finder vs. tatsächliche Position & Tiefen

- **Gewässer:** `Moskitosee` (`level_001_lake` / `克马羚诺也湖`, Szene `loc1_04`).
- **Tatsächliche Spielerposition (`catch_log.stand_x`, `stand_z`):**
  - Hauptsächlich `x = 312.07–313.95`, `z = 432.24–437.05` (**HUD `62:86` – `63:87`**).
  - Zwei frühe Fänge (`id 1509`, `1510`) weisen `stand_x = 279.08, stand_z = 468.49` (`56:94`) bzw. `245.18, 465.22` (`49:93`) auf, während `cast water check` für alle `71` Würfe bei `x = 311.95–312.97`, `z = 432.08–433.26` (**HUD `62:86` – `63:87`**) lag.
- **Passende aktive Spot-Finder-Spots am selben Ort (`fish_paint`, alle `radius = 12.0 m`):**
  - **Güster (`s.bream`):** Stand `61:88` (`305, 440`) → Ziel `62:86` (`310.9, 429.9`), `12 m` Clip, Distanz zum Spielerwurf: **`2.37 m`**.
  - **Rotauge (`c.roach`):** Stand `63:87` (`315, 435`) → Ziel `63:86` (`314.1, 429.1`), `6 m` Clip, Distanz: **`3.58 m`** (sowie weitere `c.roach`-Spots bei `63:86`→`62:85` in `6.93 m` und `62:87`→`62:85` in `7.23 m`).
  - **Flussbarsch (`perch`):** Stand `61:88` (`305, 440`) → Ziel `63:86` (`316.0, 428.0`), `16 m` Clip, Distanz: **`5.66 m`**.
  - **Frosch (`frog`):** Stand `63:87` (`315, 435`) → Ziel `63:84` (`312.7, 420.2`), `15 m` Clip, Distanz: **`11.82 m`**.
- **Tiefen- und Wurfweiten-Check (`requested_m = 4.65 – 7.51 m` bei `max_m = 10.19 m`):**
  - **Karten-/Sondentiefe (`fish_water_mask`):** Im Zielbereich `gx=38..39, gz=53..54` liegt die Wassertiefe bei **`1.0 – 2.0 m`** (weiter draußen bei `gz=51..52` `2.0 – 3.0 m`).
  - **Spot-Finder `zone_pref_depth`:** `2.0 m` (`c.roach`, `s.bream`, `perch`) bzw. `1.0 m` (`frog`).
  - **Montagetiefe (`fields_json` / `17/12`):** **`0.99 m` bis `1.00 m`** (`99–100 cm`). Bei einer Wassertiefe von `1.0–2.0 m` am Ufer ist eine Posen-Tiefe von `0.99–1.00 m` fachlich stimmig (Mittelwasser bis knapp über Grund).
  - **Technischer Hinweis im Log:** `cast water check` meldete `hasData=false near=false` für `loc=loc1_04` (Szenen-Key statt chinesischem `克马羚诺也湖`), und `bite landing` meldete `zone=无` (bezieht sich nur auf die alte `fish_zone`-Tabelle, nicht auf `fish_paint`). Die `fish_paint`-Spotgewichtung hat im Hintergrund trotzdem gegriffen.

---

## 4. Verwendete Angeltechnik, Montage & Ausrüstung (rekonstruiert aus `item` / `fields_json` & Logs)

Der Spieler angelte mit **3 Stippruten** (`rig_type = 1`, `rig_FloatSimple` / Feststellpose, keine Rolle, `skill_cat = 1`, Mastery `10.3%`→`16.0` Punkte laut `skill`-Tabelle):

1. **Rute `67770e15` (`tele_10112_5` – Kama Comfort Telescopic 5):** `5.0 m`, WG `1.0–50.0 g`, Tragkraft `5.59 kg`, Pose `bob_25003` (`0.95 g`), Haken `clas_20045` (`Syberia CHK101` Gr. `14` / internal `8`, `7.98 kg`, Qualität `25`), eingestellte Tiefe `100 cm`, aktueller Köder in DB: `scolytinae` (Borkenkäferlarve).
2. **Rute `f149d283` (`tele_10049_WS20` – Express Fishing Walrus 6m):** `6.0 m`, WG `3.0–20.0 g`, Tragkraft `7.48 kg`, Pose `bob_25003`, Haken `clas_20045` (Gr. `14`, `7.98 kg`), eingestellte Tiefe `100 cm`, aktueller Köder in DB: `cheese_cube` (Käsewürfel).
3. **Rute `bbd73962` (`tele_10049_WS20` – Express Fishing Walrus 6m):** `6.0 m`, WG `3.0–20.0 g`, Tragkraft `7.48 kg`, Pose `bob_25164`, Haken `orig_20008_14` (`Express Fishing Stinger` Gr. `14`, `3.99 kg`, Qualität `15`), Tiefe `99 cm` (gesetzt um `19:00:10`), aktueller Köder in DB: `porridge_pearl_barley` (Perlgraupenbrei).

Im Verlauf der Session wurden außerdem kurzzeitig `worm_01` (2 Würfe), `dough_honey` (2 Würfe) und `dough_sweet` (1 Wurf) verwendet. Schnur und Vorfach sind in den `rig_items` der Stippruten nicht als eigene `slot=11`-Einträge im Cast-Log sichtbar (daher dort `0`).

---

## 5. Tatsächliche Fänge & Session-Statistik

Aus `logs/gameserver.log` + `catch_log` (100% 1:1 gematcht, siehe [AP12_REAL_SESSION_CASTS.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_CASTS.csv) und [AP12_REAL_SESSION_CATCHES.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_CATCHES.csv)):

- **Würfe (`14/2 cast request`):** `71`
- **Würfe ohne Biss:** `8` (`11.3%`)
- **Bisse (`14/14 fish push` auf Würfe):** `63` (`88.7%` Bissrate; zzgl. 1 Re-Push nach `嘬饵未中钩` = `64` Logzeilen)
- **Abgegangen ohne Anhieb (`14/12 unhooked`):** `9`
- **Gehakte Fische (`14/11 fish hooked`):** `54` (`76.1%` der Würfe, `85.7%` der Bisse)
- **Aussteiger im Drill (`14/12 搏鱼脱钩`):** `3`
- **Gelandete Fische (`catch_log`):** **`51`** (**`71.8%` Fangquote pro Wurf**, **`81.0%` pro Biss**)
- **Durchschnittsgewicht:** **`446.6 g`** · **Maximalgewicht:** **`1.928 g`** (Schuppenkarpfen)
- **Gesamt-XP aus Fängen:** **`21.213 XP`** · **Fischmarkt-Erlös (`20/2`, 43 Fische):** **`115.61` Silber**
- **Grade-Verteilung:** `37x Grade 2` (Chat-Fisch), `14x Grade 1` (Normal), **`0x Trophy` (Grade 3)**, **`0x Super-Trophy` (Grade 4)**.

**Artenvielfalt (10 Arten bei 51 Fängen):**
- `c.roach` (Rotauge): **19**
- `s.bream` (Güster): **15**
- `s.orfe` (Aland): **5**
- `c.carp` (Giebel): **4**
- `ruffe` (Kaulbarsch): **2**
- `bream` (Brasse): **2**
- `carp` (Schuppenkarpfen): **1** (`1.928 g`)
- `crucian` (Karausche): **1** (`1.247 g`)
- `c_bleak` (Ukelei): **1**
- `e.chub` (Döbel): **1**

**Top-5 Fänge:** `carp` (`1.928 g`, `dough_sweet`), `crucian` (`1.247 g`, `scolytinae`), `s.orfe` (`1.132 g`, `porridge_pearl_barley`), `c.carp` (`961 g`, `scolytinae`), `c.roach` (`945 g`, `cheese_cube`).

---

## 6. Spot- und Fischbewertung

- **Zielfische & Köder:** Vollständige Übereinstimmung — Rotauge (`19x`) und Güster (`15x`) bildeten `66.7%` aller Fänge direkt an ihren Spot-Finder-Koordinaten (`62:86`–`63:87`). `scolytinae` (`16` Fänge), `cheese_cube` (`16` Fänge) und `porridge_pearl_barley` (`16` Fänge) funktionierten durchweg mit `score=1 tier=good`.
- **Erwartete, aber nicht gefangene Arten:** `perch` (Flussbarsch) und `frog` (Frosch) lagen zwar im `12 m`-Radius, wurden aber mit den gewählten Friedfischködern (`Perlgraupe`, `Käse`, `Borkenkäfer`) nicht gefangen — fachlich plausibel.
- **Erreichbarkeit & Tiefe:** Spot `62:86`–`63:87` war problemlos zu Fuß erreichbar; die Wurfweite (`4.65–7.51 m`) und Posen-Tiefe (`0.99–1.00 m` bei `1.0–2.0 m` Wassertiefe) passten exakt zur Stipprute.
- **Nachgewiesene Auffälligkeit (kein Fangfehler, aber Diagnosefund):** `cast water check` prüft gegen den Szenen-Key `loc1_04` statt `克马羚诺也湖` (`hasData=false`), und `bite landing` loggt `zone=无` für leere `fish_zone`-Einträge.

---

## 7. Haken, Schnur & Trophy-Chancen

- Beide Haken (`clas_20045` und `orig_20008_14`) haben Größe `14` (internal `size=8`), `length_mm=3.70`, `solid_scale_bp=10000`, `hold_scale_bp=10000` (`hook_bite_profile`) und passen sehr gut zu Rotauge, Güster, Aland und Giebel.
- Für die `51` gelandeten Fische (`max 1.928 g`) gab es keine Überlastung (`3.99 kg` bzw. `7.98 kg` Hakentragkraft), und `37/51` Fische (`72.5%`) erreichten `Grade 2` (Chat-Größe).
- **Trophy-Einordnung:** `0` Trophies in `51` Fängen einer 30-Minuten-Session ist statistisch unauffällig und kein Fehlernachweis; zudem fehlen im Cast-Log die realen Schnurdurchmesserwerte (`line_diameter_mm=0`), sodass ein möglicher Schnureinfluss aus dieser Session nicht isoliert ableitbar ist (hierfür sind kontrollierte Vergleichstests nötig).

---

## 8. Bewertung der Fangmethode (Level 12, Stippe)

Für einen Level-12-Spieler am Moskitosee (`62:86`–`63:87`) ist die Kombination aus 3 Stippruten (`5–6 m`), Feststellpose (`99–100 cm`), Haken Gr. `14` und Perlgraupe/Käse/Borkenkäferlarve **sehr einsteigerfreundlich, realistisch und hochproduktiv** (`71.8%` Landequote, `21.213 XP`, `115.61` Silber in ~26 Minuten reiner Angelzeit).

---

## 9. Abschließende 10-Punkte-Bewertung

1. **Passender Spot?** Ja — `62:86`–`63:87` deckt aktive `c.roach`- und `s.bream`-Spots (`2.37–3.58 m` zum Spotzentrum) exakt ab.
2. **Spot erreichbar?** Ja — alle `71` Würfe erreichten mit `4.65–7.51 m` Wurfweite das Uferwasser problemlos.
3. **Tiefen- und Clipangaben korrekt?** Ja — `1.0–2.0 m` Wassertiefe laut `fish_water_mask`, `6–12 m` Clip im Spot Finder, `0.99–1.00 m` Posen-Tiefe beim Angler.
4. **Empfohlener Köder funktioniert?** Ja — `scolytinae`, `cheese_cube` und `porridge_pearl_barley` lieferten je `16` Fänge.
5. **Fänge entsprachen den Zielfischen?** Ja — `c.roach` (`19`) und `s.bream` (`15`) dominierten deutlich.
6. **Angeltechnik sinnvoll?** Ja — 3-Ruten-Stippangeln am Ufer ist für Spot und Level ideal.
7. **Ausrüstung passend?** Ja — Haken Gr. `14` und `5.59–7.48 kg` Ruten waren ausgewogen.
8. **Hinweise auf Haken-/Schnurfehler?** Keine funktionalen Fehler im Fangablauf; lediglich im Log fehlt bei Stippruten `line_diameter_mm` (`0`).
9. **Fehlende Daten/Funktionen:** (a) `uid=1001009` (`player`) fehlt in `gw_account`, weshalb der Charakter in der `gw_account`-basierten Launcher-Auswahl nicht erschien; (b) keine Launcher-HTTP-Logs für Spot-Finder-Aufrufe; (c) `cast water check` meldet `hasData=false` auf Szenen-Key `loc1_04`; (d) keine Logzeile beim Entnehmen/Freilassen aus dem Setzkescher (8-Fisch-Differenz zu `20/2`).
10. **Empfohlene spätere Verbesserungen:**
    - `gw_account`-Sync bzw. Fallback auf `profile` für Bestandscharaktere wie `uid=1001009` prüfen.
    - `cast water check` auf den aufgelösten `statLoc` (`克马羚诺也湖`) prüfen lassen, damit `hasData=true` korrekt geloggt wird.
    - Optionales kompaktes Access-Log für `/api/spots/*` im Launcher und Logging der Stippschnur-Parameter in `cast distance calc`.

---

## Exportierte Dateien

- [AP12_REAL_SESSION_LOG_REVIEW.md](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_LOG_REVIEW.md)
- [AP12_REAL_SESSION_CASTS.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_CASTS.csv) (`71` Würfe)
- [AP12_REAL_SESSION_CATCHES.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_CATCHES.csv) (`51` Fänge)
- [AP12_REAL_SESSION_GEAR.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_GEAR.csv) (`3` Ruten/Montagen)
- [AP12_REAL_SESSION_SPOT_COMPARISON.csv](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap12/AP12_REAL_SESSION_SPOT_COMPARISON.csv) (Spot-Finder-Abgleich)
