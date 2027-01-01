# AP13 – Bestandsaufnahme & Zielkonzept (Launcher-Neuaufbau, Stilles Deployment & Spot-Finder-Karten)

**Datum:** 2026-12-31  
**Status:** Reine Bestandsaufnahme & Konzeptphase (Phase 1–2) – **noch keine produktiven Code- oder Datenbankänderungen durchgeführt**. Warten auf Freigabe durch den Nutzer.

---

## A. Launcher-Inventur (`cmd/launcher/ui/index.html` & `cmd/launcher/*.go`)

### 1. Seiten / Navigation (`9` Tabs aktuell)
| Tab-Key | Aktuelles Label | Zweck | UID-Kontext & Redundanz |
|---|---|---|---|
| `home` | Startseite | Serverstart, Online/Lokal-Wechsel, 3 Gratis-Spots, Quick-Actions | `globalCharSelect` |
| `spots` | Spot-Finder 18 | Spotliste, Methodenfilter, Pass-Freischaltung, Canvas-Tiefenkarte | `getActiveUID()` |
| `quests` | Quests & Login Neu | Tagesquests, 3-Stufen-Wochenquests, 30-Tage-Login-Bonus | **Redundantes Dropdown** `questCharSelect` |
| `catches` | Fangbuch | Letzte Fänge + Gewässerfilter (`catchWaterFilter`) | `getActiveUID()` |
| `shop` | Punkte-Shop 0 | Punkte-Bundles & Wunsch-Item-Shop (`search`, `redeem_item`) | `getActiveUID()` |
| `events` | Events & Preise | Saison-/Weihnachtsevents (Admin-geschützt) | Global (kein UID) |
| `control` | Spiel-Steuerung | Tuning, **doppelte** Profil-/Punkte-/Item-Steuerung (Admin-geschützt) | **Redundantes Dropdown** `selPlayer` + `btnSavePlayer` |
| `char` | Charakter | Profilfelder + Skill-Regler | **Redundantes Dropdown** `charTabPlayer` + **2 getrennte Save-Buttons** (`btnCharSaveSkills`, `btnCharSaveProfile`) |
| `settings` | System & Logs | RF4-Pfad, Hosts-Modus, Charakterliste/Löschen, Backup, Logs | Eigene Charakterliste (`settingsCharList`) |

### 2. Bedienelemente & UID-Pfade
- **10 `<select>`-Elemente**, davon **4 Charakter-Dropdowns**: `globalCharSelect`, `questCharSelect`, `selPlayer`, `charTabPlayer`.
- **54 Buttons mit ID** und **45 `/api/*`-Endpunkte** in `ui/index.html`.
- **Redundanzen:**
  - 3 getrennte Profil-Speicherpfade (`btnSavePlayer` in `control`, `btnCharSaveProfile` in `char`, `btnCharSaveSkills` in `char`).
  - 2 Charakterlisten-Renderings (`modalCharList`, `settingsCharList`) + 4 Dropdowns.
- **UID-Fallbacks:** Backend-seitig durch AP12-F1 bereinigt (`resolveStrictProfileUID` in `points.go`, `quests.go`, `daily_quests.go`); Frontend nutzt `getActiveUID()` / `requireActiveUID()`, besitzt aber noch die 3 sekundären Dropdowns im DOM.

---

## B. Charakterdaten, Löschen & Gateway-Login

### 1. Aktueller Zustand in `data/rf4server.db` (nur lesend geprüft)
- `profile`: `(1001001, 'DerEnni', Lvl 34)`, `(1001010, 'mcenniman', Lvl 12)`.
- `gw_account`: `(1001001, 'DerEnni', 'active')`, `(1001010, 'mcenniman', 'active')`.
- `uid=1001009` (`player`) existiert nicht mehr in `profile` / `gw_account`, hinterließ jedoch noch Altzeilen in `launcher_points` (`281`), `launcher_daily_quests`, `launcher_weekly_quests`, `launcher_login_bonus`.

