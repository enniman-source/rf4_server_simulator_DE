# AP12 – Export-Integrität & Rückverfolgbarkeit

## 1. Gefundene Mängel in den AP11-Exporten
1. **`ap10_catches.csv`:** Auf `2.000` Zeilen gekappt (nur `Lukas_Pose`), obwohl `23.641` Fänge in der DB lagen.
2. **`ap10_daily_timeline.csv`:** Enthielt nur jeden 15. Tag (`19` Zeilen je Spieler).
3. **Fehlende `Run-ID`:** Es fehlte eine eindeutige `Run-ID`, mit der CSV-Dateien, Markdown-Berichte und SQLite-Backup eindeutig demselben Lauf zugeordnet werden können (sichtbar an der Abweichung `End-Level 22 vs 24` bei `Jonas_Spin`).

## 2. Verbindlicher Standard für alle neuen Exporte (ab Phase 4)
- Jeder Testlauf generiert eine eindeutige `Run-ID` (z. B. `AP12-20261230-183000`).
- Jede CSV-Datei führt `Run_ID` als erste Spalte (oder im begleitenden Manifest `AP12_EXPORT_MANIFEST.md`) mit:
  - Vollständigkeitskennzeichnung (`VOLLSTAENDIG` vs. `STICHPROBE` inkl. Dateinamen-Markierung `*_sample.csv` bei Stichproben)
  - exakte Zeitspanne, UIDs, Anzahl geschriebener vs. gesamter Datensätze und Pfad der gesicherten Testdatenbank.
- Vollständige Historien (`ap12_catches_full.csv`, `ap12_daily_timeline_full.csv`, `ap12_economy_full.csv`, `ap12_skill_nodes.csv`) ohne stille Kappung!
