# AP15 – Verbindliche Testanweisung, Testumgebungs-To-Do & Auswertungsstandard (L1 → L34)

**Status:** Verbindliche Arbeitsgrundlage für alle AP15-Gewässertests (ab sofort, inklusive vollständiger Wiederholung von Belaja und Alter Festungssee)  
**Gültigkeitsbereich:** Alle 18 Gewässer des `rf4_server_simulator` von Level 1 (Moskitosee / Windenbach) bis Level 34 (Nordmeer)  
**Ziel:** Lückenlose Aufdeckung von Systemfehlern, fehlenden Fischarten, falschem Beißverhalten, fehlerhaften Spots/Tiefen, Köder-/Montage-Blockaden, Wirtschafts-/Shop-Lücken, Geschenk-/Level-Problemen und Café-/Trophäen-Fehlern – unter 100 % realen Bedingungen in einer isolierten Sandbox.

---

## 1. Unverrückbare Grundregeln (Null-Toleranz-Regeln)

1. **Strikte Sandbox-Isolation (Live-Schutz):**
   - Jeder Test läuft ausschließlich in einer frischen, isolierten Temp-SQLite-Datenbank (`t.TempDir()`).
   - **Keine Änderungen** an produktiven Spieldateien (`internal/...`), an `data/rf4server.db` oder an `server_data/static.sqlite3` während der AP15-Testphase.
   - Alle gefundenen Fehler und Korrekturen werden ausschließlich in der zentralen To-Do-Liste (`reports/ap15/AP15_TODO_LISTE_18_GEWAESSER.md`, Abschnitt `AP15-Final`) gesammelt und erst ganz zum Schluss nach Freigabe in einem geordneten Schritt produktiv umgesetzt.
   - **Ausnahme „Sandbox-Gegenprobe (V2)“:** Wenn in einem Gewässer ein kritischer Fehler gefunden wird (z. B. 0 %-Fisch, fehlender Köder, kaputter Spot, Ehrenfischer unmöglich), darf eine **reine Sandbox-Kopie** im Testcode angepasst werden, um die Wirksamkeit des Fixes nachzuweisen – niemals die Produktivdateien.

2. **Verbot von Erfindungen & Manipulationen:**
   - **Keine erfundenen Montagen, Köder, Spots, Fische, Preise oder Fangquoten.**
   - **Keine künstlichen XP-, Silber-, Gold- oder Skill-Manipulationen** (außer dem explizit vorgesehenen Level-30-Ehrenfischer-Prüfcharakter).
   - Alle Daten müssen direkt aus den echten Quellen des Simulators stammen:
     - Spots & Zielfische: `spot_def`, `spot_fish`
     - Fischarten & Gewichte: `loc_fish`, `fish_species`
     - Erlaubte Köder & Regeln: `loc_bait`, `fishing_bait_rules.txt`
     - Ehrenfischer-Pflichtarten: `trophyFishWhitelist` (`internal/gameserver/fish_trophy_whitelist.go`)
     - XP-Kurve & Skillpunkte: `levelXPReq`, `levelForXp`, `skillPointsForLevel` (`internal/gameserver/progress.go`)
     - Levelgeschenke: `level_gifts.go`
     - Shop-Preise & Items: `shop_item`
     - Fischmarktpreise & Café-Aufträge: `marketPriceCentsForMap`, `cafeTemplates`
     - Premium-Boni: `premium_perks.go` (Shop `-10 %`, Werkstatt `-10 %`, Fischmarkt `+20 %`, Café `+15 %`)
     - Fehlbiss-Basisrate: `hookVacuousNibbleRate` (`fish_hunt.go`, `4 %`)

3. **Wann ein Test als UNGÜLTIG gilt:**
   - Wenn für ein Gewässer nicht alle vorgesehenen Charaktere (Karriere L1→Ziel + L30 Ehrenfischer, jeweils mit/ohne Premium) gelaufen sind.
   - Wenn mit Ködern geangelt wurde, die auf dem Gewässer fachlich keinen Zielfisch haben (z. B. `corn` auf einem reinen Bass-/Wels-See).
   - Wenn Boot / Schleppangeln auf einem befahrbaren Gewässer (`boatstation_*` vorhanden) ausgelassen wurde.
   - Wenn die Auswertung unvollständig ist oder **keine konkrete Fehlerursachen-Analyse + expliziten Verbesserungsvorschläge („Was müssen wir verbessern?“)** enthält.

