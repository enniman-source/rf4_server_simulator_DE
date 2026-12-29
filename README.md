# 🎣 RF4 Server Simulator (Deutsche Community Edition)

[![CI](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml/badge.svg)](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/enniman-source/rf4_server_simulator_DE?label=Release&color=d9b980)](https://github.com/enniman-source/rf4_server_simulator_DE/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/enniman-source/rf4_server_simulator_DE/total?label=Downloads&color=7db9c2)](https://github.com/enniman-source/rf4_server_simulator_DE/releases)
[![Discord](https://img.shields.io/badge/Discord-Deutsche%20Community-5865F2?logo=discord&logoColor=white)](https://discord.gg/a8HkUHWxYp)
[![RF4 Client](https://img.shields.io/badge/RF4%20Client-4.0.25034-25363d)](#schritt-1-die-richtige-rf4-client-version-4025034-besorgen)
[![Lizenz](https://img.shields.io/github/license/enniman-source/rf4_server_simulator_DE?label=Lizenz&color=2e7d5b)](LICENSE)

**Deutsch** · [English](README.en.md) · [💬 Discord-Community](https://discord.gg/a8HkUHWxYp) · [Original-Projekt (OpenFisherCommunity)](https://github.com/OpenFisherCommunity/rf4_server_simulator)

Eine auf **Deutsch lokalisierte**, überarbeitete und mit eigenem **Desktop-Launcher** ausgestattete Community-Edition des lokalen Server-Simulators für **Russian Fishing 4 (RF4)** auf Basis von [OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator) (MIT-Lizenz).

Damit kannst du Russian Fishing 4 komplett **offline und lokal auf deinem eigenen PC** (oder im privaten LAN mit Freunden) spielen. Enthalten sind alle 18 Gewässer, eine dynamische Spot-Rotation, eine eigene Event-Steuerung und ein kompakter Desktop-Launcher ohne Browser-Weboberfläche.

![RF4 Lokal Launcher: Startseite mit Ampel & 3 Gratis-Farm-Spots](docs/screenshots/01-startseite-top-spots.jpg)

> [!IMPORTANT]
> **Wichtige Hinweise zu Version, Rechtlichem & Support:**
> - **Benötigter Spielclient:** Du brauchst deinen eigenen **RF4 Client in Version `4.0.25034`** (eine Anleitung zum Herunterladen über Steam findest du weiter unten). Dieses Repository enthält **keine** Spieldateien, keine Client-Binaries und keine urheberrechtlich geschützten Karten-Assets.
> - **Kein offizieller Support:** Dies ist ein kostenloses, privates Community-Projekt ohne Garantie oder offiziellen Support. Bei Fragen zur Einrichtung, Ideen oder Fehlermeldungen kannst du jederzeit gerne ein **GitHub Issue**, eine **Discussion** oder unseren [Discord-Server](https://discord.gg/a8HkUHWxYp) nutzen.
> - **Nur lokal / privates LAN:** Nicht für öffentliche oder kommerzielle Privatserver gedacht. Klicke im Launcher vor dem normalen Online-Spielen einfach auf **„🌐 Offiziell Online wiederherstellen“**, dann ist deine Windows-`hosts` wieder im Originalzustand.

---

## ✨ Was ist hier anders als in der Standard-Version?

Die originale Open-Source-Basis ist technisch sehr stark, war aber im Auslieferungszustand vor allem auf die chinesische Community ausgerichtet. Beim Angeln selbst gab es noch deutliche Lücken bei Fischverteilung, Köderlogik, Montagen und deutschen Übersetzungen.

In dieser **Deutschen Community Edition** wurden alle 18 Gewässer, alle Fischarten und alle Angelmethoden systematisch neu aufgebaut und intensiv getestet:

### 1. Echte RF4-Datenbasis aus Community-Quellen
Die Spot-Koordinaten, Untergründe, Fischverteilungen und Ködervorlieben wurden nicht frei erfunden, sondern anhand realer Fangdaten und offizieller Community-Daten komplett abgeglichen:
- **[de.rf4-stat.com](https://de.rf4-stat.com/):** Komplette Auswertung der Fangdaten, Heatmaps, Köder-Rankings, Echolot-Bänke im Europäischen Nordmeer sowie aller offiziellen deutschen RF4-Fischnamen.
- **[rf4-spots.de](https://www.rf4-spots.de/):** Übernahme von über 500 bekannten Community-Spots inklusive Uferpositionen, Wurfweiten, Tiefen und Bodenarten.

Jedes einzelne Gewässer wurde dabei genau geprüft, damit die Fische dort stehen, wo sie auch wirklich hingehören: passend zu Tiefe und Untergrund wie Sand, Kies, Schlamm, Kraut oder Muschelbänken.

### 2. Aktive Spots, schwächere Zonen und Spot-Rotation
Nicht an jeder Stelle eines Gewässers beißt jeder Fisch gleich gut. In jedem Gewässer gibt es aktive Top-Spots, schwächere Randbereiche und ruhigere Zonen abseits der Hotspots. Die aktiven Spots wechseln regelmäßig durch, sodass es sich lohnt, die Gewässer zu erkunden und verschiedene Stellen zu probieren.

Wer nicht lange suchen möchte, kann im eingebauten **Live Spot-Finder** im Launcher nachsehen, welche Spots auf allen 18 Gewässern aktuell laufen, inklusive Position, Ziel, Clip, Tiefe und passenden Ködern.

![Live Spot-Finder für alle 18 Gewässer](docs/screenshots/02-spot-finder.png)

### 3. Realistische Köder, Rigs und Trophäen
- **Abgestimmte Ködervorlieben:** Die Fische nehmen die zu ihnen passenden Köder und beißen nicht mehr einfach auf unpassende Fehlköder. Auch Tages- und Nachtaktivität sowie das Beißverhalten bei Grund-, Posen- und Spinnmethoden wurden sauber angepasst.
- **Realistische Trophäenmechanik:** Trophäen und Super-Trophäen sind ausgewogen in die Spielmechanik eingebaut, sodass sie wieder etwas Besonderes bleiben.
- **Montagen, Rigs und Skillpunkte:** Die verschiedenen Montagen und Rigs (darunter auch Zig-Rig, Maggot-Rig, Chod-Rig, Hinged Stiff, Pop-Up, Snowman, Method sowie klassische Grund- und Posenmontagen) sind direkt in der Spielmechanik umgesetzt und berücksichtigen Tiefe, Untergrund und Zielfisch. Auch investierte Skillpunkte in die aktive Montage sowie Ruten- und Rollenboni fließen sauber in die Berechnung ein.

### 4. Windows Desktop-Launcher (`RF4_Launcher.exe`)
Alles läuft kompakt über eine lokale Desktop-Oberfläche ohne separate Weboberfläche:
- **Server-Steuerung & Status-Ampel:** Server mit einem Klick starten/stoppen, RF4 auf Deutsch (`-region DE`) starten und per Status-Ampel direkt sehen, ob Lokal-Modus oder Offiziell Online aktiv und der Server spielbereit ist.
- **Startseite & 18-Gewässer-Spot-Finder:** Kostenlose Basis-Spots direkt auf der Startseite; der komplette Spot-Finder über alle 18 Gewässer lässt sich per Angelpunkte-Pass freischalten.
- **Quests & 30-Tage-Login-Bonus:** Mehrstufige Wochen-Quests mit automatischer Fang-Auswertung aus der lokalen Datenbank sowie ein täglicher Login-Kalender ohne Reset bei verpassten Tagen.
- **Punkte-Shop:** Ersammelte Angelpunkte lassen sich gegen In-Game-Belohnungen, Goldköder, Überraschungspakete oder Wunsch-Items einlösen.
- **Fangbuch & Persönliche Rekorde:** Statistik-Übersicht sowie Tabelle der letzten 30 Fänge inkl. Gewässer, Spot, Köder, Methode, Silber, EP und Punkten.
- **System & Backups:** Datenbank-Backups per Klick (`data/backups/`), Live-Logs, sauberes Beenden beim Fensterschließen und schneller Hosts-Wechsel zwischen Lokal-Modus und Offiziell Online.

| Fangbuch & Statistiken (letzte 30 Fänge) | Wochen-Questreihe & 30-Tage-Login-Bonus |
| --- | --- |
| ![Fangbuch](docs/screenshots/03-fangbuch.jpg) | ![Quests & Login-Bonus](docs/screenshots/04-quests-und-login.jpg) |

| Punkte-Shop mit Goldködern & Belohnungen | System, Pfad, Hosts-Wechsel & Live-Logs |
| --- | --- |
| ![Punkte-Shop](docs/screenshots/05-punkte-shop.jpg) | ![System & Logs](docs/screenshots/06-system-und-logs.png) |

### 5. Neu in Version 1.1.2
- **Charakter-Verwaltung im Launcher:** Über **„👤 + Charakter“** legst du jederzeit neue Level-1-Charaktere an oder löschst Charaktere samt Account wieder komplett. Der Benutzername wird danach sofort wieder frei. Vor jedem Löschen erstellt der Launcher automatisch ein Datenbank-Backup.
- **Level-Up-Belohnungen:** Beim Aufstieg gibt es Startsets (Posen-, Feeder-, Spinn- und Baitcast-Sets, Naturköder und Kunstköder) sowie kurze Premium-Gutscheine zum selbst Einlösen. So kommst du ohne teuren Silber-Start direkt ins Angeln.
- **Mehr Skillpunkte am Anfang:** In den ersten Leveln gibt es 2 statt 1 Skillpunkt pro Level-Up.
- **Echte Premium-Vorteile:** Mit aktivem Premium sind Geschäfte und Werkstatt günstiger, und Fischverkauf sowie Café-Aufträge bringen mehr Silber.
- **Begehbare Spots & genauerer Kompass:** Alle Spots wurden gegen die Karten geprüft. Jeder Standpunkt ist zu Fuß oder per Boot erreichbar, die Wurflinien führen über Wasser, und der Spot-Finder nutzt einen 16-Wege-Kompass. Dazu kommt eine zoombare Gewässerkarte, die ohne Spiel-Assets auskommt.
- **Wochen-Quests mit Neuwürfeln:** Die Quests passen sich deinem Level an, und pro Stufe darfst du einmal gratis neu würfeln.
- **Behobene Fehler:** Login-Absturz bei aktivem Ingame-Wettbewerb, Maggot-Rig mit Karpfenhaken, Zig-Rig-Tiefe, Happy-Hour-Fehler beim Abholen von Quest-Belohnungen und seltene Fische wie die Goldschleie, die jetzt wirklich selten bleiben.

---

## 🛠️ Schritt-für-Schritt-Anleitung (für Einsteiger)

### Schritt 1: Die richtige RF4 Client-Version (`4.0.25034`) besorgen

> [!WARNING]
> **Ganz wichtig:** Der Server funktioniert **nur mit RF4 Client-Version `4.0.25034`**!
> Wenn dein Steam-Spiel bereits auf eine neuere Version geupdatet wurde, kannst du dir Version `4.0.25034` legal über die **Steam-Konsole** als separate Kopie herunterladen. Dein normales Online-RF4 bleibt dabei komplett unberührt.

**So lädst du Version `4.0.25034` über Steam herunter:**
1. Öffne **Steam** und melde dich normal an.
2. Drücke auf deiner Tastatur **`Windows-Taste + R`**, gib Folgendes ein und drücke **Enter**:
   ```text
   steam://open/console
   ```
   *(In Steam erscheint jetzt oben ein neuer Reiter namens **„KONSOLE“**.)*
3. Suche dir auf **[SteamDB: Russian Fishing 4 Depot 766571](https://steamdb.info/app/766570/depot/766571/)** (im Reiter *Manifests*, nach Login mit deinem Steam-Account) die **Manifest-ID** für die Version **`4.0.25034`** heraus.
   - **App-ID:** `766570`
   - **Depot-ID (Windows 64-Bit):** `766571`
4. Gib in der Steam-Konsole folgenden Befehl ein (ersetze `<MANIFEST_ID>` durch die Nummer von SteamDB):
   ```text
   download_depot 766570 766571 <MANIFEST_ID>
   ```
5. Warte, bis Steam in der Konsole `Depot download complete` meldet. Das Spiel ist rund 30 bis 40 GB groß und zeigt keinen Fortschrittsbalken, daher einfach kurz abwarten.
6. Öffne den angezeigten Download-Ordner (standardmäßig `C:\Program Files (x86)\Steam\steamapps\content\app_766570\depot_766571\`) und **kopiere den kompletten Inhalt in einen eigenen Ordner**, zum Beispiel:
   ```text
   C:\Games\RF4_Lokal\
   ```
   *(So überschreibt Steam deine `4.0.25034`-Version niemals durch automatische Updates.)*

---

### Schritt 2: Server & Launcher herunterladen

#### Option A: Am einfachsten (Fertiges Release-ZIP, kein Go nötig)
1. Lade dir rechts unter **Releases** das aktuelle **`RF4_Lokal_DE_v1.1.1.zip`** herunter.
2. Entpacke das ZIP in einen beliebigen Ordner ohne Sonderzeichen, zum Beispiel `C:\RF4_Lokal_Server\`.
3. Starte per Doppelklick **`RF4_Launcher.exe`**.

#### Option B: Aus dem Quellcode selbst bauen (für Entwickler)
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
   - Sobald darunter ein grünes **`✔ Gefunden`** erscheint, passt alles. *(Der Launcher startet das Spiel automatisch auf Deutsch mit `-region DE`.)*
2. **Lokal-Modus aktivieren:**
   - Klicke rechts daneben auf **„🏠 Auf Lokal-Modus schalten“** und bestätige einmalig die Windows-Administratorabfrage.
   - Dadurch wird `api.rf4game.ru` lokal auf `127.0.0.1` umgeleitet und das lokale Server-Zertifikat eingerichtet.
3. **Server & Spiel starten:**
   - Klicke oben rechts auf **„▶ Server starten“**. Beim allerersten Start dauert es etwa 5 bis 10 Sekunden, bis die Datenbank angelegt ist und oben **„🟢 Alle Dienste Online“** steht.
   - Klicke auf **„🎣 RF4 starten“**.
   - Beim ersten Login im Spiel kannst du dir einfach einen beliebigen Benutzernamen und ein Passwort ausdenken (wird lokal gespeichert).

---

### Schritt 4: Sicher wieder offiziell Online spielen
Wenn du wieder auf den **offiziellen RF4-Servern** spielen möchtest:
1. Schließe das lokale RF4-Spiel.
2. Klicke im Launcher auf **„🌐 Offiziell Online wiederherstellen“** und bestätige die Adminabfrage.
3. Der Launcher stoppt alle lokalen Serverprozesse, bereinigt deine Windows-`hosts`-Datei und leert den DNS-Cache. Danach kannst du den offiziellen RF4-Launcher wieder ganz normal starten.

---

## 🧪 Automatisierte Tests & Qualitätssicherung

```powershell
# Standard-Testsuite inkl. Launcher, i18n, Spot-Zonen, Rig-Skillpunkte & Ökologie
go test ./cmd/launcher/... ./internal/i18n/... ./internal/ecology/... ./internal/store/... ./internal/gameserver/...

# Tiefen-Audit über alle 18 Gewässer, Hotspots, Kaltzonen und Angelmethoden
$env:RF4_DEEP_AUDIT='1'
go test -v -timeout 10m ./internal/gameserver -run 'TestDeepAll18WatersFullAudit|TestDeepAll18WatersWave2AllRigs'
```

---

## 📜 Lizenz & Danksagung

- **Lizenz:** [MIT License](LICENSE)
- **Original-Projekt (Upstream):** Großer Dank an die Entwickler und Mitwirkenden von **[OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator)**.
- **Community-Datenquellen:** [de.rf4-stat.com](https://de.rf4-stat.com/) & [rf4-spots.de](https://www.rf4-spots.de/).

<details>
<summary>🔧 Hinweise für Tester & Sandbox-Modus (optional)</summary>

Standardmäßig startet der Launcher im normalen Angelpunkte-Modus, damit der Spielfortschritt und das Spot-Entdecken langfristig spannend bleiben.

Wer zum Testen, für lokale LAN-Runden oder im freien Sandbox-Modus Zugriff auf die erweiterte **Spiel-Steuerung** (Komfort-Regeln, Spieler-Profil, Silber/Gold, direkter Item-Versand und alle Spots ohne Punktekosten) benötigt, öffnet im Launcher den Tab **🎁 Punkte-Shop**, gibt im Suchfeld unter **„Wunsch-Item gegen Angelpunkte“** den Code **`rf4SuperAdmin`** ein und klickt auf **Suchen**. Der Tab **🎛️ Spiel-Steuerung** wird damit für die laufende Sitzung eingeblendet und lässt sich jederzeit wieder ausblenden.

Mit dem Code **`rf4TopEvent`** im selben Suchfeld lässt sich außerdem der Tab **🎄 Events & Preise** für die klassischen Weihnachts-, Neujahrs- und Jubiläums-Events (inkl. Belohnungspfaden und Pokalen) für die laufende Sitzung einblenden.

</details>
