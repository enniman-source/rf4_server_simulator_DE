# 🎣 RF4 Server Simulator — Deutsche Community Edition

[![CI](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml/badge.svg)](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/enniman-source/rf4_server_simulator_DE?label=Release&color=d9b980)](https://github.com/enniman-source/rf4_server_simulator_DE/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/enniman-source/rf4_server_simulator_DE/total?label=Downloads&color=7db9c2)](https://github.com/enniman-source/rf4_server_simulator_DE/releases)
[![Discord](https://img.shields.io/badge/Discord-Deutsche%20Community-5865F2?logo=discord&logoColor=white)](https://discord.gg/a8HkUHWxYp)
[![RF4 Client](https://img.shields.io/badge/RF4%20Client-4.0.25034-25363d)](#schritt-1-die-richtige-rf4-client-version-4025034-besorgen)
[![Lizenz](https://img.shields.io/github/license/enniman-source/rf4_server_simulator_DE?label=Lizenz&color=2e7d5b)](LICENSE)

**Deutsch** · [English](README.en.md) · [💬 Discord-Community](https://discord.gg/a8HkUHWxYp) · [Original-Projekt (OpenFisherCommunity)](https://github.com/OpenFisherCommunity/rf4_server_simulator)

Eine komplett auf **Deutsch lokalisierte**, biologisch überarbeitete und mit eigenem **Desktop-Launcher** ausgestattete Community-Edition des lokalen Server-Simulators für **Russian Fishing 4 (RF4)** — basierend auf dem Open-Source-Projekt [OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator) (MIT-Lizenz).

Spiele Russian Fishing 4 komplett **offline / lokal auf deinem eigenen PC** (oder im privaten LAN mit Freunden) — so nah am echten Spielgefühl wie möglich, inklusive aller 18 Gewässer, realistischer 5-Stunden-Spot-Rotation, eigener Event-Steuerung und komfortabler Desktop-Zentrale ohne Browser-Weboberfläche.

![RF4 Lokal Launcher — Startseite mit Live Top-Spots](docs/screenshots/01-startseite-top-spots.jpg)

> [!IMPORTANT]
> **Wichtige Hinweise zu Version, Rechtlichem & Support:**
> - **Benötigter Spielclient:** Du benötigst deinen eigenen **RF4 Client Version `4.0.25034`** (Anleitung zum Herunterladen der genauen Version über Steam findest du weiter unten!). Dieses Repository enthält **keine** Spieldateien, keine Client-Binaries und keine urheberrechtlich geschützten Karten-Assets.
> - **Kein offizieller Support:** Dies ist ein kostenloses, privates Community-Projekt ohne offiziellen Support oder Garantie. Bei Fragen zur Einrichtung, Ideen oder Fehlermeldungen kannst du aber jederzeit gerne ein **GitHub Issue** oder eine **Discussion** eröffnen — wir helfen gerne, soweit es geht!
> - **Nur Lokal / privates LAN:** Nicht für öffentliche oder kommerzielle Privatserver gedacht. Klicke im Launcher vor dem normalen Online-Spielen einfach auf **„🌐 Offiziell Online wiederherstellen“**, dann sind deine Windows-`hosts` wieder 100 % sauber.

---

## ✨ Was ist hier anders & besser als in der Standard-Version?

Die originale Open-Source-Basis leistet technisch Großartiges, war aber im Auslieferungszustand stark auf die chinesische Community zugeschnitten und enthielt beim Angeln noch deutliche Realismus-Lücken (z. B. Hechte auf Teig, Haseln auf Blinker, unrealistisch häufige Trophäen, fehlende Rig-Mechaniken oder maschinell falsch übersetzte deutsche Fischnamen).

In dieser **Deutschen Community Edition** wurden **alle 18 Gewässer, alle 252 Fischarten und alle 62 Angelmethoden** systematisch neu aufgebaut und intensiv getestet:

### 1. Echte RF4-Datenbasis (30/60 Tage) aus zwei Community-Quellen
- Die kompletten **Spot-Koordinaten, Untergründe, Fischverteilungen und Ködervorlieben** wurden nicht erfunden, sondern systematisch aus realen Fangdaten der letzten **30 bis 60 Tage** zweier großer RF4-Datenbanken abgeglichen:
  - **[de.rf4-stat.com](https://de.rf4-stat.com/)** — echte Fang-Heatmaps, Köder-Rankings, 10 Echolot-Bänke im Europäischen Nordmeer (`34 m` bis `215 m`) sowie **alle 252 offiziellen deutschen RF4-In-Game-Fischnamen**.
  - **[rf4-spots.de](https://www.rf4-spots.de/)** — über **500 bekannte Community-Spots** inklusive Uferpositionen, Wurfweiten, Tiefen und Bodenarten (Sand, Kies, Schlamm, Kraut, Muschelbank).

### 2. Realistische 3-Zonen-Fisch- & 5-Stunden-Spot-Rotation
Du fängst nicht mehr an jeder Ecke denselben Fisch — die Fische wandern zeitversetzt im **5-Stunden-Zyklus** zwischen ihren echten Spots:
- **🔥 Kern-Hotspot (`0–12 m`):** Volle Aktivität (~60–65 % Zielfische + lebendiger Beifang) und **volle Trophäen- & Super-Trophäen-Chance**.
- **🌤️ Rand- / Mischzone (`12–25 m`):** Gemischter Bestand, Chat-Größen fangbar, stark reduzierte Rest-Trophäenchance.
- **❄️ Kaltzone (`> 25 m` off-spot):** Realistisches gewässerspezifisches Grundrauschen (Allerweltsfische in Chat-Größe für Café-Aufträge & Silber, aber **0 % Trophäen/Super-Trophäen** off-spot — damit sich aktives Spotsuchen lohnt!).
- **Keine Lust zum langen Suchen?** Der eingebaute **Live Spot-Finder** im Launcher zeigt dir auf Wunsch für alle 18 Gewässer die aktuell heißen Spots inkl. Stand-Koordinaten, Ziel, Clip in Metern, Tiefe, Top-Ködern und Restlaufzeit an!

![Live Spot-Finder für alle 18 Gewässer](docs/screenshots/02-spot-finder-belaja.jpg)

### 3. Realistische Trophäen, Köder- & Rig-Mechaniken (kein „alle 10 Sekunden eine Trophy“!)
- **Realistische Trophäen-Quoten:** Ungelockt ca. `0,8–1,2 %` Trophäe / `0,2 %` Super-Trophäe; aktiv angefüttert am heißen Spot ca. `2,5–3,8 %` Trophäe / `0,5–0,7 %` Super-Trophäe.
- **Strikte biologische Köder-Gesetze:** Kein Hecht auf Teig oder Regenwurm, keine Hasel auf Metallblinker, kein Schuppenkarpfen auf Kohlblatt (nur Weißer & Schwarzer Amur), realistische Boilie-/Pop-Up-/Pellet-Größen und Geschmacksrichtungen, echte Nachtaktivität (Aal, Don-Kaulbarsch, Flusskrebs) und sauberes Grundruten-Beißverhalten (33 % Köderverlust bei Fehlbiss statt 100 %).
- **Dezenter Posen-/Match-Sandwich-Bonus:** 2 verschiedene Köder auf einer Posen-/Matchrute geben einen feinen Bonus (+8–12 %), wenn der Fisch beide Köder mag.
- **Echte Spezial-Montagen (inkl. Zig-Rig & Maggot-Rig):**
  - **Fixed Zig-Rig:** Schwebt realistisch im **Mittelwasser / oberflächennah** für Karpfen, Weißen/Schwarzen Amur, Silber- & Marmorkarpfen (ohne Bodenkleber wie Kaulbarsch oder Muscheln einzusammeln).
  - **Maggot-Rig:** Höhere Bissfrequenz (+14 %) und starke Präsentation für Schleie, Brachse, Barbe, Karpfen, Karausche & Giebel.
  - **Chod-Rig & Hinged Stiff:** Boden-Vorteil auf **Schlamm & Kraut** + Großkarpfen-Tendenz.
  - **Pop-Up, Snowman, Hair, Method, Loop, Inline & Paternoster:** Alle fein differenziert nach Strömung, Bissfrequenz und Durchschnittsgröße.
- **Montage-Skillpunkte & Rutenboni werden echt ausgewertet:**
  - **Eigene investierte Skillpunkte (`0–3`) in genau der gefischten Montage:** **+0,5 % Trophäen-Chance** & **+0,1 % Super-Trophäen-Chance pro Punkt** (bei 3/3 Punkten: `+1,5 %` Trophy / `+0,3 %` Super-Trophy am Hotspot) plus leichter Größen-Shift Richtung Chat-Größe.
  - **Ruten-/Rollenboni** (z. B. `+1/+2` auf Montage oder `+7 %` auf Posen-/Grundfischen): geben **+0,01 % Trophäen-Chance pro Bonuspunkt/%**, aber **niemals Super-Trophäen** (die bleiben exklusiv für echte Skillpunkte!).

### 4. All-in-One Windows Desktop-Launcher (`RF4_Launcher.exe`)
Kein Hantieren mit schwarzen Konsolenfenstern oder Browser-Weboberflächen (`127.0.0.1:8080`) mehr nötig:
- **1-Klick Server Start / Stop** + **RF4 starten** (automatisch mit `-region DE`)
- **4 Live Top-Spots auf der Startseite** + **Spot-Finder für alle 18 Gewässer** (inkl. Nordmeer-Bänke)
- **Fangbuch** mit Gesamtfängen, Trophäen, Super-Trophäen & größtem Fang
- **🎄 Events & Preise:** Alle 6 RF4-Events (**Weihnachten/Neujahr 2024, 2025, 2026** sowie **7-, 8- & 9-Jahre-Jubiläum**) einzeln exklusiv ein-/ausschaltbar — inklusive **kompletten Belohnungspfaden & Pokalen** direkt im Launcher einsehbar und anhakbar!
- **🎛️ Spiel-Steuerung:** Werkstatt Sofort-Reparatur, Gesundheit/Energie-Verlust, Zustand-Pause, Happy Hour, Köderabriss-Schutz, Echolot, Beiß-Tempo, Skill-Fortschritt, Spieler-Profil (Level/Silber/Gold/Premium) & Item-Versand direkt im Launcher — während die kalibrierten Fischbestände geschützt bleiben!
- **🛡️ System, Backups & Sicherheit:** 1-Klick Datenbank-Backups (`data/backups/`), Live-Server-Logs und 1-Klick Wechsel zwischen **Lokal-Modus** und **Offiziell Online**.

| Fangbuch & Rekorde | Alle 6 Events inkl. Belohnungspfaden & Pokalen |
| --- | --- |
| ![Fangbuch](docs/screenshots/03-fangbuch.jpg) | ![Events & Preise](docs/screenshots/04-events-und-preise.jpg) |

| Spiel-Steuerung & Profil direkt im Launcher | System, Pfad, Hosts-Wechsel & Live-Logs |
| --- | --- |
| ![Spiel-Steuerung](docs/screenshots/05-spiel-steuerung.jpg) | ![System & Logs](docs/screenshots/06-system-und-logs.jpg) |

---

## 🛠️ Schritt-für-Schritt-Anleitung (für Einsteiger)

### Schritt 1: Die richtige RF4 Client-Version (`4.0.25034`) besorgen

> [!WARNING]
> **Ganz wichtig:** Der Server funktioniert **nur mit RF4 Client-Version `4.0.25034`**!
> Wenn dein Steam-Spiel bereits auf eine neuere Version geupdatet wurde, kannst du dir die Version `4.0.25034` ganz einfach und legal über die **Steam-Konsole** als separate Kopie herunterladen — dein normales Online-RF4 bleibt dabei komplett unberührt!

**So lädst du Version `4.0.25034` über Steam herunter:**
1. Öffne **Steam** und melde dich normal an.
2. Drücke auf deiner Tastatur **`Windows-Taste + R`**, gib Folgendes ein und drücke **Enter**:
   ```text
   steam://open/console
   ```
   *(In Steam erscheint jetzt oben ein neuer Reiter namens **„KONSOLE“**.)*
3. Suche dir auf **[SteamDB — Russian Fishing 4 Depot 766571](https://steamdb.info/app/766570/depot/766571/)** (im Reiter *Manifests*, nach Login mit deinem Steam-Account) die **Manifest-ID** für die Version **`4.0.25034`** heraus.
   - **App-ID:** `766570`
   - **Depot-ID (Windows 64-Bit):** `766571`
4. Gib in der Steam-Konsole folgenden Befehl ein (ersetze `<MANIFEST_ID>` durch die Nummer von SteamDB):
   ```text
   download_depot 766570 766571 <MANIFEST_ID>
   ```
5. Warte, bis Steam in der Konsole `Depot download complete` meldet (das Spiel ist ca. 30–40 GB groß, es gibt keinen Fortschrittsbalken — einfach abwarten!).
6. Öffne den angezeigten Download-Ordner (standardmäßig `C:\Program Files (x86)\Steam\steamapps\content\app_766570\depot_766571\`) und **kopiere den kompletten Inhalt in einen eigenen Ordner**, z. B.:
   ```text
   C:\Games\RF4_Lokal\
   ```
   *(Dadurch überschreibt Steam deine `4.0.25034`-Version niemals durch automatische Updates!)*

---

### Schritt 2: Server & Launcher herunterladen

#### Option A — Am einfachsten (Fertiges Release-ZIP, kein Go nötig!)
1. Lade dir rechts unter **Releases** das aktuelle **`RF4_Lokal_DE_v1.0.zip`** herunter.
2. Entpacke das ZIP in einen beliebigen Ordner ohne Sonderzeichen, z. B. `C:\RF4_Lokal_Server\`.
3. Starte per Doppelklick **`RF4_Launcher.exe`**.

#### Option B — Aus dem Quellcode selbst bauen (für Entwickler)
Voraussetzung: **Go 1.27+** ([go.dev/dl](https://go.dev/dl/))
```powershell
git clone https://github.com/enniman-source/rf4_server_simulator_DE.git
cd rf4_server_simulator_DE
.\build.ps1
go build -ldflags "-H=windowsgui" -o RF4_Launcher.exe .\cmd\launcher
.\RF4_Launcher.exe
```

---

### Schritt 3: Einmalige Einrichtung im Launcher (2 Minuten)
1. **RF4-Pfad eintragen:**
   - Öffne im Launcher links den Tab **„⚙️ System & Logs“**.
   - Trage oben unter **„RF4 Client-Pfad (`rf4_x64.exe`)“** den Pfad zu deiner `4.0.25034`-Installation ein (z. B. `C:\Games\RF4_Lokal\Game\rf4_x64.exe`) und klicke auf **„Speichern“**.
   - Sobald darunter ein grünes **`✔ Gefunden`** erscheint, passt alles! *(Der Launcher startet das Spiel automatisch auf Deutsch mit `-region DE`.)*
2. **Lokal-Modus aktivieren:**
   - Klicke rechts daneben auf **„🏠 Auf Lokal-Modus schalten“** (einmalig die Windows-Administratorabfrage bestätigen).
   - Dadurch wird `api.rf4game.ru` lokal auf `127.0.0.1` umgeleitet und das lokale Server-Zertifikat installiert.
3. **Server & Spiel starten:**
   - Klicke oben rechts auf **„▶ Server starten“** — warte kurz (beim allerersten Start ca. 5–10 Sekunden, bis die Datenbank automatisch angelegt ist), bis oben **„🟢 Alle Dienste Online“** steht.
   - Klicke auf **„🎣 RF4 starten“** — fertig!
   - Beim ersten Login im Spiel kannst du dir einfach einen beliebigen Benutzernamen & ein Passwort ausdenken (wird lokal gespeichert).

---

### Schritt 4: Sicher wieder offiziell Online spielen
Wenn du irgendwann wieder auf den **offiziellen RF4-Servern** spielen möchtest:
1. Schließe das lokale RF4-Spiel.
2. Klicke im Launcher auf **„🌐 Offiziell Online wiederherstellen“** (einmalig Adminrechte bestätigen).
3. Der Launcher stoppt alle lokalen Serverprozesse, bereinigt deine Windows-`hosts`-Datei und leert den DNS-Cache. Danach kannst du den offiziellen RF4-Launcher wieder völlig risikofrei starten!

---

## 🧪 Automatisierte Tests & Qualitätssicherung

```powershell
# Standard-Testsuite inkl. Launcher, i18n, Spot-Zonen, Rig-Skillpunkte & Ökologie
go test ./cmd/launcher/... ./internal/i18n/... ./internal/ecology/... ./internal/store/... ./internal/gameserver/...

# Tiefen-Audit über alle 18 Gewässer × Hotspots & Kaltzonen × 62 Angelmethoden
$env:RF4_DEEP_AUDIT='1'
go test -v -timeout 10m ./internal/gameserver -run 'TestDeepAll18WatersFullAudit|TestDeepAll18WatersWave2AllRigs'
```

---

## 📜 Lizenz & Danksagung

- **Lizenz:** [MIT License](LICENSE)
- **Original-Projekt (Upstream):** Großer Dank an die Entwickler und Mitwirkenden von **[OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator)**!
- **Community-Datenquellen (Inspiration & Verifikation):** [de.rf4-stat.com](https://de.rf4-stat.com/) & [rf4-spots.de](https://www.rf4-spots.de/).