---

## 2. Testumgebungs-To-Do (Pflichtablauf vor und während jedes Gewässertests)

Jeder Gewässertest wird exakt nach dieser Checkliste aufgebaut und abgearbeitet:

### Phase A – Bestandsaufnahme & Vorbereitung (Sandbox)
- [ ] **A1. Gewässerdaten aus DB laden:** `map_id`, Level-Freischaltung, `IsBoatable` (`boatstation_*`), alle `loc_fish`-Arten (inkl. Gewichts-/Trophy-/Super-Trophy-Schwellen), alle `spot_def` + `spot_fish`, alle tiefen Löcher.
- [ ] **A2. Ehrenfischer-Abgleich:** Alle Pflichtarten aus `trophyFishWhitelist[map]` auflisten und gegen `loc_fish` abgleichen (fehlt eine Pflichtart im `loc_fish`? Liegt eine `trophy_chance` oder `rarity` bei `0`?).
- [ ] **A3. Reale Köderliste prüfen:** Nur Köder aus `loc_bait` / `fishing_bait_rules.txt` selektieren, die zu den Zielfischen des Gewässers passen.
- [ ] **A4. Shop- & Ausrüstungscheck:** Prüfen, ob für das Freischalt-Level des Gewässers passende Ruten, Rollen, Schnüre, Vorfächer, Haken, Kunstköder und Bootstickets real im `shop_item` kaufbar sind.

### Phase B – Realer Karriere-Durchlauf (8 Charaktere: L1 → Ziel-Level)
- [ ] **B1. 8 frische Level-1-Charaktere anlegen:**
  - `Pose_OhnePrem`, `Pose_MitPrem`
  - `Grund_OhnePrem`, `Grund_MitPrem`
  - `Spin_OhnePrem`, `Spin_MitPrem`
  - `Allround_OhnePrem`, `Allround_MitPrem`
- [ ] **B2. Echter Aufstieg von Startgewässern (Moskitosee / Windenbach):**
  - Jeder Charakter startet auf Level 1 mit realer Startausrüstung und realem Startsilber.
  - Jeder Charakter angelt Tag für Tag (je `10` Würfe/Tag) mit seiner **strikten Spezialisierung** (keine artfremden Ruten beim Spezialisten!).
  - Nach jedem Tag: Fänge auf dem Fischmarkt verkaufen, passende Café-Aufträge erfüllen, reale XP verbuchen, bei Level-Up echte Levelgeschenke (`level_gifts.go`) gutschreiben.
  - Sobald Silber + Level reichen, im `shop_item` levelgerechte Upgrades kaufen (unter Berücksichtigung von `-10 %` Premium-Rabatt).
  - Durchlaufen werden jeweils alle freigeschalteten Zwischengewässer (z. B. L1 → L12 → L16 → L20 → … → Zielgewässer), bis das Ziel-Level des Testgewässers erreicht ist.
- [ ] **B3. Zielgewässer-Testphase (40 In-Game-Tage):**
  - Auf dem Zielgewässer angelt jeder der 8 Karriere-Charaktere exakt **40 In-Game-Tage** (= `400` Würfe pro Charakter, wenn nicht durch Schnurbruch/Geldmangel blockiert) über **alle Spots** des Gewässers.
  - Alle Einnahmen (Fischmarkt, Café), Ausgaben (Shop, Köder, Reparatur/Verschleiß, Bootstickets), Geschenke, XP, Fehlbisse, Ausschlitzer, Schnurbrüche, Fänge und Trophäen exakt protokollieren.

