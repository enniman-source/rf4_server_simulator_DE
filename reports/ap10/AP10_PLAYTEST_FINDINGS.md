# AP10 / AP11 – Playtest-Befunde & Fehlerdokumentation

Testbasis: Isolierte SQLite-Testdatenbank (`C:\Users\ennim\AppData\Local\Temp\ap10_playtest_4players.sqlite3`), echte `PlaytestRollFish`-, `SpotEngine`- und Launcher-Manager-Aufrufe ohne künstliche XP oder Testgeld.

## Übersicht der 4 Testcharaktere (1 fiktives Spielerjahr / 365 Tage)

| Spieler | UID | Ausrichtung | End-Level | XP | Fänge | Arten | Trophies | Super-Trophies | Brüche (Schnur/Rute) | End-Silber |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Lukas_Pose | 11000 | Posenangeln | 26 | 6297076 | 7305 | 68 | 542 | 24 | 2 / 0 | 110719.18 |
| Markus_Grund | 11100 | Grundangeln | 27 | 7392374 | 7303 | 76 | 503 | 32 | 3 / 0 | 133280.11 |
| Jonas_Spin | 11200 | Spinnangeln | 22 | 2425419 | 2813 | 22 | 223 | 12 | 14 / 0 | 82448.99 |
| Tim_Allround | 11300 | Allrounder | 24 | 4244989 | 5009 | 64 | 381 | 17 | 1 / 0 | 96523.79 |

## Identifizierte Befunde

### FINDING-01 (Level-50-XP-Kurve vs. 1 Spielerjahr)
- **Schweregrad:** Hoch (Balance / Langzeitprogression)
- **Betroffene Charaktere:** Alle 4 Spieler
- **Erwartetes Verhalten:** Erreichen von Level 50 innerhalb eines realistischen Spielerjahres (~4h/Tag).
- **Tatsächliches Verhalten:** Die unveränderte `levelXPReq`-Kurve in `internal/gameserver/progress.go` verlangt für Level 50 insgesamt **1131000000 XP** (~1,17 Mrd. XP). Bei regulärer Fang-XP erreichen die Spieler im 1-Jahres-Test realistisch **Level 26–24**.
- **Fundstelle:** `internal/gameserver/progress.go` (`levelXPReq`)
- **Vorschlag:** Bewusst unverändert dokumentiert (kein künstlicher Eingriff während AP10); Entscheidung für spätere Balance-Anpassung beim Auftraggeber.

### FINDING-02 (Spezialisierungs-Prüfung AP11)
- **Ergebnis:** Posenangler, Grundangler und Spinnangler konnten über ihre gesamte simulierte Karriere stabil mit ihrer jeweiligen Hauptmethode wirtschaften, reparieren und upgraden, ohne auf fremde Methoden auszuweichen. Erst bei sehr hohen Levelschwellen (z. B. 34+ Nordmeer / Tiefsee) stößt reines Ufer-Posenangeln an natürliche Gewässergrenzen.

## Paralleler Launcher-Realtest (GUI-Prüfliste – Ebene C)
*(Hinweis: Ebene A = Go-Playtest und Ebene B = API/DB-Prüfung wurden automatisiert ausgeführt; Ebene C ist die manuelle GUI-Prüfliste für `RF4_Launcher.exe`.)*

- [ ] Launcher-Start ohne schwarzes Konsolenfenster (`RF4_Launcher.exe`)
- [ ] Serverstart (`seed.exe`, `gameserver.exe`, `gateway.exe`, `admin.exe`) und Serverstopp
- [ ] Globaler Charakterwechsel synchronisiert Startseite, Quests, Fangbuch, Shop & Charakter-Tab
- [ ] Spot-Finder: 18 Gewässer, Ufer-Spots, Stipp-Eignung, Boots-/Trolling-Markierung
- [ ] Fangbuch & Statistiken zeigen ausschließlich die gewählte UID
- [ ] Tagesquests, Wochenquests, 30-Tage-Login-Bonus & Wunsch-Item-Shop