### 2. Warum ein im Launcher gelöschter Eintrag dennoch im RF4-Client ein Login erlaubte
- **`DeleteCharacter(uid)`** (`cmd/launcher/admin_control.go:721–785`) löscht nach Backup alle Tabellen mit `uid` oder `userid` in `data/rf4server.db` (inkl. `gw_account`, `profile`, `gw_token`).
- **Ursache des Client-Logins (`internal/gateway/login.go:860–873`):**
  1. Bei `hasCredentials(r)` gilt laut Kommentar/Implementierung: *"命中 gw_account 时绑定该账号的固定 UID；未命中则回退配置单账号，再回退按来源 IP 分配 UID"* (`useridForRemote(r.RemoteAddr)` → `gw_ip_uid`).
  2. Ist der Account aus `gw_account` gelöscht, fällt der Gateway bei bekanntem `login` oder leerem Account-Match auf den konfigurierten Single-Account bzw. die IP-Bindung (`gw_ip_uid`) zurück und signiert ein gültiges Login-Token, wodurch der RF4-Client weiter einloggen kann!
  3. Zusätzlich gilt bei bereits laufendem Client ein noch im Speicher/Client gecachtes `login_token.php`-Token bis zum Ablauf/Server-Neustart, sofern `gw_token` nicht oder erst nach Session-Ende greift.
- **Lösungskonzept (ohne Datenverlust):** Optionale strikte Account-Bindung im Gateway (`strict_gw_account_login` bzw. Ablehnung gelöschter Account-Usernames statt stillem IP-/Single-Account-Fallback, wenn `gw_account` bereits aktiv genutzt wird) + vollständige Bereinigung von `gw_ip_uid` / `gw_token` / `launcher_*` in `DeleteCharacter` (für künftige Löschungen).

---

## C. Ziel-UX (AP13)

1. **Top-Header (links, statt „RF4 Lokal“-Schriftzug):**
   - Ein einziger globaler Charakter-Umschalter mit **Charaktername, Level, UID** und Dropdown-Auswahl.
   - Kein anderes Charakter-Dropdown in irgendeiner Unterseite.
2. **Linke Navigation (bereinigt):**
   - Genau **ein** Navigationseintrag **`Charakter`** (bündelt Profil, Skills, Zustand, Charakter-Anlage/Verwaltung und Entfernen von doppelten `Speichern`-Pfaden).
   - Verbleibende Tabs: `Startseite`, `Spot-Finder 18`, `Quests & Login`, `Fangbuch`, `Punkte-Shop`, `Charakter`, `Events` (Admin), `Steuerung` (Admin), `System & Logs`.
3. **Charakter-Seite:**
   - **Genau ein „Speichern“-Button**, der in einer definierten Transaktion/Sequenz sowohl Profilwerte (`name`, `level`, `silver`, `gold`, `membership`) als auch sämtliche Skill-Kategorien (`skill`) und `angler_type` speichert.
4. **Zentraler UID-Kontext:**
   - Jede Seite und jede Mutation liest ausschließlich `getActiveUID()`, blockiert bei `<= 0` und aktualisiert bei Charakterwechsel alle aktiven Ansichten.

---

## D. Stilles Windows-Deployment (Ursache des Konsolenfensters)

- **Befund in `cmd/launcher/proc_windows.go`:**
  - `RF4_Launcher.exe` selbst wird mit `-ldflags "-H=windowsgui"` gebaut (kein Konsolenfenster).
  - `seed.exe`, `gameserver.exe`, `gateway.exe`, `admin.exe`, `tasklist`, `taskkill`, `powershell.exe`, `net`, `rundll32` werden mit `SysProcAttr{HideWindow: true, CreationFlags: createNoWindowFlag}` gestartet (`proc_windows.go:264, 486, 534, 594, 647, 659, 686, 711`).
- **Wo noch sichtbare Konsolenfenster entstehen:**
  1. **`RF4_Lokal_Starten.bat`** (`start "RF4 Server" cmd /k "powershell ... tools\start-server.ps1"`) öffnet beim Start über die Batchdatei zwingend ein sichtbares `cmd.exe`- + PowerShell-Fenster.
  2. **`OpenAppWindow`** (`proc_windows.go:727`) und **`LaunchGame`** (`proc_windows.go:699`) setzen kein `HideWindow`/`CREATE_NO_WINDOW` (für GUI-EXEs okay, aber bei Batch-/Wrapper-Aufrufen entsteht ein Konsolenfenster).
  3. **`tools/build-release-de.ps1` / `dist/`**: Auslieferung sollte direkt über `RF4_Launcher.exe` (ohne `.bat` + `cmd /k`-Wrapper) erfolgen, während Fehler/Logs weiterhin in `logs/*.log` und im Launcher-Tab `System & Logs` sowie als GUI-Alert sichtbar bleiben.

---