### Phase C – Level-30-Ehrenfischer- & Vollspektrum-Test (8 Charaktere: L30, 100 % Skills)
- [ ] **C1. 8 Level-30-Charaktere (100 % Skills, High-End-Ruten/-Montagen) anlegen:**
  - Jeweils `Pose`, `Grund`, `Spin`, `Allround` × `OhnePrem` / `MitPrem`.
  - Ausstattung: Hochwertige Ruten/Rollen/Schnüre für das jeweilige Gewässer (Karpfenruten, schwere Feeder, Match-/Bolo-Ruten, hochwertige Spin-/Jig-/Baitcast-Setups).
- [ ] **C2. Zielgerichtete Ehrenfischer- & Spot-Abdeckung (40 In-Game-Tage = 400 Würfe je Charakter):**
  - Alle `spot_fish`-Spots + alle tiefen Löcher + Grundrauschen systematisch beangeln.
  - Alle relevanten Montagen (z. B. Stippe, Feststellpose, Laufpose, Waggler, Bolo, Match / Grund, Paternoster, Schlaufe, Inline, Haar, Method / Spinning, Jig, Texas, Carolina, Dropshot, Jerk, Trolling) testen, soweit auf dem Gewässer sinnvoll und freigeschaltet.

### Phase D – Boot & Schleppangeln (Pflicht bei befahrbaren Gewässern)
- [ ] **D1. Bootsticket-Prüfung:** Auf jedem befahrbaren Gewässer (`IsBoatable: true`) müssen **Spin** und **Allround** (Karriere & L30) reale Bootstickets kaufen (Kosten protokollieren!).
- [ ] **D2. Schleppangeln (Trolling):** Separate Auswertung von `Boot / Schleppangeln` (`onBoat: true`, `lureAction: "trolling"`) gegenüber `Ufer-Spinning` über alle relevanten Kunstköder und Tiefen.

### Phase E – Tiefendiagnose bei Auffälligkeiten (Pflicht bei 0 %-Funden oder >20 % Fehlbissen)
- [ ] **E1. Arten- & Trophäen-Audit (z. B. 1.000 Rolls je Art):**
  - Für jede in `loc_fish` oder `trophyFishWhitelist` gelistete Art prüfen: Ist ein `0`-Ergebnis im 40-Tage-Test bloßes Pech (niedrige Rate) oder ein **echter 0 %-Bug** (fehlender Spot, fehlender Köder, zu enge Zeit-/Tiefen-/Temperatur-Bedingung, fehlender `loc_fish`-Eintrag)?
- [ ] **E2. Externe Gegenprüfung (`RF4Stats`, `RF4.info`) bei Problemarten:**
  - Bei 0 %-Arten oder unplausiblen Köder-/Tiefen-Ergebnissen reale RF4-Daten recherchieren und dokumentieren.
- [ ] **E3. Fehlbiss-, Ausschlitzer- & Schnurbruch-Analyse:**
  - Aufschlüsseln nach Montage, Rute, Haken, Köder, Schnurstärke vs. Fischgewicht und Tageszeit.
- [ ] **E4. Sandbox-Gegenprobe (V2) bei kritischen Blockern:**
  - Falls ein Ehrenfischer-Fisch oder eine Hauptmethode komplett blockiert ist, in einer separaten Sandbox-Gegenprobe verifizieren, welche konkrete Anpassung den Fehler sauber behebt.

---

## 3. Verbindlicher 8-Teile-Auswertungsstandard (Pflicht für jeden Gewässerbericht)

Jeder Gewässerbericht (`reports/ap15/AP15_XX_<GEWAESSER>_BERICHT.md`) **muss** exakt diese 8 Abschnitte plus zugehörige CSV-Dateien enthalten. Fehlt auch nur ein Abschnitt, ist der Bericht unvollständig.

### Abschnitt 0 – Karriere-Verlauf L1 → Ziel-Level (Pflicht ab Lvl > 1)
- Tabelle aller 8 Karriere-Charaktere:
  - Startgewässer, durchlaufene Zwischengewässer, benötigte In-Game-Tage bis zum Ziel-Level, Gesamtwürfe, erreichte XP, Level bei Eintritt ins Zielgewässer.
  - Erhaltene Levelgeschenke (inkl. Bewertung: nützlich / unbrauchbar / doppelt).
  - Verdientes Silber (Fischmarkt + Café), ausgegebenes Silber (Shop-Upgrades, Köder, Tickets), Netto-Silber beim Erreichen des Zielgewässers.
  - Klare Benennung von Progressions-Engpässen (z. B. fehlendes Silber für benötigte Rute/Rolle, unpassende Levelgeschenke).

