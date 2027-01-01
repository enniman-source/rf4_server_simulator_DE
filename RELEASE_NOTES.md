# RF4 Server Simulator – Release-Übersicht (Stand 30.12.2026)

Ein umfassend überarbeitetes Release des **RF4 Server Simulator** inklusive neuem **RF4 Launcher**, vollständig geprüfter **18-Gewässer-Ökologie**, **Spot-Finder**, **Skill- & Vorfachphysik**, **Quest-/Login-Belohnungssystem** und **Multi-Charakter-Verwaltung**.

> **Hinweis für GitHub-Release:** An den markierten Stellen (`<!-- Screenshot: ... -->`) können direkt die neuen Launcher-Screenshots eingefügt werden.

---

## 1. Launcher & Charakterverwaltung (Multi-UID)
- **Globaler Charakterwechsel:** Einheitliche Synchronisation aller drei Charakter-Auswahllisten (`#globalCharSelect`, `#questCharSelect`, `#charTabPlayer`) sowie automatischer Fallback beim Löschen des aktiven Charakters.
- **Strikte UID-Trennung:** Alle Spielerbereiche sind pro Charakter-UID isoliert:
  - Tagesquests & 3-stufige Wochenquest-Reihe (inkl. Wochenabschlussbonus)
  - 30-Tage-Login-Belohnungsreihe (ohne Reset-Strafe bei ausgelassenen Tagen; Meilensteine Tag 15 & Tag 30)
  - Punktekonto (`launcher_point_ledger`) & Wunsch-Item-Shop
  - Fangbuch (`RecentCatchesForUID`), Skill-Bonus-Offset, Happy-Hour-Reset & Charakterverwaltung
- **Wunsch-Item-Shop:** Wertbasierte Umrechnung (`1 Gold = 50 Punkte`, `1 Silber = 1 Punkt`), Level- & Verwendbarkeitsschutz sowie Sperre interner System-/Wallet-Items.
- **Premium-Vorteile & Skillpunkt-Progression:**
  - Level 2–18: 2 Skillpunkte pro Levelaufstieg (Anfängerförderung)
  - Ab Level 19: reguläre RF4-Staffelung + alle 5 Level ab Level 20 zusätzlich +5 Meilenstein-Skillpunkte.

<!-- Screenshot: Launcher Übersicht & Charakterwechsel -->

---

## 2. Spot-Finder & 18-Gewässer-Ökologie
- **Alle 18 Gewässer abgedeckt:** Vom **Moskitosee** bis zum **Europäischen Nordmeer** (inkl. **Ladogasee** mit ergänzten `b_omul` & `sv_sig`-Spots).
- **Erreichbare Ufer- & Stipp-Spots (`TestAP8ShorelineAndReachabilityAudit`):**
  - 0 Ufer-/Erreichbarkeitsfehler über alle 18 Gewässer; keine Spots mehr im offenen Wasser ohne Uferstandpunkt.
  - Geeignete Posen- und Stipp-Spots (4–8 m Stippruten), Grund-, Spinn-, Jig-, Texas-, Trolling- (auf Bootsgewässern) und Meeresangel-Spots.
- **Spot-Radien & Bereinigung (`Migration 00161` & `static.sqlite3`):**
  - 5 defekte `0 m`-Null-Spots (`Wolchow / s.bream`) entfernt.
  - Alle aktiven Süßwasser-Spot-Radien auf mindestens **`12.0 m`** angehoben (`24.0–32.0 m` im Nordmeer).
- **Spot-Routine & Grundrauschen (`spot_zones.go`):**
  - Gestaffelte **5-Stunden-Echtzeit-Rotation** je `(Gewässer, Fischart)` zwischen aktiven und ruhenden Spots.
  - **Core-Zone (`0–12 m`, Trolling `+6 m`):** voller Hotspot-Boost sowie volle Trophy- & Super-Trophy-Chancen (in tiefen Löchern `+25 %`).
  - **Edge-/Misch-Zone (`12–25 m` bzw. ruhender Spot):** `45–70 %` Aktivität, volle Chat-Größen (`grade 2`), `5 %` Rest-Trophy-Chance.
  - **Grundrauschen (`spotZoneCold`, `> 25 m` außerhalb aktiver Spots):** Allround-/Brotfische (`45 %`), wandernde Spezialisten (`22 %`), seltene/Habitat-Arten (`1.5–18 %`); auf allen 17 Süßwassergewässern im Test verifiziert (`40/40` Fänge pro Gewässer inkl. Chat-Größen).

<!-- Screenshot: Spot-Finder & Gewässeransicht -->

---

## 3. Fanglogik, Köderregeln, Skillboni & Vorfachphysik
- **Skillboni auch im Standardmodus (`grade_ratio_enabled = 1`):**
  - `+0,50` Prozentpunkte Trophy-Chance und `+0,01` Prozentpunkte Super-Trophy-Chance pro relevantem Skillpunkt (ohne Doppelvergabe).
- **Vorfachphysik über alle Montagen:** Vorfachmaterial, Länge und Durchmesser wirken im Fangprozess (`leader_buoyancy.go` / `fishing.go`).
- **Bereinigte Köderregeln:**
  - **Quappe (`burbot`):** Blinker (`亮片类` / `亮片`) vollständig ausgeschlossen.
  - **Brassen (`bream` / `e_bream`):** Kunstköder-Verbot (`NoLure`) durchgängig durchgesetzt.
- **Europäisches Nordmeer:** Alle **57 Fischarten**, **57/57 Trophäen** sowie **Rekordfische >= 200 kg** über alle Tiefenbänke und Methoden verifiziert.

<!-- Screenshot: Questreihe, Login-Bonus & Wunsch-Item-Shop -->

---

## 4. Qualitätssicherung (verifiziert vor Release)
- `go test ./...` – alle Pakete erfolgreich (`PASS`)
- `go vet ./...` – ohne Beanstandungen (`Exit-Code 0`)
- `go build ./...` – kompletter Build erfolgreich (`Exit-Code 0`)
- `PRAGMA integrity_check` auf `server_data/static.sqlite3` – `ok` (ohne `-wal`/`-shm`-Altlasten)
- `RF4_Launcher.exe` frisch aus dem finalen Stand kompiliert.
