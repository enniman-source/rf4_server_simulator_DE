# AP12 – Folgeauftrag: Phase 1 (Bestandsaufnahme) & Phase 2 (Priorisierter Korrekturplan)

**Datum:** 2026-12-30  
**Status:** Phase 1 & 2 abgeschlossen – **noch keine produktiven Code- oder Datenbankänderungen durchgeführt** (Freigabe durch Nutzer erforderlich).

---

## PHASE 1 – Aktuelle Bestandsaufnahme (8 Bereiche)

### 1. Zentrale Charakterverwaltung (KRITISCH)
- **Ursache im Backend (`cmd/launcher/admin_control.go`):**
  - `ListCharacters()` (Z. 605–611) selektiert `FROM gw_account a LEFT JOIN profile p ON p.uid = a.userid`. Charaktere wie `player` (`uid=1001009`), die in `profile`, `item`, `catch_log`, `launcher_points` und Quests existieren, aber keinen `gw_account`-Eintrag haben, fehlen dort komplett.
  - `resolvePrimaryUID(db, requestedUID)` in `cmd/launcher/points.go` (Z. 355–366) fällt bei `requestedUID <= 0` stillschweigend auf `ORDER BY uid ASC LIMIT 1` bzw. `1001001` zurück.
- **Ursache im Frontend (`cmd/launcher/ui/index.html`):**
  - Es existieren drei getrennte `<select>`-Elemente (`globalCharSelect` Z. 834, `questCharSelect` Z. 1138, `charTabPlayer` Z. 3586), die nicht in allen Tabs strikt einen einzigen aktiven Charakterkontext ohne `0`-Fallback erzwingen.
- **Risiko:** Käufe/Belohnungen können bei fehlender Auswahl an die falsche UID gebucht werden; Bestandscharaktere ohne `gw_account` bleiben unsichtbar.

### 2. Levelgeschenke (KRITISCH)
- **Befund (`data/rf4server.db` `uid=1001009` & `internal/gameserver/level_gifts.go`):**
  - `uid=1001009` besitzt im Inventar u. a. `tele_10012_tl16`, `tele_10049_WS20 x2`, `tele_10112_5`, `tele_10166`, `tele_10166_700`, `tele_10166_BK4 x2`, `tele_10166_BK8` (entstanden vor AP12-02 bzw. durch Set-Entpackung).
  - In `level_gifts.go` (AP12-02) existiert bereits ein L1–L50-Plan mit `isUniqueEquipmentGiftCategory` (`3,6,35,40,41,55`) und `substituteConsumableForGift`.
  - **Offene Lücken in `level_gifts.go`:**
    1. Set-Pakete (`gift_float_start`, `gift_float_start_plus`, `gift_float_pro`, `gift_feeder_*`, `gift_spin_*`) sind selbst nicht in `isUniqueEquipmentGiftCategory` (Typ `gift_pack`), sodass ein Spieler, der bereits die enthaltene Rute besitzt (z. B. `tele_10049_WS20`), das Set trotzdem nochmals bekommen kann, wenn nur `item_id` des Sets geprüft wird.
    2. Level- und Skillvoraussetzungen (z. B. `skill_node` für Bolognese/Match/Feeder/Casting) sowie Rollenkompatibilität bei Ruten ohne Set werden bei der Geschenkvergabe noch nicht gegen das Spielerprofil geprüft.

### 3. Spot Finder (SEHR HOCH)
- **Referenz erhalten:** Der Realsession-Test am Moskitosee (`62:86`–`63:87`, `c.roach` `19x`, `s.bream` `15x`, `51` Fänge) zeigt, dass die `fish_paint`-Koordinaten (`radius = 12.0 m`) und Tiefenangaben (`1.0–2.0 m`) im realen Spiel funktionieren.
- **Offene Prüfung:** Konsistenz über alle 18 Gewässer, alle Angelmethoden (inkl. Stippe, Pose, Grund, Spinn, Jig, Texas, Boot/Trolling) und Abgleich API ↔ Frontend-Kartenfilter (`spotMatchesFilter`) ohne Verschlechterung der Moskitosee-Referenz.