### Abschnitt 1 – Gesamtübersicht der 16 Charaktere (Wirtschaft & Fangerfolg auf dem Zielgewässer)
- Vollständige Tabelle aller 16 Charaktere (8 Karriere + 8 L30, jeweils Ohne vs. Mit Premium):
  - `Charakter`, `Typ`, `Level`, `Premium`, `Würfe`, `Bisse`, `Fehlbisse (%)`, `Ausschlitzer (%)`, `Schnurbrüche`, `Gelandet`, `Arten`, `Trophies`, `Super-Trophies`, `Fischmarkt-Silber`, `Café-Silber`, `Ausgaben (Köder/Tickets/Gear)`, `Netto-Gewinn`, `XP/Tag`.
- Expliziter Vergleich **Ohne Premium vs. Mit Premium** (Fischmarkt `+20 %`, Café `+15 %`, Shop `-10 %`, Bootsticket-Auswirkung).

### Abschnitt 2 – Einzelauswertung je Angelart (Spezialisierungen im Detail)
- **2.1 Posenangler (Stippe / Feststell / Laufpose / Waggler / Bolo / Match):**
  - Verwendete Ruten, Rollen, Schnüre, Posen, Haken, Tiefen, Montagen.
  - Tabelle pro Setup/Montage: `Versuche`, `Fehlbisse`, `Ausschlitzer`, `Schnurbrüche`, `Gelandet`, `Trophies`, `Ø Gewicht`, `Silber`.
- **2.2 Grundangler (Grund / Paternoster / Schlaufe / Inline / Haar / Method / Karpfen):**
  - Gleiche Detailtabelle je Setup/Montage.
- **2.3 Spinnangler (Spinner / Blinker / Wobbler / Jig / Texas / Carolina / Dropshot / Jerk / Trolling):**
  - Gleiche Detailtabelle je Setup/Montage (Ufer vs. Boot getrennt).
- **2.4 Allrounder (Kombination aller 3 Methoden):**
  - Gleiche Detailtabelle je Methode & Setup.

### Abschnitt 3 – Boot & Schleppangeln vs. Uferangeln
- Auf befahrbaren Gewässern:
  - Ticketpreise & Rentabilität (Ticketkosten vs. Fang-Silber).
  - Vergleich `Boot/Trolling` vs. `Ufer-Spinning` (Bisse, Arten, Ø Gewicht, Trophies, Fehlbisse, Schnurbrüche).
- Auf nicht befahrbaren Gewässern: expliziter Vermerk `Nicht befahrbar (kein boatstation_*-Eintrag)`.

### Abschnitt 4 – Ehrenfischer-Prüfung & Arten-/Trophäen-Audit
- Vollständige Tabelle **aller** Pflichtarten aus `trophyFishWhitelist[map]` UND aller übrigen `loc_fish`-Arten:
  - `Art-ID`, `Deutscher Name`, `Pflicht für Ehrenfischer?`, `Vorkommen in loc_fish?`, `Gelandet (Karriere)`, `Gelandet (L30)`, `Trophies (Gesamt)`, `Super-Trophies`, `Gemessene Trophy-Quote (1.000-Roll-Audit bei Bedarf)`, `Top-Köder`, `Top-Spot`, `Status (✅ Machbar / ⚠️ Selten / ❌ Blockiert / 0 %)`.
- Klare Aussage: **Ist der Ehrenfischer auf diesem Gewässer aktuell vollständig erreichbar? Wenn nein: welche Art(en) blockieren ihn und warum?**