## E. Spot-Finder-Werte, Einheiten & Karten (18 Gewässer)

### 1. Nachgewiesene Ursachen
1. **Nordmeer-Fehlerwerte (`439:473 m Bank`, `Echolot 439:473 m`, `439:473 m Wassertiefe`):**
   - `spot_fish` enthält für `挪威海` 31 Einträge: sowohl Tiefen/Bänke (`30`, `34`, `30m-Bank`, `55 noname`, `80`, `170`) als auch **Koordinatenstrings** (`439:473`, `462:316`, `41:543`, `542:546`, `668:475`, `20:20`).
   - `buildNorthSeaSpots()` (`cmd/launcher/spots.go:1150–1154`) hängt pauschal `+ " m Bank"` / `"Echolot " + bank + " m"` / `+ " m Wassertiefe"` an, wodurch Koordinaten fälschlich die Einheit `m` erhalten und `depthVal` auf `0` fällt.
2. **Donez (`北顿涅茨河`) & Kartenmarker:**
   - `fish_water_mask` für Donez hat `1.637` Zellen (`gx=0..125, gz=19..118` → `x=0..1000, z=152..944`); `fish_paint` hat `412` aktive Punkte (`394` mit Standpunkt, `18` ohne `px/pz`).
   - In `drawSpotMap()` (`index.html:2723`) werden **alle** Pins/Pfeile ausgeblendet, wenn `!state.waterData.spot_finder_unlocked`; bei aktivem Pass werden Marker über `s.target_x / s.target_z` gezeichnet — Spots ohne `target_x`/`target_z` (`0,0`) oder `stand_x/z` außerhalb des gezoomten Ausschnitts bzw. fehlende `px/pz` (`18` Boot-Spots am Donez) erzeugen fehlende Standpunkt-/Pfeil-Marker. Zudem ist `water_mask` beim Nordmeer `0` (`is_marine = true`).
3. **Moskitosee-Referenz:** `432` Wassermasken-Zellen, `253` aktive `fish_paint`-Punkte (alle `253` mit `px/pz`) — bleibt strikt geschützt.

### 2. Definierte Ziel-Feldsemantik (verbindlich)
- **Koordinate (`StandHUD` / `TargetHUD`):** `X:Z` (HUD-Planquadrat ohne `m`!).
- **Entfernung / Clip (`ClipM` / `ClipLabel`):** Meter (`m`, z. B. `12 m Clip` oder `Ufernah (6–10 m)`).
- **Wassertiefe (`DepthM` / `DepthLabel`):** Meter (`m`, z. B. `Grund 2,0 m` oder `Pose 0,8–1,5 m (Grund 2,0 m)`).
- **Echolot / Marine-Bank (`BankDepth`):** Entweder echte Tiefenbank in `m` (z. B. `55 m Bank` bei rein numerischer/Bank-Tiefe) **oder** Koordinaten-Spot (`Koordinate 439:473`, ohne `m`!) mit sauber geparster Tiefe.

---

## F. Umsetzungsphasen (nach Freigabe)

| Phase | Umfang | Risiko / Schutz |
|---|---|---|
| **AP13-1** | **Backend Charakter & Gateway:** `DeleteCharacter`-Bereinigung + Gateway-Login-Schutz gegen gelöschte Accounts (`login.go`), Tests | Isolierte Test-DB, keine Bestandsmigration |
| **AP13-2** | **Spot-Finder Einheiten & Karten:** Nordmeer-Bank/Koordinaten-Parsing (`spots.go`), Donez-Marker-Fix (`spots.go`/`index.html`), 18-Gewässer-Marker-Test, Moskitosee-Schutz | Keine Änderung an `fish_paint` / Fanggewichten |
| **AP13-3** | **UX-Redesign Frontend:** Header-Charakter-Box (Name, Level, UID), 1x `Charakter`-Tab mit 1x `Speichern`, Entfernung der 3 sekundären Dropdowns, zentrale UID-Bindung | Schrittweiser UI-Test je Tab |
| **AP13-4** | **Stilles Windows-Deployment:** Konsolenfreier Direktstart über `RF4_Launcher.exe` (ohne `cmd /k`-Batch), Log-/Fehleranzeige im GUI erhalten | Verifikation via `go test ./...`, `go vet`, `go build`, 5-Binary-Build |

**Bereit für deine Freigabe:** Soll ich nach diesem Konzept mit **Phase AP13-1** beginnen?
