# Änderungsprotokoll — Deutsche Community Edition (DE / EN)

Dieses Dokument fasst alle wesentlichen Unterschiede zwischen der **Deutschen Community Edition** und dem ursprünglichen Upstream-Stand von `OpenFisherCommunity/rf4_server_simulator` zusammen.

---

## 1. Lokalisierung & Bedienung (DE)
- **Admin-Weboberfläche:** Vollständig auf Deutsch umgestellt; fehleranfällige Client-Auto-Übersetzung entfernt.
- **Konfiguration:** `config.example.yaml` komplett auf Deutsch mit Region `DE` als Standard.
- **Windows-Skripte im Hauptverzeichnis:**
  - `RF4_Lokal_Starten.bat` — schaltet `hosts` lokal, installiert das lokale Zertifikat, startet Server & Client (`-region DE`).
  - `RF4_Lokal_Stoppen.bat` — beendet zuverlässig `admin.exe`, `gateway.exe` und `gameserver.exe` inkl. Prozessprüfung.
  - `RF4_Official_Wiederherstellen.bat` — beendet alle lokalen Serverprozesse, stellt `hosts` sauber zurück und leert den DNS-Cache für offizielles Online-Spielen.
- **Werkstatt-Fix:** Sofortige Gold-Reparaturen ohne fehlerhafte 5h-Wartezeit.

## 2. 4-Säulen-Biologie & Köder-Realismus (Alle 18 Gewässer)
- **Strikte biologische Fischklassen (`internal/gameserver/lure_realism.go`):**
  - Reine Friedfische beißen niemals auf Blinker, Spinner, Wobbler, Jigs, Fischfetzen, Köderfisch oder Frosch.
  - Strenge Raubfische (Hecht, Zander, Lachse, Taimen, Forellen) beißen niemals auf Teig, Brei, Brot, Mais oder Regenwurm.
  - Filternde Muscheln (Fluss-/Wandermuschel) beißen nur auf Kleinstnahrung, niemals auf Boilies, Pellets, Teig oder Fischfetzen.
  - Pelagische Maränen & Renken (Zwergmaräne, Felchen, Peled, Stint) beißen niemals auf Karpfen-Boilies/Pellets/Tigernüsse und stehen nicht in flachen `< 2,5 m` Schilfbuchten.
  - Flussbarsch auf toten `Fischfetzen` realistisch reduziert (Tag `0,10×`, Nacht `0,02×`), damit Quappe, Aal, Wels, Zander & Krebs dominieren.
- **Karpfen- & Boilie-Logik (`internal/gameserver/amber_lake_rules.go`):**
  - Geschmacksfamilien (Süß, Frucht, Gewürz, Wurm, Fisch/Fleisch) und Maulgrößen-Filter für alle 17 Süßwasser-Gewässer.
  - Große Boilies/Pop-Ups (`20–26 mm`) drücken den Untermaß-Anteil deutlich Richtung Chat-Größe (z. B. Spiegelkarpfen von ~33 % auf ~4 % Untermaß), ohne Trophäen künstlich aufzublähen.
- **Alle 62 RF4-Angelmethoden (Rigs `1–35` & Nordmeer `50–60`) repariert:**
  - `Zig-Rig` (`baitType 17`), `Flohkrebs` (`baitType 12`), `Nordmeer Pilker / Solvpilk 500` (`lureType 6`), `Nordmeer Jakobsmuschel & Miesmuschel` (`baitType 16`), `Hair-Jig` (`lureType 19`), `Spinnerbait` (`lureType 20`), `Topwater Maus Nacht` (`lureType 10`), `Frosch-Pose` (`baitfrog`) und `Köderfisch-Grundmontage` (`RigType 17` inkl. Hecht-Boden-Toleranz).

## 3. Gewässer-Datenbasis, Spots & 3-Zonen-Rotation
- **Migrationen bis `v150` (`internal/store/migrations/`):**
  - Integration von **501 Community-Spots (`rf4-spots.de`)** sowie 30/60-Tage-Fang-Heatmaps & Köderpräferenzen (`rf4-stat.com`) über alle **18 Gewässer**.
  - Realistische Grund-Gewichtungen (keine überproportionalen Rapfen, Zobel, Don-Kaulbarsche oder Muscheln mehr).
  - Reale Wassertiefe am Wurf-Spot auch für Spinn- und Grundmontagen (`maskWaterDepthM`), realistische Flachfluss-Angriffszone für Spinnköder (z. B. Belaja/Windenbach) und korrekte Oberflächen-/Posen-Tiefen für Ukelei, Hasel, Frosch, Gründling & Co.
- **3-Zonen-Spot-Engine (`internal/gameserver/spot_zones.go`):**
  - Gestaffelte **5-Stunden-Spot-Rotation** je `(Gewässer, Fischart)`.
  - **Kern-Spot (0–12 m):** 100 % Aktivität + volle Trophy- & Super-Trophy-Chance.
  - **Rand-Mischzone (12–25 m):** gemischter Beifang, Chat-Größen, 5 % Rest-Trophy-Chance, keine Super-Trophies.
  - **Kalter Spot (>25 m):** Grundrauschen (~65 % Chat-Größe für Kaffee-Aufträge & Silber), garantiert `0,00 %` Trophy / Super-Trophy.
  - **Tiefenloch-Bonus:** In echten Tiefenlöchern (≥ P85 & ≥ 3 m) stehen verstärkt Wels, Zander, Quappe, Stör, Aal, große Brachsen & Großkarpfen.

## 4. Trophäen-, Größen- & Biss-Tempo-Balance
- **Trophy- & Super-Trophy-Raten (über 54.000 Stichproben je Gewässer verifiziert):**
  - Ungefüttert (Daily): ~64 % Chat-Größe, **~0,8–1,2 % Trophy**, **~0,15–0,30 % Super-Trophy**.
  - Aktiv angefüttert: ~78 % Chat-Größe, **~2,5–3,8 % Trophy**, **~0,45–0,75 % Super-Trophy**.
- **Biss-Tempo & Spielgefühl:**
  - Direkteres Grundruten-Beißverhalten (kein endloses Posen-Zuppeln auf Feeder/Picker).
  - Nachtaktive Arten (Aal tagsüber gesperrt, Don-Kaulbarsch & Flusskrebs stark nachtaktiv).
  - Kupfersee realistisch gedrosselt (~39,6 s Ø Grund-Wartezeit statt Dauerbiss).

## 5. Automatisierte Testabdeckung (English Summary)
- **Wave 1 Deep Audit (`deep_18_waters_audit_test.go`):** `9,372` scenarios (18 waters × hotspots + cold spots × 26 freshwater / 6 marine methods) — **0 violations**.
- **Wave 2 All-Rigs Audit (`deep_18_waters_wave2_test.go`):** `12,972` scenarios (18 waters × hotspots + cold spots × 36 remaining freshwater / 8 marine methods) — **0 violations**.
- **18-Water Matrix (`all_18_waters_matrix_test.go`):** `405` fast regression scenarios run on every `go test`.
- **Weight, Trophy & Pacing Audit (`weight_trophy_pacing_test.go`):** `54,000+` grade/weight samples across all 18 waters, `24,000` boilie/hook selectivity samples, all `253` `fish_grade_lines` validated, plus per-water bite delay verification.