### Abschnitt 5 – Köder- & Montage-Matrix (Fisch × Köder & Fehlbiss-Analyse)
- Tabelle aller getesteten Köder auf dem Zielgewässer:
  - `Köder`, `Methode`, `Würfe`, `Gelandet`, `Fangquote (%)`, `Fehlbisse (%)`, `Ausschlitzer (%)`, `Top-3-Zielfische`, `Trophies`, `Bewertung (Funktioniert / Tot / Zu hohe Fehlbissrate)`.
- Benennung aller Köder, die laut RF4-Erwartung fangen müssten, im Simulator aber `0 %` liefern.

### Abschnitt 6 – Spot- & Tiefenprüfung (Alle Spots + Tiefe Löcher + Grundrauschen)
- Tabelle über **jeden einzelnen Spot** in `spot_def`/`spot_fish` + `Tiefe Löcher` + `Grundrauschen`:
  - `Spot-ID`, `Koordinaten`, `Empfohlener Zielfisch / Methode`, `Würfe`, `Gelandet`, `Zielfisch-Trefferquote (%)`, `Beifang-Arten`, `Trophies`, `Status (✅ / ⚠️ / ❌)`.
- Prüfung auf: tote Spots (`0` Fänge), fehlende Spots für bestimmte `loc_fish`-Arten, unplausible Tiefen oder Clip-Weiten.

### Abschnitt 7 – Gefundene Fehler, Ursachenanalyse & Konkrete Verbesserungsvorschläge (PFLICHT!)
Dieser Abschnitt ist der wichtigste Teil der Auswertung und darf niemals allgemein bleiben. Jeder Befund wird mit **Code-/DB-Ursache**, **Auswirkung für den Spieler** und **konkretem Lösungsvorschlag** benannt, unterteilt in:
- **7.1 Kritische Blocker (0 %-Arten, unmöglicher Ehrenfischer, kaputte Spots)**
- **7.2 Köder-, Montage- & Fehlbiss-/Ausschlitzer-Probleme**
- **7.3 Ausrüstungs-, Shop-, Levelgeschenk- & Karriere-Probleme**
- **7.4 Wirtschafts-, Café- & Bootsticket-Balance**
- **7.5 Übertrag in `AP15-Final`:** Jeder Punkt bekommt eine eindeutige ID (z. B. `BEL-01`, `OST-01`) und wird direkt in `reports/ap15/AP15_TODO_LISTE_18_GEWAESSER.md` unter `AP15-Final` eingetragen.

---

## 4. Exportierte CSV-Pflichtdateien je Gewässer

Für jedes getestete Gewässer müssen folgende CSV-Dateien unter `reports/ap15/` abgelegt und automatisch in `reports/html/index.html` eingebunden werden:
1. `ap15_XX_<gewaesser>_karriere_summary.csv` (Charaktere, Karriere L1→Ziel, Zielgewässer-Wirtschaft & Fänge)
2. `ap15_XX_<gewaesser>_setups.csv` (Einzelauswertung aller Ruten/Montagen/Methoden)
3. `ap15_XX_<gewaesser>_species_ehrenfischer.csv` (Alle Arten inkl. Ehrenfischer-Status & Trophy-Audit)
4. `ap15_XX_<gewaesser>_baits_spots.csv` (Köder-Matrix & Spot-Trefferquoten)

---

## 5. Reihenfolge der verbleibenden Gewässer (ab sofort nach diesem Standard)

1. **Moskitosee (`level_001_lake`)** – ✅ Abgeschlossen (V1–V3)
2. **Windenbach (`level_002_kirzah_river`)** – ✅ Abgeschlossen (V1–V2 + Fehlbiss-Analyse)
3. **Elk Lake / Älgsjön (`level_019_american_pond`)** – ✅ Abgeschlossen (V2 + Arten-/Trophy-Audit)
4. **Belaja (`level_010_belaya`)** – 🔄 **Wird nach diesem Standard komplett neu getestet (V1 ungültig)**
5. **Alter Festungssee (`level_004_torfyanoe_ozero`)** – 🔄 **Wird nach diesem Standard komplett neu getestet (V1 ungültig)**
6. Danach sukzessive nach Freischalt-Level weiter bis **Level 34 (Nordmeer)** über alle verbleibenden Gewässer.