### 4. Questsystem (SEHR HOCH)
- **Befund (`cmd/launcher/daily_quests.go`, `cmd/launcher/quests.go`):**
  - `pickDailyTemplate` (Z. 206–223) prüft `MinLevel`, `MinSkillPct` und `RequiredNodeID`, **aber ignoriert die aktive Angler-Spezialisierung** (`float`, `bottom`, `spin`, `allrounder`). Dadurch bekam `uid=1001009` (reiner Posenangler, `skill_id=1: 16.0`, `skill_id=3: 0.0`) die Grundquest `dq2_bottom_12` („12 Fische mit der Grundrute“).
  - Auch in `quests.go` (Wochenquests) erhielt `uid=1001009` in Stufe 2 `s2_mix_zander_burbot_carp_mix` (Zander/Quappe + Karpfen) ohne Spezialisierungs- und Ausrüstungs-/Gewässer-Machbarkeitsfilter.
- **Positiver Befund:** Café-Aufträge funktionieren technisch (2 echte Abschlüsse durch Nutzer); es fehlt lediglich die detaillierte Log-Ausgabe.

### 5. Haken, Schnur und Trophy-Wahrscheinlichkeit (HOCH)
- **Befund (`internal/gameserver/fish_hunt.go`, `fishing.go`):**
  - `effectiveHookSpawnMatchStrength()` (`fish_hunt.go:76–80`) liefert default `0` (`tunableHookSpawnMatchStrength`). Solange `0`, werden weder `applyHookSpawnMatch` (`fish_hunt.go:967`) noch `applyHookBiteProfile` (`fish_hunt.go:685`: `if !f.HookSpawnMatched`) ausgeführt.
  - `hookBiteDelayFactor` (`fish_hunt.go:520`) wirkt hingegen immer auf die Bissverzögerung.
  - `grade_ratio_enabled = 1` (`fishing.go:2261`) steuert Grade 1–4.
- **Nächster Schritt:** Kontrollierte Vergleichstests (gleicher Spot, Art, Köder, Tageszeit, Skills; Variation nur Hakengröße/-modell bzw. Schnurdurchmesser/Vorfach) bei `grade_ratio_enabled = 1` mit großer Stichprobe – **ohne** voreilige Balanceänderungen.

### 6. Spinnfischen und Angelmethoden
- **Befund:** Nach AP12-03 (`RigType: 5` statt `16`) funktionierten Spinner, Blinker und Wobbler im Test (`48/48`).
- **Offene Prüfung:** Systematische Produktivlogik-Prüfung getrennt nach Methoden (Spinner, Blinker, Wobbler, Gummifisch, Jig `6`, Texas `7`, Drop-Shot etc.) ohne Test-Fallbacks.

### 7. Logging und Datenintegrität
- **Vier konkrete Lücken aus `AP12_REAL_SESSION_LOG_REVIEW.md`:**
  1. Café-Annahme, Fischabgabe, Abschluss und Belohnung ohne dediziertes Gameserver-Log.
  2. Launcher-Spot-Finder-Aufrufe (`/api/spots/*`) ohne Access-/Auswahl-Log.
  3. `cast distance calc` loggt bei Stippruten `line_diameter_mm=0` / `line_length_m=0`.
  4. `cast water check` prüft mit Szenen-Key (`loc1_04`) statt aufgelöstem `statLoc` (`克马羚诺也湖`), wodurch `hasData=false` geloggt wird; zudem fehlt eine klare Log-Unterscheidung bei Setzkescher-Freilassen vs. Verkauf/Abgabe.

### 8. Seed und Deployment
- **Befund (`internal/store/repos_integrity.go:56`):** `"launcher_daily_quests"` ist inzwischen registriert und `bin/seed.exe` wurde im letzten 5-Binary-Build neu gebaut.
- **Offener Nachweis:** Echter Start von `RF4_Launcher.exe` + Serverstart durch den Nutzer/E2E-Check ohne `seed.exe`-Fehler.

---

## PHASE 2 – Priorisierter Korrektur- und Umsetzungsplan

| Paket | Priorität | Ziel & Umfang | Betroffene Dateien (geplant) |
|---|---|---|---|
| **AP12-F1** | **KRITISCH** | **Zentrale Charakterverwaltung:** `ListCharacters` um `profile`-Einträge ohne `gw_account` erweitern (ohne falsche Account-Erzeugung); `resolvePrimaryUID`-Fallback (`ORDER BY uid ASC LIMIT 1` / `1001001`) entfernen; Käufe/Claims bei `uid <= 0` strikt blockieren; ein einziger globaler Charakter-Selector direkt neben dem `RF4 Lokal`-Logo (Name, Level, UID) mit Refresh aller 10 Bereiche bei Wechsel. | `cmd/launcher/admin_control.go`, `cmd/launcher/points.go`, `cmd/launcher/main.go`, `cmd/launcher/ui/index.html` |
| **AP12-F2** | **KRITISCH** | **Levelgeschenke L1–L50:** Set-Inhaltsprüfung gegen bereits vorhandene Ruten/Rollen in `item`, Skill-/Level-Voraussetzungen für Geschenke prüfen, keine Ruten ohne passende Rolle vergeben, vollständiger abgestimmter L1–L50-Plan für `float`, `bottom`, `spin`, `allrounder` inkl. sinnvoller Ersatz-Verbrauchsgüter. | `internal/gameserver/level_gifts.go`, `internal/gameserver/level_gifts_and_skills_community_test.go` |
| **AP12-F3** | **SEHR HOCH** | **Questsystem nach Spezialisierung:** Eigene Questpools / strikte Spezialisierungs-, Level-, Skill-, Ausrüstungs- und Gewässer-Filterung für Tages- und Wochenquests (`float`, `bottom`, `spin`, `allrounder`), sodass z. B. ein Level-12-Posenangler keine Grund-/Zander-/Quappen-Pflichtquests erhält. | `cmd/launcher/daily_quests.go`, `cmd/launcher/quests.go`, Tests |
| **AP12-F4** | **SEHR HOCH** | **Spot Finder (18 Gewässer & alle Methoden):** Konsistenzprüfung Backend ↔ API ↔ Kartenfilter über alle 18 Gewässer und alle Methoden; Moskitosee-Posenreferenz (`62:86`–`63:87`) explizit als Regressionstest absichern. | `cmd/launcher/spots.go`, `cmd/launcher/spots_test.go`, `cmd/launcher/ui/index.html` |
| **AP12-F5** | **HOCH** | **Haken, Schnur, Vorfach & Trophy-Vergleichstests:** Kontrollierte Simulationen (ohne Balance-Änderung!) für Hakengrößen, Hakenmodelle, Schnurdurchmesser, Vorfachmaterial und `hook_spawn_match_strength` bei `grade_ratio_enabled = 1`; Auswertung & Bericht vor etwaigen Balance-Entscheiden. | `internal/gameserver/ap12_verification_test.go` (oder eigener Test), CSV-Report |
| **AP12-F6** | **MITTEL** | **Spinnfischen & alle Methoden (Produktivlogik):** Produktiv-Verifikation für Spinner, Blinker, Wobbler, Gummifisch, Jig, Texas, Drop-Shot getrennt von Test-Fallbacks. | `internal/gameserver/*_test.go` |
| **AP12-F7** | **MITTEL** | **Logging & Datenintegrität:** Strukturierte Logs für Café-Annahme/Abgabe/Abschluss, `/api/spots/*`-Aufrufe (ohne Tokens), Stippruten-Schnurparameter in `cast distance calc`, `cast water check` auf aufgelöstem `statLoc`, und Fisch-Verbleib (`keep`/`release`/`sell`/`cafe`). | `internal/gameserver/fishing.go`, `internal/gameserver/cafe*.go`, `cmd/launcher/main.go` |
| **AP12-F8** | **HOCH** | **Seed & 5-Binary-Deployment:** Abschließender `go test ./...`, `go vet ./...`, `go build ./...`, Neubau aller 5 Binaries und Nachweis eines fehlerfreien Launcher-/Seed-Starts. | `bin/*`, `RF4_Launcher.exe` |

---

## PHASE 3 – Vorlage zur Freigabe

Bitte prüfe diesen Befund- und Korrekturplan (`AP12-F1` bis `AP12-F8`).  
Nach deiner Freigabe setze ich die Pakete **schrittweise und einzeln** (mit jeweils anschließendem Testnachweis) um, beginnend mit **AP12-F1 (Zentrale Charakterverwaltung)** und **AP12-F2 (Levelgeschenke)**.
